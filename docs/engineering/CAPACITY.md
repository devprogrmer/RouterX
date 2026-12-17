# Capacity decision 1 · 17 December 2026

[Hosted run 50057894477](https://github.com/devprogrmer/RouterX/actions/runs/50057894477) at aa17c5da629ce3011f9ace0d00ffff80b8e2b4a2 passed the native deployment suite and the [benchmark](../../lab/capacity.py) on ubuntu-24.04. The fixture used a private PostgreSQL 16.16 database with migrations 001 and 002, 10,000 live synthetic sessions and 112,000 votes across 1,000 pairs, eight slots and 14 days. The database occupied 46,373,911 bytes before the queries. No real users, providers, paid services or container runtime were involved.

| Workload | Samples | Clients | Median ms | p95 ms | Transactions/s |
|---|---:|---:|---:|---:|---:|
| Lock account and recheck live session | 4000 | 4 | 0.339 | 0.679 | 5593.3 |
| Indexed two-week vote query | 4000 | 4 | 0.082 | 0.130 | 24384.5 |
| Whole-history rollup | 30 | 1 | 19.3685 | 20.687 | 48.8 |
| Native control dry-run with disposable signed input | 30 | 1 | 63.9387 | 63.9763 | n/a |

pgbench uses prepared statements and seed 42. Throughput includes client startup. Native timings include sudo and process startup. Repeat through Transport dispatch with native packaging. Single-host samples omit network, endpoint authentication overhead, production concurrency and sustained ingestion. This measures demand for additional components. No cross-engine speed comparison or provider provisioning claim follows from these results.

## Adopt or defer

* **Retain [PostgreSQL](https://www.postgresql.org/about/licence/)** under the PostgreSQL License as the entitlement and review authority. Existing native deployment can start and roll back without any candidate below. Preserve encrypted backups and measured restore tests.
* **Defer [Redis 8](https://redis.io/legal/licenses/)**. Available license choices include AGPLv3, RSALv2 and SSPLv1. Require a reviewed choice before adoption. Caching these checks would introduce invalidation work while mandatory revocation and row locks still require the database. A primary and replica add two managed processes, duplicated memory, failover handling and credential rotation. Revisit disposable, non-authoritative caching if measured lookup p95 exceeds 5 ms under representative load after query tuning. Require outage and stale-revocation tests.
* **Defer [ClickHouse](https://github.com/ClickHouse/ClickHouse/blob/master/LICENSE)** under Apache 2.0. A 14-day indexed history is inexpensive at this volume. A separate analytics copy adds ingestion, compression, replica storage, retention controls and restore drills. Revisit if a representative rollup exceeds 250 ms p95 or analytical scans interfere with admissions. Require a redacted export, deletion and backfill parity, and compare resource usage on the same fixture before adoption.
* **Defer [Terraform](https://github.com/hashicorp/terraform/blob/main/LICENSE)**. Review the applicable Business Source License 1.1 terms and each provider separately before use. The existing-host path has zero provider operations. A native plan checks the package and host, while creating networks and hosts requires a different control plane. No authorized provider inventory exists. Adding provider orchestration would introduce a secured remote state store, locking, drift review, provider credential rotation and recovery. Revisit on approved infrastructure creation or recurring unmanaged drift. Benchmark plan and no-op convergence separately on that inventory. Keep native installation independent.

The triggers are review thresholds selected for this decision. They are not latency promises. Current incremental service spend is zero. For any future adoption price compute-hours, replicated data and backup GB-months, egress, license terms and on-call hours against actual owner-approved rates. No price quotes are available. Reopen A03 on a material workload or ownership change.
