# V06 · Hosted test tiers

Baseline 03a9cb6, directive §23. Acceptance 51809793352 passed. V01–V05 remain governed by their original evidence and thresholds. V05 at 6025217 ran Android for 25m01s, Desktop for 12m40s and Transport for 11m15s. Repeating those builds solely for an aggregate result would consume another 48m56s of runner time.

| Area | Before | V06 design |
| --- | --- | --- |
| Routine | Register reconciled all historical runs on main and PRs. No tier policy test. | Run fast rejection fixtures and toolchain contracts before historical reconciliation. Keep trace on every change. |
| Integration | Independent paths missed shared inputs including Android Rust and driver inputs for Desktop. Some branches ran twice. | Main pushes and PRs, common inputs, distinct cache namespaces, cancel superseded routine work. Retain all native suites. |
| Candidate | Separate runs could be green on different revisions. Linux packaging conditional. | Dispatch on main after producers. Require the latest same-SHA attempt, complete matrix and current artifacts before pixel comparison. No promotion or write token. |
| Evidence | Short-lived binaries and raw logs. | Retain compact per-platform results and failure reasons for 30 days. Keep short lifetimes on binary and screenshot artifacts. |
| Limits | Inventory assembles a separate engineering kit. Dependency review proposes updates. | Neither substitutes for qualification. Z01, J18 and owner gates remain separate. No settings change, signing, deployment or device claim. |

## Operating the tiers

For current main, use the [full CI coordinator](FULL_CI.md) to start missing producers and collect same-revision evidence. The manual steps below remain useful for diagnosis.

1. The always-reported `trace` job on main and PRs runs `test_work_*.py` (including policy and toolchain tests) and receipt tests before hosted history reconciliation. Fast checks fail inside the existing job so no second checkout is needed. A path-filtered producer alone cannot close V06.
2. Relevant main pushes and PRs run integration suites concurrently. A branch without a PR can use manual dispatch. The suite, event and ref identify superseded work. Manual runs have their own groups. The release gate does not cancel active candidates. A single Ubuntu package installation now supplies the Transport lab and portal. The register, Transport and Android timeouts allow for history growth and cold builds.
3. For an engineering candidate, use main and include `[linux-binaries]` on a Transport push, or dispatch Transport. Use `gh workflow run <suite>.yml --ref main` for each missing producer below. Check the latest attempts with `gh run list --commit <full-sha>`. After all pass, run `gh workflow run qualification.yml --ref main` while the source artifacts are live. Do not advance main until the matrix finishes. Rebuild expired or failed producers at the candidate SHA and repeat the gate. Do not mix attempts. A new SHA requires new evidence.
4. Three parallel read-only jobs validate 12 workflows and 15 producer jobs. Native work stays on its original hosted platform. The Linux readers require exact job names, current attempts, host group, image, steps, nonempty unexpired artifacts, creation windows and SHA-256 metadata. They do not download executables or claim independent byte reproducibility. The V04 comparison consumes the three verified run IDs. Review changed pixels separately before visual acceptance. The final job runs on failure too. Both dependencies must succeed. The acceptance register checks the five candidate jobs and skill receipt.

## Audit boundaries

