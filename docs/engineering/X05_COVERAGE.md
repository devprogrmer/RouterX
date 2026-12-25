# X05 credential and trust recovery

## Baseline at ddc8266

[Transport 50353970851](https://github.com/devprogrmer/RouterX/actions/runs/50353970851) at 60ce8eb verified F06 node CA replacement, revocation and partition expiry. [Transport 51695461246](https://github.com/devprogrmer/RouterX/actions/runs/51695461246) at 5d0d97c passed the automatic Transport checks. These runs did not establish recovery from grant signer compromise. [Windows service 50794245592](https://github.com/devprogrmer/RouterX/actions/runs/50794245592) at a26bb6e covered software CNG enrollment, replacement and stale IPC denial. X01–X03 retain their tested revisions and receipts. [X04](X04_COVERAGE.md) retains 26 independent review holds across 403 delivery inputs.

## Coverage by boundary

| Boundary | Before | After and acceptance checks |
|---|---|---|
| Secrets and rotation | ConfigureCatalog used the seed present at restart. Node CA rotation already existed. | [Issuer history](../../control/internal/platform/issuer.go) keeps one head per catalog and preserves revoked and retired pins. Offline compare-and-replace rejects stale expected pins, repeated keys and catalog reuse. [Windows booking](../../control/internal/platform/windows_booking_test.go) exercises normal rotation and emergency replacement. |
| Issuer compromise | A signer could stay in a replica after its credential file changed. | Transactions take a shared lock before grant signing, Windows booking, mobile extension and phone setup. Exclusive cutover expires bound leases, removes queued proofs and invalidates pending affected setup. A running old replica fails new booking and renewal even after recovery. |
| Signed configuration | Catalog publication already checked successors, stale revisions and signatures. Startup retains the newer database policy over older bootstrap files. Fabric publication independently checks signed generations. | Recovery leaves the signed head intact. Windows booking rejects a different signed policy at the same revision. [Native admission](../../control/internal/platform/grants_test.go) checks competing publishers, older policies, restart and library downgrade. [Installed checkout](../../lab/checkout.py) requires revision 41 after recovery. |
| Release separation | The installer authenticated a detached signature. Mobile signing already checked independent pins. | [Installer](../../control/cmd/routerx-install/credentials_linux.go) compares role public pins and public keys derived from seeds with the pinned release key. Native dry runs reject both forms of reuse. Service startup separately rejects a shared catalog and grant key. |
| Storage and access | systemd supplied credentials. The signing seed reads were unbounded. | Require regular private seed files and bounded exact-size reads. Installer requires root ownership, no group or other permissions and a single link for protected files. Clear temporary seed and derived installer key buffers. CLI input contains public pins only. No new HTTP route. |
| Emergency revocation | Managed relays withdrew on payment reversal. Offline grants could survive a partition. | [Hosted systemd rehearsal](../../lab/systemd.sh) requires an active listener to disappear on revocation, refuses the retired signer, replaces authority pins and requires a new paid game echo before repeating the existing reversal check. |

## Evidence

At 233dc4f12104c5b5787261a3fac1cb5812f57fd8, [Source assurance](https://github.com/devprogrmer/RouterX/actions/runs/51754413455/job/159994559199) passed. [Register 51754413347](https://github.com/devprogrmer/RouterX/actions/runs/51754413347) rejected the missing issuer history table in the schema inventory. Added it to [the implementation contract](../IMPLEMENTATION.md) without changing the comparison or the acceptance baseline.

[Automatic Transport 51754413287](https://github.com/devprogrmer/RouterX/actions/runs/51754413287/job/159994559305) and [Android 51754413320](https://github.com/devprogrmer/RouterX/actions/runs/51754413320/job/159994559294) passed at 233dc4f. The automatic Transport run skipped Linux packaging. [Dispatched Transport 51755760312](https://github.com/devprogrmer/RouterX/actions/runs/51755760312/job/159999032943) passed all three installer denials and a valid dry run, then failed platform activation. No live recovery claim for that revision.

The first check treated every group-read mask as a public grant. [systemd's credential implementation](https://github.com/systemd/systemd/blob/v255/src/core/exec-credential.c#L176-L192) grants read access to a named service user. The activation failure was consistent with rejecting that mask. At 9fa856d the service accepts 0440 only under the exact private platform mount, with matching credential environment and a non-root identity. The Windows booking fixture sets that environment to an ordinary directory and still requires rejection. Host seeds remain restricted to 0400 or 0600. The installer continues to reject public access and linked private inputs.

[Register 51757411308](https://github.com/devprogrmer/RouterX/actions/runs/51757411308) passed the schema inventory comparison and rejected the contract link containing a heading fragment. The contract check treats each target as a literal file path. Linked to the platform file and named the section in prose. No gate changed.

### Tested revision 9fa856defe05361be963508395a0b7fb0ef386f5

- [Source assurance 51757411137](https://github.com/devprogrmer/RouterX/actions/runs/51757411137/job/160004350688) passed history, component and license inventory, Windows target and full advisory gates. This is the register suite for X05. Runtime evidence comes from Transport.
- [Transport 51757411213](https://github.com/devprogrmer/RouterX/actions/runs/51757411213/job/160004351417) passed Go vet and race tests with PostgreSQL, the portal and node revocation fixtures, and the Linux packaging step. At 08:55:21 UTC the installer rejected release pin reuse, seed reuse and unsafe permissions. At 08:56:09 UTC the live relay had withdrawn, the retired key was refused and signed revision 41 was retained. The replacement path returned 32 of 32 packets with one mapping. The wrong certificate delivered zero. The same run passed isolated database restore.
- [Register 51757915450](https://github.com/devprogrmer/RouterX/actions/runs/51757915450) passed on d9a9ed7. The only changes after the tested revision were the file link in docs/IMPLEMENTATION.md and this coverage record. The test paths, workflows, runtime and migration were unchanged.
- [Android 51757411105](https://github.com/devprogrmer/RouterX/actions/runs/51757411105/job/160004350439) passed on the same tested revision. Physical devices remain outside this rehearsal.

## Recovery limits

Follow the [operator procedure](../PLATFORM.md#issuer-recovery). The first binding and database are trusted. A full database restore requires an independent comparison with the latest signed head and retirement record. Never restart pre-fence writers. Drain legacy undelivered grants before migration. Linked and unlabelled legacy setup material must be handled during cutover. File checks assume a protected parent directory. Clearing temporary buffers does not guarantee erasure of runtime copies.

An online denial stops a managed worker. Network silence can preserve it until expiry. A stolen signer can issue fresh proofs to any consumer still trusting it. Quarantine unreachable consumers and replace every affected pin before resuming. Installation checks cover local role material. Cross-host custody, actual commercial release signing, real provider credentials, physical devices, ISP trials and production restoration remain separate owner gates.

## Skill review

CheckPlan and Verify passed. The [sanitized receipt](skill-evidence/X05-9fa856defe05361be963508395a0b7fb0ef386f5-assurance-51757411137-57cd77fdbf7a0447f44fcffa.json) covers 80 of 456 discovered files, including two identical Graphify installations. The separate provider and plugin review covered artifact templates, app control, media, sites and collaboration. No matching additional implementation workflow. Restricted instructions used single-agent source review and disposable hosted checks. No external analysis, installed dependencies, local product tests, live incident response or release. Graphify code-only extraction and clustering resolved ChangeIssuer, privateSeed and credentialAllowed. The missing SQL parser leaves platform 001 and 002 pending. Android inventory line 12 and driver stage header line 24 report partial parsing. Reviewed these sources directly. Retry offline extraction when parser support is available.

**Review and delivery**

api-and-interface-design, audit-context-building, ci-cd-and-automation, code-review-and-quality, constraint-driven-development, context-engineering, debugging-and-error-recovery, debugging-strategies, deployment-pipeline-design, differential-review, documentation-and-adrs, doubt-driven-development, git-workflow-and-versioning, graphify, incremental-implementation, planning-and-task-breakdown, source-driven-development, spec-driven-development, spec-to-code-compliance, technical-writing, test-driven-development, using-agent-skills.

**RouterX**

routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-disaster-recovery, routerx-graphify, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-release-engineering, routerx-release-regression, routerx-secure-update, routerx-server-automation, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-subscription-security, routerx-tunnel-fabric.

**Security and recovery**

access-review, api-security, attack-tree-construction, auth-implementation-patterns, containment, disaster-recovery, iam-review, ir-playbook, owasp-security-code-review, pipeline-security, privileged-access, secret-serialization, secrets-management, secure-code-review, security-and-hardening, security-model, security-requirement-extraction, security-review, sharp-edges, stride-analysis-patterns, threat-mitigation-mapping, threat-modeling, zero-trust-assessment, zeroize-audit.

**Implementation and operations**

ansible, bash-defensive-patterns, golang-concurrency, golang-context, golang-database, golang-error-handling, golang-lint, golang-safety, golang-security, golang-testing, golang-troubleshooting, linux-server-provisioning, linux-service-management, postgresql-best-practices, postgresql-table-design.
