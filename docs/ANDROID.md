# Android game routing

RouterX uses a foreground VpnService, Kotlin and Compose for the application, and Rust with JNI for the protected QUIC socket and TUN file descriptor. The service is private to the application. No full-device default route is requested.

## Connection lifecycle

1. The native verifier checks the signed mobile profile, expiry, catalog key, grant, device certificate digest, transport and canonical game socket. Android checks the installed package name, one signing certificate, enabled state and UID isolation. These checks repeat before establishing the interface and during the session.
2. After system consent, the service protects a UDP socket before QUIC connection setup. It adds only the approved application to the interface and one host route. The opposite IP family remains outside the tunnel. There is no wildcard port, address range or DNS proxy.
3. Each valid UDP source port can occupy one of four slots for the single approved destination. An invalid packet cannot claim a slot. Before opening TUN the client establishes four authenticated QUIC connections over one protected socket. The three extra handshakes share a six-second startup deadline. Each slot has a distinct socket at the egress. Idle connections can close. As long as another slot survives, a closed slot can be reopened on demand. A reopening slot holds at most the initial payload for 500 ms and drops further packets during that handshake. The client never duplicates one game packet across slots. A fifth simultaneous socket is dropped without replacing an active flow. IPv4 uses the shared packet adapter. IPv6 requires a complete UDP packet with matching addresses, lengths, ports, hop limit and checksum. Fragments, extension headers and mismatched tuples are dropped. The signed destination alone receives game payloads.
4. A network change or manual path refresh requests a new protected socket on the existing QUIC endpoint. The app waits for return traffic before confirming the new path. Successful socket replacement alone does not demonstrate that a match survived.
5. Disconnect, platform revocation, expired permission or withdrawal of the signed profile stop forwarding. The native thread closes its owned descriptor. The app clears connection metrics. Production signing, catalog trust provisioning, secure device key storage and physical background lifecycle testing remain release requirements.

## Measurements and preferences

Relay RTT, variation and QUIC loss describe the first assigned live slot, or the first connected slot before traffic. They can change source after a connection closes. The aggregate packet counters describe forwarded game datagrams and replies written back to the interface. An asymmetric game protocol can legitimately have different counts. Do not infer packet loss from their difference.

The connection details view reports QUIC loss from transport counters and absolute change between RTT samples when the sent count advances. A missing observation appears as a dash. The prior sample resets after socket replacement. The light theme and slower statistics refresh are local display preferences. The five-second display interval reduces telemetry updates without changing the packet path or grant checks. Pre-authentication reserves up to four relay slots per device. Its effects on connection setup, data cost and battery life require measurement.

## Limits to test before field use

A single signed profile targets one IPv4 or IPv6 destination, one destination port and up to four local UDP source ports. The outer relay can use a different address family. The IPv6 interface MTU is 1280 bytes. The current QUIC payload bound remains 1150 bytes for both families. Larger datagrams are dropped. TCP, multiple destinations, extension headers and fragmentation are unsupported in the mobile adapter. Other traffic to the selected host can be dropped because host routes do not distinguish ports. The service does not hide these limitations by adding a default route.

The hosted workflow uses disposable Android packages, private emulator profile data, two isolated test origins and an actual native relay. The controlled origin waits for all four payloads per round and returns them in reverse arrival order. The probe verifies each reply on its original socket and requires a distinct stable origin mapping per socket across endpoint replacement. Verify production app signatures, physical Wi-Fi and cellular changes, OEM power behavior, handshake delays, simultaneous sessions and real game traffic separately. A device accepting one debug profile does not establish support for other games.
## Disconnect verification

The native adapter releases the interface before it asks the protected QUIC endpoint to close. It allows up to one second for transmission. The hosted authenticated relay must release four UDP sockets before the second session and four more after the profile is withdrawn. A missing close frame during an actual network outage may require remote idle timeout. Only an application close with code zero and the exact RouterX disconnect reason is classified as an orderly shutdown.
