# J06 · PAIR3

## Audit at 0cca7d5

| Boundary | Before | Added for hosted verification |
|---|---|---|
| Identity and permission | J04 Transport 50928423225 accepted ordered WireGuard inventory. J05 Transport 51923327650 bound live Sync sessions and enrolled keys to a signed edge without packet delivery. | Reuse both sessions, publication, role checks and debit path. Only explicit offers for the exact QUIC datagram or TLS stream contract qualify. Ordinary workers still advertise WireGuard only. |
| Carriers | T01 Transport 50113553461 covered profiles. WireGuard 51825677364 covered separate kernel churn fixtures. Neither compared enrolled payloads across three carriers. | Native WireGuard with signed keys and /32 overlays, QUIC v1 DATAGRAM with streams disabled, TLS 1.3 fixed frames. TLS peers verify CA, name on initiator and exact enrolled opposite leaf. |
| Accounting | No PAIR3 receiver. | Four 128-byte frames each way. Check job, sender, sequence and contents. Count a repeated final reverse sample once. Distinguish no handshake, return timeout and partial delivery. |
| Lifecycle | J05 released authorization state. | Compare route tables, interfaces, namespace list and listening sockets against baseline and check controller slot count after each case. Kill an enrolled Sync process and stop the controller independently. |

## Boundaries

Only the pair3-tagged hosted test opens adapter sockets. The fixture has loopback and two documentation addresses, no external interface or default route. A 16 KiB setup reservation includes the WireGuard warm-up. Synthetic frames each debit the shared job before send. The cap accounts for reserved setup and application bytes, not measured link overhead. Two directions of payload use one authorized initiating role. The partial case replaces a frame with a duplicate and the timeout case withholds replies. These are controlled faults, not loss-rate estimates. No path ranking, MTU search, suitability or J07 claim.

quic-go v0.66.0 is a test-only MIT dependency pinned by module checksum. The existing Rust client is unchanged. No extra production listener, lease or capability advertisement. Graphify has pending parser errors for platform SQL 001 and 002. Enrollment and head definitions checked directly. Retry parsing when available.

## Evidence

CheckPlan passed for 89 of 456. Hosted results and Verify pending.
