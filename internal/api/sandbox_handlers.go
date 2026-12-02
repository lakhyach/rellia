package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/lakhyach/rellia/internal/sandbox"
	postgres "github.com/lakhyach/rellia/internal/store/postgres"
)

const sandboxTokenHeader = "X-Rellia-Sandbox-Token"

func (s *Server) createSandboxSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if ok, retry := s.sandboxSessionLimiter.Allow("public-sandbox-session-create"); !ok {
		w.Header().Set("Retry-After", "60")
		writeProblem(w, r, s.log, Problem{Type: "about:blank", Title: "Too many requests", Status: http.StatusTooManyRequests, Code: "RATE_LIMITED", Detail: "Please wait before starting another isolated demo session."})
		_ = retry
		return
	}
	session, err := s.sandbox.CreateSession(r.Context())
	if err != nil {
		if errors.As(err, new(postgres.SandboxCapacityError)) {
			writeProblem(w, r, s.log, Problem{Type: "about:blank", Title: "Demo capacity reached", Status: http.StatusServiceUnavailable, Code: "SANDBOX_CAPACITY", Detail: "The public demo is at capacity. Please try again shortly."})
			return
		}
		writeProblem(w, r, s.log, problemInternal())
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, session)
}

func (s *Server) sandboxToken(w http.ResponseWriter, r *http.Request) (string, bool) {
	token := strings.TrimSpace(r.Header.Get(sandboxTokenHeader))
	if _, err := s.sandbox.ValidateToken(r.Context(), token); err != nil {
		writeProblem(w, r, s.log, Problem{Type: "about:blank", Title: "Sandbox session required", Status: http.StatusUnauthorized, Code: "SANDBOX_SESSION_REQUIRED", Detail: "Start a new demo session and send its sandbox token."})
		return "", false
	}
	return token, true
}

func (s *Server) listSandboxRuns(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	token, ok := s.sandboxToken(w, r)
	if !ok {
		return
	}
	runs, err := s.sandbox.ListRuns(r.Context(), token)
	if err != nil {
		writeProblem(w, r, s.log, problemInternal())
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"items": runs})
}

func (s *Server) createSandboxRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	token, ok := s.sandboxToken(w, r)
	if !ok {
		return
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	var input sandbox.RunInput
	if !s.decodeBody(w, r, &input) {
		return
	}
	run, replayed, err := s.sandbox.CreateRun(r.Context(), token, key, input)
	if err != nil {
		switch {
		case errors.Is(err, sandbox.ErrInvalidKey):
			writeProblem(w, r, s.log, problemBadRequest("INVALID_IDEMPOTENCY_KEY", "send an Idempotency-Key between 8 and 128 characters"))
		case errors.Is(err, sandbox.ErrInvalidScenario), errors.Is(err, sandbox.ErrInvalidCity):
			writeProblem(w, r, s.log, problemValidation("choose a supported scenario and city", FieldError{Field: "scenario/city", Rule: "supported value"}))
		case errors.As(err, new(postgres.SandboxQuotaError)):
			writeProblem(w, r, s.log, Problem{Type: "about:blank", Title: "Demo run limit reached", Status: http.StatusTooManyRequests, Code: "SANDBOX_QUOTA", Detail: "This isolated session can run up to eight scenarios. Reset the demo or start a fresh session."})
		case errors.As(err, new(postgres.SandboxIdempotencyConflictError)):
			writeProblem(w, r, s.log, Problem{Type: "about:blank", Title: "Idempotency conflict", Status: http.StatusConflict, Code: "IDEMPOTENCY_CONFLICT", Detail: "That idempotency key was already used for a different scenario."})
		case errors.Is(err, sandbox.ErrInvalidToken), errors.Is(err, postgres.ErrSandboxSessionNotFound):
			writeProblem(w, r, s.log, Problem{Type: "about:blank", Title: "Sandbox session expired", Status: http.StatusUnauthorized, Code: "SANDBOX_SESSION_EXPIRED", Detail: "Start a fresh demo session to continue."})
		default:
			writeProblem(w, r, s.log, problemInternal())
		}
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	status := http.StatusCreated
	if replayed {
		status = http.StatusOK
	}
	writeJSON(w, status, run)
}

func (s *Server) resetSandbox(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	token, ok := s.sandboxToken(w, r)
	if !ok {
		return
	}
	if err := s.sandbox.Reset(r.Context(), token); err != nil {
		writeProblem(w, r, s.log, problemInternal())
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]bool{"reset": true})
}
