# Rellia

**Durable workflows, recoverable execution, and an account-scoped operations cockpit.** Rellia is a workflow orchestration platform built around an explicit state machine and a PostgreSQL ledger. Signed-in users can register definitions, create instances, inspect execution history, and apply recovery actions inside private workspaces.

[![CI](https://github.com/lakhyach/rellia/actions/workflows/ci.yml/badge.svg)](https://github.com/lakhyach/rellia/actions/workflows/ci.yml)
[![CDC integration](https://github.com/lakhyach/rellia/actions/workflows/cdc-integration.yml/badge.svg)](https://github.com/lakhyach/rellia/actions/workflows/cdc-integration.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**Live platform:** [rellia-workflow.vercel.app](https://rellia-workflow.vercel.app) · **Repository:** [github.com/lakhyach/rellia](https://github.com/lakhyach/rellia)

**Start here:** [Open the platform](https://rellia-workflow.vercel.app) · [Architecture](docs/ARCHITECTURE_DECISIONS.md) · [Local setup](docs/DEVELOPMENT.md) · [Security](SECURITY.md) · [Reliability evidence](docs/RELIABILITY_EVIDENCE.md)

> Supabase Auth provides account sign-in. The API derives each private workspace from the verified user token and scopes workflows, definitions, idempotency, and operator actions to that account. The seeded `starter-echo` workflow is a deterministic sample integration; it does not make real bookings or payments.

## Product tour

The signed-in **Operations** cockpit is the application: workflow overview and detail, attempts, event history, dead-letter queue, health, metrics, and account-owned definitions. A new account can start from `starter-echo` or register its own versioned definitions. The included echo participant returns its input unchanged so users can exercise durable creation, execution, history, retries, and recovery without a real external business integration.

## Product visual

![Rellia workflow control plane identity and product overview](docs/assets/rellia-social-preview.png)

## Capabilities

| Area | Implementation |
| --- | --- |
| Workflow state | Pure deterministic Go state machine, optimistic version checks, explicit terminal states |
| Durable history | PostgreSQL transactions, append-only audit/ledger records, versioned migrations |
| Recovery | Retry scheduling, worker leases and fencing, deadlines, compensation, manual recovery and dead-letter operations |
| Duplicate protection | Idempotency keys and request fingerprints on workflow placement |
| Event delivery | Transactional outbox, bounded relay, optional Kafka transport |
| Access control | Supabase Auth ES256 JWT validation, UUID-derived workspace scope, operator API-key compatibility, rate limits, same-origin Vercel proxy |
| Account isolation | Tenant-owned workflows and definitions; tenant-scoped idempotency and dead-letter/operator actions |
| External integration | Read-only Open-Meteo adapter with bounded timeout/body, fixed destinations, retry policy and safe fallback |
| Visibility | React cockpit, operational readiness, Prometheus metrics, request IDs and durable event timelines |

## Architecture

```mermaid
flowchart LR
  User[Signed-in account] -->|Supabase access token| Proxy[Vercel same-origin API proxy]
  Operator[Trusted internal operator] -->|API key| API[Go control API]
  Proxy --> API
  API --> PG[(PostgreSQL)]
  API -->|fixed-city read-only request| Weather[Open-Meteo]
  Scheduler[Recovery scheduler] --> PG
  Worker[Workflow worker] --> PG
  PG --> Outbox[Transactional outbox]
  Outbox --> Relay[Event relay]
  Relay --> Kafka[(Optional Kafka)]
```

The backend derives account scope from the verified JWT subject; it never trusts a client-supplied workspace ID. Migration `0005_account_workspaces` adds tenant ownership to workflows, definitions, and idempotency reservations while preserving legacy operator records in a system workspace. Child history and actions are accessible through tenant-checked workflow IDs. Production does not mount the previous public sandbox API.

The deployment is designed for portfolio evaluation, not a production SLA. Render's free web service can sleep and restart; the external Kafka free tier can suspend. The workflow engine and recovery code are real. The included `echo` participant is a deterministic sample; domain-specific integrations must be registered by a deployment connected to its business services.

## Stack

- **Backend:** Go, PostgreSQL, optional Kafka, Open-Meteo
- **Frontend:** React 19, TypeScript, Vite, Tailwind CSS
- **Hosting:** Vercel frontend and same-origin proxy; Render API; Supabase PostgreSQL
- **Quality:** GitHub Actions for formatting, static analysis, unit/race tests, build checks, frontend checks, and an optional CDC integration workflow

## Run locally

### Requirements

- Go version declared in `go.mod`
- Node.js 22 or later and npm
- PostgreSQL 17 or later
- Docker only for the optional CDC integration smoke stack

Create a local database and copy the example environment file:

```powershell
Copy-Item .env.example .env
```

Replace the fake local database URL and API keys, then import the environment values into the current PowerShell process:

```powershell
Get-Content .env | Where-Object { $_ -match '^\s*[^#][^=]*=' } | ForEach-Object {
  $name, $value = $_ -split '=', 2
  [Environment]::SetEnvironmentVariable($name.Trim(), $value.Trim(), 'Process')
}
go run ./cmd/rellia
```

The backend applies embedded migrations at startup. In a second terminal:

```powershell
cd web
npm ci
npm run dev
```

Copy `web/.env.example` to `web/.env.local`, set `VITE_SUPABASE_URL` and the public publishable key as `VITE_SUPABASE_ANON_KEY`, then open [http://127.0.0.1:5173](http://127.0.0.1:5173), create an account, and sign in. Keep `.env` and `.env.local` local; never publish database credentials, Supabase secrets, or operator keys.

The `FATHOM_*` backend environment names are retained as compatibility identifiers for the existing hosted service. They are configuration keys, not the product name. Vercel proxy settings accept the Rellia-prefixed names first (`RELLIA_API_ORIGIN`, `RELLIA_API_TARGET`) and the legacy names as fallbacks.

## Deployment notes

The Render service uses the dedicated PostgreSQL URL, applies schema migrations at startup, and needs `FATHOM_SUPABASE_URL` to verify user tokens. Vercel serves `web/` and proxies `/api/*` to the HTTPS API origin. Set `VITE_SUPABASE_URL` and the public publishable key in Vercel for production, preview, and development. Database URLs and operator API keys stay in backend secret settings and never enter the browser bundle.

Review [the threat model](docs/THREAT_MODEL.md) and [deployment guide](docs/DEVELOPMENT.md) before changing the public API boundary. Workspace ownership is enforced by API and store queries. Direct database access with a privileged service credential remains trusted server-side and must never be exposed in the browser.

## Verification

From the repository root:

```powershell
go test ./...
go vet ./...
go build ./...
```

Frontend checks:

```powershell
cd web
npm run typecheck
npm test
npm run lint
npm run build
```

The deterministic state-machine tests run without a database or external provider. Database integration suites are opt-in through `FATHOM_TEST_DATABASE_URL`; use a disposable database, never the deployed project. See [reliability evidence and reproduction steps](docs/RELIABILITY_EVIDENCE.md).

## Project map

| Path | Responsibility |
| --- | --- |
| `cmd/rellia/` | Single backend entry point and control, worker, relay, and local-all modes |
| `internal/engine/` | Deterministic workflow state machine |
| `internal/store/postgres/` | Workflow persistence, outbox, migration and sandbox repositories |
| `internal/sandbox/` | Session identity, safe public scenarios, quotas and expiry |
| `internal/participants/openmeteo/` | Bounded read-only weather integration |
| `internal/worker/`, `internal/scheduler/`, `internal/relay/` | Execution, recovery, and event delivery |
| `internal/api/` | HTTP control plane, role checks, sandbox endpoints and problem responses |
| `web/` | Account sign-in, operations cockpit, and same-origin API proxy |
| `db/migrations/` | Embedded, versioned PostgreSQL migrations |
| `docs/` | Product, architecture, security, development, and reliability references |
| `.github/workflows/` | Continuous integration and CDC verification |

## Further reading

- [Documentation index](docs/README.md)
- [Architecture decisions](docs/ARCHITECTURE_DECISIONS.md)
- [Workflow state machine](docs/WORKFLOW_STATE_MACHINE.md)
- [Data and API contracts](docs/DATA_AND_API_CONTRACTS.md)
- [Threat model](docs/THREAT_MODEL.md)
- [Development guide](docs/DEVELOPMENT.md)
- [Reliability evidence](docs/RELIABILITY_EVIDENCE.md)
- [License and attribution](docs/ATTRIBUTION_AND_LICENSES.md)

## License

MIT. See [LICENSE](LICENSE) and [attribution notes](docs/ATTRIBUTION_AND_LICENSES.md).
