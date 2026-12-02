# Rellia Portfolio Upgrade Plan

This plan records the scope and acceptance gates for the portfolio-grade upgrade.
The public walkthrough must stay separate from operator data, and every simulated
action must be labeled. No capacity or security claim is made without a repeatable
check and recorded evidence.

## Workstreams

| Workstream | Scope | Acceptance evidence |
| --- | --- | --- |
| Brand and repository | **Complete.** Rellia is used in active UI, repository metadata, executable, and current docs. Legacy database, metrics, and runtime environment identifiers remain for compatibility. | [README and screenshots](../README.md), GitHub About metadata, current docs index, CI and deployment checks. |
| Visitor sandbox | **Complete for portfolio-demo scope.** Visitors receive temporary isolated identities with bounded runs; operator APIs and records remain separate. | API and storage isolation tests, disposable PostgreSQL integration suite, production browser walkthrough and reset. |
| External participant | **Complete.** Fixed-city read-only Open-Meteo adapter has bounded timeout/retry, input validation, tests, and a safe fallback. | `go test ./internal/participants/openmeteo ./internal/sandbox ./internal/api`; live retry scenario recorded fallback when weather was unavailable. |
| Identity and tenant boundary | **Complete for demo scope; commercial identity is not implemented.** Public visitors use short-lived sandbox tokens. Operators use API keys and roles. This is not account-based multi-tenancy. | Cross-session authorization test, RLS-enabled sandbox schema with no public policies, expiry/reset checks, explicit [threat model](THREAT_MODEL.md). |
| Reliability evidence | **Complete as a smoke-test baseline; no load test or SLA claim.** Includes production scenario timings, CI, and a database integration run. | [Measured evidence](RELIABILITY_EVIDENCE.md), GitHub CI and CDC runs, `go test -tags integration ./internal/store/...` against disposable PostgreSQL. |

## Gate order

1. Confirm current code, runtime configuration, and production database boundaries.
2. Complete the brand and repository contract before adding visitor-facing links.
3. Implement and test tenant-scoped storage/authentication before opening sandbox writes.
4. Add the sandbox and external participant behind strict quotas and finite lifetimes.
5. Run reliability and security checks, record only observed results, then update GitHub and deploy.

## Hosting limits

The current free-tier services sleep and may restart. A portfolio demo can demonstrate
durability across application restarts only if the database and migration behavior prove
it; free service uptime is not an availability guarantee. Public workflow creation stays
bounded and isolated. Production-scale claims require different hosting and measured load.

## Explicit follow-up scope

Rellia is ready to present as a complex portfolio project. The following are
productization work, not hidden demo failures: OIDC or passkey sign-in, durable
organizations and membership, administrator-managed tenant lifecycle, a
distributed quota/rate-limit service, a sustained load and failover campaign,
tracing across the worker/relay boundary, and real external business
participants. The public demo intentionally does not collect real payment,
reservation, location, or personal data.
