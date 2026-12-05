# Rellia product status and next steps

This page describes the current deployed portfolio build. The signed-in
operations platform is the live product; the former public sandbox experience
is retired and is not shown at the root domain.

## Delivered capabilities

| Area | Current implementation |
| --- | --- |
| Identity and isolation | Supabase Auth; the API derives account scope from verified identity and applies it to workflow and definition operations. |
| Definitions | Account-owned, versioned definitions, including the deterministic `starter-echo` sample. |
| Execution | Go state machine, PostgreSQL persistence, worker leases/fencing, deadlines, retries, compensation, and idempotency. |
| History and recovery | Durable event ledger, workflow detail and attempt views, dead-letter queue, and version-aware operator actions. |
| Delivery | Transactional outbox and Kafka relay with bounded publish timeouts, TLS/SASL, and a configurable provider CA. |
| Operations | Readiness and liveness checks, Prometheus metrics, workflow census, event history, and account-scoped settings. |
| Deployment | Vercel frontend and same-origin API proxy; Render API process; Supabase PostgreSQL; Aiven Kafka. |

## Product boundary

The live catalog has a safe echo sample. The repository contains additional
local-only sandbox implementation and a read-only weather adapter, but they are
not presented as live commercial workflows. The platform does not make bookings,
charge payments, or connect to user-selected external business systems.

The deployment uses free-tier services for evaluation. They can sleep, restart,
or be suspended and do not provide a production availability commitment. The
application should be described as a substantial portfolio implementation, not
as an SLA-backed commercial service.

## Productization work still ahead

- Domain-specific participant integrations with provider-specific credentials
  and idempotency contracts.
- Organizations, membership, delegated roles, and tenant administration beyond
  the current account-scoped model.
- Sustained load, failover, and recovery campaigns with reproducible results.
- Distributed tracing across API, worker, scheduler, relay, and external
  participants.
- Production-grade hosting, alerting, backups, and operational support targets.

These are explicit future productization areas. The current state and
reproducible checks are documented in the [README](../README.md),
[development guide](DEVELOPMENT.md), [threat model](THREAT_MODEL.md), and
[reliability evidence](RELIABILITY_EVIDENCE.md).
