# Y05 · Payment initiation and timeout recovery

Y05 integrated at 0093a72b44e8ea1154ef052311653df7eae3669c. PR 24 retained 35 original checks and passed 35 again after integration. Transport 53080253168 exercises checkout with disposable PostgreSQL and synthetic adapters. No live merchant. CheckPlan and Verify passed structurally for 85 of 504 skills. See Y05_COVERAGE.md and sanitized receipts for run IDs and skill selections. 100 verified. 138 engineering tasks and 8 external gates. 138 active, 0 future.

## Revision history

[PR 24](https://github.com/devprogrmer/RouterX/pull/24) had 35 successful checks on e554eee, including [Transport 53012873140](https://github.com/devprogrmer/RouterX/actions/runs/53012873140). The reconciled c46490a passed all 35 again, including [Transport 53078356058](https://github.com/devprogrmer/RouterX/actions/runs/53078356058). Its tree matches the integrated revision. The merge retained phone restrictions, both sets of owner controls and the full roadmap.

## Backend evidence

Transport runs the entire Go suite under the race detector with disposable PostgreSQL. TestCheckoutService uses two concurrent requests and requires exactly one outbound initiation. A 12,000 Toman order must produce 120,000 rial for the synthetic Zibal request. A second account cannot initiate, read status or request recovery. The test checks the default continuation limit, 5 and 60 minute overrides, invalid bounds, unchanged earlier terms, expired reservation and expired continuation.

An ambiguous result keeps the original attempt. The authenticated status request waits at least ten seconds from dispatch and permits one lookup per order every thirty seconds. The optional reader gets a two-second context outside the database transaction. The fixture returns wrong amounts, orders, providers and attempts, then a timeout, then a matching response. Only a match restores the reference. The test requires the original deadline and unchanged dispatch count. The lookup cannot settle the order. An unavailable reader leaves the order pending. There is no automatic redispatch.

## Surface review

The web panel uses server time with a monotonic clock, a three-minute warning, bilingual controls and explicit status refresh. Policy changes go through the owner permission map and operator log. Client continuation, abandoned-order recovery, provider returns and refunds retain their separate roadmap entries. No independent physical-client checkout or merchant acceptance is claimed.

## Integrated main

- [Acceptance register 53080253091](https://github.com/devprogrmer/RouterX/actions/runs/53080253091) — success
- [Android 53080253214](https://github.com/devprogrmer/RouterX/actions/runs/53080253214) — success
- [Android quick UI 53080253115](https://github.com/devprogrmer/RouterX/actions/runs/53080253115) — success
- [CI coverage and Windows lifecycle 53080253222](https://github.com/devprogrmer/RouterX/actions/runs/53080253222) — success
- [Desktop 53080253086](https://github.com/devprogrmer/RouterX/actions/runs/53080253086) — success
- [Desktop quick UI 53080253160](https://github.com/devprogrmer/RouterX/actions/runs/53080253160) — success
- [Native account contracts 53080253078](https://github.com/devprogrmer/RouterX/actions/runs/53080253078) — success
- [Source assurance 53080253089](https://github.com/devprogrmer/RouterX/actions/runs/53080253089) — success
- [Transport 53080253168](https://github.com/devprogrmer/RouterX/actions/runs/53080253168) — success

## Limits

Only disposable hosted fixtures were used. Offline Graphify could not fully parse 001.sql, 002.sql, billing.sql, support.sql or reverse-indexes.sql. SQL review relies on source inspection and hosted database tests. The receipts record skill names and structural checks. No physical-device, ISP, merchant, production or release approval is implied.
