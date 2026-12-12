# Progress
- M0 discovery. Empty remote, main unborn, Actions enabled. Found 168 general SKILL.md entries, 20 project skills and Graphify launcher outside PATH. No local toolchain provisioning.
- M0 specification, traceability and ADRs recorded. M1A signed endpoint and peer binding under remote verification.
- M1A initial grant checks passed. Added relay, QUIC connector, bounded UDP and half-close aware TCP path. Not yet packet tested.
- Added lab/ and tests/forwarding.rs with ephemeral roots and separate network namespace for relay.
- Added redundant grant and shared UDP socket for one signed flow per relay. This dependency of Fabric and MatchShield precedes full node automation so socket continuity can be tested independently.
- Pinned the AWS-LC dependency graph. Expanded lab to two client legs and separate game link with controlled outage and restoration.
- Added control/internal/catalog policy verifier and lab-only issuer. Cross-language authorization before adding live enrollment.
- Added Fabric lease validator, graph safety tests, plan diff and proposed v1 RPC. No node-side state changes yet.
- Added control and single-pass agent binaries for signed assignment delivery. Sync authorization binds the authenticated certificate SPKI. Atomic Linux generation persistence uses private directory lock and fsync.
