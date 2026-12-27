# L04 · Database recovery · after

[Transport 52108206507](https://github.com/devprogrmer/RouterX/actions/runs/52108206507) passed at 521cbd3. Recovered the encrypted database and issuer in 762 ms. Interrupted reversal, four-index rollback and replay took 347 ms with the catalog digest and marker intact.

The isolated restore used a fresh database on the hosted cluster. The fixture refused a truncated encrypted archive before publication, compared the decrypted bytes and issuer, then checked schema version 1, catalog revision 41 and marker 73. The reported intervals cover only the fixture operations.

Physical fleet and real recovery remain under E04.

| Boundary | Verified change | Evidence boundary |
|---|---|---|
| Migration | Disconnect before commit, reverse four non-unique lookup indexes, replay 002.sql and compare the catalog digest. | Scoped additive rollback. No destructive downgrade of user data or schema version fence. |
| Backup | deploy/vault.sh seals a copy and checks integrity before publication | Original installer dump remains plaintext |
| Restoration | Compare decoded archive bytes, schema, marker and catalog revision | Isolated database on same hosted cluster |
| Credentials and timing | Seal issuer separately, recover and compare bytes, measure two monotonic intervals | No live disaster recovery or physical RTO claim |
