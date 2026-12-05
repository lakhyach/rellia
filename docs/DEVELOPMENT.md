# Rellia developer guide

This guide covers local setup for the authenticated workflow platform. The live
site uses the operations cockpit; the old `/demo` UI route redirects to `/`.
Sandbox API support and demo participant code remain for local development, but
the hosted API disables those public endpoints.

## Requirements

- Go version declared by the root `go.mod`
- Node.js 22 or later and npm
- PostgreSQL 17 or later
- A Supabase project for local account sign-in
- Docker Desktop only for optional CDC/integration smoke checks

## Start the API and UI

Copy the example files, then replace the local database URL, API keys, and
Supabase settings with values from your own development environment:

```powershell
Copy-Item .env.example .env
Copy-Item web/.env.example web/.env.local
```

Import backend values into the current PowerShell process and enable the local
deterministic echo participant:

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

In another terminal:

```powershell
cd web
npm ci
npm run dev
```

Set `VITE_SUPABASE_URL` and `VITE_SUPABASE_ANON_KEY` in `web/.env.local`, then
open `http://127.0.0.1:5173/`, create an account, and sign in. The app applies
embedded PostgreSQL migrations when the API starts. The sample echo participant
returns the input unchanged; it does not call an external business service.

The backend environment variables retain their `FATHOM_*` names for deployed
service compatibility. Frontend proxy configuration prefers `RELLIA_API_TARGET`
and `RELLIA_API_ORIGIN` and accepts the previous names as fallbacks. These are
configuration identifiers, not product branding.

## Disposable PostgreSQL integration checks

Integration tests migrate and mutate the configured database. Use only a
throwaway local instance, never the hosted database:

```powershell
docker run --rm --detach --name rellia-test-postgres --env POSTGRES_USER=rellia_test --env POSTGRES_PASSWORD=rellia_temporary_only --env POSTGRES_DB=rellia_test --publish 127.0.0.1:55432:5432 postgres:17

$env:FATHOM_TEST_DATABASE_URL = 'postgres://rellia_test:rellia_temporary_only@127.0.0.1:55432/rellia_test?sslmode=disable'
go test -count=1 -tags integration ./internal/store/...
docker stop rellia-test-postgres
```

The suite covers persistence, idempotency, sandbox isolation, and migration
round-trips. The container binds to loopback and has no persistent volume.

## Quality checks

From the repository root:

```powershell
go test ./...
go vet ./...
go build ./...
```

From `web/`:

```powershell
npm run typecheck
npm test
npm run lint
npm run build
```

GitHub Actions runs the regular Go and frontend gates plus the optional CDC
workflow. See [reliability evidence](RELIABILITY_EVIDENCE.md) for observed
results and their limits.

## Configuration and security

`.env.example` and `web/.env.example` list supported variables. Keep `.env`,
`.env.local`, database URLs, operator keys, and service credentials out of Git.
Never point integration tests at the hosted Supabase database. Review the root
[security policy](../SECURITY.md), [threat model](THREAT_MODEL.md), and
[contribution guide](../CONTRIBUTING.md) before changing public routes or tenant
isolation.
