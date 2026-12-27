# L04 · Database recovery · before

Source baseline 1b1c46f. [Historical Linux fixture](https://github.com/devprogrmer/RouterX/actions/runs/49967997589) at 7aa8ccb is background evidence only.

| Boundary | Existing coverage | Required extension |
|---|---|---|
| Migration | Store.Migrate holds an advisory lock in one transaction | Disconnect before commit, reverse four non-unique lookup indexes, replay 002.sql and compare the catalog digest. |
| Backup | Installer creates private plaintext custom pg_dump | deploy/vault.sh seals a copy and checks integrity before publication |
| Restoration | Existing pg_restore to routerx_restored checked marker and schema | Compare decoded archive bytes, schema, marker and catalog revision |
| Credentials and timing | Existing recovery file and private issuer | Seal issuer separately, recover and compare bytes, measure two monotonic intervals |
