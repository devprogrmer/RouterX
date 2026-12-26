# J14 · AUTO3 Choose

## Audit at 1ec1b1c

[PLAN-AUTO item 3](../../tasks/tunnel-preflight.md) follows [J13](J13_COVERAGE.md) Transport 51982965308 and register 51992389083. [P02](P02_COVERAGE.md) and release_scope.py require Transport at the tested SHA. J14 is advisory only.

| Before | Required change |
|---|---|
| R01 b75d25f, Android 50545638196, Windows 50545638198 and Transport 50545638181. Both clients use signed Plan.compare and five integers. | Retain that ABI and its passive veto. Expose the same complete matched echoes for independent ranking across fresh rounds. |
| routing.rs scores 100 samples and guards in-match switching. It can select without direct evidence. | Preserve live hysteresis and egress rules. Require comparable direct evidence and deterministic pre-play choices. |
| T04 eaa2a8a Transport 51975926805 handles dual grants and bounded setup. J13 checks client and pair separately. | Require current independent qualification, payload, capacity, confidence, policy, latency and budget per path. Never add leg RTTs. |
| J12 handles consent. Booking and activation are separate. | Return reasons and optional standby without any activation, reroute or billing authority. |

CheckPlan passed for 85 of 456. Verify passed and the Transport receipt was exported. Offline Graphify has known gaps in 001.sql and 002.sql (missing SQL parser), inventory.gradle and stage.h. Inspect directly if affected. No install or wire changes.

## Hosted decision evidence

