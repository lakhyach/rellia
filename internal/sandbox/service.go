// Package sandbox provides bounded public walkthroughs over a completely
// separate, expiring data surface. Each browser receives a random bearer
// token; PostgreSQL stores only its hash and every read is scoped by the
// resulting session ID. Simulated reservation/payment steps never touch real
// inventory, payment rails, or the operator workflow tables.
package sandbox

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/lakhyach/rellia/internal/engine"
	"github.com/lakhyach/rellia/internal/id"
	"github.com/lakhyach/rellia/internal/participants/openmeteo"
	"github.com/lakhyach/rellia/internal/store/postgres"
)

const sessionTTL = 2 * time.Hour

var (
	ErrInvalidToken    = errors.New("sandbox: invalid or expired session token")
	ErrInvalidScenario = errors.New("sandbox: unsupported scenario")
	ErrInvalidCity     = errors.New("sandbox: unsupported city")
	ErrInvalidKey      = errors.New("sandbox: invalid idempotency key")
)

type Repository interface {
	CreateSandboxSession(context.Context, string, []byte, time.Duration) (postgres.SandboxSession, error)
	FindSandboxSession(context.Context, []byte) (postgres.SandboxSession, error)
	FindSandboxRunByIdempotency(context.Context, string, string, []byte) (postgres.SandboxRun, bool, error)
	CreateSandboxRun(context.Context, postgres.SandboxRun) (postgres.SandboxRun, bool, error)
	ListSandboxRuns(context.Context, string) ([]postgres.SandboxRun, error)
	GetSandboxRun(context.Context, string, string) (postgres.SandboxRun, error)
	ResetSandbox(context.Context, string) error
}

type ForecastProvider interface {
	Get(context.Context, openmeteo.City) (openmeteo.Forecast, int, error)
}

type Service struct {
	store   Repository
	weather ForecastProvider
	now     func() time.Time
}

func New(store Repository, weather ForecastProvider) (*Service, error) {
	if store == nil {
		return nil, errors.New("sandbox: repository is required")
	}
	if weather == nil {
		weather = openmeteo.NewClient()
	}
	return &Service{store: store, weather: weather, now: func() time.Time { return time.Now().UTC() }}, nil
}

