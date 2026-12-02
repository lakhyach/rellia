# Rellia Portfolio Upgrade Plan

This plan records the scope and acceptance gates for the portfolio-grade upgrade.
The public walkthrough must stay separate from operator data, and every simulated
action must be labeled. No capacity or security claim is made without a repeatable
check and recorded evidence.

## Workstreams

| Workstream | Scope | Acceptance evidence |
| --- | --- | --- |
| Brand and repository | Use Rellia consistently in the public repository, executable, docs, links, and project metadata; preserve explicit compatibility where deployed settings still use old identifiers. | Repository scan, clean Go/frontend checks, polished README, GitHub metadata and link verification. |
| Visitor sandbox | Give each visitor an isolated, expiring sandbox identity and a small, rate-limited set of disposable workflow runs. Do not grant access to operator APIs or records. | Cross-session access tests, expiry/reset tests, rate-limit tests, public browser walkthrough. |
| External participant | Add one fixed-destination, read-only provider adapter with timeouts, bounded retries, validation, and a deterministic test seam. | Unit and API contract tests; provider attribution and a clear degraded-mode path. |
| Identity and tenant boundary | Use established identity tokens for signed-in workspaces where available; scope every workspace read/write and audited action. Keep unauthenticated access limited to the sandbox. | Authorization tests proving two workspaces cannot read or mutate each other; documented account and recovery behavior. |
| Reliability evidence | Add a reproducible load/failure harness, an operator runbook, and report actual measured results without implying production SLA. | CI runs deterministic gates; benchmark output includes environment, command, duration, and limits. |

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
