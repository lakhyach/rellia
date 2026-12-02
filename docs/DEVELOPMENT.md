# Rellia developer guide

This guide describes the current Rellia repository. Start with the root README for
the product overview, architecture, screenshots, and portfolio demo.

## Requirements

- Go version declared by the root <code>go.mod</code> (currently Go 1.26.5)
- Node.js 22 or later and npm
- PostgreSQL 17 or later
- Docker Desktop for disposable database and CDC integration checks

## Local application

1. Copy <code>.env.example</code> to <code>.env</code> and replace the example database URL and API key
   values with local-only values. The app reads process environment variables;
   it does not load <code>.env</code> automatically.
2. Import those values into PowerShell and start the Go API:

~~~powershell
Get-Content .env | Where-Object { $_ -match '^\s*[^#][^=]*=' } | ForEach-Object {
  $name, $value = $_ -split '=', 2
  [Environment]::SetEnvironmentVariable($name.Trim(), $value.Trim(), 'Process')
}
go run ./cmd/rellia all
~~~

3. In another terminal, install the locked frontend dependencies and start Vite:

~~~powershell
cd web
npm ci
npm run dev
~~~

Open <code>http://127.0.0.1:5173/demo</code> for the public sandbox. It needs no operator
key. Open the root route for the operations cockpit and add a local key from
<code>FATHOM_API_KEYS</code> through Settings. Demo reservations and payment outcomes are
synthetic; operator records remain behind the API-key boundary.

Vite proxies <code>/api/*</code> to <code>RELLIA_API_TARGET</code>, then <code>FATHOM_API_TARGET</code>, then
<code>http://127.0.0.1:8080</code>. Vercel uses <code>RELLIA_API_ORIGIN</code> first and accepts the
legacy <code>FATHOM_API_ORIGIN</code> value for the existing hosted service. The <code>FATHOM_*</code>
names are current compatibility identifiers, not product branding.

## Disposable PostgreSQL integration tests

The integration-tagged storage tests migrate and mutate their database. Use a
throwaway container, never the hosted Supabase database:

~~~powershell
docker run --rm --detach --name rellia-test-postgres --env POSTGRES_USER=rellia_test --env POSTGRES_PASSWORD=rellia_temporary_only --env POSTGRES_DB=rellia_test --publish 127.0.0.1:55432:5432 postgres:17

$env:FATHOM_TEST_DATABASE_URL = 'postgres://rellia_test:rellia_temporary_only@127.0.0.1:55432/rellia_test?sslmode=disable'
go test -count=1 -tags integration ./internal/store/...
docker stop rellia-test-postgres
~~~

The test migrates the database, exercises workflow and sandbox persistence,
idempotency, reset, cross-session isolation, and a full migration down/up cycle.
The container is published to loopback only and has no persistent volume.

## Quality checks

~~~powershell
go test ./...
go vet ./...
go build ./...

cd web
npm ci
npm run typecheck
npm test
npm run lint
npm run build
~~~

GitHub Actions also runs race-enabled Go tests, portability builds, cross-compiles,
dependency integrity checks, frontend tests, and the optional CDC smoke workflow.
See [reliability evidence](RELIABILITY_EVIDENCE.md) for observed production and
database results, with their limits.

## Configuration and security

<code>.env.example</code> is the authoritative list of runtime variables. Keep <code>.env</code>, API
keys, database URLs, and visitor tokens out of Git. Do not use hosted data in
integration tests. Review the root [security policy](../SECURITY.md), the
[threat model](THREAT_MODEL.md), and the [contribution guide](../CONTRIBUTING.md)
before changing public endpoints or database isolation.
