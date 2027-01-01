# Y07 · Refund and reversal handling

Engineering verified at 5198cbc03e2eb9df617d42037ceba5fa30209ac7 in Transport 53164267331. PR 39 uses disposable PostgreSQL and synthetic gateway credentials. E06 remains independent. No production payment transport or external notification provider is enrolled.

## Trust and failure boundaries

* The HTTP handler checks the protected operation proof before entering the actor transaction. The signed challenge binds the exact body and operation. Review, owner approval and dispatch each consume a new assertion. MCP has no approval authority. The finance grant and privileged owner session must still exist at the dispatch claim.
* Support submits a reason, order and full Toman amount for review. Billing may initiate and review. The authenticated owner uses a separate operation to approve. The optional single-owner path requires explicit policy, a below-threshold sale and a separate assertion. The server sums exposure across accounts and providers for the financial day and a rolling 24 hours. This conservative rule may require independent approval even for unrelated buyers.
* Refunds pin an immutable original receipt and policy revision. The PostgreSQL guard row serializes capacity claims across revisions. Limits of zero do not grant capacity. Pending dispatch and uncertain provider outcomes remain counted across day and month transitions. The clock uses IANA civil labels with elapsed request deadlines. A repeated local minute resolves to the later occurrence. A missing minute resolves to the first following real minute in that day. Unsupported civil dates fail closed. The Jalali conversion is bounded to 1970–2200.
* The dispatch claim commits before provider I/O. A crash after commit may leave an unsent operation classified as uncertain. Never infer failure from absence of a response. Reconcile the exact order, receipt and amount using the existing trusted settlement importer. Do not retry a refund on the basis of an inbox acknowledgment, expired approval, provider timeout or unsuccessful delivery.
* The notice worker only receives a delivery identifier, account and neutral templates. Permanent failure can use a configured alternate channel. Unknown outcomes are distinct from definitive rejection. The protected inbox and audit trail remain available independently. External transport conformance requires authorized fixtures.

## Hosted checks

| Contract | Fixture |
| --- | --- |
| Unpaid, unsupported, replayed, lost response and terminal subscription state | TestGatewayContracts and TestVerifiedPaymentsAndReversals |
| Owner scope, policy validity, zero limits, version and audit | TestOperatorBoundaries and TestRefundPolicy |
| Independent review, changed amount, exception defaults, splitting, revocation and 15-minute expiry | TestRefundReservation |
| Concurrent reservation, exactly one dispatch, unresolved capacity and signed out-of-order results | TestRefundConcurrentLimits |
| Nowruz, leap years, timezone gaps and folds | TestFinancialClock |
| Delivery failure, safe fallback, submission versus delivery and schedules | TestAlertFallback |
| Real TLS portal, virtual WebAuthn, owner controls and language switching | TestOwnerBrowser |

The integrated tree matches PR 39 at 24edd01. CheckPlan and Verify passed for 90 of 504 entries. The receipt records the skill names. The hosted contract inventory passed after the policy action and schema corrections. The offline graph excludes six SQL sources because tree_sitter_sql is unavailable. Review 002.sql, support.sql and alerts.sql directly together with store.go migration order and operatorSchema. No local compilation or test execution.
