package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/lakhyach/rellia/internal/participants/openmeteo"
	"github.com/lakhyach/rellia/internal/sandbox"
	postgres "github.com/lakhyach/rellia/internal/store/postgres"
)

type sandboxMemory struct {
	mu       sync.Mutex
	sessions map[string]postgres.SandboxSession
	byID     map[string]postgres.SandboxSession
	runs     map[string]postgres.SandboxRun
	keys     map[string]string
}

func newSandboxMemory() *sandboxMemory {
	return &sandboxMemory{sessions: map[string]postgres.SandboxSession{}, byID: map[string]postgres.SandboxSession{}, runs: map[string]postgres.SandboxRun{}, keys: map[string]string{}}
}
func (m *sandboxMemory) CreateSandboxSession(_ context.Context, id string, hash []byte, ttl time.Duration) (postgres.SandboxSession, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item := postgres.SandboxSession{ID: id, TokenHash: append([]byte(nil), hash...), CreatedAt: time.Now(), ExpiresAt: time.Now().Add(ttl)}
	m.sessions[string(hash)] = item
	m.byID[id] = item
	return item, nil
}
func (m *sandboxMemory) FindSandboxSession(_ context.Context, hash []byte) (postgres.SandboxSession, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	item, ok := m.sessions[string(hash)]
	if !ok || time.Now().After(item.ExpiresAt) {
		return item, postgres.ErrSandboxSessionNotFound
	}
	return item, nil
}
func (m *sandboxMemory) FindSandboxRunByIdempotency(_ context.Context, session, key string, hash []byte) (postgres.SandboxRun, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.keys[session+"/"+key]
	if !ok {
		return postgres.SandboxRun{}, false, nil
	}
	run := m.runs[id]
	if !bytes.Equal(run.RequestHash, hash) {
		return run, false, postgres.SandboxIdempotencyConflictError{Key: key}
	}
	return run, true, nil
}
func (m *sandboxMemory) CreateSandboxRun(_ context.Context, run postgres.SandboxRun) (postgres.SandboxRun, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	session, ok := m.byID[run.SessionID]
	if !ok {
		return run, false, postgres.ErrSandboxSessionNotFound
	}
	key := run.SessionID + "/" + run.IdempotencyKey
	if id, exists := m.keys[key]; exists {
		old := m.runs[id]
		if !bytes.Equal(old.RequestHash, run.RequestHash) {
			return run, false, postgres.SandboxIdempotencyConflictError{Key: run.IdempotencyKey}
		}
		return old, true, nil
	}
	run.CreatedAt = time.Now()
	run.ExpiresAt = session.ExpiresAt
	m.runs[run.ID] = run
	m.keys[key] = run.ID
	return run, false, nil
}
func (m *sandboxMemory) ListSandboxRuns(_ context.Context, session string) ([]postgres.SandboxRun, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []postgres.SandboxRun
	for _, run := range m.runs {
		if run.SessionID == session {
			out = append(out, run)
		}
	}
	return out, nil
}
func (m *sandboxMemory) GetSandboxRun(_ context.Context, session, id string) (postgres.SandboxRun, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	run, ok := m.runs[id]
	if !ok || run.SessionID != session {
		return run, postgres.ErrSandboxRunNotFound
	}
	return run, nil
}
func (m *sandboxMemory) ResetSandbox(_ context.Context, session string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, run := range m.runs {
		if run.SessionID == session {
			delete(m.runs, id)
			delete(m.keys, session+"/"+run.IdempotencyKey)
		}
	}
	return nil
}

type sandboxWeatherStub struct{}

func (sandboxWeatherStub) Get(_ context.Context, city openmeteo.City) (openmeteo.Forecast, int, error) {
	return openmeteo.Forecast{City: city.Name, Provider: "Open-Meteo"}, 1, nil
}

func TestPublicSandboxSessionIsolationAndIdempotency(t *testing.T) {
	store := newSandboxMemory()
	service, err := sandbox.New(store, sandboxWeatherStub{})
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{sandbox: service, log: slog.New(slog.NewTextHandler(io.Discard, nil)), maxBody: defaultBody, sandboxSessionLimiter: NewRateLimiter(30, time.Minute)}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/sandbox/sessions", server.createSandboxSession)
	mux.HandleFunc("GET /v1/sandbox/runs", server.listSandboxRuns)
	mux.HandleFunc("POST /v1/sandbox/runs", server.createSandboxRun)
	mux.HandleFunc("POST /v1/sandbox/reset", server.resetSandbox)
	request := func(method, path, token, key string, body any) *httptest.ResponseRecorder {
		var raw []byte
		if body != nil {
			raw, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(raw))
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			req.Header.Set(sandboxTokenHeader, token)
		}
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	create := request(http.MethodPost, "/v1/sandbox/sessions", "", "", map[string]any{})
	if create.Code != http.StatusCreated {
		t.Fatalf("create session: %d %s", create.Code, create.Body.String())
	}
	var first sandbox.Session
	if err := json.Unmarshal(create.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ValidateToken(context.Background(), first.Token); err != nil {
		t.Fatalf("session token validation: %v (token length %d)", err, len(first.Token))
	}
	input := map[string]string{"scenario": "retry", "city": "singapore"}
	created := request(http.MethodPost, "/v1/sandbox/runs", first.Token, "same-key-0001", input)
	if created.Code != http.StatusCreated {
		t.Fatalf("create run: %d %s", created.Code, created.Body.String())
	}
	var run sandbox.Run
	if err := json.Unmarshal(created.Body.Bytes(), &run); err != nil {
		t.Fatal(err)
	}
	if run.State != "COMPLETED" {
		t.Fatalf("retry run state=%s", run.State)
	}
	replay := request(http.MethodPost, "/v1/sandbox/runs", first.Token, "same-key-0001", input)
	if replay.Code != http.StatusOK {
		t.Fatalf("idempotent replay: %d %s", replay.Code, replay.Body.String())
	}
	conflict := request(http.MethodPost, "/v1/sandbox/runs", first.Token, "same-key-0001", map[string]string{"scenario": "success", "city": "singapore"})
	if conflict.Code != http.StatusConflict {
		t.Fatalf("key conflict: %d %s", conflict.Code, conflict.Body.String())
	}
	secondRec := request(http.MethodPost, "/v1/sandbox/sessions", "", "", map[string]any{})
	var second sandbox.Session
	_ = json.Unmarshal(secondRec.Body.Bytes(), &second)
	other := request(http.MethodGet, "/v1/sandbox/runs", second.Token, "", nil)
	var list struct {
		Items []sandbox.Run `json:"items"`
	}
	_ = json.Unmarshal(other.Body.Bytes(), &list)
	if other.Code != http.StatusOK || len(list.Items) != 0 {
		t.Fatalf("session isolation: code=%d runs=%d", other.Code, len(list.Items))
	}
	reset := request(http.MethodPost, "/v1/sandbox/reset", first.Token, "", map[string]any{})
	if reset.Code != http.StatusOK {
		t.Fatalf("reset: %d %s", reset.Code, reset.Body.String())
	}
	if _, err := store.GetSandboxRun(context.Background(), first.ID, run.ID); !errors.Is(err, postgres.ErrSandboxRunNotFound) {
		t.Fatalf("reset did not remove requesting session's run: %v", err)
	}
	if _, err := store.GetSandboxRun(context.Background(), second.ID, run.ID); !errors.Is(err, postgres.ErrSandboxRunNotFound) {
		t.Fatalf("foreign session unexpectedly has run: %v", err)
	}
}
