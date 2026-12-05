# Contributing

Thanks for helping improve Rellia. Changes should keep the workflow state machine, API contracts, account boundaries, and product copy aligned.

## Before opening a pull request

1. Keep changes focused and update the relevant architecture or API documentation.
2. Add deterministic tests for state transitions, API behavior, or client components. Avoid depending on external services in unit tests.
3. Run `go test ./...`, `go vet ./...`, `go build ./...`, then from `web/` run `npm run typecheck`, `npm test`, `npm run lint`, and `npm run build`.
4. Never commit `.env`, database dumps, API credentials, visitor tokens, or production data.
5. For schema work, provide both up and down migrations and test against a disposable PostgreSQL database.

## Review checklist

- Are retries, compensation, duplicate delivery, and terminal-state behavior explicit?
- Are workflow reads and writes scoped to a verified account identity?
- Are request sizes, network destinations, timeouts, and persistence bounds defined?
- Does the UI distinguish live engine behavior from simulated business side effects?
- Does observability expose useful state without exposing secrets or visitor tokens?
