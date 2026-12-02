-- The public sandbox has its own short-lived data surface. It does not write
-- into operator workflow tables and stores only SHA-256 hashes of one-hour
-- bearer tokens, synthetic scenario input, provider output, and run history.
CREATE TABLE rellia_sandbox_session (
  id          UUID PRIMARY KEY,
  token_hash  BYTEA NOT NULL UNIQUE CHECK (octet_length(token_hash) = 32),
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at  TIMESTAMPTZ NOT NULL,
  run_count   INT NOT NULL DEFAULT 0 CHECK (run_count BETWEEN 0 AND 8),
  CHECK (expires_at > created_at)
);
CREATE INDEX rellia_sandbox_session_expiry ON rellia_sandbox_session (expires_at);

CREATE TABLE rellia_sandbox_run (
  id               UUID PRIMARY KEY,
  session_id       UUID NOT NULL REFERENCES rellia_sandbox_session(id) ON DELETE CASCADE,
  idempotency_key  TEXT NOT NULL CHECK (length(idempotency_key) BETWEEN 1 AND 128),
  request_hash     BYTEA NOT NULL CHECK (octet_length(request_hash) = 32),
  scenario         TEXT NOT NULL CHECK (scenario IN ('success', 'retry', 'compensate')),
  city             TEXT NOT NULL CHECK (city IN ('singapore', 'london', 'tokyo', 'helsinki')),
  state            TEXT NOT NULL CHECK (state IN ('COMPLETED', 'ABORTED', 'FAILED', 'FAILED_MANUAL')),
  steps            JSONB NOT NULL,
  weather          JSONB,
  created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at       TIMESTAMPTZ NOT NULL,
  UNIQUE (session_id, id),
  UNIQUE (session_id, idempotency_key)
);
CREATE INDEX rellia_sandbox_run_by_session ON rellia_sandbox_run (session_id, created_at DESC, id);
CREATE INDEX rellia_sandbox_run_expiry ON rellia_sandbox_run (expires_at);

CREATE TABLE rellia_sandbox_event (
  session_id   UUID NOT NULL,
  run_id       UUID NOT NULL,
  seq          INT NOT NULL CHECK (seq >= 1),
  step_type    TEXT NOT NULL,
  attempt      INT NOT NULL CHECK (attempt >= 0),
  state        TEXT NOT NULL,
  reason_code  TEXT NOT NULL,
  detail       JSONB NOT NULL DEFAULT '{}'::jsonb,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (session_id, run_id, seq),
  FOREIGN KEY (session_id, run_id) REFERENCES rellia_sandbox_run(session_id, id) ON DELETE CASCADE
);

ALTER TABLE rellia_sandbox_session ENABLE ROW LEVEL SECURITY;
ALTER TABLE rellia_sandbox_run ENABLE ROW LEVEL SECURITY;
ALTER TABLE rellia_sandbox_event ENABLE ROW LEVEL SECURITY;