- Rust 1.91.1 for core, service and Android, 1.92.0 for the desktop tree. Cargo caches use separate suite, OS, architecture, toolchain and lock inputs, with distinct service and UI entries and no broad restore prefix. The V05 reference builds retain isolated target directories. Gradle cache writes are restricted to push. Existing Go 1.27.5 module caches use go.sum. The candidate verifier uses no build cache.
- Node 24.22.3 with npm ci, Temurin 17.0.21+2, Gradle 8.11.1, NDK 27.3.13750724, cargo-ndk 4.1.2, WDK 10.0.26100.6584. The fast checks audit hosted runner labels and immutable action pins. See [toolchain policy](../TOOLCHAINS.md). Hosted image patch levels, system packages, emulator images and current advisory databases can change. They remain integration inputs, not hermetic compiler guarantees.
- Of the original 17 workflows, 12 supply the candidate, native UDP runs under Transport, and Visual is reused after the matrix. The other three are dependency proposals (including floating discovery versions), inventory assembly and archived evidence comparison. Keep them separate from a candidate result. The inventory reader still expects a single benchmark job and needs reconciliation with the paired V05 job during Z01. No inventory or release approval is implied.
- Read-only branch inspection returned unprotected main. CI cannot prevent a direct push. No branch protection, secrets, signing policy or external permissions changed. P04 and all prior receipts remain in place. GitHub [matrix outputs](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax) and [cache restrictions](https://docs.github.com/en/actions/reference/workflows-and-actions/dependency-caching) informed the design.

## Hosted evidence for 68bfb2143eaa16f603877e42ea40f19589a90ef6

The [incomplete candidate](https://github.com/devprogrmer/RouterX/actions/runs/51825785706) deliberately ran before nine producers had completed. All three matrix jobs failed, pixels skipped and required failed. Reports 17864675001, 17864277427 and 17862849697 were retained for 30 days. This is negative evidence only.

| Producer | Hosted run | Required exercise |
| --- | --- | --- |
| work-register | [51825677440](https://github.com/devprogrmer/RouterX/actions/runs/51825677440) | Regression fixtures, receipt protection and ledger replay |
| assurance | [51825677407](https://github.com/devprogrmer/RouterX/actions/runs/51825677407) | History, dependency advisories and SBOM |
| transport | [51825677527](https://github.com/devprogrmer/RouterX/actions/runs/51825677527) | Linux x86-64, Rust, Go race and fuzz, portal, lab, DTLS, fabric and Linux artifacts |
| benchmark | [51825677429](https://github.com/devprogrmer/RouterX/actions/runs/51825677429) | Historical and V05 paired budgets |
| wireguard | [51825677364](https://github.com/devprogrmer/RouterX/actions/runs/51825677364) | Peer churn, rekey and IPv6 |
| monitoring | [51825677401](https://github.com/devprogrmer/RouterX/actions/runs/51825677401) | Native monitoring and playbook syntax |
| fabric-bindings | [51825677361](https://github.com/devprogrmer/RouterX/actions/runs/51825677361) | Regenerate protocol bindings |
| windows | [51825677439](https://github.com/devprogrmer/RouterX/actions/runs/51825677439) | x64 service, controller and isolation |
| driver | [51825677427](https://github.com/devprogrmer/RouterX/actions/runs/51825677427) | WDK, INF, maintenance without driver load |
| checkpoint | [51825677473](https://github.com/devprogrmer/RouterX/actions/runs/51825677473) | Contention and metadata recovery |
| desktop | [51825677417](https://github.com/devprogrmer/RouterX/actions/runs/51825677417) | NSIS, installed upgrade and rollback, browser and startup |
| android | [51825677357](https://github.com/devprogrmer/RouterX/actions/runs/51825677357) | API 29 build floor, arm64-v8a and x86_64, APK/AAB, API 35 x86_64 emulator and startup |

## Skill and navigation evidence

CheckPlan passed for 41 files (40 distinct names, two Graphify installations) out of 456. Provider and plugin metadata was reviewed separately. No applicable additional CI skill. Existing repository tools and Python standard library only. Single agent, hosted tests, offline code graph and direct source inspection supersede generic local test, deployment, external integration and delegation instructions.

bash-defensive-patterns, ci-cd-and-automation, code-review-and-quality, constraint-driven-development, debugging-and-error-recovery, dependency-scanning, deployment-pipeline-design, documentation-and-adrs, gha-security-review, git-workflow-and-versioning, github-actions-templates, golang-continuous-integration, graphify, incremental-implementation, modern-python, pipeline-security, planning-and-task-breakdown, python-testing-patterns, routerx-architecture, routerx-autonomous-workflow, routerx-benchmark-integrity, routerx-checkpoint, routerx-context-optimization, routerx-cross-platform-testing, routerx-graphify, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-release-engineering, routerx-release-regression, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, secrets-management, security-and-hardening, source-driven-development, spec-driven-development, technical-writing, test-driven-development, testing-setup.

Graphify resolved qualification.validate, package_evidence.check_job and work_register.suites_for. Read workflows and contracts directly. Offline retry still lacked SQL extraction for 001.sql and 002.sql and reported partial android/inventory.gradle and windows/driver/stage.h. No parser installation. Recheck with the next authorized graph refresh.

## Acceptance

[Qualification 51828863657](https://github.com/devprogrmer/RouterX/actions/runs/51828863657) passed in 55 seconds. All 12 producers above succeeded on attempt one. Register 51825677440 ran 30 policy and recovery tests, 8 receipt tests and checked 57 prior receipts. All five candidate jobs passed. The three reports have empty failure maps. Retained originals include job IDs, asset IDs, sizes and digests for [Linux](v06-results/linux.json), [Windows](v06-results/windows.json) and [Android](v06-results/android.json). GitHub artifact IDs are 17864204294, 17865585610 and 17865192320 respectively.

The [pixel report](v06-results/pixels.json) covers 46 pairs. Three were identical. Reviewed all 43 changed sheets. Differences included status clocks and RTT readings on Android, focus outlines and report clocks on Desktop, and timestamps, fixture IDs, table spacing and animation phase on the portal. No new layout break was evident. Temporary engineering references remain in use. No product UI source or V01–V05 thresholds changed.

Cold caches and full Linux packaging cost time. Desktop took 23m55s, Transport 15m06s and Android 25m25s from workflow creation to completion. The Windows service job took 11m37s against 12 minutes. Monitor cold starts. The aggregate reused all producers without another native build. No matched warm-cache speedup is claimed. The Gradle action flagged the pinned 8.11.1 version as older. Keep the approved pin pending a separate toolchain review.

Verify passed for 41/456 after saving the private UTF-8 plan with a BOM for Windows PowerShell. The first attempt failed to decode a Graphify excerpt. No evidence requirement changed. One sanitized V06 receipt binds the candidate run to tools/qualification.py. 75 engineering tasks and 8 external gates. 58 active, 17 future.
