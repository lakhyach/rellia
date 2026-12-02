//go:build integration

package postgres

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/lakhyach/rellia/internal/id"
)

func TestSandboxStorageIsolationIdempotencyAndReset(t *testing.T) {
	sessionID := id.New()
	tokenHash := sha256.Sum256([]byte("integration-only-sandbox-token"))
	session, err := testStore.CreateSandboxSession(ctxc(), sessionID, tokenHash[:], time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = testStore.Pool().Exec(ctxc(), `DELETE FROM rellia_sandbox_session WHERE id=$1`, sessionID)
	})
	if _, err := testStore.FindSandboxSession(ctxc(), tokenHash[:]); err != nil {
		t.Fatalf("session lookup: %v", err)
	}
	inputHash := sha256.Sum256([]byte(`{"scenario":"success","city":"tokyo"}`))
	steps, _ := json.Marshal([]map[string]any{{"name": "reserve_room", "state": "SUCCEEDED", "attempts": 1, "compensable": true}})
	entry := SandboxRun{ID: id.New(), SessionID: session.ID, IdempotencyKey: "sandbox-integration-001", RequestHash: inputHash[:], Scenario: "success", City: "tokyo", State: "COMPLETED", Steps: steps,
		Events: []SandboxRunEvent{{Seq: 1, StepType: "reserve_room", Attempt: 1, State: "COMPLETED", ReasonCode: "DEMO_ROOM_RESERVED", Detail: []byte(`{"title":"reserved"}`), CreatedAt: time.Now().UTC()}}}
	created, replay, err := testStore.CreateSandboxRun(ctxc(), entry)
	if err != nil || replay {
		t.Fatalf("create run: replay=%v err=%v", replay, err)
	}
	if len(created.Events) != 1 || created.Events[0].ReasonCode != "DEMO_ROOM_RESERVED" {
		t.Fatalf("event ledger missing: %+v", created.Events)
	}
	got, found, err := testStore.FindSandboxRunByIdempotency(ctxc(), session.ID, entry.IdempotencyKey, inputHash[:])
	if err != nil || !found || got.ID != entry.ID {
		t.Fatalf("idempotent read: found=%v run=%+v err=%v", found, got, err)
	}
	otherHash := sha256.Sum256([]byte("different request"))
	if _, _, err := testStore.FindSandboxRunByIdempotency(ctxc(), session.ID, entry.IdempotencyKey, otherHash[:]); err == nil {
		t.Fatal("same key with changed request did not conflict")
	}
	foreignHash := sha256.Sum256([]byte("foreign-integration-token"))
	foreign, err := testStore.CreateSandboxSession(ctxc(), id.New(), foreignHash[:], time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = testStore.Pool().Exec(ctxc(), `DELETE FROM rellia_sandbox_session WHERE id=$1`, foreign.ID)
	})
	if _, err := testStore.GetSandboxRun(ctxc(), foreign.ID, entry.ID); !errors.Is(err, ErrSandboxRunNotFound) {
		t.Fatalf("foreign session read returned %v", err)
	}
	if err := testStore.ResetSandbox(ctxc(), session.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := testStore.GetSandboxRun(ctxc(), session.ID, entry.ID); !errors.Is(err, ErrSandboxRunNotFound) {
		t.Fatalf("reset left run visible: %v", err)
	}
}
