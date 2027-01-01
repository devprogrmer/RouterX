# Website, operator console and security delivery

J52–J59 also require [OP01–OP12](operator-automation.md) in 0.0.1.

This queue extends WEB1–WEB6. H05 owns the public journey. H01–H04 already cover operational foundations. Preserve published acceptance evidence. The [queue](todo.md) gives individual acceptance cases, the [map](acceptance-map.md) lists accountable parents and suites, and the [security plan](../docs/engineering/SECURITY_ROADMAP.md) defines risk priorities. Use the J ID for governance, tests and receipts.

## Order and scope

1. Retain the current UI work. At the post-U07 backend audit trace every control to its API, authorization, persistence, error recovery and real impact. Inventory existing tests first. Address critical risks immediately.
2. SITE01–08 cover WEB1–5. Implement shared accessible components first. Integrate public journeys, private sign-in, storefront, operator-managed content and final discoverability checks. Require approved assets and truthful, measured claims. Public routes must never expose private controls.
3. ADM01–08 extend WEB6. Reuse scoped operators and their history. Deliver the authority matrix before enabling sensitive changes. Every write needs an authorized success, wrong-role denial, lost-session case, conflict check and safe rollback. No remote arbitrary executable content. Exercise external actions with disposable services.
4. SEC01–40 are qualification tasks. Reuse existing controls, document any gap and implement only missing behavior. Verify the affected boundary independently. Reconcile cross-service scope, direct routing consent and J36–J43. Security Center delivery belongs to ADM08. SEC38 and SEC39 independently qualify alert delivery and response. SEC40 waits for all other children in this batch. The real candidate still requires separate owner and field decisions.

## Per-task requirements

- Discover the full current catalog at every task and scope change. Include provider, plugin, system, global and project sources. Read and apply every compatible relevant instruction and reference. Classify every exclusion. The following minimums are additive, never a ceiling. For visible changes evaluate all design, anti-slop, Persian, RTL, accessibility and performance skills. For API and infrastructure changes include the affected security, platform and recovery disciplines.
- Run Discover, CheckPlan before implementation and Verify after testing with the exact J ID. Record the effect of each skill, evidence locations, limitations and excluded instructions. An unavailable or incompatible minimum blocks acceptance pending a reviewed policy update. Never substitute an empty evidence statement or execute untrusted instructions.
- The [policy](../tools/required_task_skills.json) is shared by the private gate and hosted receipt check. Each required name must have disposition apply. Only sanitized receipts belong in Git. These structural checks cannot prove semantic quality. Review actual results and exceptions.
- Require the named parent, every suite on the same revision, task-specific hosted regression paths, a sanitized receipt per success and the final register. Keep real external evidence separate. Preserve prior counts as historical records. No purchases, deployment or release authority is granted here.

