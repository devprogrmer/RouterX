# O03 · Observer incident delivery

The [worker](../../monitoring/incidents.py) handles one dedicated platform target per observer. The [timer](../../monitoring/routerx-incidents.timer) polls every 15 seconds. The [unit](../../monitoring/routerx-incidents.service) runs independently of game traffic. No handler can change routes, authorize fleet actions or publish a player notice.

| Requirement | Behavior | Evidence |
|---|---|---|
| Detection and correlation | Combine five platform and two link alarms with missing data, availability, credential and objective faults under one random incident ID. Report the union of causes seen during its lifetime. | [State tests](../../monitoring/test_incidents.py) cover simultaneous causes, reversed order, new incidents and stale data. [Native scrape](../../monitoring/verify_scrape.py) reads deployed rules. |
| Missing data | Reject ambiguous, absent or invalid scalars. Require observations of availability, desired nodes and both recording rules within 45 seconds with two seconds of future tolerance. Treat p95 at or above 2 seconds or success below 95% as degraded. Warm-up can trigger a warning. | A previously fresh rule sample aged to 46 seconds is missing even when target data remains fresh. |
| Delivery and deduplication | POST to localhost ports 9443 and 9444 over TLS 1.3 with server verification and per-channel client files. Only HTTP 204 with the matching key acknowledges a revision. Escalate critical faults and failed primary opens immediately, persistent warnings after 60 seconds. | [Installed fixture](../../monitoring/verify_incidents.py) checks leaf identity, expired primary, rotation, 503, identical retry, restart and two-channel resolution. |
| Persistence | Sync the file before sending, replace atomically and sync its directory. Persist at most two pending deliveries in one protected record. Bound each revision to four attempts per receiver, with delays of 15, 30 and 60 seconds. A new revision supersedes pending older messages. | Interrupted delivery reuses the body and key. Sustained failure makes eight attempts across both receivers. The last interrupted attempt can require operator reconciliation. |
| Recovery and rollback | Require two healthy observations with oldest sample times at least 15 seconds apart. Retain pending resolution until acknowledged. A returning fault cancels pending closure and reopens the same incident with a higher revision. | State tests exercise failed closure and relapse. The hosted observer drill requires a new PID and authenticated scrape after process loss. Restart budget is three starts per five minutes. |
| Limits and privacy | Cap query bodies at 65,536 bytes, result vectors at 32 rows and state reads at 8,192 bytes. Limit the worker to 64 MiB, eight tasks, half a CPU and 12 seconds per invocation. Use loopback only. | Installed unit readback, omitted private labels, rejection of an unexpected queued field and assertions on receiver payloads. The worker logs only event ID, phase, channel, attempt, outcome or generic failure text. |

## Recovery procedure

Install the worker under /opt/routerx-observer with the service and timer on the dedicated observer. Provision the exact files named in LoadCredential through the operator's protected credential process. Supply separate receiver identities. The receivers must authenticate clients, store each key durably before acknowledging, return the same acknowledgement on replay and reject older revisions after a newer transition. Transport retries alone cannot guarantee exactly-once paging.

