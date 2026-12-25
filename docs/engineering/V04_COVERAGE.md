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
