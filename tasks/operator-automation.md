# Operator automation for 0.0.1

Every current and new feature must include its operator workflow in the same release. These are mandatory acceptance criteria under J52–J59. Apply them to the [queue](todo.md), all [36 packages](future-releases.md), Y01–Y32 and Q01–Q12. Preserve historical receipts. Existing functionality requires fresh integration evidence under the relevant open parent.

## Coverage and execution

J52 maintains a versioned inventory per feature and action covering UI path, typed API, worker, effective policy, scope, owner role, risk, event or schedule, timeout, recovery and test ID. Compare against backend routes, jobs, CLI operations and client settings in CI. Block missing or orphan mappings. Mark immutable, user-consent and physical steps with reason, responsible party and evidence status. After bootstrap every routine operation must run from the panel without SQL, shell, code edits or redeployment. Display actual applied state and last sync alongside desired state.

Offer manual, event-driven and scheduled execution with timezone, preview, affected count, limits, approval policy, pause, cancel, retry and emergency stop. Version rules and reject stale writes. Recheck permissions and scope at execution. Persist idempotency keys, serialize conflicting changes, bound retries and quarantine exhausted jobs. Resume after restart. Show redacted before/after audit, actor, rule, timing, result and rollback or compensation path. Never replay uncertain provider operations blindly.

Preauthorize reversible routine work within explicit bounds. Route money movement outside approved contracts, pricing changes, destructive operations, privilege elevation, signing, spending and publication to explicit owner approval with strong authentication and independent review where required. Never expose private keys or arbitrary command execution. Bind approvals to exact inputs and expire on change. Agents use the same policy. Keep user consent, platform controls and E01–E08 independent.

## Acceptance matrix

| Criterion | Parent | Feature dependencies | Operator workflow and proof |
|---|---|---|---|
| OP01 | J52 | Y17–Y20 | Provide mobile Persian RTL and English dashboards, keyboard search, saved filters, pagination beyond 50, configurable widgets and account timelines. Cross-check session and financial totals and deny cross-tenant results. |
| OP02 | J52 | Y01–Y03 Y17 J29 | Manage enrollment, approval, revocation, suspensions, device limits, replacement windows and simultaneous games separately. Preview account, plan and global precedence. Test concurrent reservations and grandfathered purchases. |
| OP03 | J53 | J44–J51 | Preview, localize, schedule, publish and revert site content, menus, SEO, legal notices and status pages. Test stale drafts and cache expiry. |
| OP04 | J54 | J19 J33 J34 J35 Y32 | Manage game editions, licensed assets, support requests, console sharing, router, OS and SDK compatibility by build. Stage signed catalog changes and verify withdrawal, unsupported targets and offline recovery. |
| OP05 | J55 | J22 J23 J24 J25 J26 | Set per-game profiles, protocols, eligible links, usage budgets, diagnostics and remote flags. Respect opt-out and local overrides. Replay jitter, link failure and stale policies. |
| OP06 | J55 | Q01–Q12 J27 J28 | Manage MCP providers, tools, budgets, tasks, model versions, consented datasets, training, evaluation, fallback and candidate updates. Test provider outage, denied actions, staged rollout and automatic rollback on regression. |
| OP07 | J56 | J29 J30 J31 | Manage squads, cafés, partner tenants, referral credits, wallet rules, coupons, audience campaigns and notification schedules. Verify isolation, opt-out and duplicate event suppression. |
| OP08 | J57 | Y04–Y16 J30 J31 | Configure plan availability, regions, games, capacity, renewals, gateway references, deadlines, reconciliation, invoices, tax and refund approvals. Align UI/API/database capacity above ten where authorized. Test downgrade timing, double callbacks and uncertain payments. |
| OP09 | J57 | Y07 Y08 | Reconcile revenue, churn, tax, refunds, server cost per hour and margins. Schedule scoped Persian-calendar reports and safe CSV/XLSX exports. Verify ledger totals, formula escaping and expired access. |
| OP10 | J58 | J20 J21 J22 J23 J24 | Automate inventory discovery, node provisioning, pair checks, routing weights, quarantine, recovery and drift reconciliation. Compare ISP and session metrics, suppress sparse cohorts and rehearse a failed rollout with bounded failover. |
| OP11 | J58 | J19 J32 Y24–Y30 | Route tickets by SLA, assign on-call staff, correlate outages, notify affected cohorts and propose compensation. Replay repeated alerts and confirm one incident and no duplicate credits. |
| OP12 | J59 | J32 Y17–Y19 | Manage WebAuthn, roles, last-owner protection, invitations, issuer and node rotation, security alerts, backup schedules and isolated restore drills. Test revoked sessions, recovery objectives and emergency shutdown independent of AI. |

## Evidence per action

Run free hosted disposable fixtures through panel, API and worker. Verify success, denied role, revoked permission while queued, duplicate events, overlapping schedules, restart after partial failure, rollback and audit redaction. Include accessible FA/EN browser checks and actual client readback where applicable. Attach revision, suite, run and artifacts to each parent. Add missing hosted suites before acceptance. Physical trials and real integrations stay pending until separately qualified. A planning test proves only mapping integrity.
