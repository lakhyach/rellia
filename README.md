# Rellia

**Durable workflows, recoverable execution, and an operator cockpit.** Rellia is a portfolio-grade workflow orchestration platform built around an explicit state machine and a PostgreSQL ledger. It demonstrates how multi-step work can remain understandable when participants time out, retry, or need compensation.

[![CI](https://github.com/lakhyach/rellia/actions/workflows/ci.yml/badge.svg)](https://github.com/lakhyach/rellia/actions/workflows/ci.yml)
[![CDC integration](https://github.com/lakhyach/rellia/actions/workflows/cdc-integration.yml/badge.svg)](https://github.com/lakhyach/rellia/actions/workflows/cdc-integration.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**Live demo:** [rellia-workflow.vercel.app](https://rellia-workflow.vercel.app) · **Repository:** [github.com/lakhyach/rellia](https://github.com/lakhyach/rellia)

**Start here:** [Try the public sandbox](https://rellia-workflow.vercel.app/demo) · [Architecture](docs/ARCHITECTURE_DECISIONS.md) · [Local setup](docs/DEVELOPMENT.md) · [Security](SECURITY.md) · [Reliability evidence](docs/RELIABILITY_EVIDENCE.md)

> The public sandbox is safe to explore. Each browser session has its own temporary identity, isolated rows, and an eight-run limit. Booking and payment steps are deterministic simulations; no reservation or money movement occurs. Operator data remains protected behind the separate API-key boundary.

## Product tour

The public **Demo** screen runs success, retry, and failed-compensation scenarios through Rellia's state machine. Each run gets a private event timeline and step snapshot that are persisted for up to two hours. Optional weather context comes from the read-only [Open-Meteo API](https://open-meteo.com/) using one of four fixed cities; no location is collected from the visitor.

The **Operations** cockpit is for an authorized operator: workflow overview and detail, attempts, event history, dead-letter queue, health, metrics, and connection settings. It requires an operator key and does not expose the shared service database to public visitors.

## Product visuals

The screenshots below were captured from the live production demo. The desktop view shows a completed retry scenario with its persisted step and event history; the mobile view shows the responsive public sandbox.

![Rellia live demo on desktop, showing the isolated retry workflow and event ledger](docs/assets/rellia-demo-desktop.png)

<details>
<summary>View the mobile experience</summary>

![Rellia public workflow sandbox on a mobile screen](docs/assets/rellia-demo-mobile.png)

</details>

## Capabilities

| Area | Implementation |
| --- | --- |
| Workflow state | Pure deterministic Go state machine, optimistic version checks, explicit terminal states |
| Durable history | PostgreSQL transactions, append-only audit/ledger records, versioned migrations |
| Recovery | Retry scheduling, worker leases and fencing, deadlines, compensation, manual recovery and dead-letter operations |
| Duplicate protection | Idempotency keys and request fingerprints on placement and sandbox runs |
| Event delivery | Transactional outbox, bounded relay, optional Kafka transport |
| Access control | API keys with reader/operator/admin roles, rate limits, same-origin Vercel proxy |
| Public demo isolation | Cryptographically random short-lived bearer session, hash-only token storage, session-scoped reads and writes, quotas and expiry |
| External integration | Read-only Open-Meteo adapter with bounded timeout/body, fixed destinations, retry policy and safe fallback |
| Visibility | React cockpit, operational readiness, Prometheus metrics, request IDs and durable event timelines |

## Architecture

```mermaid
flowchart LR
  Visitor[Public demo visitor] -->|short-lived sandbox token| API[Go control API]
  Operator[Authorized operator] -->|API key via same-origin proxy| API
  API --> PG[(PostgreSQL)]
  API -->|fixed-city read-only request| Weather[Open-Meteo]
  Scheduler[Recovery scheduler] --> PG
  Worker[Workflow worker] --> PG
  PG --> Outbox[Transactional outbox]
  Outbox --> Relay[Event relay]
  Relay --> Kafka[(Optional Kafka)]
  Browser[React cockpit] --> Proxy[Vercel API proxy]
  Proxy --> API
```

Sandbox data lives in dedicated `rellia_sandbox_*` tables with row-level security enabled and no public table policies. All sandbox queries are constrained by the server-validated session identity. Those tables are separate from operator workflow and audit tables. A reset deletes only the requesting session's demo runs.

The deployment is designed for portfolio evaluation, not a production SLA. Render's free web service can sleep and restart; the external Kafka free tier can suspend; demo sessions and run history expire. The workflow engine and recovery code are real, while the demo participant side effects are intentionally synthetic.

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

Open [http://127.0.0.1:5173](http://127.0.0.1:5173). The public sandbox needs no API key. To inspect the operator cockpit, enter a locally configured key in **Settings**. Keep `.env` local; never publish database credentials or operator keys.

The `FATHOM_*` backend environment names are retained as compatibility identifiers for the existing hosted service. They are configuration keys, not the product name. Vercel proxy settings accept the Rellia-prefixed names first (`RELLIA_API_ORIGIN`, `RELLIA_API_TARGET`) and the legacy names as fallbacks.

## Deployment notes

The Render service uses the dedicated PostgreSQL URL and applies schema migrations during startup. The Vercel project serves the `web/` app and proxies `/api/*` to the private HTTPS API origin. Database URLs and operator API keys belong only in backend secret settings; they do not belong in the browser bundle or Vercel frontend variables.

Review [the threat model](docs/THREAT_MODEL.md) and [deployment guide](docs/DEVELOPMENT.md) before changing the public API boundary. This demo uses API-key authentication for the operator surface and temporary bearer tokens for isolated public sandbox sessions; it does not claim permanent user accounts or commercial multi-tenant identity.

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

The sandbox state-machine tests run without a database or external provider. Database integration suites are opt-in through `FATHOM_TEST_DATABASE_URL`; use a disposable database, never the deployed project. See [reliability evidence and reproduction steps](docs/RELIABILITY_EVIDENCE.md).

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
| `web/` | Public experience, operations cockpit, and same-origin proxy |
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
