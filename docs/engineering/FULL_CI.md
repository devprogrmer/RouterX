# RouterX full CI

Open [RouterX full CI](https://github.com/devprogrmer/RouterX/actions/workflows/full-ci.yml), choose **Run workflow** on `main` and keep that branch stable until the run finishes. The equivalent command is `gh workflow run full-ci.yml --ref main`. A full pass qualifies one engineering revision. It never signs, deploys to live infrastructure, approves a title or updates the acceptance register.

## What runs

| Trigger | Coverage |
| --- | --- |
| Routine pushes and pull requests | Existing fast register checks, source assurance and affected integration suites keep their path filters. |
| Catalog, directory or coordinator changes | The additional read-only catalog job runs policy tests and the Go directory suite. It checks every reference against the Windows and Android filters by ID, English name, Persian name and any alias. All returned pages must remain non-routable. |
| Manual full run on trusted main | The catalog job runs first. The project job checks the 12 producers below, then requests candidate qualification with visual comparisons and the independent engineering inventory. |

- Linux includes the acceptance register, Transport with unsigned Linux packaging, gaming benchmarks, source assurance, fleet monitoring including incidents, WireGuard and Fabric bindings. Transport runs the existing database, browser, protocol, network impairment, recovery, isolation, fuzz and catalog tests.
- Windows includes the service, desktop, WFP driver build and hosted checkpoint resilience. A successful build does not prove signed kernel execution.
- Android checks the build, three network pairs, seven migration levels and aggregated captures.
- The final two workflows require the platform matrices, pixel comparisons, required gate and independent inventory verification. Inspect the visual review sheets for meaningful differences. Dependency update proposals and historical evidence archival remain independent maintenance workflows.

## Reading the result

Check the run summary and download `reference-catalog-<attempt>` (14 days) and `full-ci-<attempt>` (30 days). The first records title IDs, platform references, revision and directory digest. It describes metadata discovery only. It cannot certify publishers, real games, live endpoints, anti-cheat compatibility or ISP performance. The second records the source run, attempt and outcome for each suite, open engineering IDs and separate E-series requirements. A failed catalog check blocks dispatch. When a producer fails, inspect the linked job, fix the failure and dispatch again. An interrupted or timed-out runner may leave incomplete reports.

Only the isolated project job receives Actions write permission, used to start a fixed set of workflows on main with the built-in token. No input selects a command, repository, branch or workflow. The coordinator reads Actions metadata and never executes producer artifacts. Catalog tests and pull requests receive read-only permissions. Jobs use the standard GitHub-hosted runners.

Existing evidence must match the candidate revision, job set, attempt, runner labels, required steps and artifact checks in `tools/qualification.py`. A normal Transport push omits Linux packages, so the coordinator dispatches Transport when that evidence is missing. For an intentional integrated build, include `[linux-binaries]` in the push commit message to let full CI join the running package build. Valid existing runs are reused. An expired artifact, incomplete run or unsuccessful earlier attempt requires fresh evidence. If main moves or someone reruns a producer, a mixed result must not qualify. Start again on the current revision. The coordinator never cancels another workflow.

The engineering output stops at verified test packages. Signing, physical Windows and Android tests, authorized staging, ISP trials, provider access, independent review and public release approval remain separately tracked. A green run leaves unrelated open engineering tasks open.

## Maintenance record

V06 maintenance uses the existing skill governance and receipt policy. This change does not add a roadmap acceptance entry. One primary agent reviewed 456 catalog files and provider metadata. CheckPlan selected 41 files including two Graphify installations. Hosted-only testing, existing dependency pins, private skill records, no credential publication and no production deployment govern all examples. Offline Graphify has known SQL, Gradle and driver-header gaps. Check workflow YAML and producer names directly against Actions logs.

Skills applied to the coordinator, regression tests, catalog discovery and evidence review include `graphify`, `routerx-anti-cheat-compatibility`, `routerx-architecture`, `routerx-autonomous-workflow`, `routerx-benchmark-integrity`, `routerx-checkpoint`, `routerx-context-optimization`, `routerx-cross-platform-testing`, `routerx-game-detection`, `routerx-graphify`, `routerx-privacy-engineering`, `routerx-progress-tracking`, `routerx-project-memory`, `routerx-release-engineering`, `routerx-release-regression`, `routerx-session-recovery`, `routerx-skill-enforcement`, `routerx-skill-security`, `bash-defensive-patterns`, `ci-cd-and-automation`, `code-review-and-quality`, `constraint-driven-development`, `debugging-and-error-recovery`, `dependency-scanning`, `deployment-pipeline-design`, `documentation-and-adrs`, `github-actions-templates`, `git-workflow-and-versioning`, `incremental-implementation`, `modern-python`, `pipeline-security`, `planning-and-task-breakdown`, `python-testing-patterns`, `secrets-management`, `security-and-hardening`, `source-driven-development`, `spec-driven-development`, `technical-writing`, `test-driven-development`, `using-agent-skills`.
