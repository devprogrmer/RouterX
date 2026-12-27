# H01 · Operator management

The approved scope is section 19 of the owner requirements and H01 in the work register. B01–B05 supply the commercial primitives, H02–H03 cover fleet operations and incidents. G01 title qualification is separate.

| Area | At 925d320 | Changes and checks |
|---|---|---|
| Accounts and seats | One administrator could block a player and invalidate access. Paid terms and concurrent seats already existed. | Users can be blocked or restored by the users role. The subscriptions role can add 1–31 days to an unblocked player, starting at the later of now or expiry. It cannot change its own entitlement. Existing seats and payment records are unchanged. TestOperatorConcurrentCredit requires one durable credit and one journal entry under contention. |
| Billing and referrals | Plans, discounts, checkout, campaign limits, credits and reversal existed. | Separate billing and referral roles. Gateway changes remain with the administrator. Existing plan creation clients send a policy reason. Replacements require a current console version. No operator payment settlement or gateway credential access added. |
| Support and devices | Replies, closure, consented diagnostics and revocation existed. | Support sees tickets and threads. Staff cannot answer their own tickets. Device staff see a derived device identifier. Revocation checks owner and active device, then reuses lease expiry and setup removal. |
| Catalog | Signed preview, compare-and-swap publication, expiry and successor validation already existed. | Only the bootstrap administrator can publish. Each accepted successor records its signed revision in the same transaction. The browser exercises revision 41 to 42 and rejection of the old catalog. |
| Delegation | HTTP admin check and session recheck, RPC forwarding. | The administrator verifies the intended staff identity independently and matches account ID and session code. One scope per granted account for up to one hour, bounded by session expiry. The code cannot authenticate. Reassignment replaces the prior grant. Revocation, expiry, logout and account invalidation remove access. Tests exercise grants, scoped reads, session mismatch, expiry, revocation and denial over TLS. |
| History | Existing events plus specialized network and policy histories. | The commercial journal starts at migration. It records actor, action, numeric target, constrained reason, safe detail, timestamp and version. The admin and audit role can export descending JSON pages of 500. The UI shows the last 100. No ticket body, session code, device key, payment reference or catalog bytes are exported. No historical backfill or external immutable archive. |
| Recovery | Domain constraints, session lock and transactional writes. | Check the version captured before reading mutable views. A stale write rolls back with its journal entry. Refresh and review before retrying. Signed catalog writes use their own expected revision. Unversioned policy bootstrap permits only a new plan. Use the existing HTTPS overview to obtain the version for commercial RPC mutations. |

Use dedicated staff accounts. Check the recipient and role before granting access. The existing network, relief and incident controls retain their original domain-specific approval and evidence paths. The journal stores operational metadata, so downloaded files require operator-controlled retention and deletion. No production data was used.

## Hosted evidence

The first Transport run 52126393181 passed the Go stage but failed parsing the browser test because a download variable was already in use. The corrected test uses a distinct binding and checks the contents and allowed fields of the download. GitHub superseded the companion Android run 52126393117. No acceptance relies on that run.

[Transport 52127148005](https://github.com/devprogrmer/RouterX/actions/runs/52127148005) passed at 4f53dead6e98c225c41f27f0600075f37b92d488. Job 161185230697 ran the PostgreSQL platform package under the race detector, TestPlatformHTTP and the native TLS portal journey, followed by network and cleanup checks. Native UDP and fabric comparison passed. [Source assurance](https://github.com/devprogrmer/RouterX/actions/runs/52127147852), [baseline register](https://github.com/devprogrmer/RouterX/actions/runs/52127147919) and [all 12 Android jobs](https://github.com/devprogrmer/RouterX/actions/runs/52127147892) passed. CheckPlan and Verify passed for 81 of 456 entries. Windows PowerShell required a UTF-8 byte-order mark on the private evidence file for exact excerpt checks. [Receipt](skill-evidence/H01-4f53dead6e98c225c41f27f0600075f37b92d488-transport-52127148005-43ef7d6e439ea3f2d3a8cd64.json).

## Skill application

Reviewed the checkout and directives, screened local guidance, refreshed the offline index, checked source relationships and isolated the tested changes from prior edits.

`routerx-session-recovery`, `routerx-skill-enforcement`, `routerx-skill-security`, `routerx-checkpoint`, `routerx-progress-tracking`, `routerx-project-memory`, `routerx-context-optimization`, `routerx-autonomous-workflow`, `routerx-graphify`, `planning-and-task-breakdown`, `git-workflow-and-versioning`, `documentation-and-adrs`, `graphify`, `technical-writing`, `using-agent-skills`

Kept native controls, bilingual labels, logical direction and existing component state. Checked the hosted portal journey. No independent screen reader certification.

`routerx-persian-localization-qa`, `frontend-ui-engineering`, `react-state-management`, `typescript`, `accessibility`, `web-accessibility-testing`, `internationalization-i18n`, `localization-l10n`, `persian-localization`, `persian-orthography`, `persian-translation-review`, `persian-writing`, `persian-locales`, `rtl-design`, `rtl-internationalization`, `playwright-best-practices`, `ux-writing`, `vercel-react-best-practices`, `accessibility-compliance`, `accessibility-engineering`, `best-practices`

Mapped acceptance to source, reviewed downstream callers and checked hosted positive, negative and recovery paths. Used the existing CI environments.

`routerx-release-regression`, `routerx-cross-platform-testing`, `auth-implementation-patterns`, `spec-to-code-compliance`, `code-review-and-quality`, `differential-review`, `incremental-implementation`, `ci-cd-and-automation`, `debugging-and-error-recovery`, `test-driven-development`, `golang-testing`, `e2e-testing-patterns`, `webapp-testing`, `javascript-testing-patterns`

Kept the Go transaction boundary, request context, typed fields, static SQL projections, bound parameters and closed error responses.

`routerx-architecture`, `api-and-interface-design`, `golang-concurrency`, `golang-context`, `golang-database`, `golang-error-handling`, `golang-safety`, `golang-security`, `postgresql-best-practices`, `postgresql-table-design`, `code-simplification`

Reviewed role boundaries, request validation, scoped reads, redaction and misuse cases against the platform and tests.

`routerx-privacy-engineering`, `routerx-anti-abuse`, `routerx-subscription-security`, `routerx-payment-integrity`, `routerx-support-diagnostics`, `routerx-game-detection`, `access-review`, `privileged-access`, `rbac-design`, `api-security`, `security-and-hardening`, `secure-code-review`, `owasp-security-code-review`, `security-review`, `security-requirement-extraction`, `threat-modeling`, `sharp-edges`, `owasp-top-10-web`, `rate-limiting-abuse-protection`

The two installed Graphify entries have identical content. Provider media, hosted security services, publishing and document tools fall outside this workflow. Single-agent review and the existing GitHub jobs take precedence over advice to delegate, install tooling, execute locally, replace the stack or repeat unchanged suites. No skill code was added. Graphify could not parse the five SQL files and only partly indexed inventory.gradle and stage.h. Review SQL and browser behavior against source and hosted evidence.

