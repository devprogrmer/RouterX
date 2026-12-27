# Android CI scheduling · V06 maintenance

The previous API 35 emulator ran six networking scenarios in sequence before any migration could begin. In [52030922668](https://github.com/devprogrmer/RouterX/actions/runs/52030922668), the emulator step took 22m54s. Build reuse permits a shorter critical path without reducing coverage.

At `1b1c46f`, mobile-build runs the existing toolchain, native and packaging checks, startup measurement and instrumentation. It publishes only three APKs and three host programs as shared test inputs, consumed by artifact ID from the same run. Trust material and databases stay on disposable runners. Existing cache write policy and source triggers remain unchanged because the Go service embeds the portal.

Seven API 29–35 migration jobs and three API 35 network jobs depend on mobile-build. The pairs are IPv4 then TCP, IPv6 then transit, and dual then personal. Each starts on a clean emulator and requires package removal between scenarios. The screens job checks the 22 expected paths before publishing android-ui. Candidate and inventory checks bind android-engineering and android-ui to their respective producing jobs and require all twelve jobs. Historical register entries retain their original job names.

## Hosted measurements

Wall time spans creation through completion. Runner time sums each job's elapsed seconds and excludes queue time. Values are observations on standard GitHub-hosted Ubuntu runners. Queue delays, cache state and emulator boot speed vary. A single comparison cannot establish a stable speedup.

| Android run | Jobs | Wall time | Sum of job times |
| --- | ---: | ---: | ---: |
| [52022591914](https://github.com/devprogrmer/RouterX/actions/runs/52022591914) | 8 | 31:34 | 45:34 |
| [52030922668](https://github.com/devprogrmer/RouterX/actions/runs/52030922668) | 8 | 30:14 | 45:59 |
| [52039527400](https://github.com/devprogrmer/RouterX/actions/runs/52039527400) | 8 | 31:35 | 46:35 |
| [52043324497](https://github.com/devprogrmer/RouterX/actions/runs/52043324497) | 12 | 15:16 | 48:40 |

Wall time fell by 16m18s (51.6%) from the previous three-run median. Aggregate runner time rose by 2m41s (5.8%) from its median. All ten downstream emulator jobs started within three seconds of build completion. The slowest pair took 9m37s. The final job confirmed all 22 captures.

[Register 52043324513](https://github.com/devprogrmer/RouterX/actions/runs/52043324513) passed 40 policy and eight receipt tests, including negative checks for missing, repeated and wrong-attempt jobs. [Source assurance](https://github.com/devprogrmer/RouterX/actions/runs/52043324510) passed.

## Scope and governance

[Inventory 52043324533](https://github.com/devprogrmer/RouterX/actions/runs/52043324533) validated Android including all 22 screenshot headers, then stopped because the earlier Transport push omitted Linux packaging. [Explicit Linux packaging](https://github.com/devprogrmer/RouterX/actions/runs/52045083016) failed in the unsigned build step, blocking [full inventory](https://github.com/devprogrmer/RouterX/actions/runs/52045124145). Recheck inventory after a successful Linux package run. No Android rerun is needed for unchanged Android inputs while artifacts remain valid.

CheckPlan and Verify passed for 38 of 456 files. At implementation, 48 engineering tasks remained (31 active, 17 future) with eight external gates.

V06 retains its prior acceptance. No new roadmap status or release approval. Offline Graphify reported missing SQL support and partial Gradle and driver header extraction. Workflow, scripts, checks and tests were inspected directly. Skill review restricted execution to hosted tests and offline analysis, with no external profiling or delegation.

Selected files include both graphify installations. The distinct skill names are `graphify`, `routerx-android-battery`, `routerx-android-networking`, `routerx-autonomous-workflow`, `routerx-benchmark-integrity`, `routerx-checkpoint`, `routerx-context-optimization`, `routerx-cross-platform-testing`, `routerx-graphify`, `routerx-network-testing`, `routerx-progress-tracking`, `routerx-project-memory`, `routerx-release-engineering`, `routerx-release-regression`, `routerx-session-recovery`, `routerx-skill-enforcement`, `routerx-skill-security`, `android-cli`, `bash-defensive-patterns`, `ci-cd-and-automation`, `code-review-and-quality`, `debugging-and-error-recovery`, `deployment-pipeline-design`, `documentation-and-adrs`, `e2e-testing-patterns`, `github-actions-templates`, `git-workflow-and-versioning`, `gradle-run`, `incremental-implementation`, `modern-python`, `performance-rca`, `pipeline-security`, `python-testing-patterns`, `security-and-hardening`, `source-driven-development`, `test-driven-development`, `using-agent-skills`.
