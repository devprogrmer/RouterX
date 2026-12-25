# V04 compatibility qualification

## Before and after

The starting point is 1e82c9d. V01–V03 are retained. The new fixtures change no production transport, eligibility, OS service or UI. A supported offer restricts authorization. It never grants a seat or a destination.

| Boundary | Before | Added in V04 |
| --- | --- | --- |
| Game profiles | T01 at 81d4d51, Android 50113553587 and Transport 50113553461. TestVersionFence derives tokens from Profile. T02 added explicit DTLS. | lab/v04_profiles_test.go uses literal tokens from PROTOCOL.md against the original and current Go decision functions. Six modes × sixteen offers plus 24 Fabric combinations per generation. Hosted result pending. |
| Independent stream peer | tests/forwarding.rs uses the Rust connector for both families. | lab/v04_peer.py uses Python/OpenSSL with ephemeral lab PKI, a Go grant, the built Rust relay and a TCP listener. Check both directions before and after denied connections. Hosted result pending. |
| Visual | QUALIFICATION.md records inventory and PNG structure only. | Owner approved temporary engineering references desktop 17852032291, Android 17851292870 and portal 17848974616. Pixel comparisons pending. No U07, premium design or M6D approval. |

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
