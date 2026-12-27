# B04 billing and rewards

| Boundary | Behavior | Hosted fixture |
|---|---|---|
| Terms | Existing day plans use 24-hour days. Calendar plans add 1, 3, 6 or 12 UTC months with end-of-month clamping. | TestBillingLifecycle, TestAccounts |
| Pricing | Integer Toman, percentage discount rounded down, one redemption per account per code. Admin expiry blocks new orders. | TestBillingLifecycle, TestGatewayContracts |
| Recovery | RequestKey scoped to account and bound to plan and promotion. Pending orders remain visible. Replaying settlement never adds another term. | TestBillingLifecycle, portal.spec.ts |
| Policy | No campaign by default. Admin sets local start and end converted to UTC, minimum net Toman, optional plan, days for each party and monthly inviter limit. | TestBillingLifecycle |
| Abuse | One qualifying reward per invited account. Previous handles still accepted alongside unique RX codes. Existing invitations are immutable. Refund removes both credits without reopening quota. | TestBillingLifecycle |
| Receipts | Internal receipt number, price, settlement dates and reversal status in Orders. No merchant receipt in browser. Inbox and credit history are account scoped. | portal.spec.ts |
| Controls | Portal supports monthly terms, campaign activation and disable, discount expiry and gateway selection when configured. | Hosted browser builds, only paths asserted by portal.spec.ts are interaction-tested |

Only synthetic subscriptions and policies are used. E06 remains independent. The monthly count uses UTC and includes withdrawn awards. An unredeemed discount is reserved when its order is placed. Recover the pending order instead of reusing the code.

## Skill review

CheckPlan passed. Applied within the single-agent, offline inspection and hosted-only testing constraints. SQL reviewed directly because the Graphify SQL parser is unavailable.

accessibility, accessibility-compliance, accessibility-engineering, api-and-interface-design, api-security, auth-implementation-patterns, best-practices, billing-automation, code-review-and-quality, constraint-driven-development, coverage-analysis, design-system-patterns, documentation-and-adrs, e2e-testing-patterns, frontend-design, frontend-ui-engineering, git-workflow-and-versioning, golang-concurrency, golang-context, golang-database, golang-error-handling, golang-observability, golang-safety, golang-security, golang-testing, graphify, incremental-implementation, interaction-design, internationalization-i18n, javascript-testing-patterns, localization-l10n, owasp-security-code-review, persian-locales, persian-localization, persian-orthography, persian-translation-review, persian-writing, planning-and-task-breakdown, playwright-best-practices, postgresql-best-practices, postgresql-table-design, rate-limiting-abuse-protection, rbac-design, react-state-management, referrals, routerx-anti-abuse, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-gaming-ux, routerx-graphify, routerx-network-resource-exhaustion, routerx-network-testing, routerx-payment-integrity, routerx-persian-localization-qa, routerx-premium-design, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-interoperability, routerx-skill-enforcement, routerx-skill-security, routerx-subscription-security, rtl-design, rtl-internationalization, secret-serialization, secrets-management, secure-code-review, security-and-hardening, security-review, sharp-edges, source-driven-development, spec-driven-development, spec-to-code-compliance, technical-writing, test-driven-development, typescript, using-agent-skills, ux-writing, vercel-react-best-practices, web-accessibility-testing, webapp-testing.
