# Rellia

**Durable workflow orchestration with an account-scoped operations cockpit.** Rellia records workflow state in PostgreSQL, runs versioned definitions, and gives signed-in operators a traceable view of execution, retries, and recovery.

[![CI](https://github.com/lakhyach/rellia/actions/workflows/ci.yml/badge.svg)](https://github.com/lakhyach/rellia/actions/workflows/ci.yml)
[![CDC integration](https://github.com/lakhyach/rellia/actions/workflows/cdc-integration.yml/badge.svg)](https://github.com/lakhyach/rellia/actions/workflows/cdc-integration.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

**Live application:** [rellia-workflow.vercel.app](https://rellia-workflow.vercel.app/) · **Source:** [github.com/lakhyach/rellia](https://github.com/lakhyach/rellia)

New users can create an account and sign in. The live site opens the original operations platform; it does not present the retired public sandbox. Workflows and definitions are scoped to the signed-in account. The included `starter-echo` definition is a deterministic sample and has no booking, payment, or other external business side effects.

## Interface preview

![Illustrative view of Rellia's authenticated workflow operations cockpit](docs/assets/rellia-social-preview.png)

*This project-owned illustration represents the live product layout; it is not a screenshot or a live-data capture.*

## What the platform does

- Register immutable, versioned workflow definitions and create account-owned workflow instances.
- Apply idempotency keys, optimistic version checks, deadlines, and explicit state transitions.
- Run work through a worker with leases and fencing; recover work with scheduled retries and compensation.
- Persist an append-only event ledger and transactional outbox in PostgreSQL.
- Publish outbox records through a bounded Kafka relay; the hosted service uses a TLS/SASL broker.
- Inspect workflow details, attempts, audit events, dead letters, readiness, and Prometheus-backed metrics in the cockpit.
- Authenticate with Supabase Auth and derive tenant scope from the verified identity on the server.

The hosted environment currently registers `starter-echo`, which returns its input unchanged. The repository also contains a bounded, read-only Open-Meteo participant and isolated sandbox code for local development; neither is a real business integration in the hosted workflow catalog. The old `/demo` front-end path redirects to the operations app, and public sandbox endpoints are disabled in the hosted API.

## Architecture

```mermaid
flowchart LR
  User[Signed-in user] -->|Supabase JWT| Web[Vercel cockpit]
  Web -->|same-origin API proxy| API[Go control plane]
  API --> PG[(PostgreSQL ledger)]
  Scheduler[Recovery scheduler] --> PG
  Worker[Workflow worker] --> PG
  PG --> Outbox[Transactional outbox]
  Outbox --> Relay[Bounded relay]
  Relay --> Kafka[(Kafka topic)]
```

The backend verifies the Supabase token and uses its subject to scope workflow, definition, idempotency, and operator queries. It does not accept a browser-supplied tenant ID. PostgreSQL migrations are embedded and run at service startup. The Render process runs the API, worker, scheduler, and relay together; Vercel serves the React app and forwards `/api/*` to the API.

## Stack

| Layer | Technology |
| --- | --- |
| Workflow engine and API | Go 1.26.5, explicit state machine, HTTP API |
| Durable storage | PostgreSQL, transactional ledger and outbox |
| Event delivery | franz-go Kafka producer, TLS/SASL support, configurable provider CA |
| Identity | Supabase Auth, verified JWT, account-scoped API access |
| Operations UI | React 19, TypeScript, Vite, Tailwind CSS, Recharts, React Flow |
| Hosting | Vercel frontend and API proxy, Render API, Supabase PostgreSQL, Aiven Kafka |
| Quality gates | GitHub Actions, Go and frontend checks, optional CDC integration workflow |

## Run locally

### Requirements

- Go version declared in `go.mod`
- Node.js 22 or later and npm
- PostgreSQL 17 or later
- A Supabase project for account sign-in; Docker Desktop is optional for CDC smoke tests

Copy the environment examples and set local-only database, API-key, and Supabase values:

```powershell
Copy-Item .env.example .env
Copy-Item web/.env.example web/.env.local
```

Load backend values into the current PowerShell process. This parser strips inline comments from the examples:

```powershell
Get-Content .env | ForEach-Object {
  $line = $_.Trim()
  if ($line -and -not $line.StartsWith('#')) {
    $name, $value = $line -split '=', 2
    $value = ($value -split '\s+#', 2)[0].Trim()
    [Environment]::SetEnvironmentVariable($name.Trim(), $value, 'Process')
  }
}
$env:FATHOM_DEV_ECHO = '1'
go run ./cmd/rellia all
```

The backend applies migrations at startup. In a second terminal:

```powershell
cd web
npm ci
npm run dev
```

Set `VITE_SUPABASE_URL` and the public publishable key in `web/.env.local`, open [http://127.0.0.1:5173](http://127.0.0.1:5173), then create an account or sign in. Local `.env` files, database URLs, and API keys are excluded from Git. The backend `FATHOM_*` names remain as compatibility identifiers for the existing deployment; they are not user-facing brand names.

## Deployment configuration

The checked-in `render.yaml`, `web/vercel.json`, `.env.example`, and `web/.env.example` describe service wiring and variable names. Production secrets are configured in their providers and must never be added to the repository. The hosted API verifies Supabase access tokens, scopes account data, runs migrations, and uses configured Kafka TLS/SASL credentials and the provider CA for relay delivery.

The live deployment is a portfolio environment, not an availability or capacity commitment. Free services can sleep or restart. The built-in sample participant is for exercising the engine; production business integrations require deployment-specific participant handlers and provider credentials.

## Verification

```powershell
# Go: run from the repository root
go test ./...
go vet ./...
go build ./...

# Frontend: run from web/
npm run typecheck
npm test
npm run lint
npm run build
```

Database integration suites use `FATHOM_TEST_DATABASE_URL` and mutate their database. Run them only against a disposable local PostgreSQL instance, never the hosted database. See [reliability evidence and reproduction steps](docs/RELIABILITY_EVIDENCE.md).

## Repository map

| Path | Contents |
| --- | --- |
| `cmd/rellia/` | Backend entry point and control, worker, relay, and combined modes |
| `internal/engine/` | Deterministic workflow state machine and recovery rules |
| `internal/store/postgres/` | Persistence, migrations, event ledger, outbox, and queries |
| `internal/worker/`, `internal/scheduler/`, `internal/relay/` | Execution, retries, leases, and Kafka delivery |
| `internal/api/` | HTTP control plane, authentication, rate limits, optional local sandbox routes |
| `web/` | Account sign-in, operations cockpit, and same-origin API proxy |
| `db/migrations/` | Embedded PostgreSQL schema history |
| `deploy/`, `scripts/`, `tools/` | CDC smoke stack, operational scripts, and isolated diagnostics |
| `docs/` | Current product/security/development guides and archived engineering reports |
| `.github/workflows/` | CI and optional CDC integration workflow |

## Documentation

- [Documentation index](docs/README.md)
- [Developer setup](docs/DEVELOPMENT.md)
- [Architecture decisions](docs/ARCHITECTURE_DECISIONS.md)
- [Workflow state machine](docs/WORKFLOW_STATE_MACHINE.md)
- [Data and API contracts](docs/DATA_AND_API_CONTRACTS.md)
- [Threat model](docs/THREAT_MODEL.md)
- [Reliability evidence](docs/RELIABILITY_EVIDENCE.md)
- [Attribution and licenses](docs/ATTRIBUTION_AND_LICENSES.md)
- [Security policy](SECURITY.md)

## License

MIT. See [LICENSE](LICENSE) and [third-party attribution](docs/ATTRIBUTION_AND_LICENSES.md).
