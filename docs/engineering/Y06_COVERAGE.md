# Y06 · Independently verified checkout returns

[PR 31](https://github.com/devprogrmer/RouterX/pull/31) at 689aece passed 35 Actions checks. The tree matches main 65455fd1fb434992ccd5089942da69da69fc1ab2. [Transport 53113899974](https://github.com/devprogrmer/RouterX/actions/runs/53113899974) ran the complete race suite on disposable PostgreSQL. The test helper requires RX_TEST_DB and fails when absent.

* TestCheckoutService follows the actual synthetic callback URL. An incorrect authoritative amount leaves both paid and receipt unset. Six concurrent notifications after expiry yield one subscription_paid event for the expected receipt.
* TestGatewayContracts exercises six synthetic adapters, duplicate keys, wrong order, failed verification, POST then GET replay and projected entitlement state. A callback never selects a processor or authorizes a refund.
* TLS, a canonical attempt, bounded single-source input, independent verification and stored reference matching precede settlement. The existing account and order locks protect the ledger. The status route remains authenticated. Provider traffic from a shared address may encounter the existing request budget. E06 remains closed. Y07 owns authorized refunds, Y08 abandonment and Y09–Y11 client handoff.

## Qualification and exceptions

Original 99cb4c0 failed the route contract and Go compilation. Corrected both at 689aece. Desktop 53110885450 timed out at Stop Pending on the first attempt and passed on attempt two without changing the timeout. Cause unconfirmed. Keep the separate physical gates. PR 32 additionally logged both named payment tests in [Transport 53111686240](https://github.com/devprogrmer/RouterX/actions/runs/53111686240). No timing improvement is claimed.

CheckPlan and Verify passed structurally. The private plan used direct review and hosted tests in place of delegated or local execution. Verify initially rejected an excerpt affected by text encoding. Re-read the source and repeated both gates. Offline Graphify could not parse five SQL inputs because tree_sitter_sql was unavailable. Reviewed 001.sql, 002.sql and billing.sql directly for orders, event history, attempts and credits. Also checked support.sql and deploy/reverse-indexes.sql for checkout references.

## Integrated main runs
* [Source assurance 53113899887](https://github.com/devprogrmer/RouterX/actions/runs/53113899887) passed.
* [Native account contracts 53113899878](https://github.com/devprogrmer/RouterX/actions/runs/53113899878) passed.
* [CI coverage and Windows lifecycle 53113900003](https://github.com/devprogrmer/RouterX/actions/runs/53113900003) passed.
* [Acceptance register 53113899920](https://github.com/devprogrmer/RouterX/actions/runs/53113899920) passed.
* [Desktop quick UI 53113899858](https://github.com/devprogrmer/RouterX/actions/runs/53113899858) passed.
* [Android quick UI 53113899803](https://github.com/devprogrmer/RouterX/actions/runs/53113899803) passed.
* [Transport 53113899974](https://github.com/devprogrmer/RouterX/actions/runs/53113899974) passed.
* [Desktop 53113899841](https://github.com/devprogrmer/RouterX/actions/runs/53113899841) passed.
* [Android 53113899799](https://github.com/devprogrmer/RouterX/actions/runs/53113899799) passed.

## Applied skills

api-and-interface-design, api-security, api-security-review, billing-automation, code-review-and-quality, code-review-security, code-security, documentation-and-adrs, git-workflow-and-versioning, golang-concurrency, golang-context, golang-database, golang-error-handling, golang-safety, golang-security, golang-testing, graphify, incremental-implementation, owasp-security-code-review, owasp-top-10-web, postgresql-best-practices, routerx-anti-abuse, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-disaster-recovery, routerx-graphify, routerx-network-resource-exhaustion, routerx-network-testing, routerx-payment-integrity, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-release-regression, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-subscription-security, secure-code-review, security-review, test-driven-development, web-security-review. The two Graphify catalog entries share a display name.
