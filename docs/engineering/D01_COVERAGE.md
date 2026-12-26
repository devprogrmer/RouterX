# D01 · Android game TCP

**V at [66f8edc](https://github.com/devprogrmer/RouterX/commit/66f8edcc364650054c0e9ddf731e2504786cc926)** · [Android job 160653829087](https://github.com/devprogrmer/RouterX/actions/runs/51960934665/job/160653829087) and [Transport job 160653801591](https://github.com/devprogrmer/RouterX/actions/runs/51960934669/job/160653801591) passed on standard Ubuntu runners. CheckPlan and Verify passed after saving the private UTF-8 plan with a Windows byte-order mark and rechecking the digest. Two sanitized receipts accompany the register. 65 engineering tasks and 8 external gates. 48 active, 17 future.

Baseline main 0c85404. Android 51955788068 passed at 135635d with unchanged Android inputs. J11 register 51957270902 passed. 66 engineering tasks remain (49 active, 17 future) and eight external gates.

| Requirement | Before | Verified result |
|---|---|---|
| Scope | mobile.go and profile_bytes accepted UDP only | Go signed TCP assignment test covers the exact build and route, rejects another port, UDP and legacy identity. Android refused a UDP proof for TCP. |
| Identity and exclusion | Signed.installed checks UID, signer and APK set. GameService.openTun uses the allowlist and host routes. | API 35 rejected a signed wrong APK. An excluded package reached the ordinary TCP origin on the identical tuple while the game reached the isolated origin. |
| Stream | Core open_game_stream and relay pump existed. Android Flow handled datagrams only. | The game received a greeting before sending. A delayed 512 KiB upload was echoed exactly after FIN. A second connection uploaded a byte after server FIN. |
| Bounds and recovery | Four UDP slots and protected socket | Four fixed TCP slots in source. Native tests filled a 32 KiB pipe, checked a blocked write, advanced the idle age and observed worker release. The emulator recovered from an origin reset on a fresh stream. The shared stalled-sink test passed. |
| Cleanup | JNI owns TUN and checks lifetime and service state | Disconnect released the live origin stream and TUN. The formerly selected game then reached the ordinary origin. |
| Regression | Existing dual, transit, IPv4, IPv6 and managed emulator fixtures | 14 native tests, both Android ABIs, APK and bundle builds, instrumentation and all UDP scenarios passed, including live split replacement and explicit reconnect. |

### Boundaries

The TCP emulator uses IPv4. Both families passed relay stream tests and the Android tuple filter has IPv6 unit coverage. Concurrent mixed transports, mixed-family assignments and wider companion coverage remain under the combined AND1 work with D02. The UDP picker is unchanged in scope. This result cannot certify physical power, OEM, radio or ISP behavior. E03 remains external. W03 and D01 now satisfy the P02 prerequisites for J12. No J12 work was performed.

The offline graph initially refused a one-node decrease after the commit hook. Re-extraction with the deduplication option on the backed-up graph restored the same 4,739 nodes as the pre-commit extraction. The indexed SHA matched 66f8edc and verify_tcp and mobile_tcp_endpoint resolved to their source files.

Initial CheckPlan passed for 104 of 456 entries before dependency triage. E03 covers real devices. J12 unopened. Offline extraction retries still lack the SQL parser for 001.sql and 002.sql, with incomplete Gradle inventory and Windows stage header parsing. Use direct inspection for these files. No schema or Windows change planned.

## Candidate review

At 8621e26 the Android dependency resolution from 51958604631 introduced heapless 0.8.0. Assurance 51959445801 rejected RUSTSEC-2026-0574 through 0582. No suppression. Repeated discovery and CheckPlan for advisory triage selected 106/456. Native 51959955901 at bee5466 resolved smoltcp 0.14.0 (0BSD) and heapless 0.9.4 (MIT or Apache-2.0) and passed 14 tests including saturation, expiry and cancellation. The main candidate uses the reviewed hosted lock and adds the IPv6 filter case.

TCP uses explicit mobile assignment. The UDP-only game picker cannot authorize a TCP destination. The issuer verifies the signed library build and checks the TCP delivery target against the same rule. Kotlin retains the installed APK, publisher, version, UID and consent gates. The shared lease check rejects late renewal or scope replacement. The protected endpoint uses the existing Keystore client identity and requires the explicit TCP-open ALPN. Four smoltcp sockets use fixed 32 KiB windows and bounded duplex pipes. No packet chooses a relay. Worker failure aborts one flow and service exit drops all workers. The hosted probe uses fixed synthetic data with no production addresses, game processes or private payload logging.

## Selected skills and restrictions

CheckPlan covered 106 entries with 105 distinct names, including both Graphify installations. The catalog contained 456 local entries. The separate provider and plugin review found no additional compatible work for media, browser, document, scheduling or hosted third-party security services. The private plan retains classifications and source-specific notes. No subagents, local builds, third-party skill scripts, live infrastructure, physical-device runs or paid APIs were used. All verification uses the repository's free standard hosted workflows. Security and supply-chain review applied to the changed dependencies and trust boundaries. No new automated deployment or telemetry was added.

### Project rules, architecture and network qualification

graphify, routerx-android-battery, routerx-android-networking, routerx-anti-abuse, routerx-anti-cheat-compatibility, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-congestion-control, routerx-context-optimization, routerx-cross-platform-testing, routerx-game-detection, routerx-graphify, routerx-latency-optimization, routerx-low-end-optimization, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-packet-analysis, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-engine, routerx-protocol-interoperability, routerx-quic-engineering, routerx-release-regression, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-tunnel-fabric

### Android and Kotlin platform review

android-cli, android-intent-security, android-jni-security, android-permissions-security, anr-audit-and-fix, gradle-run, kotlin-api-design, kotlin-concurrency-and-flow, kotlin-control-flow

### Rust implementation and review

rust-async, rust-concurrency, rust-ecosystem, rust-error-handling, rust-mastery, rust-memory-optimization, rust-networking, rust-observability, rust-ownership, rust-performance, rust-review, rust-security, rust-testing, rust-unsafe

### Go, Python and shell fixtures

bash-defensive-patterns, golang-error-handling, golang-safety, golang-security, golang-testing, modern-python, python-testing-patterns

### Dependency, workflow and security review

cve-triage, dependency-scanning, gha-security-review, github-actions-templates, license-auditor, patch-prioritization, pipeline-security, secure-code-review, security-and-hardening, security-requirement-extraction, security-review, sharp-edges, skill-scanner, supply-chain-risk-auditor, threat-mitigation-mapping, threat-modeling

### Design, debugging, testing and evidence

api-and-interface-design, audit-context-building, ci-cd-and-automation, code-review-and-quality, code-simplification, code-simplifier, constraint-driven-development, context-engineering, coverage-analysis, debugging-and-error-recovery, debugging-strategies, differential-review, documentation-and-adrs, doubt-driven-development, e2e-testing-patterns, find-bugs, git-workflow-and-versioning, incremental-implementation, network-performance, network-troubleshooting, planning-and-task-breakdown, property-based-testing, source-driven-development, spec-driven-development, spec-to-code-compliance, technical-writing, test-driven-development, using-agent-skills, variant-analysis

## Hosted qualification history

- [Baseline Android](https://github.com/devprogrmer/RouterX/actions/runs/51955788068) passed before D01. The [first native review](https://github.com/devprogrmer/RouterX/actions/runs/51959065716) passed 12 tests at 511e039.
- At 8621e26 the [first emulator](https://github.com/devprogrmer/RouterX/actions/runs/51959445796) logged both FIN orders, server-first traffic, direct exclusion and disconnect. The replacement push cancelled that run during UDP regressions. It cannot establish acceptance. [Transport](https://github.com/devprogrmer/RouterX/actions/runs/51959445853) passed. The [dependency failure](https://github.com/devprogrmer/RouterX/actions/runs/51959445801) remains in history.
- At 66f8edc [source assurance](https://github.com/devprogrmer/RouterX/actions/runs/51960934654) passed including the dependency advisory gate. The original UDP paths and assertions remain in the Android workflow.
