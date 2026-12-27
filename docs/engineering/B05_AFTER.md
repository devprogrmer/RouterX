# B05 support and incident relief

| Boundary | Implemented behavior | Hosted test |
|---|---|---|
| Player and operator | Scoped support queue, reply, follow-up thread, resolution timestamp and terminal closure | TestSupportAndRelief and portal.spec.ts |
| Privacy | Optional consent for three diagnostic codes. No diagnostic files or network identifiers. Support text remains visible to the ticket owner and operators. | TestSupportAndRelief rejects arbitrary diagnostic strings and missing consent |
| Delivery | Durable in-app inbox, batches of 20, acknowledgement and retry lease, manual retry after five failed attempts | TestSupportAndRelief covers lost acknowledgements, retry delay, exhaustion, recovery and foreign acknowledgement denial |
| Eligibility | Manual affected account selection by admin, resolved incident timestamps, configured minimum seconds, overlap with paid non-refunded service | TestSupportAndRelief checks inactive account and insufficient outage |
| Approval | Disabled by default. Incident-specific seconds, versioned policy history, preview and explicit approval. Recompute eligibility under lock. | TestSupportAndRelief rejects stale approval and duplicate credits, checks exact entitlement and one notice |
| Portal | Support, Messages, Inbox, Outage policy, Policy history, Credit review and Credits | Browser checks cover both languages, opt-in diagnostic and player follow-up. API test exercises approval. |

This is manual incident relief. The administrator identifies affected accounts. Service overlap alone never issues a credit. The minimum uses the interval from publication to resolution. Notification delivery is in-app. No email, SMS or external diagnostic uploads. Free-form tickets are not automatically scrubbed of user-entered personal data.

## Operator controls

1. Resolve the incident through the existing publication workflow. Record its ID.
2. In Outage policy set the incident ID, minimum outage and service credit in seconds. Enable the policy for this incident only.
3. In Credit review enter the affected player account and incident. Preview eligibility, then check the displayed duration and policy version.
4. Approve once. A policy change invalidates an earlier preview. Disabling the policy retains approval history.

Players can review the result in Credits and Inbox. Delivery records acknowledge receipt by an authenticated client. They do not establish that a person read a message.

## Skill review

The support diagnostics and privacy guidance informed the opt-in code list and account projections. The database and abuse guidance informed row locks, versioned approvals and uniqueness by incident and player. Browser and localization guidance informed the two-language support forms and consent flow. The platform tests exercise retry exhaustion by moving the disposable retry deadline, with no delay change in the service.

CheckPlan passed. Applied within the single-agent, offline inspection and hosted-only testing constraints. SQL reviewed directly because the Graphify SQL parser is unavailable.

accessibility, accessibility-compliance, accessibility-engineering, api-and-interface-design, api-security, auth-implementation-patterns, best-practices, billing-automation, code-review-and-quality, constraint-driven-development, coverage-analysis, design-system-patterns, documentation-and-adrs, e2e-testing-patterns, frontend-design, frontend-ui-engineering, git-workflow-and-versioning, golang-concurrency, golang-context, golang-database, golang-error-handling, golang-observability, golang-safety, golang-security, golang-testing, graphify, incremental-implementation, interaction-design, internationalization-i18n, javascript-testing-patterns, localization-l10n, owasp-security-code-review, persian-locales, persian-localization, persian-orthography, persian-translation-review, persian-writing, planning-and-task-breakdown, playwright-best-practices, postgresql-best-practices, postgresql-table-design, rate-limiting-abuse-protection, rbac-design, react-state-management, routerx-anti-abuse, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-gaming-ux, routerx-graphify, routerx-network-resource-exhaustion, routerx-network-testing, routerx-payment-integrity, routerx-persian-localization-qa, routerx-premium-design, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-interoperability, routerx-skill-enforcement, routerx-skill-security, routerx-subscription-security, routerx-support-diagnostics, rtl-design, rtl-internationalization, secret-serialization, secrets-management, secure-code-review, security-and-hardening, security-review, sharp-edges, source-driven-development, spec-driven-development, spec-to-code-compliance, technical-writing, test-driven-development, typescript, using-agent-skills, ux-writing, vercel-react-best-practices, web-accessibility-testing, webapp-testing.

B05 verified at e83d6a3 in Transport 52039527509. CheckPlan and Verify 84/456, one receipt. TestSupportAndRelief and portal.spec.ts covered scoped replies, diagnostics consent, closure, retries, incident approval and single credit. 48 engineering tasks and 8 external gates. 31 active, 17 future. B02 verified. J15-J18 and release held.