[Transport 51994201918, job 160759171401](https://github.com/devprogrmer/RouterX/actions/runs/51994201918/job/160759171401) at 4012971d100e80ba82a46934bd788d2b749c55bf passed 51 Rust tests with zero ignored, including matched_choices, independent_gates and all four R01 probe tests. Clippy, native UDP and fabric comparison passed. J13 repeated 12 simultaneous requests sharing one trial, 13 independent echoes and zero remaining invitations or sockets.

These are decision outputs from deterministic synthetic inputs. Times below are fixture values in milliseconds. They do not measure a player's network.

| Three sets of eight paired samples | Result |
|---|---|
| Direct 50, candidates 25 and 30, confidence 90 | Primary 90, standby 91. Minimum cost improvements 25 and 20. |
| Equal 25 costs with reordered policy and probe slots | 90 first in both orders. |
| Candidate 91 alternates 10 and 80 with a final 10, stable 90 costs 25 | 90 only. Route 91 failed the gain test despite its 10 median. |
| Direct 15 | NoGain for both. Offer direct. |
| Missing direct echo or only two rounds | InsufficientEvidence. No selection. |
| One missing relay echo or 90.001 against a 90 ceiling at each of 24 positions | Missing relay excluded, healthy 91 alone. Every ceiling violation rejected. |
| Eleven-second age, overlapping rounds or changed revision or game | Stale or Mismatch. No selection. |
| Both paths full or no candidates | NoEligiblePath. Full paths each report Capacity. |
| Shared failure domain or marginal third round | No standby. A duplicate route invalidates the comparison. |

[Frame benchmark 51994202156](https://github.com/devprogrmer/RouterX/actions/runs/51994202156), [Windows 51994202110](https://github.com/devprogrmer/RouterX/actions/runs/51994202110), [source assurance 51994202012](https://github.com/devprogrmer/RouterX/actions/runs/51994202012) and [pre-acceptance register 51994202045](https://github.com/devprogrmer/RouterX/actions/runs/51994202045) passed. Transport is the required J14 suite. The first receipt attempt rejected a Unicode excerpt under Windows PowerShell. Shorter literal excerpts passed the unchanged gate.

## Implementation at 4012971

| Acceptance | After |
|---|---|
| Comparable baseline | [Plan::measure](../../src/routing/probe.rs) collects the same eight interleaved RXG1 exchanges at the same game endpoint as R01. Three sequential rounds must match the policy scope and game, finish by the decision and start within ten seconds. Each route must match its ingress slot throughout. Reused, future, incomplete and expired windows fail closed. |
| Eligibility | [Policy::choose](../../src/routing/auto.rs) accepts at most the two R01 alternatives. Reject duplicate identities. Check permission, both qualifications, revision, validity through the decision, payload ceiling, load below 95%, confidence within the configured floor through 100%, forecast bytes within the remaining interval allowance, low-data overhead at most 25%, all observed RTTs within the latency ceiling and the primary passive veto. |
| Stability | Require every echo. For each round use R01 median plus one quarter of the maximum excess over median plus mean adjacent absolute variation. A passive session response can raise the current relay cost. It cannot create a gain. Require at least seven paired wins and a cost advantage strictly greater than the larger of 3 ms and 10% of direct cost, rounded down in microseconds. Require all three rounds to pass. |
| Deterministic order | Rank by lowest worst round cost, largest minimum paired cost improvement, lower load, lower overhead, higher confidence, fewer bytes and finally smaller route ID. A standby must pass the same checks and use a distinct failure domain. No duplicate transmission, continuity guarantee or in-match switch. |
| Explain and protect | Return per-slot scores or explicit rejection reasons. No primary means offer direct play. Incomplete evidence is not proof of superior direct connectivity. A measured win is a recommendation only. The synchronous selector takes immutable measurements, time and policy. It has no socket, booking, charging, grant, forwarding or session mutation capability. Failed collection returns no round. |

### Boundaries

The trusted caller supplies the approved game revision and qualification snapshot including both legs, policy validity, failure domain, available capacity, historical confidence and projected bytes. Invalidate these on any material change. Route IDs identify the complete route within that revision. This API cannot authenticate an arbitrary caller. No new public RPC, wire format, dependency, traffic source or diagnostic identifier was added.

Windows and Android retain Plan::compare. Its five values are unchanged. Plan::measure exposes the same collector to AUTO3 without scheduling more traffic. Each decision uses fixed arrays and existing evidence. The three-round requirement follows the architecture's consistent-improvement rule and the existing three-observation challenge. If the budget cannot support it, offer direct play. The 100-sample in-match selector, egress pinning, T04 pre-open timeout and J13 qualification remain separate. No evidence here establishes a seat refund, activation, real ISP improvement or release readiness. B02 and D03 remain partial, W03 is verified and J15 is unopened.

### Skill review

85 selections from 456 local entries, including the two installations each of Graphify and review-agent. Separate system, provider and plugin review found no additional compatible workflow. Single-agent review, local inspection, offline indexing and hosted fixtures replace suggestions to delegate, run local tools, install packages or use external services. No third-party implementation imported.

api-and-interface-design, audit-context-building, ci-cd-and-automation, code-review-and-quality, code-simplification, code-simplifier, constraint-driven-development, debugging-and-error-recovery, debugging-strategies, differential-review, documentation-and-adrs, doubt-driven-development, find-bugs, git-workflow-and-versioning, graphify, incremental-implementation, mutation-testing, network-performance, performance-optimization, planning-and-task-breakdown, prompt-injection, property-based-testing, review-agent, routerx-anti-abuse, routerx-anti-cheat-compatibility, routerx-architecture, routerx-autonomous-workflow, routerx-benchmark-integrity, routerx-checkpoint, routerx-context-optimization, routerx-cross-platform-testing, routerx-global-routing, routerx-graphify, routerx-latency-optimization, routerx-low-end-optimization, routerx-multipath, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-packet-analysis, routerx-payment-integrity, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-engine, routerx-protocol-interoperability, routerx-release-engineering, routerx-release-regression, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-smart-routing, routerx-subscription-security, routerx-support-diagnostics, routerx-tunnel-fabric, rust-async, rust-ecosystem, rust-error-handling, rust-mastery, rust-memory-optimization, rust-networking, rust-observability, rust-ownership, rust-performance, rust-review, rust-security, rust-testing, secrets-management, secure-code-review, security-and-hardening, security-requirement-extraction, security-review, sharp-edges, skill-scanner, source-driven-development, spec-driven-development, spec-to-code-compliance, technical-writing, test-driven-development, testing-setup, threat-mitigation-mapping, threat-modeling, using-agent-skills
