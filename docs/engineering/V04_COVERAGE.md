# V04 compatibility qualification

## G01 temporary engineering references · 2026-12-27

The original approved archives disappeared from GitHub Actions. Candidate run 52157469714 passed all three platform matrices and failed on the missing comparison inputs. The owner authorized temporary replacements after provenance and compatibility review. Historical [pixel evidence](V04_PIXELS.json) and original IDs remain below. This grants no UI/UX, premium design, U07 or M6D approval.

| Surface | Historical artifact | Replacement run | Replacement artifact | Screens |
| --- | ---: | ---: | ---: | ---: |
| Desktop | 17852032291 | 52152825457 | 17993143974 | 10 |
| Android | 17851292870 | 52149548485 | 17993061588 | 22 |
| Portal | 17848974616 | 52149548448 | 17992601213 | 16 |

[Hosted intake](https://github.com/devprogrmer/RouterX/actions/runs/52158305821) verified the successful main producer identities, ancestor revisions, archive IDs, SHA-256 digests, bounded ZIP entries, exact PNG sets, headers, decoding and dimensions against adceee7. Contact sheets were inspected for fixture content. The portal now includes pair-en and recovery-fa. The [manifest](visual-references/2026-12-27/sources.json) records both sides and each reference PNG hash.

Keep those exact three ZIPs in Git alongside the manifest. The comparator pins the approved archive hashes and revisions independently, checks ancestry, validates all entries and compares every RGBA channel against fresh hosted candidates. No automatic baseline updates, masking, tolerance or fallback to a candidate. If a copy is lost, restore the pinned bytes from Git. New references require owner approval, hosted intake and review in a new dated directory. Preserve earlier evidence.

## Before and after

The starting point is 1e82c9d. V01–V03 are retained. The new fixtures change no production transport, eligibility, OS service or UI. A supported offer restricts authorization. It never grants a seat or a destination.

| Boundary | Before | Added in V04 |
| --- | --- | --- |
| Game profiles | T01 at 81d4d51, Android 50113553587 and Transport 50113553461. TestVersionFence derives tokens from Profile. T02 added explicit DTLS. | lab/v04_profiles_test.go uses literal tokens from PROTOCOL.md against the original and current Go decision functions. Six modes × sixteen offers plus 24 Fabric combinations per generation. 240/240 passed. |
| Independent stream peer | tests/forwarding.rs uses the Rust connector for both families. | lab/v04_peer.py uses Python/OpenSSL with ephemeral lab PKI, a Go grant, the built Rust relay and a TCP listener. Check both directions before and after denied connections. 10/10 passed. |
| Visual | QUALIFICATION.md records inventory and PNG structure only. | Owner approved temporary engineering references desktop 17852032291, Android 17851292870 and portal 17848974616. 46 pairs compared and reviewed. No U07, premium design or M6D approval. |

## Compatibility contract

| Assignment | Exact profile | Pre-DTLS server | Current server |
| --- | --- | --- | --- |
| udp | quic-datagram/1 | v1 | v1 |
| tcp | quic-stream/1 | v1 | v1 |
| tls | tls-stream/1 | v1 | v1 |
| adaptive | adaptive-datagram/1 | v1 | v1 |
| redundant | redundant-datagram/1 | v1 | v1 |
| dtls | dtls13-datagram/1 | unsupported | explicit v1 only |

The first five accept an absent offer with floor zero. Empty offers, missing required offers, cross-mode tokens, duplicate or malformed tokens, future-only offers and a higher floor fail. Additional well-formed tokens can coexist with the exact profile. Legacy peers offering the first five cannot select DTLS. The stream ALPN is routerx/stream/1, distinct from the admission token. No UDP-to-TCP substitution. These are protocol generations within 0.0.1 engineering builds, not released product versions.

Fabric requires plan/1, plus wireguard/1 for links and wireguard-ipv6/1 for IPv6. Managed sets also need wireguard-set/1 and signed capacity. T03 stock peer run 50177851761 at 249378b covers roaming, churn, rekey and signed IPv6. T02 50296901373 at 5f2d7a2 covers Go to Rust DTLS through translated ports. Keep DTLS separate from QUIC and WireGuard internal to the Fabric.

## Platform scope and reusable staging cases

Use the version and ABI pins in [TOOLCHAINS](../TOOLCHAINS.md). Use only disposable test identities and a synthetic origin. Do not copy live profiles, keys or traffic into evidence.

| Platform | Hosted scope | Follow-up outside the runner |
| --- | --- | --- |
| Windows x64, windows-2025 | f10d41f Windows 51794554149. windows/service/qualify.ps1 exercises UDP and TCP on both families, parallel sessions, IPv6 adaptive, regional scope, transit, Auto and measured fallback, booking, profile replacement, revocation and stop. Desktop installed-controls.ps1 checks the installed client. Standard and Native are distinct. | E01/E02. On approved Windows 10 and 11 hardware use a signed matching package. Repeat the same approved tuple and unrelated-process probes before, during and after sleep, service stop, profile withdrawal and uninstall. Require the selected flow only, no residual routes or consent, and record driver and rollback results separately. |
| Android API 35 x86_64 | android/qualification.py runs IPv4, IPv6, transit, dual and personal enrollment with a Linux origin. managed.rs requires one exact quic-datagram/1 acknowledgement. Install the platform first. Existing legacy UDP is scoped to its original grant. | E03. Repeat approved and excluded app probes on arm64 at the minimum and target API and representative OEMs. Revoke consent, hand off Wi-Fi to cellular, suspend and restore. Require fresh authorization when revoked and no unrelated traffic capture. ABI builds do not prove physical operation. |
| Ubuntu 24.04 x86-64 | Transport verifies the Linux relay, Go platform, disposable trust and network namespaces. See tests/forwarding.rs, lab/verify.sh and the DTLS and stock WireGuard evidence above. | E04/E05. On approved staging nodes repeat both client flows against the same Linux revision, compare origin identifiers before and after a path loss and deny unknown offers before any seat or target connection. Drain and restore the compatible pair on failure. Separate ISP observations by carrier. |

For each staging case record exact client, relay and platform revisions, OS, ABI, mode, family, expected and observed reply counts, denial, cleanup and rollback. Any missing prerequisite is blocked. These are replay instructions, not field results. Windows hosted fixtures do not load a production signed driver. Android TCP, unqualified automatic selection, additional deployment options and physical sign-off remain under D01–05, W01/W02/W06, T04, J19 and external gates. No unsupported combination is counted as passing.

## Visual replay

Dispatch visual.yml with the full Transport candidate revision and successful main run IDs for Desktop, Android and Transport. Earlier client runs must be ancestors with a clean diff outside the V04 peer, visual tooling and engineering records. Use fresh captures while the source artifacts are retained. The comparator checks source identities, archive digests, exact path sets, dimensions and all decoded RGBA channels. A synthetic one-level red change and an alpha-only change must both register. No masks or pixel tolerance. Inspect each changed bounding box in the review artifact from left to right as reference, candidate and difference. A completed measurement alone cannot approve visual changes. If references expire, obtain new approval before changing their IDs.

## Hosted results and failure resolution

[Transport 51801896808](https://github.com/devprogrmer/RouterX/actions/runs/51801896808/job/160146780046) at 1e655f7 verified 120 legacy and 120 current decisions. This is a comparison of actual server decision functions with fixed client offers. It does not claim two shipped server releases. TestPairWireCompatibility also reads frozen NodeReport fields 1–5 with the current schema and reads new field 6 with an older descriptor. The platform limits Android Auto to eligible UDP rules and checks transport before reservation. The Windows booking reader accepts UDP and TCP. Signed adaptive and TLS policies have separate checks in bridge.rs.

The independent peer received replies for exact v1 and mixed v2/v1 on IPv4 and IPv6. Future-only returned fatal alert 120 on each family. Missing ALPN and an unrelated client leaf did not reach the origin. No certificate bypass. Run 51798973646 at 404804e failed when Python returned no reason string. Run 51800420359 at 4a624ec received a handshake record before the alert. The final fixture reads the OpenSSL decoded inbound alert and requires failed negotiation. Neither failure required a product change.

V01 repeated 56/80 direct, 56/80 single, 80/80 dual and 32/32 IPv6. V02 served 117/117 on each affected client and 353/353 on the control, withdrew six overlays and removed seven namespaces. V03 contract checks remained enabled. Source assurance 51801896858 and register 51801896920 passed on the same revision.

[Desktop 51799015881](https://github.com/devprogrmer/RouterX/actions/runs/51799015881) and [Android 51799019990](https://github.com/devprogrmer/RouterX/actions/runs/51799019990) passed at 404804e. Desktop built the pinned 7826f00 predecessor with a synthetic installer version, exercised rollback and kept revoked enrollment denied through MSI reinstall. Android verified independent transit roots, stale confirmation refusal, split replacement and explicit reconnect, and Keystore restart. No client, product or capture source changed through 1e655f7. The hosted comparator verified ancestry and the restricted diff. Windows service coverage from f10d41f is retained with unchanged production and qualification inputs. No physical Windows-to-Linux session is inferred.

### Pixel review

[Run 51803269123](https://github.com/devprogrmer/RouterX/actions/runs/51803269123/job/160151186491) at 1e655f7 produced artifact 17855945194. [Per-screen results](V04_PIXELS.json) retain the reference and candidate run, revision, archive digest, image hashes, dimensions, changed count and bounds beyond artifact expiry.

| Surface | Compared | Exact | Review of all changed pairs |
| --- | ---: | ---: | --- |
| Desktop | 10 | 0 | Last-check and report times, wave rasterization and control borders. Both report graphs retained their data and positions. |
| Android | 22 | 0 | Status clock and measured RTT, variation and response digits across IPv4, IPv6, dual and transit screens. Light and dark layouts retained. |
| Portal | 14 | 2 | Admin and route review exact. Times, synthetic device IDs, table spacing, tab and button states and edge pixels varied. The largest delta was 127,038 pixels in the Persian landing animation, confined to its orbit area. Orbit.tsx advances by animation frame. |

All 46 pairs matched names and dimensions. Inspected all 44 changed review sheets against the reference and difference mask. No missing controls, new overlap or displaced section identified. This is a reviewed engineering comparison with variable live content. It does not certify pixel identity, accessibility, premium quality or final design. U07 stays open and M6D redesign requires explicit owner review.

### Governance and recovery

CheckPlan and Verify passed for 58 selected and 398 excluded files. Provider and plugin entries reviewed separately. The three sanitized V04 receipts bind Transport, Desktop and Android. The visual run supplements the permitted register suites. Private plans remain outside the tree. The first Verify read a Unicode excerpt incorrectly. Saving the private plan with a UTF-8 BOM resolved it without gate changes. Only hosted tests were used. Graphify was refreshed offline. Missing tree_sitter_sql for platform 001 and 002 and partial inventory.gradle and stage.h were checked directly. Retry indexing when parser support is available.
Selected skills by name, grouped by source.

- Project — routerx-android-networking, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-cross-platform-testing, routerx-graphify, routerx-network-leak-prevention, routerx-network-testing, routerx-persian-localization-qa, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-engine, routerx-protocol-interoperability, routerx-quic-engineering, routerx-release-engineering, routerx-release-regression, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-tunnel-fabric, routerx-windows-networking
- Global and system — api-and-interface-design, audit-context-building, ci-cd-and-automation, code-review-and-quality, compose-ui-testing-patterns, constraint-driven-development, coverage-analysis, debugging-and-error-recovery, debugging-strategies, differential-review, documentation-and-adrs, doubt-driven-development, e2e-testing-patterns, gha-security-review, git-workflow-and-versioning, github-actions-templates, golang-testing, graphify, incremental-implementation, modern-python, monorepo-management, mtls-configuration, pipeline-security, planning-and-task-breakdown, playwright-visual-regression, protobuf, python-testing-patterns, rust-networking, rust-testing, secure-code-review, source-driven-development, spec-driven-development, technical-writing, test-driven-development, using-agent-skills