| Register ID | Task | Mandatory minimum skill names |
|---|---|---|
| J44 | SITE01 | routerx-persian-localization-qa, frontend-ui-engineering, frontend-design, impeccable, web-accessibility-testing |
| J45 | SITE02 | routerx-persian-localization-qa, frontend-ui-engineering, routerx-game-detection, api-and-interface-design |
| J46 | SITE03 | routerx-persian-localization-qa, frontend-ui-engineering, routerx-secure-update, routerx-release-engineering |
| J47 | SITE04 | routerx-persian-localization-qa, frontend-ui-engineering, routerx-payment-integrity, routerx-subscription-security |
| J48 | SITE05 | routerx-persian-localization-qa, frontend-ui-engineering, auth-implementation-patterns, routerx-support-diagnostics |
| J49 | SITE06 | routerx-persian-localization-qa, frontend-ui-engineering, routerx-privacy-engineering, routerx-benchmark-integrity |
| J50 | SITE07 | routerx-persian-localization-qa, frontend-ui-engineering, content-strategy, routerx-privacy-engineering |
| J51 | SITE08 | routerx-persian-localization-qa, frontend-ui-engineering, routerx-seo-aeo-geo-aio-sxo, core-web-vitals, accessibility |
| J52 | ADM01 | routerx-persian-localization-qa, api-security-review, access-review, api-security |
| J53 | ADM02 | routerx-persian-localization-qa, api-security-review, content-strategy, web-security-review |
| J54 | ADM03 | routerx-persian-localization-qa, api-security-review, routerx-game-detection, license-auditor |
| J55 | ADM04 | routerx-persian-localization-qa, api-security-review, routerx-secure-update, routerx-release-regression |
| J56 | ADM05 | routerx-persian-localization-qa, api-security-review, routerx-anti-abuse, routerx-privacy-engineering |
| J57 | ADM06 | routerx-persian-localization-qa, api-security-review, routerx-payment-integrity, routerx-subscription-security |
| J58 | ADM07 | routerx-persian-localization-qa, api-security-review, routerx-tunnel-fabric, routerx-iranian-isp-analysis |
| J59 | ADM08 | routerx-persian-localization-qa, api-security-review, incident-response, routerx-ai-controller |
| J60 | SEC01 | security-requirement-extraction, routerx-architecture |
| J61 | SEC02 | security-requirement-extraction, threat-mitigation-mapping |
| J62 | SEC03 | security-requirement-extraction, mtls-configuration |
| J63 | SEC04 | security-requirement-extraction, access-review |
| J64 | SEC05 | security-requirement-extraction, secrets-management |
| J65 | SEC06 | security-requirement-extraction, linux-hardening |
| J66 | SEC07 | security-requirement-extraction, firewall-review |
| J67 | SEC08 | security-requirement-extraction, routerx-anti-ddos |
| J68 | SEC09 | security-requirement-extraction, routerx-network-resource-exhaustion |
| J69 | SEC10 | security-requirement-extraction, routerx-tunnel-fabric |
| J70 | SEC11 | security-requirement-extraction, api-security |
| J71 | SEC12 | security-requirement-extraction, auth-implementation-patterns |
| J72 | SEC13 | security-requirement-extraction, access-review |
| J73 | SEC14 | security-requirement-extraction, routerx-subscription-security |
| J74 | SEC15 | security-requirement-extraction, api-security |
| J75 | SEC16 | security-requirement-extraction, routerx-payment-integrity |
| J76 | SEC17 | security-requirement-extraction, routerx-subscription-security |
| J77 | SEC18 | security-requirement-extraction, routerx-anti-abuse |
| J78 | SEC19 | security-requirement-extraction, android-permissions-security |
| J79 | SEC20 | security-requirement-extraction, access-review |
| J80 | SEC21 | security-requirement-extraction, routerx-protocol-interoperability |
| J81 | SEC22 | security-requirement-extraction, routerx-multipath |
| J82 | SEC23 | security-requirement-extraction, routerx-game-detection |
| J83 | SEC24 | security-requirement-extraction, routerx-network-leak-prevention |
| J84 | SEC25 | security-requirement-extraction, routerx-multipath, routerx-network-leak-prevention |
| J85 | SEC26 | security-requirement-extraction, routerx-windows-driver-security |
| J86 | SEC27 | security-requirement-extraction, routerx-windows-networking |
| J87 | SEC28 | security-requirement-extraction, tauri-security, tauri-ipc |
| J88 | SEC29 | security-requirement-extraction, android-jni-security, android-permissions-security |
| J89 | SEC30 | security-requirement-extraction, routerx-secure-update |
| J90 | SEC31 | security-requirement-extraction, postgresql-best-practices |
| J91 | SEC32 | security-requirement-extraction, routerx-privacy-engineering |
| J92 | SEC33 | security-requirement-extraction, routerx-ai-controller, llm-security |
| J93 | SEC34 | security-requirement-extraction, routerx-game-detection, routerx-secure-update |
| J94 | SEC35 | security-requirement-extraction, routerx-disaster-recovery |
| J95 | SEC36 | security-requirement-extraction, gha-security-review |
| J96 | SEC37 | security-requirement-extraction, sbom-analysis |
| J97 | SEC38 | security-requirement-extraction, routerx-support-diagnostics |
| J98 | SEC39 | security-requirement-extraction, incident-response |
| J99 | SEC40 | security-requirement-extraction, routerx-release-engineering |

## Open device and subscription work from Y01

These are acceptance details for existing owners. The implementation in PR 17 remains subject to its own review. Use [the reconciliation](../docs/engineering/POST_U07.md) alongside the queue.

