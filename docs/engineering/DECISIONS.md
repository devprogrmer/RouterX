# Accepted architecture decisions

1. **Remote-only verification.** The workstation has storage constraints. Use ordinary free hosted runners for all toolchains. Keep Git and offline Graphify local. Longer feedback is acceptable. Track jobs by SHA.
2. **Constrained QUIC first.** A common handshake tests unreliable datagrams and reliable streams without designing cryptography. Separate protocol grants and endpoint checks reduce confused-deputy risk. This does not cover UDP-blocked networks. Verify TLS fallback separately.
3. **Independent Fabric.** GitHub license metadata for AminMGMT/BackPack and B3hnamR/EZTunnel reported AGPL-3.0 (license blobs 0ad25db4 and fe6b9036). Compare engine throughput and guided two-node setup as concepts only. Prefer centrally leased topology over manually paired nodes. No reference implementation imports. Verify convergence under partition.
4. **No fixed global acceleration claim.** Compare per-game routes against direct and prefer direct on inconclusive data. Preserve existing match identity over marginal score gains.
5. Issue grants from canonical Ed25519-signed catalogs. The relay trusts a separate issuer and pins the authenticated leaf digest. A lab helper supplies a synthetic application digest. OS identity verification and persistent anti-rollback state remain mandatory.