At 0d6c798 a missing credential could stop service startup before escalation. Invalid public defaults now let the service start while TLS still fails closed for the affected identity. See [Ubuntu systemd credential precedence](https://manpages.ubuntu.com/manpages/noble/man5/systemd.exec.5.html). A missing or malformed key creates a credential fault even during an otherwise healthy poll. A certificate within five minutes of expiry also triggers it. Failure of shared trust or both receivers requires local operator attention.

Watch the timer, service result and protected journal independently. If exhausted, check observer time and fresh samples, restore trust and receiver availability, then compare the protected pending keys against receiver acknowledgements. Stop the timer and worker before repairing state. Preserve a restricted copy. Reconcile unresolved deliveries through the approved receiver process with the same keys before clearing acknowledged jobs. Restore malformed state only from a reviewed known-good copy. Restart the timer and confirm fresh observations, matching receipts and no duplicate pages. Never clear a record solely to silence a failed unit. If the observer hits its restart limit, correct the service fault before resetting the failed unit and verifying a fresh authenticated scrape.

## Evidence

The original [monitoring run](https://github.com/devprogrmer/RouterX/actions/runs/52122482805), [register](https://github.com/devprogrmer/RouterX/actions/runs/52122482782) and [assurance](https://github.com/devprogrmer/RouterX/actions/runs/52122482755) passed at 0d6c798. Review found that the previous loader accepted extra queued fields and that a missing credential could disable both channels. The new tests exercise both faults.

At [a4eb540](https://github.com/devprogrmer/RouterX/commit/a4eb5402b46f17ec887c140ca71885fb4e8d10f9), [job 161174275611](https://github.com/devprogrmer/RouterX/actions/runs/52123725812/job/161174275611) ran six state tests in 0.923 seconds and the installed mTLS scenario. The first incident produced five observed requests including one refused primary request, its identical retry and both closures. Removing the primary key caused a separate escalation. Effective limits matched the unit. The fixture shares one accepted client identity between two test endpoints and simulates Prometheus responses. No external paging provider, live fleet or real player traffic was involved.

[Native qualification](https://github.com/devprogrmer/RouterX/actions/runs/52123725812/job/161174275537) passed eight provisioned panels and twelve PromQL results, stale measurement rejection, fresh recovery, pinned client authentication, drift refusal and automatic observer restart. [Source assurance](https://github.com/devprogrmer/RouterX/actions/runs/52123789278) and the [implementation register](https://github.com/devprogrmer/RouterX/actions/runs/52123725827) passed. These checks cover isolated hosted services. Real fleet qualification remains E04 and on-call ownership remains E08.

## Governance

CheckPlan and Verify passed with 61 selected entries, 395 excluded and none unavailable. Two Graphify installations share a name. The provider and plugin review retained the single-agent and hosted-only constraints. No new runtime dependency, live delivery, local testing, delegated workflow or semantic service was used. Offline Graphify resolved the incident functions. Five SQL files lack parser support, inventory.gradle and stage.h have partial parses. None supplies O03 behavior. Review unit files and runner steps directly alongside Python.

[Sanitized receipt](skill-evidence/O03-a4eb5402b46f17ec887c140ca71885fb4e8d10f9-monitoring-52123725812-b98bedae0a5bbdd5541df61d.json)

- graphify · Rebuilt the offline index and checked incident symbols against Python.
- routerx-anti-abuse · Fixed two receivers and four tries per channel and revision.
- routerx-architecture · Kept all observer work separate from clients and packet forwarding.
- routerx-autonomous-workflow · Resumed the existing plan and reviewed the runner results sequentially.
- routerx-benchmark-integrity · Separated synthetic delivery from native scrape and physical fleet evidence.
- routerx-checkpoint · Recorded the baseline and hardening checkpoint before hosted qualification.
- routerx-context-optimization · Kept run IDs and outcomes in recovery entries without raw logs.
- routerx-disaster-recovery · Checked durable replay and rollback when a fault returns during closure.
- routerx-graphify · Reconciled the worker definitions and parser gaps with source inspection.
- routerx-latency-optimization · Preserved the existing latency objective without changing forwarding.
- routerx-low-end-optimization · Reused a validated TLS context per receiver within the poll.
- routerx-network-resource-exhaustion · Checked active systemd ceilings and bounded response, state and outbox sizes.
- routerx-network-testing · Used deterministic clocks plus hosted loopback TLS and fault injection.
- routerx-privacy-engineering · Allowed fixed causes only and rejected injected fields in persisted messages.
- routerx-progress-tracking · Bound O03 to its independent monitoring run and preserved O01 and O02.
- routerx-project-memory · Kept checkpoint and test evidence in the existing engineering files.
- routerx-protocol-interoperability · Kept TLS 1.3, the notification path and exact acknowledgement key.
- routerx-server-automation · Retained the installed observer configuration and reapply drill.
- routerx-session-recovery · Compared the original six edits and recovered 0d6c798 on main.
- routerx-skill-enforcement · Linked each selected source to a concrete monitoring or governance action.
- routerx-skill-security · Reviewed local guidance without executing bundled third-party helpers.
- routerx-support-diagnostics · Inspected log fields and checked that credentials and node labels stay private.
- alerting-irm · Traced the existing seven alert rules to the worker allowlist.
- alert-triage · Reviewed immediate critical escalation and the 60 second warning delay.
- ansible · Checked observer provisioning and refusal of implicit identity changes.
- api-and-interface-design · Read both sender and receiver contracts including HTTP 204 and key matching.
- api-security · Traced server trust, client identity and expired certificate rejection.
- ci-cd-and-automation · Required both monitoring jobs and checked the companion assurance run.
- code-review-and-quality · Reviewed privacy, crash safety, TLS and bounded state before acceptance.
- constraint-driven-development · Limited changes to O03 and reused the hosted Ubuntu path.
- debugging-and-error-recovery · Traced missing file failure to systemd credential loading before Python starts.
- disaster-recovery · Exercised auto restart and two fresh observations before resolution.
- documentation-and-adrs · Explained why invalid credential defaults preserve independent delivery.
- gha-security-review · Inspected the read-only workflow and pinned checkout without credential persistence.
- github-actions-templates · Used ephemeral runner PKI and no embedded live keys.
- git-workflow-and-versioning · Separated the tested implementation commit from the evidence commit.
- grafana-oss · Checked native Grafana panel and query results in the monitoring job.
- incremental-implementation · Added credential and replay regressions to the existing incident harness.
- ir-playbook · Kept remediation confined to the observer and documented manual escalation.
- linux-service-management · Read effective unit properties from the installed worker.
- linux-troubleshooting · Preserved DynamicUser and systemd protection during missing-key recovery.
- log-analysis · Reviewed hosted outcome markers and the limited incident log schema.
- modern-python · Used standard library contexts and injected time with no extra dependencies.
- mtls-configuration · Checked both peer identity validation and TLS version on hosted receivers.
- performance-optimization · Read effective CPU, memory, task and timeout limits on the installed unit.
- planning-and-task-breakdown · Mapped missing data, notification failure, persistence and recovery individually.
- post-incident-review · Recorded the original missing-key and unchecked replay gaps and their tests.
- prometheus · Added freshness checks for both objective rule outputs.
- prometheus-label-strategy · Kept arbitrary labels out of the outbox and verified a private label cannot pass.
- promql · Checked the timestamp queries against installed Prometheus.
- python-testing-patterns · Added interrupted acknowledgement and corrupted state cases using temporary files.
- rate-limiting-abuse-protection · Kept network attempts per poll bounded independently of outage duration.
- secrets-management · Used manager-provided keys and invalid nonsecret defaults only.
- secure-code-review · Validated persisted job shape, allowed causes and exact payload before sending.
- slo-implementation · Separated configured SLO thresholds from hosted fixture outcomes.
- source-driven-development · Checked Ubuntu systemd.exec credential precedence before choosing invalid defaults.
- spec-to-code-compliance · Compared the numbered O03 acceptance row with source and hosted outcomes.
- technical-writing · Led coverage with the tested revision, operational behavior and evidence.
- test-driven-development · Added missing-key and corrupt replay regression assertions before the fixes. Hosted execution followed the combined change.
- using-agent-skills · Used targeted recovery and hosted verification without delegation.
- graphify · Checked the second Graphify installation against the same code-only workflow.
