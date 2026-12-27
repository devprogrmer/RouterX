# H04 · Release management

Section 19 and H04 require an operational console for staged targeting, promotion, halt, rollback history and separate publishing authority. H01 provides the authenticated session, grant and journal boundary. Before this change RouterX had independent update and recovery signatures in desktop/update-policy.ps1, installer qualification and deployment rollback procedures. None provided a central release decision or an operator promotion workflow.

| Criterion | Implemented control | Hosted checks |
|---|---|---|
| Version lifecycle | An administrator selects a sequence from a preprovisioned inbox. Validate the recovery predecessor, higher update sequence and newer version. A cancelled draft consumes its sequence. An interrupted transaction consumes nothing. | TestReleaseLifecycle exercises valid preparation, replay, downgrade, cancellation, savepoint rollback and retry. |
| Targeting | Bind the decision to the authenticated account, channel, Windows x64 platform and installed sequence. Stable account buckets use the same threshold across consecutive stages. No client-supplied account or percentage can opt into a decision. | TestReleaseCohorts checks range, repeatability and coverage across 10,000 account IDs. The lifecycle test checks 5%, 25%, 50%, 100%, skipped stages, wrong predecessor and full eligibility. |
| Authority | The bootstrap administrator can prepare and cancel. A distinct publisher session is required to promote, resume or revert. Either can halt. A publisher cannot grant permissions. Update and recovery require distinct RSA authorities supplied outside the portal. | Role denial, missing configuration, unknown and duplicate fields, mismatched channels, wrong signer, expired metadata and shared keys. The browser uses two independent cookie jars. |
| Integrity | Verify the existing WIN5 message format with RSA-PSS/SHA-256 and the content digests of the installer, application and service. Verify both records on preparation, promotion and resumption. A halt works without package access. Recovery checks the pinned predecessor independently. | Go exercises altered artifacts and recovery after repair. The independent Node fixture creates three distinct disposable objects per version and signs records in memory for the TLS portal. |
| Recovery | Serialize transitions in PostgreSQL and reject stale revisions. Store the accepted pair with the history row and append a redacted audit entry in the same transaction. The previously active decision continues during draft review. Halting that rollout supersedes the pending draft and retains the sequence ceiling. | Competing browser promotions must return one 200 and one 403. The browser checks halt, rollback and the recovery decision. The Go test checks interruption, history count, rollback after a full rollout and pending-draft halt. |

## Operating boundary

The existing Go platform reads optional releases/trust.json under its controlled configuration directory. The store is disabled without the directory. A malformed policy prevents startup. Trust is independent of the records. It specifies a single channel, canonical positive floor and separate base64 public moduli of 3072–8192 bits with exponent 65537. Rotate pins through controlled configuration and revalidate the records before resuming. Keep the inbox read-only to the service. The browser cannot supply paths, URLs, policy keys or artifact bytes.

The metadata file for a sequence is its decimal number followed by .json. Prior and Next contain the signed WIN5 recovery and update records. The three files per record are addressed by lowercase SHA-256 digest. The management profile accepts canonical three-part numeric versions and bounds each file at 512 MiB. Only hosted-lab was exercised. The profile recognizes stable and preview channel names. Native driver packages, prereleases and other platform formats require their own qualification.

The release-decision endpoint returns eligible signed metadata or an empty record. It never serves, installs or runs a package. A client must independently verify package bytes, publisher trust, signatures, freshness and the installed predecessor. W06, physical checks, signing authority, production promotion and the Z-series remain separate. A halt stops new offers and cannot undo a previously delivered decision. For an interrupted write, refresh history before retrying. For suspected damage, halt and repair the pinned content or explicitly revert to a verified predecessor. Reverting does not require the damaged update package.

## Hosted evidence

Transport 52131022746 on c7a9bf0 stopped in go vet on an unused SQL import in the test file. The correction removes the import and covers the pending-draft halt transition. No failed run is acceptance evidence.

