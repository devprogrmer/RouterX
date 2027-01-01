# Y04 · Gateway runtime configuration

Y04 integrated at da21a80ae3d17aa0145feb98efd11e37f3f99cbd. PR 23 integrated at d3e99dc with independent Transport 53011366238. Later full main qualification passed. The reviewed gap to 774f11fc622f7c402426414bd082a5df94e2b46b contains Y03 documentation and receipts only. No change to source, tests, workflows or Y04 requirements. No live merchant. CheckPlan and Verify passed structurally for 85 of 504 skills. See Y04_COVERAGE.md and sanitized receipts for run IDs and skill selections. 99 verified. 139 engineering tasks and 8 external gates. 139 active, 0 future.

## Independent review

[Transport 53011366238](https://github.com/devprogrmer/RouterX/actions/runs/53011366238) passed on the original PR 23 merge. Android quick UI failed and Android was cancelled on that revision. The ledger uses the later all-green integrated revision below. The gateway runtime and gateway test files were unchanged across these two revisions.

The service configures six fixed provider references and periodically refreshes readiness. Linux file handling checks the trusted directory, owner, mode, link count, exact length, provider header, expiration and file identity. Credential bytes are cleared after the callback. A file alone cannot enable a merchant transport. See [gateway operations](Y04_GATEWAYS.md).

The Transport workflow starts disposable PostgreSQL and runs the Go suite with race detection. TestGatewayFileCredentials checks invalid input, callback error handling and atomic replacement. TestGatewayCredentialRuntime exercises six simulated transports, removes one credential and substitutes another. Only four remain healthy. A player cannot request reload. An authorized reload journals the outcome. The gateway selection test in gateways_test.go selects a healthy alternative before dispatch and denies fallback after dispatch. These are suite results, not individually timed gateway jobs. Live adapter operation remains gated by E06.

## Integrated main

- [Acceptance register 53073616722](https://github.com/devprogrmer/RouterX/actions/runs/53073616722) — success
- [Android 53073616646](https://github.com/devprogrmer/RouterX/actions/runs/53073616646) — success
- [Android quick UI 53073616686](https://github.com/devprogrmer/RouterX/actions/runs/53073616686) — success
- [CI coverage and Windows lifecycle 53073616721](https://github.com/devprogrmer/RouterX/actions/runs/53073616721) — success
- [Desktop 53073616638](https://github.com/devprogrmer/RouterX/actions/runs/53073616638) — success
- [Desktop quick UI 53073616674](https://github.com/devprogrmer/RouterX/actions/runs/53073616674) — success
- [Native account contracts 53073616678](https://github.com/devprogrmer/RouterX/actions/runs/53073616678) — success
- [Source assurance 53073616601](https://github.com/devprogrmer/RouterX/actions/runs/53073616601) — success
- [Transport 53073616710](https://github.com/devprogrmer/RouterX/actions/runs/53073616710) — success

## Limits

Only disposable hosted fixtures were used. Offline Graphify could not fully parse 001.sql, 002.sql, billing.sql, support.sql or reverse-indexes.sql. SQL review relies on source inspection and hosted database tests. The receipts record skill names and structural checks. No physical-device, ISP, merchant, production or release approval is implied.
