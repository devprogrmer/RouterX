# Y17 · Privileged authentication

[PR 33](https://github.com/devprogrmer/RouterX/pull/33) integrated at 1019dc8b85efd3d978238acd26cf82b2e296395b. Git showed the same tree as a12c5cc. The hosted database and browser fixtures use synthetic accounts and keys.

## Test map

- TestOwnerPermit, TestOwnerCeremony and TestOwnerBrowser cover single-use bootstrap, primary and backup proof, stale sessions, targeted revocation, replacement of an enrolled key and forced sign-out. TestPrivilegedKeyPolicy exercises credential eligibility.
- TestIdentityCase and TestInvitationBrowser cover personal key proof, independent officer decisions, suspension, invitation scope, expiry, cancellation, competing claims, rollback before commit, browser activation and two durable notices. The invitation browser test starts with a server fixture issuing the invitation. It exercises the recipient UI. The owner issuance and officer state transitions have separate server tests.
- TestPlatformHTTP checks proof binding and replay. The portal suite separates author and publisher. Android qualification exercises catalog roles and signed content with fresh assertions.
- TestRecoveryClock and TestTrusteeRecovery cover roster delay, four separately confirmed deliveries, retry, quorum loss, timing boundaries, objections and owner-only history. A submission is insufficient to count as delivery.
- TestOwnerReplacement and TestReplacementBrowser exercise independent review, the 15-minute grant, two tested replacement keys, atomic password and credential change, old session invalidation and explicit new login.

## Failure review

The endpoint inventory omitted POST /v1/privileged/replacement. The HTTP fixture had a loopback session and an overridden relying-party host. It now restricts cookie forwarding to the same test server and rejects redirects. The additional remote session uses its own fixture address while the original 15-request budget remains intact. Migration API 32 failed at installed(3). Fresh dumps and display wake preserve the exact language assertion. The earlier log cannot establish the cause of the missing node. Desktop 53145704569 failed reading an NSIS stub in the prior checkout and passed attempt two without changing the packaging checks.

## Boundaries

The shared delivery service and live destinations belong to J56. Recovery tests use a synthetic signed receiver. No live provider, physical authenticator certification, external gate or release approval is implied. The alternative offline sole-owner contingency remains disabled. Offline Graphify lacked the SQL parser on retry. Review 001.sql, 002.sql, billing.sql, support.sql and reverse-indexes.sql directly until indexed. The hosted PostgreSQL suite exercises the schema.

The private skill plan covers 89 of 504 entries. Local execution of builds, tests, dependency scanners and browser automation was replaced with hosted checks. The sanitized receipts identify the selected skills. Structural gates do not attest test results.

## Integrated checks

[Transport](https://github.com/devprogrmer/RouterX/actions/runs/53148586937) and [Source assurance](https://github.com/devprogrmer/RouterX/actions/runs/53148586945) passed on the merge commit. Android 53148586948 passed API 32 on the first attempt. API 29 timed out installing the old APK via ADB and passed on a fresh hosted emulator. No timeout or assertion changed.

Desktop 53148586994 exceeded both the step and job deadlines during qualify.ps1. Cancellation requested. A replacement run 53152538353 targets the identical merge commit. No acceptance based on the stalled job.

GitHub reported the original job exceeded 30 minutes and closed it as cancelled. Desktop 53152538353 passed package, installed-player and frame-review on the same SHA.
