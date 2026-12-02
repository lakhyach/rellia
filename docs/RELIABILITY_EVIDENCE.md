# Reliability evidence

This note links claims to checks a reviewer can run. It intentionally records no throughput or availability number unless a command below measures it in the chosen environment.

## What is exercised

| Property | Evidence | Reproduction |
| --- | --- | --- |
| Workflow outcomes | Pure state-machine transition tests for successful completion, a retry that succeeds, and failed compensation ending in `FAILED_MANUAL` | `go test ./internal/sandbox ./internal/engine` |
| External API bounds | Open-Meteo adapter tests verify fixed destinations and city values, retry after a server error, no retry for a permanent client error, response decoding, and cancellation | `go test ./internal/participants/openmeteo` |
| Public isolation | Sandbox session tokens are generated from 256 random bits, only SHA-256 hashes are stored, and all run reads/writes include the validated session UUID | Review `internal/sandbox/` and `internal/store/postgres/sandbox.go`; database integration suite below |
| Duplicate requests | Session-scoped unique idempotency key plus request fingerprint; same request replays its run, changed request conflicts | Review sandbox service/store implementation; run a scenario twice with the same key in an API test |
| Resource bounds | Two-hour session expiry, eight runs per session, 2,000 active-session capacity, 30 session creations per process per minute, request/response size limits, provider timeout and body cap | `db/migrations/0004_live_sandbox.up.sql`, `internal/api/sandbox_handlers.go`, `internal/participants/openmeteo/client.go` |
| Frontend regressions | Typecheck, unit tests, lint, production build | From `web/`: `npm run typecheck; npm test; npm run lint; npm run build` |
| Full Go gate | Unit tests, static checks, and compilation | `go test ./...; go vet ./...; go build ./...` |

The database integration suite is opt-in. Set `FATHOM_TEST_DATABASE_URL` only to a disposable PostgreSQL database before running the integration-tagged tests. Never point a destructive test harness at the hosted database.

### Disposable database run — December 2, 2026

With Docker Desktop running, the storage integration suite passed against a fresh
PostgreSQL 17 container bound to `127.0.0.1:55432`:

~~~powershell
go test -count=1 -tags integration ./internal/store/...
~~~

The run applied migrations 0001–0004, checked migration down/up, and exercised
workflow persistence, sandbox event history, idempotency, reset, and cross-session
isolation. The temporary container was removed after the test. This does not use
or modify the hosted Supabase database.

## Measure the deployed sandbox

After deploying migrations and backend code, run this from PowerShell:

```powershell
./scripts/measure-sandbox.ps1
```

Use `-BaseUrl` to measure another deployment. The script creates one temporary demo session, runs each deterministic scenario once, and prints only the scenario, terminal state, elapsed response time, event count, and step count. It does not print the bearer token or run identifiers. Measurements include the Vercel proxy, Render wake-up time, database, and weather provider; repeat after the service is warm if you want to distinguish cold-start latency from steady state. These observations describe that run and are not an uptime guarantee or load test.

### Production smoke run — December 2, 2026

The public production URL `https://rellia-workflow.vercel.app` was exercised through its same-origin proxy. Each scenario ran once in a newly created temporary session:

| Scenario | Result | Response | Events | Steps |
| --- | --- | ---: | ---: | ---: |
| Successful completion | `COMPLETED` | 5,267.2 ms | 7 | 4 |
| Transient failure and retry | `COMPLETED` | 4,773.5 ms | 9 | 4 |
| Failure and manual recovery | `FAILED_MANUAL` | 4,846.9 ms | 7 | 4 |

The retry scenario recorded an unavailable weather response and continued with the documented fallback. These are three individual observations, not percentile or load-test results. A separate browser smoke check received `201` for session creation and run creation, `200` for history and reset, and reported no browser console errors.

## Operational limits

- Render Free may sleep or restart; first-request duration is not representative of a warm service.
- Kafka is optional for the public sandbox flow. The sandbox records its own isolated run ledger and does not depend on the relay.
- Weather enrichment is optional. A provider error is retried once, then the workflow continues with a recorded fallback.
- Scenarios use the real transition reducer but simulated reservation/payment participant outcomes; they are not payment or booking integrations.
- Sandbox sessions are temporary and are not user accounts. They provide a private visitor workspace, not commercial multi-tenant authentication.