[Transport 52131507117](https://github.com/devprogrmer/RouterX/actions/runs/52131507117) passed at fabc39d704efd1cb7fdbfd0edd17ac37a40ba665. Job 161199228442 passed Go vet, race tests, PostgreSQL, both browser tests in 24.8 seconds and the network lab. Native UDP and fabric comparison passed. [Source assurance](https://github.com/devprogrmer/RouterX/actions/runs/52131507165) and [baseline register](https://github.com/devprogrmer/RouterX/actions/runs/52131507137) passed. [Receipt](skill-evidence/H04-fabc39d704efd1cb7fdbfd0edd17ac37a40ba665-transport-52131507117-609c66e8a558d4f669ad662f.json) covers 85 selected entries out of 456. CheckPlan initially covered 84 and was repeated before adding the hosted shell fixture.

[Android 52131507150](https://github.com/devprogrmer/RouterX/actions/runs/52131507150) finished successfully on attempt two. Attempt one failed on the API 29 predecessor install timeout and API 32 language preference lookup after upgrade. The failed jobs alone were retried. Jobs 161205920857 and 161205920523 passed the original assertions with the same revision. The other ten jobs passed initially. No Android code or workflow changes since H01. The cause of the two transient failures remains unconfirmed. The earlier c7a9bf0 Android and register runs were superseded.

## Skill application

Reviewed the checkout and directives, screened local guidance, refreshed the offline index, checked source relationships and isolated the tested changes from prior edits.

`routerx-session-recovery`, `routerx-skill-enforcement`, `routerx-skill-security`, `routerx-checkpoint`, `routerx-progress-tracking`, `routerx-project-memory`, `routerx-context-optimization`, `routerx-autonomous-workflow`, `routerx-graphify`, `planning-and-task-breakdown`, `git-workflow-and-versioning`, `documentation-and-adrs`, `graphify`, `technical-writing`, `using-agent-skills`

Kept native controls, bilingual labels, logical direction and existing component state. Checked the hosted portal journey. No independent screen reader certification.

`routerx-persian-localization-qa`, `frontend-ui-engineering`, `react-state-management`, `typescript`, `accessibility`, `web-accessibility-testing`, `internationalization-i18n`, `localization-l10n`, `persian-localization`, `persian-orthography`, `persian-translation-review`, `persian-writing`, `persian-locales`, `rtl-design`, `rtl-internationalization`, `ux-writing`, `vercel-react-best-practices`, `accessibility-compliance`, `accessibility-engineering`, `best-practices`

Mapped acceptance to source, reviewed downstream callers and checked hosted positive, negative and recovery paths. Used the existing CI environments and kept the shipped tests intact.

`routerx-release-regression`, `routerx-cross-platform-testing`, `spec-to-code-compliance`, `code-review-and-quality`, `differential-review`, `incremental-implementation`, `ci-cd-and-automation`, `debugging-and-error-recovery`, `test-driven-development`, `golang-testing`, `playwright-best-practices`, `e2e-testing-patterns`, `webapp-testing`, `javascript-testing-patterns`, `property-based-testing`

Kept the Go transaction boundary, request context, typed fields, static SQL projections, bound parameters and closed error responses.

`routerx-architecture`, `api-and-interface-design`, `golang-concurrency`, `golang-context`, `golang-database`, `golang-error-handling`, `golang-safety`, `golang-security`, `postgresql-best-practices`, `postgresql-table-design`, `code-simplification`

Reviewed role boundaries, request validation, scoped reads, redaction and misuse cases against the platform and tests.

`routerx-privacy-engineering`, `routerx-anti-abuse`, `access-review`, `privileged-access`, `rbac-design`, `api-security`, `security-and-hardening`, `secure-code-review`, `owasp-security-code-review`, `auth-implementation-patterns`, `security-review`, `security-requirement-extraction`, `threat-modeling`, `sharp-edges`, `owasp-top-10-web`, `rate-limiting-abuse-protection`, `routerx-release-engineering`, `routerx-secure-update`, `routerx-disaster-recovery`, `deployment-pipeline-design`, `pipeline-security`, `secrets-management`, `bash-defensive-patterns`

The two installed Graphify entries have identical content. Provider media, hosted security services, publishing and document tools fall outside this workflow. Single-agent review and the existing GitHub jobs take precedence over advice to delegate, install tooling, execute locally, replace the stack or repeat unchanged suites. No skill code was added. Graphify could not parse the five SQL files and only partly indexed inventory.gradle and stage.h. Review SQL and browser behavior against source and hosted evidence.

