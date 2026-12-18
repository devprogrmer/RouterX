# Native game datagrams

The `dtls13-datagram/1` profile carries a single authorized UDP flow without QUIC. Its purpose is to retain datagram boundaries when a path can carry standard DTLS 1.3 traffic. It is an opt-in implementation under qualification. No production transport should be advertised without a compatible client and provisioned relay. Automatic selection and recovery policy belong to T04.

## Admission

1. The authenticated game admission request on `POST /v1/admission` must select `dtls`, offer the exact profile and supply minimum version 1. The server checks device, subscription and capacity under the existing account lock. An explicit offer grants no access by itself.
2. The signed catalog chooses the game, region, application, traffic category and endpoint. The Go issuer signs a version 1 game proof containing the client leaf digest, mode, destination and expiry. The preassigned relay retrieves the same proof through mutual TLS on `GET /v1/relay-grant`. Legacy UDP mode is for QUIC only. Managed Android requests remain restricted to their existing protocol.
3. The host supplies one connected UDP socket per admitted peer, a locally protected leaf and key, and the opposite role’s trust anchor. The client also supplies the expected relay name and its classified private loopback pair. A loopback address alone cannot establish process identity. Windows and Android dispatch must enforce classification before enabling this profile.
4. [dimpl](https://docs.rs/dimpl/0.9.0/dimpl/) implements the DTLS handshake and record layer. Use DTLS 1.3 only, no early data, PSKs or version fallback. [rustls server verification](https://docs.rs/rustls/latest/rustls/client/struct.WebPkiServerVerifier.html) and [client verification](https://docs.rs/rustls/latest/rustls/server/struct.WebPkiClientVerifier.html) enforce separate trust roots, validity, usage and server identity. The current profile expects P-256 leaves signed directly by their configured roots. Reject any client whose leaf hash differs from the signed policy.
5. The relay uses only the statically configured game socket after matching the signed destination and verified client. No message can set a target. Both endpoints require the completed handshake and verified peer before releasing data.

## Framing and resource bounds

Each application record contains the 32-byte SHA-256 digest of the complete signed proof, an unsigned 64-bit big-endian sequence number, then 0–1150 game bytes. Each direction starts at zero and maintains a 128-position replay window. Never reuse an association after a fatal transport error. A new mapped port requires a fresh authenticated association. Retain the original signed deadline. A new mapping can disrupt an active match, so a connection manager must not silently switch paths.

The outer UDP payload is capped at 1232 bytes. The fixed 40-byte prefix costs 3.48% of a 1150-byte game payload before DTLS, UDP and IP headers. The transport drops oversize input, has an eight-second handshake budget and retires an idle association after 30 seconds. An idle transition is not transparent recovery. Callers must bound concurrent handshakes and enforce congestion and session policy. Cancel the association when the owner withdraws authorization.

Use fixed counters for authenticated connections, submitted and delivered frames, oversize drops, repeated application sequences and policy denials. Records rejected by the DTLS engine before application decoding do not appear in the sequence counter. No player or address labels. Failure of any eligibility or identity check must not trigger an automatic downgrade.

## Hosted qualification and rollback

The Linux engineering artifact contains the single-association `routerx-dtls-relay` worker and its checksums. Run it unprivileged under a supervisor with an absolute, private `CREDENTIALS_DIRECTORY`. The directory holds owner-only files named `bind` and `peer` (fixed local and remote socket addresses), `authority.pub` (raw Ed25519 public key), `game.grant`, `leaf.der`, `key.der` (PKCS #8) and `trust.der`. The worker derives the origin from the verified grant. Terminate it with SIGTERM on withdrawal. The supervisor must never restart an expired assignment. The independent binary remains outside automatic deployment.

The Transport workflow uses ephemeral, role-separated credentials, a Go catalog issuer, Rust peers, duplicate and cross-session ciphertext checks, and an isolated source NAT fixture. The two rounds use distinct translated ports and the same signed proof. Their timing includes the handshake and 32 maximum-size exchanges. This is a functional measurement on a shared runner, unsuitable for regional latency or throughput promises. Verify behavior on authorized devices and networks separately.

To disable eligibility, withdraw the DTLS catalog assignment and revoke the session. Do not reinterpret a DTLS grant as an existing UDP grant. Remove the independent adapter from the distribution if compatibility or dependency qualification fails. Keep the release blocked until distribution notices, client policy and release gates are satisfied.
