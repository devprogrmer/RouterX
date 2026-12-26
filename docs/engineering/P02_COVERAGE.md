# P02 acceptance controls

The [original migration](https://github.com/devprogrmer/RouterX/actions/runs/50703007722) established a reversible overlay. [V06 register](https://github.com/devprogrmer/RouterX/actions/runs/51829385230) at 1e68748 is the pre-transition snapshot. Preserve its 58 receipts, the activation baseline and every ledger line. P02 is governance under A01. Its checklist decision adds no engineering success row or receipt.

## Accounting and order

| Scope | Verified | Active open | Deferred open | External open |
|---|---:|---:|---:|---:|
| Original 99 | 47 | 44 | 0 | 8 |
| J01–J35 | 4 | 14 | 17 | 0 |
| Combined 134 | 51 | 58 | 17 | 8 |

The [54 planning references](../../tasks/acceptance-map.md) cover 37 current and 17 future items. A reference, suite, retry or profile adds no package. J01 and J02 cover P03 and P04. J03 covers Standard negative inventory only. All 17 future children remain deferred. The original subtotal includes 39 partial and five unstarted engineering packages.

| Requirement | Evidence and dependency decision |
|---|---|
| M2 W01 | [Driver and binding](W01_CHECKLIST.md) at 711d3c9. Hosted rollback and process isolation remain partial. |
| M2 W02 | [Interception](W02_COVERAGE.md) at 4b388c0 and fce42df. Hosted BFE checks cannot prove live signed forwarding. |
| M2 W06 | [Maintenance](W06_COVERAGE.md) at ba6116f and 7d5e09f. Real NSIS and simulated driver. Retain MSI, predecessor, downgrade, adapter and removal obligations. |
| T04 | Client eligibility, measured budgets, UDP failure, fallback, recovery and session safety. Historical Windows partials remain partial. Require Transport, Windows, Android and Benchmark together. |
| FAB1 | J04 PAIR1 [Transport 50928423225](https://github.com/devprogrmer/RouterX/actions/runs/50928423225) at 8f3ab72 verifies inventory only. J05–J11 cover PAIR2–8 in order. J05 is next because J04 and F06 are verified. |
| FAB2 | J12–J18 cover AUTO1–7 after J11. Require the previous child and the [mapped dependencies](../../tools/release_scope.py). T04 gates client eligibility. J18 requires Windows, Desktop, Android and Transport at one revision including operator evidence through the portal job in Transport. Preserve E02–E05. |
| M6Q/M7 | V06 proves the workflow matrix only. Keep Z01 separate profile inventories and provenance, Z02 package-tested instructions and recovery, Z03 integrated qualification including J18. Hold release until all required engineering, external decisions and [release gates](../../RELEASE_GATES.md) pass. X04 still needs independent review. |

## How to evaluate a future Windows decision

1. Keep restricted records private. The owner can confirm a digest of a sanitized private review on the exact candidate using an unedited GitHub commit comment. Use the existing review reference with the comment ID encoded as 16 lowercase hexadecimal digits after `review-`. The register reads the comment through the existing read-only repository token. A missing, changed, foreign or mismatched approval fails closed.
2. The exact comment is `RouterX <gate> approved <40-hex revision> <detail>`. For E01 the detail is `Native+Standard+Android signing <64-hex digest>`. For E02 use `Native+Standard Windows10+11 physical <64-hex digest>`. E02 requires E01 at that same revision. Each gate requires independent evidence for all its original criteria. The digest identifies a review. Only the owner can assess private evidence. No live approvals were requested or exercised.
3. For each W01, W02 or W06 decision require successful driver, Windows and Desktop runs and exact task receipts at the same approved revision. Use windows/driver/build.ps1 for W01 and W02, windows/driver/maintenance/qualify.ps1 for W06, windows/service/qualify.ps1 and desktop/qualify.ps1. Prefix scope with `Native ` except for W06 Desktop, which requires `Native+Standard ` and both inventories. Retain W03–W05 and J03. Inspect actual jobs and scope before acceptance. Profile labels and structural checks alone cannot prove coverage.
4. Submit a complete set in one register change. Failures or partials clear accumulated suites for the affected ID. Never reuse a successful run for that same task and suite. Preserve unsuccessful attempts. Recheck active approvals against the candidate tree on every run, excluding engineering records and task planning files. A denied transition leaves the prior snapshot available. Correct a rejected proposal before accepting it. Never roll back past accepted child evidence. CI reports violations after direct pushes and cannot enforce branch protection.

## Evidence and limits

[Transition rehearsal](https://github.com/devprogrmer/RouterX/actions/runs/51920112686) at 64171da uses the real pre-transition snapshot, mocked owner and hosted responses, and a synthetic 72 engineering / 6 external result only inside the test. The receipt gate rejects this snapshot without matching receipts. Replaying the original gives 75 engineering and 8 external. Existing hosted suites also exercise history loss, malformed totals, duplicate references, changed receipts and migration rollback.

Job 160525125082 passed 36 policy tests, eight receipt tests and all 58 receipt checks. CheckPlan and Verify passed at 64171da after encoding private Unicode excerpts as JSON escapes for Windows PowerShell. Activation pins this hosted run and adds checks for stale candidate inputs, every mapped dependency, duplicate totals and the original 1e68748 history.

Single agent, Git inspection, offline graph, hosted standard runners and standard-library fixtures. Graphify resolves transition and reconcile. The SQL parser remains unavailable for platform 001 and 002. Android inventory.gradle and Windows stage.h parse partially. Retry on future refresh. P02 uses direct inspection of the Python readers, callers, tests and workflow. No application, signing, hardware or deployment work.

Selected 58 of 456 catalog entries including two Graphify locations. Provider and plugin review found no additional repository gate. No third-party execution, local tests or delegation.

audit-context-building, ci-cd-and-automation, code-review-and-quality, constraint-driven-development, debugging-and-error-recovery, debugging-strategies, deployment-pipeline-design, differential-review, documentation-and-adrs, doubt-driven-development, find-bugs, gha-security-review, git-workflow-and-versioning, github-actions-templates, graphify, incremental-implementation, modern-python, mutation-testing, pipeline-security, planning-and-task-breakdown, property-based-testing, python-testing-patterns, routerx-anti-cheat-compatibility, routerx-architecture, routerx-autonomous-workflow, routerx-benchmark-integrity, routerx-checkpoint, routerx-context-optimization, routerx-cross-platform-testing, routerx-graphify, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-interoperability, routerx-release-engineering, routerx-release-regression, routerx-secure-update, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-smart-routing, routerx-tunnel-fabric, routerx-windows-driver-security, routerx-windows-networking, secrets-management, secure-code-review, security-and-hardening, security-requirement-extraction, security-review, sharp-edges, source-driven-development, spec-driven-development, spec-to-code-compliance, technical-writing, test-driven-development, testing-setup, using-agent-skills.