type Session struct {
	ID        string    `json:"id"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

type RunInput struct {
	Scenario string `json:"scenario"`
	City     string `json:"city"`
}

type Step struct {
	Name        string `json:"name"`
	State       string `json:"state"`
	Attempts    int    `json:"attempts"`
	Compensable bool   `json:"compensable"`
}

type Event struct {
	Sequence   int             `json:"sequence"`
	Step       string          `json:"step"`
	Attempt    int             `json:"attempt"`
	State      string          `json:"state"`
	ReasonCode string          `json:"reason_code"`
	Detail     json.RawMessage `json:"detail"`
	CreatedAt  time.Time       `json:"created_at"`
}

type Run struct {
	ID        string          `json:"id"`
	Scenario  string          `json:"scenario"`
	City      string          `json:"city"`
	State     string          `json:"state"`
	Steps     []Step          `json:"steps"`
	Weather   json.RawMessage `json:"weather"`
	Events    []Event         `json:"events"`
	CreatedAt time.Time       `json:"created_at"`
	ExpiresAt time.Time       `json:"expires_at"`
}

func (s *Service) CreateSession(ctx context.Context) (Session, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return Session{}, fmt.Errorf("sandbox: mint session token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	hash := sha256.Sum256([]byte(token))
	stored, err := s.store.CreateSandboxSession(ctx, id.New(), hash[:], sessionTTL)
	if err != nil {
		return Session{}, err
	}
	return Session{ID: stored.ID, Token: token, ExpiresAt: stored.ExpiresAt}, nil
}

func (s *Service) ValidateToken(ctx context.Context, token string) (postgres.SandboxSession, error) {
	if len(token) < 40 || len(token) > 128 {
		return postgres.SandboxSession{}, ErrInvalidToken
	}
	hash := sha256.Sum256([]byte(token))
	session, err := s.store.FindSandboxSession(ctx, hash[:])
	if err != nil {
		if errors.Is(err, postgres.ErrSandboxSessionNotFound) {
			return postgres.SandboxSession{}, ErrInvalidToken
		}
		return postgres.SandboxSession{}, err
	}
	return session, nil
}

func (s *Service) CreateRun(ctx context.Context, token, key string, input RunInput) (Run, bool, error) {
	if len(key) < 8 || len(key) > 128 {
		return Run{}, false, ErrInvalidKey
	}
	if input.Scenario != "success" && input.Scenario != "retry" && input.Scenario != "compensate" {
		return Run{}, false, ErrInvalidScenario
	}
	city, ok := openmeteo.CityByID(input.City)
	if !ok {
		return Run{}, false, ErrInvalidCity
	}
	session, err := s.ValidateToken(ctx, token)
	if err != nil {
		return Run{}, false, err
	}
	body, err := json.Marshal(input)
	if err != nil {
		return Run{}, false, fmt.Errorf("sandbox: hash request: %w", err)
	}
	requestHash := sha256.Sum256(body)
	if old, found, err := s.store.FindSandboxRunByIdempotency(ctx, session.ID, key, requestHash[:]); err != nil {
		return Run{}, false, err
	} else if found {
		return toRun(old), true, nil
	}
	workflow, events, weatherJSON := s.execute(ctx, city, input.Scenario)
	steps := make([]Step, 0, len(workflow.Steps))
	for _, step := range workflow.Steps {
		attempts := 0
		if step.ActiveAttempt > 0 {
			attempts = step.ActiveAttempt
		}
		steps = append(steps, Step{Name: step.Type, State: string(step.State), Attempts: attempts, Compensable: step.Compensable})
	}
	stepsJSON, err := json.Marshal(steps)
	if err != nil {
		return Run{}, false, fmt.Errorf("sandbox: encode step snapshot: %w", err)
	}
	record := postgres.SandboxRun{
		ID: id.New(), SessionID: session.ID, IdempotencyKey: key, RequestHash: requestHash[:],
		Scenario: input.Scenario, City: city.ID, State: string(workflow.State), Steps: stepsJSON,
		Weather: weatherJSON, Events: events,
	}
	stored, replayed, err := s.store.CreateSandboxRun(ctx, record)
	if err != nil {
		return Run{}, false, err
	}
	return toRun(stored), replayed, nil
}

func (s *Service) ListRuns(ctx context.Context, token string) ([]Run, error) {
	session, err := s.ValidateToken(ctx, token)
	if err != nil {
		return nil, err
	}
	stored, err := s.store.ListSandboxRuns(ctx, session.ID)
	if err != nil {
		return nil, err
	}
	out := make([]Run, 0, len(stored))
	for _, run := range stored {
		out = append(out, toRun(run))
	}
	return out, nil
}

func (s *Service) GetRun(ctx context.Context, token, runID string) (Run, error) {
	session, err := s.ValidateToken(ctx, token)
	if err != nil {
		return Run{}, err
	}
	stored, err := s.store.GetSandboxRun(ctx, session.ID, runID)
	if err != nil {
		return Run{}, err
	}
	return toRun(stored), nil
}

func (s *Service) Reset(ctx context.Context, token string) error {
	session, err := s.ValidateToken(ctx, token)
	if err != nil {
		return err
	}
	return s.store.ResetSandbox(ctx, session.ID)
}

func toRun(in postgres.SandboxRun) Run {
	var steps []Step
	_ = json.Unmarshal(in.Steps, &steps)
	var weather json.RawMessage
	if len(in.Weather) > 0 {
		weather = append(json.RawMessage(nil), in.Weather...)
	}
	events := make([]Event, 0, len(in.Events))
	for _, event := range in.Events {
		detail := append(json.RawMessage(nil), event.Detail...)
		events = append(events, Event{Sequence: event.Seq, Step: event.StepType, Attempt: event.Attempt,
			State: event.State, ReasonCode: event.ReasonCode, Detail: detail, CreatedAt: event.CreatedAt})
	}
	return Run{ID: in.ID, Scenario: in.Scenario, City: in.City, State: in.State,
		Steps: steps, Weather: weather, Events: events, CreatedAt: in.CreatedAt, ExpiresAt: in.ExpiresAt}
}

func (s *Service) execute(ctx context.Context, city openmeteo.City, scenario string) (engine.Workflow, []postgres.SandboxRunEvent, []byte) {
	now := s.now()
	w, _ := engine.Create(id.New(), []engine.StepSpec{
		{Type: "load_weather", MaxAttempts: 2},
		{Type: "reserve_room", MaxAttempts: 1, Compensable: true, CompensatorTask: "release_room"},
		{Type: "capture_demo_payment", MaxAttempts: 2},
		{Type: "confirm_booking", MaxAttempts: 1},
	})
	events := make([]postgres.SandboxRunEvent, 0, 10)
	appendEvent := func(result engine.Result, step string, attempt int, reason string, detail any) {
		payload, _ := json.Marshal(detail)
		seq := len(events) + 1
		events = append(events, postgres.SandboxRunEvent{Seq: seq, StepType: step, Attempt: attempt,
			State: string(result.Workflow.State), ReasonCode: reason, Detail: payload, CreatedAt: now.Add(time.Duration(seq) * time.Millisecond)})
	}
	start, _ := engine.Start(w, w.Version, now)
	w = start.Workflow
	appendEvent(start, "load_weather", 1, "WORKFLOW_STARTED", map[string]any{"title": "Workflow accepted", "detail": "The isolated run was accepted by the Rellia state machine."})
	apply := func(step string, outcome engine.Outcome, class engine.ErrorClass, reason string, detail any) {
		attempt := activeAttempt(w)
		result, err := engine.ApplyResult(w, engine.ResultEvent{EventID: id.New(), WorkflowID: w.ID,
			StepType: step, Attempt: attempt, Outcome: outcome, ErrorClass: class, ExpectedVersion: w.Version}, false, now)
		if err != nil {
			return
		} // All events below are constructed from the active state machine edge.
		w = result.Workflow
		appendEvent(result, step, attempt, reason, detail)
	}
	weather, weatherAttempts, weatherErr := s.weather.Get(ctx, city)
	var weatherJSON []byte
	weatherDetail := map[string]any{"title": "Live weather context loaded", "detail": "Current conditions came from Open-Meteo; the reservation and payment actions remain simulated.", "provider_attempts": weatherAttempts}
	if weatherErr == nil {
		weatherJSON, _ = json.Marshal(weather)
		apply("load_weather", engine.OutcomeSucceeded, "", "WEATHER_CONTEXT_LOADED", weatherDetail)
	} else {
		apply("load_weather", engine.OutcomeFailed, engine.ErrRetryable, "WEATHER_PROVIDER_RETRY", map[string]any{"title": "Weather provider delayed", "detail": "The read-only weather request failed. Rellia recorded a retry decision; no visitor location or custom URL is sent."})
		if w.State == engine.StateRetryWaiting {
			retry, err := engine.Retry(w, w.Version, now.Add(engine.Backoff(1)))
			if err == nil {
				w = retry.Workflow
				appendEvent(retry, "load_weather", 2, "WEATHER_RETRY_ISSUED", map[string]any{"title": "Weather retry issued", "detail": "A new attempt was issued through the workflow state machine."})
				weather, weatherAttempts, weatherErr = s.weather.Get(ctx, city)
			}
		}
		if weatherErr == nil {
			weatherJSON, _ = json.Marshal(weather)
			apply("load_weather", engine.OutcomeSucceeded, "", "WEATHER_CONTEXT_LOADED", map[string]any{"title": "Weather context recovered", "detail": "The retried provider call succeeded.", "provider_attempts": weatherAttempts})
		} else {
			weatherJSON, _ = json.Marshal(map[string]any{"available": false, "city": city.Name, "provider": "Open-Meteo", "attribution": "https://open-meteo.com/"})
			apply("load_weather", engine.OutcomeSucceeded, "", "WEATHER_OPTIONAL_FALLBACK", map[string]any{"title": "Continuing without weather", "detail": "Weather enrichment is optional; the booking scenario continues with a recorded fallback."})
		}
	}

	apply("reserve_room", engine.OutcomeSucceeded, "", "DEMO_ROOM_RESERVED", map[string]any{"title": "Demo room reserved", "detail": "A synthetic reservation was recorded only in this sandbox run."})
	if scenario == "retry" {
		apply("capture_demo_payment", engine.OutcomeFailed, engine.ErrRetryable, "DEMO_PAYMENT_TRANSIENT_FAILURE", map[string]any{"title": "Transient payment timeout", "detail": "A deterministic demo fault was injected; no real payment was attempted."})
		if w.State == engine.StateRetryWaiting {
			retry, err := engine.Retry(w, w.Version, now.Add(engine.Backoff(1)))
			if err == nil {
				w = retry.Workflow
				appendEvent(retry, "capture_demo_payment", 2, "DEMO_PAYMENT_RETRY_ISSUED", map[string]any{"title": "Payment retry issued", "detail": "The engine advanced the attempt and preserved the first failure in the ledger."})
			}
		}
	}
	if scenario == "compensate" {
		apply("capture_demo_payment", engine.OutcomeFailed, engine.ErrTerminal, "DEMO_PAYMENT_DECLINED", map[string]any{"title": "Demo payment declined", "detail": "A synthetic terminal failure triggered compensation; no payment rail was contacted."})
		apply("reserve_room", engine.OutcomeFailed, engine.ErrTerminal, "DEMO_COMPENSATION_FAILED", map[string]any{"title": "Operator attention required", "detail": "The simulated room release failed. The engine moved the run to FAILED_MANUAL and emitted a dead-letter effect."})
		return w, events, weatherJSON
	}
	apply("capture_demo_payment", engine.OutcomeSucceeded, "", "DEMO_PAYMENT_CAPTURED", map[string]any{"title": "Demo payment captured", "detail": "A synthetic payment record completed; no money moved."})
	apply("confirm_booking", engine.OutcomeSucceeded, "", "DEMO_BOOKING_CONFIRMED", map[string]any{"title": "Booking confirmed", "detail": "The sample workflow reached its terminal state."})
	return w, events, weatherJSON
}

func activeAttempt(w engine.Workflow) int {
	for _, step := range w.Steps {
		if step.State == engine.StepIssued || step.State == engine.StepCompensating || step.State == engine.StepCompensationPending {
			return step.ActiveAttempt
		}
	}
	return 1
}
