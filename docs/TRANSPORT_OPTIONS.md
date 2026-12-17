# Transport options · RouterX 0.0.1 · decision 1

T05 assesses additional transports before adoption. None of these optional candidates is enabled by this review. The release policy still requires real endpoint interoperability, field loss and latency evidence, application isolation and maintained implementation review before adding a transport. See [existing protocols](PROTOCOL.md) and [the hosted calculation](../lab/transport_costs.py).

## Apples-to-apples packet budgets

The unit is bytes above one UDP game payload on the IP wire. Assume a steady-state packet with no IP options, IPv6 extensions, ACKs, padding, application framing, extra encryption wrapper, retransmission, handshake, coalescing or link-layer header. Use the same family inside and out. These are modeled examples under specified assumptions. They do not measure throughput, latency, CPU or traffic under loss.

| Profile | IPv4 bytes | IPv6 bytes | Assumptions |
|---|---:|---:|---|
| QUIC DATAGRAM reference | 56 | 76 | IP 20/40, UDP 8, short header 1 + 8-byte connection ID + 2-byte packet number, tag 16, final DATAGRAM type 1 without length |
| HTTP/3 CONNECT-UDP | 58 | 78 | Reference plus one-byte quarter stream ID and zero context in one byte |
| HTTP/3 CONNECT-IP | 86 | 126 | Same HTTP fields plus complete inner IP and UDP headers |
| GRE | 52 | 92 | Outer IP plus basic four-byte GRE and inner IP/UDP, no optional checksum |
| IPv4 in IPv4 | 48 | outside this profile | Outer IPv4 and inner IPv4/UDP |
| DTLS 1.3 | 48 | 68 | IP/UDP plus one header octet, two sequence octets, no CID or length, one inner content type and 16-byte tag |

The [QUIC short header](https://www.rfc-editor.org/rfc/rfc9000.html#section-17.3), [DATAGRAM format](https://www.rfc-editor.org/rfc/rfc9221.html#section-4), [HTTP datagram mapping](https://www.rfc-editor.org/rfc/rfc9297.html#section-2.1) and [DTLS record format](https://www.rfc-editor.org/rfc/rfc9147.html#section-4) define the modeled fields. A 1,150-byte game payload leaves just four bytes below 1,280 with the CONNECT-IP example. An eight-byte quarter stream ID adds seven more bytes and exceeds that budget by three. Require measured path limits and encapsulation-specific payload ceilings before activation. Unprotected GRE and IP-in-IP figures exclude any required secure underlay and cannot justify switching on their own.

## Eligibility and failure decisions

| Candidate | Isolation and compatibility | Failure behavior and decision |
|---|---|---|
| [CONNECT-UDP](https://www.rfc-editor.org/rfc/rfc9298.html) | A reviewed HTTP/3 proxy must pin each stream to one authorized game socket and reject arbitrary targets, redirects and resolution changes. Requires Extended CONNECT and datagram support at both peers. | UDP blockage also affects HTTP/3. Reject absent settings, unknown contexts and proxy refusal. Ordered capsule transport changes loss behavior and cannot replace realtime datagrams silently. Defer until a compatible approved proxy shows a measured path benefit over direct QUIC. |
| [CONNECT-IP](https://www.rfc-editor.org/rfc/rfc9484.html) | IP packets and routes increase the permitted traffic surface. Consider only for an isolated managed link with exact source, destination, port and protocol filters at both ends. No default route or device-wide client mode. | Reject broader prefixes, unsupported fragments, source spoofing and stale assignments. Withdraw routes on loss of authorization. Defer pending a concrete need and isolation and MTU evidence. |
| [GRE](https://www.rfc-editor.org/rfc/rfc2784.txt) | Protocol 47 needs provider support and restricted endpoints. Basic GRE does not supply origin authentication, confidentiality or replay defense. Only consider inside a mutually authenticated private fabric boundary. | Intermediary filtering and nested overhead can break reachability. Reject public client use. Defer managed use until a non-IP payload requirement and measured gain justify the extra encapsulation. |
| [IPv4 in IPv4](https://www.rfc-editor.org/rfc/rfc2003.txt) | Protocol 4 carries the inner IP packet. Require private authenticated peers, exact prefixes and independent egress checks. No standalone security or port-based NAT contract. | Black holes from filtering, MTU and recursive routes must cause link withdrawal. Reject public client use and defer private adoption while signed WireGuard links meet this role. |
| [DTLS 1.3](https://www.rfc-editor.org/rfc/rfc9147.html) | A credible independent UDP candidate for T02. Require verified peer identity, signed binding, explicit replay protection, enrollment-compatible key handling, rate limits and supported client libraries. | Packet loss, reordering and NAT rebinding still require application handling and congestion control. Evaluate libraries and test key update, address changes, loss bursts and replay before adoption. No claim of implementation under T02. |

Revisit on measured compatibility gaps, materially better controlled route quality or a new provider requirement. Reject any fallback that changes the active game socket, egress identity or approved scope. Preserve T01 through T04 and the independent PMTU work under C02.
