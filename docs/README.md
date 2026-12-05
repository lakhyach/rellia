# Rellia documentation

Use this index to find the current product contracts and implementation evidence.
The root [README](../README.md) is the public overview and includes an original
interface illustration. It is not a live screenshot or a capture of account data.

## Current guides

| Guide | Purpose |
| --- | --- |
| [Developer guide](DEVELOPMENT.md) | Local setup, disposable PostgreSQL tests, and quality checks |
| [Threat model](THREAT_MODEL.md) | Trust boundaries, abuse cases, and mitigations |
| [Data and API contracts](DATA_AND_API_CONTRACTS.md) | Persisted data and HTTP/event interfaces |
| [Workflow state machine](WORKFLOW_STATE_MACHINE.md) | State transitions and recovery behavior |
| [Reliability evidence](RELIABILITY_EVIDENCE.md) | Reproducible checks and measured production observations |
| [Portfolio upgrade plan](PORTFOLIO_UPGRADE_PLAN.md) | Scope, delivered status, and explicit follow-up work |
| [Architecture decisions](ARCHITECTURE_DECISIONS.md) | Architectural choices and their evidence |
| [Attribution and licenses](ATTRIBUTION_AND_LICENSES.md) | Dependency notices, asset provenance, and inspiration record |

## Historical design and validation records

The dated phase specifications, visual reviews, and validation reports are kept
in [`history/`](history/) as project history. They describe earlier snapshots and may contain retired
names, assumptions, or gaps that later work resolved. Use the current guides
above and the root README as the source of truth for the live product.

The original project codename remains in a few historical decision records and
in compatibility identifiers such as the deployed <code>FATHOM_*</code> runtime
variables and Prometheus metric names. Those identifiers are retained for data
and deployment compatibility; the product name and active user interface are
Rellia.
