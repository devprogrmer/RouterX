# Synthetic game qualification

Run **Actions → Synthetic game qualification → Run workflow → main**. Leave **Include Desktop installer and Android emulator suites** enabled for both clients. Clear it for the smaller relay and Windows service run. No game installation, publisher account, signed kernel package, public relay or purchased machine is required.

The manual run matches the current main SHA. The coordinator uses the existing full CI dispatcher, reuses validated jobs, and waits for missing suites in parallel on standard GitHub-hosted runners. An ordinary Transport push without complete evidence cannot stand in for the dispatched suite. Results on private or review branches are outside this run. Push and PR runs of the policy job only check the validator. They are never gameplay verification.

## Read the results

Open the summary or download the synthetic-games artifact. Open game-report.html offline. game-report.json holds measurements, SHA, job IDs and artifact digests. The linked jobs hold detailed evidence, including desktop-ui, desktop-webview and android-ui when clients were requested. The report never copies logs, private art, credentials or packet captures.

| Evidence | What passes |
|---|---|
| Windows service | Authenticated relay sessions for TCP and UDP on both loopback families. The excluded process keeps direct access. The source socket must match the peer seen at the origin. UDP updates and 64 KiB bulk TCP downloads stay direct during and after forwarding. Signed region selection, fallback and revocation also pass. |
| Transport | Seed 22017 intentionally loses primary frames. Expect 56/80, 56/80 and 80/80 unique deliveries for direct, single and dual respectively. Check duplicates, copy cost, recovery, timing order, DNS recovery, six agents and no residual overlay resources. |
| Benchmark | Existing V05 regression and absolute budgets for authenticated QUIC. The report shows controlled candidate medians and the 120,000 echo sample count per measured pass. |
| Optional clients | Complete same-revision Desktop and Android qualification matrices, including their installed and emulator fixtures. These are separate suites, not a simultaneous cross-device session. |

A non-green producer, missing evidence, changed attempt, incomplete matrix, stale SHA or expired required artifact prevents a pass. Inspect the failed producer before retrying. Do not retry until green. If main advanced, start a new run at the current revision. Retain the original failure. The 36-minute coordinator wait includes runner queues. Target 30 minutes for candidate results and record exceptions. Keep raw traffic and user data out of reports.

The game is a controlled test process using a configured endpoint. Evidence does not certify G01 commercial games, automatic kernel routing, anti-cheat compatibility, physical devices, ISP performance, U02 visual parity or release readiness. No acceptance or deployment action is performed.

## Review scope

Workflow trust, test coverage, metrics, privacy and recovery guidance selected for this task (38 of 504 entries). Structural review does not certify performance or commercial readiness.

routerx-autonomous-workflow, routerx-checkpoint, routerx-cross-platform-testing, routerx-graphify, routerx-progress-tracking, routerx-project-memory, routerx-release-engineering, routerx-release-regression, routerx-skill-enforcement, routerx-skill-security, ci-cd-and-automation, deployment-pipeline-design, documentation-and-adrs, gha-security-review, github-actions-templates, git-workflow-and-versioning, pipeline-security, routerx-android-networking, routerx-anti-cheat-compatibility, routerx-architecture, routerx-benchmark-integrity, routerx-game-detection, routerx-latency-optimization, routerx-multipath, routerx-network-leak-prevention, routerx-network-testing, routerx-packet-analysis, routerx-privacy-engineering, routerx-protocol-interoperability, routerx-quic-engineering, routerx-session-recovery, routerx-windows-networking, coverage-analysis, e2e-testing-patterns, modern-python, network-performance, python-testing-patterns, test-driven-development.
