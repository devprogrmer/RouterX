# D05 · Android qualification

Baseline 53038f7 built unsigned release APK/AAB and V05 measured a disposable signed release on API 35. D04 run 52018346847 verified foreground service recovery and real emulator VPN consent withdrawal. D05 keeps V05 timing and uses the same transient key generator.

| Requirement | Enforcement and hosted oracle |
|---|---|
| Packaging | Candidate version code 2, min SDK 29, target 35, unchanged product version. Check non-debuggable APK metadata for all three builds and presence of base manifest, DEX and bundle configuration. Keep existing runtime notice and debug-only fixture checks. |
| Native compatibility | Compile both ABI targets. Compare packaged RouterX shared object hashes, check ELF64 architecture and load segments for 16 KiB alignment. Check APK ZIP alignment. |
| Signature integrity | Generate disposable identities only in runner temporary storage. Check APK signature and signer continuity. Reject appended APK content. Verify signed AAB payload entry certificates against the generated identity and reject an added unsigned asset. |
| Upgrade | Fresh x86_64 emulator for every API from 29 through 35. Install release code 1 and change the language. Stage and abandon an install session, launch the prior app, install code 2 and verify the preference survives. |
| Rejection and rollback | Require Android to reject a differently signed code 3 and the original lower code 1. Confirm code 2 still launches. Rebuild the prior application source at code 3 for forward recovery. Use the same aligned native library for all three builds. |
| Revocation and uninstall | Revoke notifications on API 33 and above. Set VPN operation to ignored and check after recovery. No automatic TUN on launch. Confirm removal and clean install with default language, then uninstall. |

The migration fixture uses the reviewed RouterX source at 53038f7, with the candidate JNI binary. It exercises application rollback and data retention, not a native library downgrade or a previously distributed production binary. Only unsigned packages cross jobs. Signed copies and keys stay on their original runner. Physical arm64 execution, OEM differences and hardware key continuity remain E03. E01 covers real signing and distribution trust. E08 still bars release without owner approval.

## Evidence

First run 52022088198 on cf9f2bc stopped on the strict APK ABI inventory. Gradle now filters packaged libraries to the supported pair. No acceptance check was removed.

[Android 52022591914](https://github.com/devprogrmer/RouterX/actions/runs/52022591914) passed on 8fb9578. Mobile job 160850154952 and all seven x86_64 migration jobs passed on APIs 29 through 35. APK and AAB signatures, ELF targets and alignment, interrupted install, upgrade, tamper, wrong signer and downgrade rejection, revoke, forward recovery and clean reinstall passed. E01 and E03 remain external. Source assurance 52022591907 and baseline register 52022591881 passed. GitHub reported a Node 20 compatibility warning for the pinned artifact download action running under Node 24. The engineering build still uses the reviewed Gradle 8.11.1 pin.

| API | Hosted job |
|---|---|
| 29 | 160860448091 |
| 30 | 160860448144 |
| 31 | 160860448123 |
| 32 | 160860448143 |
| 33 | 160860448146 |
| 34 | 160860448116 |
| 35 | 160860448197 |

Unsigned input SHA-256 values apply only to this hosted build.

- APK `542e85b25942a36da7124c9bf0a274ffab03e328df0d9080a0e8c58d42419764`
- AAB `fd4cc57dd283909104bb13951e304cd07720815cc43d7f267078f0d26c738de8`

## Skill review

CheckPlan selected 101 of 456 catalog entries. Equivalent duplicate entries appear once below. Guidance was limited to source review, offline Graphify and existing free hosted workflows. Device operations, additional agents, unreviewed scripts, private uploads and local build or scan steps were excluded. Graphify has incomplete ASTs for platform migrations 001 and 002. Neither migration changed. Kotlin build scripts, manifests and fixtures were inspected directly.

android-cli, android-intent-security, android-jni-security, android-performance-observability, android-permissions-security, anr-audit-and-fix, api-and-interface-design, api-security, audit-context-building, auth-implementation-patterns, bash-defensive-patterns, ci-cd-and-automation, code-review-and-quality, code-simplification, code-simplifier, compose-ui-testing-patterns, constraint-driven-development, debugging-and-error-recovery, debugging-strategies, dependency-scanning, deployment-pipeline-design, deprecation-and-migration, differential-review, documentation-and-adrs, doubt-driven-development, e2e-testing-patterns, find-bugs, gha-security-review, git-workflow-and-versioning, github-actions-templates, gradle-run, graphify, incremental-implementation, kotlin-api-design, kotlin-concurrency-and-flow, kotlin-control-flow, license-auditor, modern-python, mtls-configuration, owasp-security-code-review, pipeline-security, planning-and-task-breakdown, prompt-injection, property-based-testing, python-testing-patterns, review-agent, routerx-android-battery, routerx-android-networking, routerx-anti-abuse, routerx-anti-cheat-compatibility, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-cross-platform-testing, routerx-disaster-recovery, routerx-game-detection, routerx-graphify, routerx-low-end-optimization, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-engine, routerx-protocol-interoperability, routerx-release-engineering, routerx-release-regression, routerx-secure-update, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-support-diagnostics, rust-ecosystem, rust-error-handling, rust-mastery, rust-memory-optimization, rust-ownership, rust-review, rust-security, rust-testing, rust-unsafe, sbom-analysis, secrets-management, secure-code-review, security-and-hardening, security-requirement-extraction, security-review, sharp-edges, skill-scanner, source-driven-development, spec-driven-development, spec-to-code-compliance, supply-chain-risk-auditor, technical-writing, test-driven-development, testing-setup, threat-mitigation-mapping, threat-modeling, using-agent-skills

## Register follow-up

[Register 52026399364](https://github.com/devprogrmer/RouterX/actions/runs/52026399364) rejected the failed ABI attempt because GitHub recorded a skipped migration with no runner group. Mobile job 160848555257 failed on the standard runner. Migration 160849734166 had no runner identity, no steps and a skipped conclusion. It supplies no execution evidence.

At 9743642 the register requires an actual failed hosted build for this unallocated dependency case. Executed jobs retain the runner checks. Successful Android migration matrices must include every API from 29 to 35 exactly once. [Register 52027080792](https://github.com/devprogrmer/RouterX/actions/runs/52027080792) passed 39 work-register tests, eight receipt tests and reconciliation of 85 receipts. The original failure and success rows remain intact. No new product acceptance row was added.

D05-register discovery, CheckPlan and Verify covered 62 of 456 entries under the same restrictions. The review used workflow metadata and hosted negative tests. Selected names follow with duplicate entries grouped.

api-and-interface-design, api-security, audit-context-building, ci-cd-and-automation, code-review-and-quality, code-simplification, code-simplifier, constraint-driven-development, debugging-and-error-recovery, debugging-strategies, differential-review, documentation-and-adrs, doubt-driven-development, e2e-testing-patterns, find-bugs, gha-security-review, git-workflow-and-versioning, github-actions-templates, graphify, incremental-implementation, modern-python, owasp-security-code-review, pipeline-security, planning-and-task-breakdown, prompt-injection, property-based-testing, python-testing-patterns, review-agent, routerx-android-networking, routerx-anti-abuse, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-cross-platform-testing, routerx-graphify, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-release-engineering, routerx-release-regression, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, secrets-management, secure-code-review, security-and-hardening, security-requirement-extraction, security-review, sharp-edges, skill-scanner, source-driven-development, spec-driven-development, spec-to-code-compliance, technical-writing, test-driven-development, testing-setup, threat-mitigation-mapping, threat-modeling, using-agent-skills
