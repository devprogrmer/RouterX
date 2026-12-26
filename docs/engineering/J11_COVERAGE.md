# J11 · PAIR8 qualification

Baseline 37b853d. P02 requires Transport and WireGuard on one tested revision. No release, live path, player selection or J12 work.

| Boundary | Before | Qualification target |
|---|---|---|
| Families | J04 matched offers, J06 exercised IPv4 only | Signed IPv4, IPv6 and both choices on dual stack for WireGuard, QUIC DATAGRAM and TLS |
| Delivery | J06 simulated missing return and replay | Drop real UDP after authentication, prove stream independence, exclude streams for datagrams and leave recommendation empty |
| Impairments | V01 compared Rust forwarding policies, J07 used synthetic samples | Enrolled WireGuard with asymmetric loss, jitter, duplicate, reordered frames, mismatched MTU, translated source and recovery |
| Authority | J05 expiry, J06 wrong TLS leaf, J07 decision rejection | Reuse negative tests, check wrong WireGuard key and exhausted job followed by fresh admission |
| Resources | J09 and J10 checked controller teardown | Check leases, listeners, namespaces, routes, firewall and WG interfaces after each row |

## Protocol fixed before execution

PAIR8 v1 uses Ubuntu 24.04, Go 1.27.5 race build, ephemeral keys and loopback-only outer namespaces. No default route. Compare a single attempt and one bounded retry on one signed link. Repeat twice in reversed order with seeds 811 and 812. Each row warms the handshake with one byte then sends 128 numbered 128-byte requests with matching replies. Eight first replies are lost. Require 120 baseline and 128 recovered RTTs, floor 100. Include timeouts and validation in elapsed goodput and successful retry latency. Stop on any unexpected outcome. Limit each job to 12 seconds and 65536 reserved bytes including 12288 setup for measurements, 192 per measurement send and 1024 for the final compatibility frames. No production policy inference.
