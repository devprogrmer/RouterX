# RouterX project control and development through MCP

## First release contract

Version 0.0.1 includes the working management interface, provider connections, project memory, issue analysis, development, update preparation and the complete rehearsal. [Q01–Q12](todo.md) are active obligations in the [acceptance map](acceptance-map.md). The operator must be able to start with a Persian request and inspect a tested candidate without copying messages between services. Registering the plan grants no runtime permissions.

Keep the MCP service and scheduler outside the packet path. A provider adapter handles model requests. An MCP client discovers and invokes typed service tools. The Go control plane authorizes each call against the authenticated operator, project, role, budget, action, target and revision. Model output cannot grant authority. Keep Rust forwarding, the local routing fallback and manual operator controls available during complete scheduler or model failure. Existing I01–I04 cover policy foundations. Q work requires separate project-control evidence.

## Operating model and tools

Use one executing agent under current rules. Roles are scoped profiles. An independent authorized reviewer must approve sensitive changes. Changing profiles or providers cannot turn the author into that reviewer. Parallel agents require a later explicit owner policy change. Do not infer authority from a ticket, prompt, memory entry or this plan.

| Profiles | MCP capabilities in 0.0.1 | Boundary and required negative case |
|---|---|---|
| Project manager, architect, documentation | Core register, GitHub issue drafts, knowledge search, dependency graph, checkpoint and task queue | Re-read current source before edits. Reject cycles, stale revisions, conflicting claims and cross-project retrieval. |
| Backend, Windows, Android, frontend, UI/UX, database | Scoped repository reads, edits, migrations and design proposals on assigned branches | Isolate checkout, identity and file allowlist. Deny unrelated repositories, direct main writes, arbitrary shell and production database access. |
| Network, routing, ISP, performance, monitoring, operations, cost | Aggregate network, ISP, path, fleet, health, alert, analytics and cost tools | Propose changes with confidence, time range, baseline and rollback. Deny packet payloads, raw IP histories, superuser access, purchases and live infrastructure changes. |
| Support, data, ML engineering | Redacted diagnostics, ticket drafts, synthetic training, evaluation and model registry | Deny cross-account data, prompt-driven actions, export of raw telemetry, customer training without consent and unsupervised model promotion. |
| Security, QA, bug repair, review, CI/CD, release | Defensive findings, issue reproduction, regression jobs, pull requests, review history, release candidates and update rehearsal | Separate author, reviewer and publisher. Reject self-approval, unsafe workflow changes, unverified artifacts, real signing keys and publication. |

Q01 maintains a versioned inventory of inputs, outputs, read/write class, identity, minimum scopes, retention, timeouts, quotas, destination allowlist, idempotency and compensation per tool. Authenticate network transports, validate caller and destination, constrain local processes, pin dependencies and review tool/schema changes before enabling them. Treat retrieved text, code, logs and tool descriptions as untrusted input. Record actor, approval, tool version, input digest, result, cost and correlation ID in protected audit records. Never put secrets, personal paths or unredacted account information in model context, shared memory or CI output.

Q02 provides an accessible FA/EN owner dashboard with RTL, chat, role creation and retirement, model selection, fallback order, schedules, queue depth, per-task history, cost and error trends, approvals, cancellation, rollback and daily/weekly/monthly Persian reports. Default to read-only. Allow analysis, proposal, scoped PR and authorized disposable rehearsal as separate grants. No grant includes pricing changes, financial transactions, permission changes, destructive actions, production deployment or release. Require fresh, scoped human authorization for sensitive transitions. The independent emergency stop must revoke outstanding capabilities, stop scheduled retries and survive restart. Reconcile uncertain writes before resuming.

Q03 covers OpenAI GPT/Codex, Claude, Gemini and a compatible local model. Support direct MCP clients and a host adapter where provider capabilities differ. Negotiate supported operations, cap daily and monthly spend and per-job calls, redact before dispatch and disallow fallback to providers outside the approved data policy. No paid calls or real provider credentials in CI. Test with replayable provider fixtures and at least one fully functioning local MCP client and server. Keep real provider compatibility claims separate until authorized and measured.

Q04–Q06 keep revision-linked project decisions, release queues, known defects, sanitized failures, Graphify pointers, skill evidence and resumable work. Treat the repository as authoritative. Use expiring leases, deduplication, bounded retries, durable cancellation and optimistic concurrency. Prove a provider switch can resume without taking another operator's work or repeating a mutation. Require source attribution, correction, deletion and retention rules. Escalate unresolved decisions to the owner in Persian.

## Acceptance rehearsal

Q10 must suggest the [next release](release-sequence.md) and request independent approval. Q07–Q12 use a disposable repository fixture and free standard GitHub-hosted runners. A test report must trace one request from incident through a reproduced failing test, minimal patch, green rerun, independently reviewed PR, release notes, candidate integrity check and rollback. Drive the real service and tool handlers. Substitute isolated providers, repositories and deployment targets at their external boundaries. Repeat with interrupted writes, expired access, malicious issue text, duplicate events, an outdated approval, budget exhaustion, incompatible provider and emergency stop. Demonstrate no duplicate PR or rollout, no leaked secrets and no interruption of normal game traffic.

For each Q task run the [mapped suites](acceptance-map.md) at one SHA and add missing functional jobs before acceptance. Exercise the operator UI through hosted browser tests, including RTL, permission denials and error recovery. Attach sanitized run links, evaluated policy, artifact digests and per-task receipts. A green register test proves only the mapping. Follow full skill discovery for each task including controller, architecture, agent and MCP security, privacy, code review, CI/CD and release guidance as applicable. Preserve E01–E08. Real provider use, user data processing, staging access, live operations and publication need their own approvals.

## Growth after the first release

| Target | Additional work after Q12 | Evidence before enabling |
|---|---|---|
| 0.0.2–0.1.0 | Link regression reports and approved ISP cohorts to memory and diagnostics | Reproduce a reported issue and suppress sparse or stale cohorts. |
| 0.2.0–0.3.0 | Extend advisory tools to route prediction and multi-internet diagnostics | Show abstention and enforce per-link consent and budgets. |
| 0.4.0 | Connect J27–J28 to training, model evaluation and Persian support | Compare models in shadow mode and rehearse rollback. |
| 0.5.0 | Extend development and support to team and partner workflows | Test tenant isolation and independent review. |
| 0.6.0–0.7.0 | Evaluate multiple reviewers, specialist scheduling and drift-triggered training proposals | Require owner approval for concurrency and prove isolation, quality gains and cost bounds. |
| 0.8.0–0.9.0 | Rehearse limited staging automation, outage recovery and security review | Use authorized staging only and exercise kill switch, canary and rollback. |
| 1.0.0 and later | Evaluate bounded commercial operations, custom model substitution and later platform ports | Retain human release gates and prove operation without external models. |

These extensions guide later planning. Only the twelve Q tasks add new register rows. They leave the 36 deferred packages and their parent IDs intact.
