package postgres

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// SandboxSession is a short-lived visitor identity. The plaintext token is
// never stored; only its fixed-size digest reaches PostgreSQL.
type SandboxSession struct {
	ID        string
	TokenHash []byte
	CreatedAt time.Time
	ExpiresAt time.Time
}

type SandboxRunEvent struct {
	Seq        int
	StepType   string
	Attempt    int
	State      string
	ReasonCode string
	Detail     []byte
	CreatedAt  time.Time
}

type SandboxRun struct {
	ID             string
	SessionID      string
	IdempotencyKey string
	RequestHash    []byte
	Scenario       string
	City           string
	State          string
	Steps          []byte
	Weather        []byte
	CreatedAt      time.Time
	ExpiresAt      time.Time
	Events         []SandboxRunEvent
}

func (s *Store) CreateSandboxSession(ctx context.Context, id string, tokenHash []byte, ttl time.Duration) (SandboxSession, error) {
	var out SandboxSession
	if ttl <= 0 || ttl > 4*time.Hour {
		return out, errors.New("store: sandbox session ttl must be between 0 and 4 hours")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return out, fmt.Errorf("sandbox session begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('rellia.sandbox.session-cap'))`); err != nil {
		return out, fmt.Errorf("sandbox capacity lock: %w", err)
	}
	// Bounded cleanup keeps abandoned visitor data from growing without bound.
	if _, err := tx.Exec(ctx, `DELETE FROM rellia_sandbox_session WHERE id IN (
		SELECT id FROM rellia_sandbox_session WHERE expires_at <= now() ORDER BY expires_at LIMIT 500)`); err != nil {
		return out, fmt.Errorf("sandbox session cleanup: %w", err)
	}
	var active int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM rellia_sandbox_session WHERE expires_at > now()`).Scan(&active); err != nil {
		return out, fmt.Errorf("sandbox active session count: %w", err)
	}
	if active >= 2000 {
		return out, SandboxCapacityError{}
	}
	if err := tx.QueryRow(ctx, `INSERT INTO rellia_sandbox_session (id, token_hash, expires_at)
		VALUES ($1, $2, now() + $3 * interval '1 second') RETURNING id::text, token_hash, created_at, expires_at`, id, tokenHash, ttl.Seconds()).
		Scan(&out.ID, &out.TokenHash, &out.CreatedAt, &out.ExpiresAt); err != nil {
		return out, fmt.Errorf("sandbox session insert: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return SandboxSession{}, fmt.Errorf("sandbox session commit: %w", err)
	}
	return out, nil
}

func (s *Store) FindSandboxSession(ctx context.Context, tokenHash []byte) (SandboxSession, error) {
	var out SandboxSession
	err := s.pool.QueryRow(ctx, `SELECT id::text, token_hash, created_at, expires_at
		FROM rellia_sandbox_session WHERE token_hash = $1 AND expires_at > now()`, tokenHash).
		Scan(&out.ID, &out.TokenHash, &out.CreatedAt, &out.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, ErrSandboxSessionNotFound
	}
	if err != nil {
		return out, fmt.Errorf("sandbox session lookup: %w", err)
	}
	return out, nil
}

func (s *Store) FindSandboxRunByIdempotency(ctx context.Context, sessionID, key string, requestHash []byte) (SandboxRun, bool, error) {
	var id string
	var storedHash []byte
	err := s.pool.QueryRow(ctx, `SELECT id::text, request_hash FROM rellia_sandbox_run
		WHERE session_id = $1 AND idempotency_key = $2 AND expires_at > now()`, sessionID, key).Scan(&id, &storedHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return SandboxRun{}, false, nil
	}
	if err != nil {
		return SandboxRun{}, false, fmt.Errorf("sandbox idempotency lookup: %w", err)
	}
	if !bytes.Equal(storedHash, requestHash) {
		return SandboxRun{}, false, SandboxIdempotencyConflictError{Key: key}
	}
	run, err := readSandboxRun(ctx, s.pool, sessionID, id)
	if err != nil {
		return SandboxRun{}, false, err
	}
	return run, true, nil
}

func (s *Store) CreateSandboxRun(ctx context.Context, in SandboxRun) (SandboxRun, bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return SandboxRun{}, false, fmt.Errorf("sandbox run begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var expires time.Time
	var used int
	if err := tx.QueryRow(ctx, `SELECT expires_at, run_count FROM rellia_sandbox_session
		WHERE id = $1 AND expires_at > now() FOR UPDATE`, in.SessionID).Scan(&expires, &used); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SandboxRun{}, false, ErrSandboxSessionNotFound
		}
		return SandboxRun{}, false, fmt.Errorf("sandbox session lock: %w", err)
	}
	var existingID string
	var existingHash []byte
	err = tx.QueryRow(ctx, `SELECT id::text, request_hash FROM rellia_sandbox_run
		WHERE session_id = $1 AND idempotency_key = $2`, in.SessionID, in.IdempotencyKey).Scan(&existingID, &existingHash)
	if err == nil {
		if !bytes.Equal(existingHash, in.RequestHash) {
			return SandboxRun{}, false, SandboxIdempotencyConflictError{Key: in.IdempotencyKey}
		}
		out, err := readSandboxRun(ctx, tx, in.SessionID, existingID)
		if err != nil {
			return SandboxRun{}, false, err
		}
		if err := tx.Commit(ctx); err != nil {
			return SandboxRun{}, false, fmt.Errorf("sandbox replay commit: %w", err)
		}
		return out, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return SandboxRun{}, false, fmt.Errorf("sandbox idempotency lookup: %w", err)
	}
	if used >= 8 {
		return SandboxRun{}, false, SandboxQuotaError{}
	}
	if _, err := tx.Exec(ctx, `UPDATE rellia_sandbox_session SET run_count = run_count + 1 WHERE id = $1`, in.SessionID); err != nil {
		return SandboxRun{}, false, fmt.Errorf("sandbox session quota update: %w", err)
	}
	in.ExpiresAt = expires
	if err := tx.QueryRow(ctx, `INSERT INTO rellia_sandbox_run
		(id, session_id, idempotency_key, request_hash, scenario, city, state, steps, weather, expires_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING created_at`, in.ID, in.SessionID, in.IdempotencyKey, in.RequestHash, in.Scenario, in.City,
		in.State, in.Steps, nullableJSON(in.Weather), expires).Scan(&in.CreatedAt); err != nil {
		return SandboxRun{}, false, fmt.Errorf("sandbox run insert: %w", err)
	}
	for _, event := range in.Events {
		if _, err := tx.Exec(ctx, `INSERT INTO rellia_sandbox_event
			(session_id,run_id,seq,step_type,attempt,state,reason_code,detail,created_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`, in.SessionID, in.ID, event.Seq, event.StepType,
			event.Attempt, event.State, event.ReasonCode, defaultJSON(event.Detail), event.CreatedAt); err != nil {
			return SandboxRun{}, false, fmt.Errorf("sandbox event insert: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return SandboxRun{}, false, fmt.Errorf("sandbox run commit: %w", err)
	}
	in.Weather = append([]byte(nil), in.Weather...)
	return in, false, nil
}

func (s *Store) ListSandboxRuns(ctx context.Context, sessionID string) ([]SandboxRun, error) {
	rows, err := s.pool.Query(ctx, `SELECT id::text, session_id::text, idempotency_key, request_hash,
		scenario, city, state, steps, weather, created_at, expires_at FROM rellia_sandbox_run
		WHERE session_id = $1 AND expires_at > now() ORDER BY created_at DESC, id LIMIT 8`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("sandbox runs query: %w", err)
	}
	defer rows.Close()
	var out []SandboxRun
	for rows.Next() {
		var run SandboxRun
		if err := rows.Scan(&run.ID, &run.SessionID, &run.IdempotencyKey, &run.RequestHash,
			&run.Scenario, &run.City, &run.State, &run.Steps, &run.Weather, &run.CreatedAt, &run.ExpiresAt); err != nil {
			return nil, fmt.Errorf("sandbox run scan: %w", err)
		}
		events, err := readSandboxEvents(ctx, s.pool, run.SessionID, run.ID)
		if err != nil {
			return nil, err
		}
		run.Events = events
		out = append(out, run)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sandbox runs iteration: %w", err)
	}
	return out, nil
}

func (s *Store) GetSandboxRun(ctx context.Context, sessionID, runID string) (SandboxRun, error) {
	return readSandboxRun(ctx, s.pool, sessionID, runID)
}

func (s *Store) ResetSandbox(ctx context.Context, sessionID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("sandbox reset begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var active bool
	if err := tx.QueryRow(ctx, `SELECT true FROM rellia_sandbox_session WHERE id = $1 AND expires_at > now() FOR UPDATE`, sessionID).Scan(&active); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSandboxSessionNotFound
		}
		return fmt.Errorf("sandbox reset session: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM rellia_sandbox_run WHERE session_id = $1`, sessionID); err != nil {
		return fmt.Errorf("sandbox reset runs: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE rellia_sandbox_session SET run_count = 0 WHERE id = $1`, sessionID); err != nil {
		return fmt.Errorf("sandbox reset quota: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("sandbox reset commit: %w", err)
	}
	return nil
}

func readSandboxRun(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, sessionID, runID string) (SandboxRun, error) {
	var out SandboxRun
	err := q.QueryRow(ctx, `SELECT id::text, session_id::text, idempotency_key, request_hash,
		scenario, city, state, steps, weather, created_at, expires_at FROM rellia_sandbox_run
		WHERE session_id = $1 AND id = $2 AND expires_at > now()`, sessionID, runID).
		Scan(&out.ID, &out.SessionID, &out.IdempotencyKey, &out.RequestHash, &out.Scenario,
			&out.City, &out.State, &out.Steps, &out.Weather, &out.CreatedAt, &out.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return out, ErrSandboxRunNotFound
	}
	if err != nil {
		return out, fmt.Errorf("sandbox run lookup: %w", err)
	}
	events, err := readSandboxEvents(ctx, q, sessionID, runID)
	if err != nil {
		return out, err
	}
	out.Events = events
	return out, nil
}

func readSandboxEvents(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, sessionID, runID string) ([]SandboxRunEvent, error) {
	rows, err := q.Query(ctx, `SELECT seq,step_type,attempt,state,reason_code,detail,created_at
		FROM rellia_sandbox_event WHERE session_id = $1 AND run_id = $2 ORDER BY seq`, sessionID, runID)
	if err != nil {
		return nil, fmt.Errorf("sandbox events query: %w", err)
	}
	defer rows.Close()
	var out []SandboxRunEvent
	for rows.Next() {
		var event SandboxRunEvent
		if err := rows.Scan(&event.Seq, &event.StepType, &event.Attempt, &event.State,
			&event.ReasonCode, &event.Detail, &event.CreatedAt); err != nil {
			return nil, fmt.Errorf("sandbox event scan: %w", err)
		}
		out = append(out, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sandbox events iteration: %w", err)
	}
	return out, nil
}

func nullableJSON(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return b
}

func defaultJSON(b []byte) []byte {
	if len(b) == 0 {
		return []byte(`{}`)
	}
	return b
}
