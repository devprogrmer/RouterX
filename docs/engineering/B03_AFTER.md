# Multi-gateway compatibility and evidence

The official sources below define the fixture subset. No real provider connection, merchant credential or sandbox is installed. E06 retains all onboarding, live qualification and settlement authority. Version labels describe source routes only.

The first six rows are implemented and fixture-verified for the operations shown. Each ran as a separate subtest of [TestGatewayContracts](../../control/internal/platform/gateways_test.go) in [Transport 52037445437](https://github.com/devprogrmer/RouterX/actions/runs/52037445437) on d4cf3a0. Official sandbox verification and merchant authorization are pending for all six. The remaining rows have no implemented adapter. Unavailable documentation means a usable official contract could not be established during this review.

| Provider | Published contract or research location | Qualification scope |
|---|---|---|
| ZarinPal | [Node SDK v4](https://github.com/ZarinPal/ZarinPal-node-SDK/tree/main/src/resources), [callback](https://github.com/ZarinPal/zarinpal-php-sdk/blob/main/examples/Verify.php) and [SDK tests](https://github.com/ZarinPal/ZarinPal-node-SDK/blob/main/tests/ZarinPalSDK.test.ts) | IRR, authority, verify and reverse |
| Zibal | [v1 gateway](https://github.com/zibalco/gateway-nodejs/blob/master/src/index.js), [callback](https://github.com/zibalco/gateway-php-sample) | IRR, trackId, verified amount and status |
| IDPay | [v1.1 official plugin](https://github.com/idpay/idpay-woocommerce-plugin) | IRR, id, tracking number and amount |
| NextPay | [unversioned nx](https://nextpay.org/nx/docs) | Toman, order, verified amount and refund request |
| Vandar | [v3 IPG](https://github.com/vandarpay/docs/blob/master/ipg/index.html) | IRR, exact amount, token and factor number. Payer-added fees require manual review |
| PayPing | [v3 official client](https://github.com/payping/plugins-woocommerce/blob/master/class-wc-gateway-payping.php) | Toman, stored payment code and reference, HTTP success |
| Pay.ir | [documentation location](https://pay.ir/docs) | Documentation unavailable |
| Shaparak direct | [network](https://www.shaparak.ir/) | No verified common direct PSP contract |
| Behpardakht Mellat | [provider](https://www.behpardakht.com/) | Documentation unavailable |
| Saman Electronic Payment | [official IPG archive](https://sep.ir/uploads/1/2026/May/11/IPG_Doc.zip) | Archive inaccessible to documentation reader |
| Parsian | [provider](https://www.pec.ir/) | Documentation unavailable |
| Pasargad | [provider](https://www.pep.co.ir/) | Documentation unavailable |
| Sadad | [provider](https://sadadpsp.ir/) | Documentation unavailable |
| Asan Pardakht | [provider](https://asanpardakht.ir/) | Documentation unavailable |

## Refund and reconciliation limits

Only the documented ZarinPal reverse and NextPay refund results have provider-specific reversal fixtures. The [Vandar refund API](https://github.com/vandarpay/docs/blob/master/refund/index.html) can acknowledge a request while settlement is pending. The available material did not establish how to authenticate the final settlement notification. The [PayPing client](https://github.com/payping/plugins-woocommerce/blob/master/class-wc-gateway-payping.php) uses a separately initialized refund service. Its status polling example did not establish a complete terminal success mapping. Do not convert a pending acknowledgement or a client return into a refund. Keep these operations disabled pending confirmation. No partial-refund entitlement rule is assumed.

## Operations

| Stage | Control | Limit |
|---|---|---|
| Policy | admin-gateway accepts Provider, Available and Priority. checkout accepts Order and optional Provider | Only configured transports. No outbound network implementation |
| Fallback | Select lowest priority number with a fresh health lease before dispatch | Explicit choice never silently switches. An ambiguous dispatch stays locked |
| Verification | Look up the provider, order and reference before using provider-scoped verification | Internal normalized callback boundary only. No public merchant webhooks |
| History | Account-scoped payments with English and Persian states, settlement audit and existing order projection | Full refunds only where tested. Unconfirmed or inconsistent events never grant access |

Hosted fixture checks passed. Provider credentials belong in isolated adapter transports. Do not send them through admin requests or store callback payloads.

## Skill review

CheckPlan passed. Applied within the single-agent, offline inspection and hosted-only testing constraints. SQL reviewed directly because the Graphify SQL parser is unavailable.

api-and-interface-design, api-security, auth-implementation-patterns, billing-automation, code-review-and-quality, constraint-driven-development, coverage-analysis, documentation-and-adrs, git-workflow-and-versioning, golang-concurrency, golang-context, golang-database, golang-error-handling, golang-observability, golang-safety, golang-security, golang-testing, graphify, incremental-implementation, internationalization-i18n, owasp-security-code-review, persian-localization, persian-orthography, planning-and-task-breakdown, postgresql-best-practices, postgresql-table-design, rate-limiting-abuse-protection, rbac-design, routerx-anti-abuse, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-graphify, routerx-network-resource-exhaustion, routerx-network-testing, routerx-payment-integrity, routerx-persian-localization-qa, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-interoperability, routerx-skill-enforcement, routerx-skill-security, routerx-subscription-security, secret-serialization, secrets-management, secure-code-review, security-and-hardening, security-review, sharp-edges, source-driven-development, spec-driven-development, spec-to-code-compliance, technical-writing, test-driven-development, using-agent-skills.

B03 verified at d4cf3a0 in Transport 52037445437. CheckPlan and Verify 58/456, one receipt. TestGatewayContracts and TestUncertainCheckout covered six provider contracts, callback replay, exact amounts, two reversal paths and timeout isolation. E06 pending. 50 engineering tasks and 8 external gates. 33 active, 17 future. B02 verified. J15-J18 and release held.