- [ ] J52/J57 with Y17–Y19. Show the effective policy, origin, expiry and reset at account, plan and global scope. Preview affected accounts, require specific authorization for reductions below purchased capacity and audit actor, reason, previous and new values. Deny stale edits and test rollback. Keep device slots separate from game reservations.
- [ ] J59 with Y01/Y20. Cover reversible device suspension, device selection after reduction, reauthorization, replacement quota reset, cooldown removal and scoped session termination. Keep emergency revocation immediate. Test Persian warnings, remaining replacements, next eligible time, key continuity, lost-device recovery and unauthorized actions on installed clients.
- [ ] J57 with Y04–Y11 and Y20. Show current and scheduled UTC periods, effective dates and seat changes in Persian and English before confirmation and in history. Preserve immutable order snapshots without stacking seats. Rehearse simultaneous renewals, refunds, exact expiry and migration on disposable hosted PostgreSQL. Do not charge invented legacy replacement events.

## Required 0.0.1 notification and security acceptance

### J56 / ADM05 and OP07

Deliver a durable inbox and outbox shared by security notifications and trial reminders. Support separately configurable email, SMS and push adapters, verified destinations, ordered fallback, multiple routes, localized messages and redacted tracking. Restrict configuration by role, require fresh strong verification and delayed activation for security-sensitive changes. Keep security notices independent of marketing preferences. Preserve campaign consent and frequency limits.

Persist the event and each recipient in the initiating transaction. Immediately notify the owner and each of three trustees on a recovery request. Record attempts, provider receipt identifiers, authenticated delivery confirmations, retry schedule and terminal errors independently of recovery approvals. Show per-recipient status and protected history in the panel. Require idempotency across scheduled, event-driven and manual retries. Use bounded exponential backoff, fallback delivery, alerting and emergency review on exhaustion. A provider acceptance response alone never counts as delivery. Neither an operator nor MCP may synthesize delivery evidence.

Use only synthetic receivers in hosted qualification. Cover partial delivery, duplicate and forged receipts, reordered events, disconnected adapters, restarts between send and acknowledgment, fallback and exhaustion, stale policy writes, bilingual notices, redaction and denied roles. Prove no double notification or unintended recovery advancement. Require separately authorized real adapter integration and delivery qualification before 0.0.1 operation.

### J52, J59 / Y17 and SEC20

Require fresh owner WebAuthn before trustee changes. Apply additions, replacements and removals only after seven days, notifying the owner and all outgoing and incoming trustees. Freeze membership during active recovery. Changing the roster invalidates all related requests and approvals. Require equivalent protection and a waiting period for destination and security settings. Show pending policy changes, delivery, objections and recovery history without exposing secrets.

Use trusted server UTC. Each distinct single-use trustee approval lasts seven days. Start a full 48-hour objection window only after confirmed delivery to all four recipients and two independent approvals with strictly more than 48 hours remaining. A secure objection stops completion. Revalidate quorum and membership on completion. Quorum loss stops the timer and requires a new full window after restoration. Snapshot policy so edits cannot shorten active protection. Deny unilateral administrative and MCP overrides. Exercise equality boundaries, simultaneous changes, cancellation, replay, lost quorum and notification failures in hosted tests. Preserve the separately reviewed sole-owner contingency as disabled pending security review.

### J57, J58 and J56 / Y12

Verify owner-only trial configuration and campaigns, limits and authorized exception history, enforceable entitlements, duplicate prevention and purchase timing in J57. Verify aggregate conversion reporting and privacy-preserving abuse review in J58. Exercise timely bilingual reminders, expiration and delivery retries in J56. Retain the full owner policy in the engineering decisions and require end-to-end Y12 evidence on all three clients.

### Y17 / J59 · Existing privileged account enrollment · 0.0.1

Require the invitation policy in DECISIONS.md on browser, API and automation routes. Distinguish the bootstrap owner from delegated roles. Test wrong recipient, missing independent proof, stale owner assertion, self-authorization, blocked account, expired and revoked requests, two simultaneous claims, replay, cancellation during enrollment and failure before commit on disposable hosted PostgreSQL. Confirm exactly one activation, no premature privileged session and two durable success notices. Verify Persian and English controls, audit redaction and retries. No privileged enrollment by MCP delegation.

Include independent pre-invitation identity onboarding and personal key registration for new candidates. Pin verified identity, credential, role and scope through activation. Exercise impersonation, stolen invitations, role changes, revoked credentials and unchanged ordinary registration in GitHub Actions. Include invitation management, expiry, revocation and history in the administrative panel.

Y17 and J59 must test the first officer appointment ceremony, restricted panel permissions, suspension and revocation during an open case, distinct principals, signature and case binding, expiry, replay, key substitution, protected audit and data minimization. Use synthetic people on hosted PostgreSQL and browser fixtures. Confirm the officer receives no billing, administration or publishing rights and ordinary registration and purchases require no identity case.
