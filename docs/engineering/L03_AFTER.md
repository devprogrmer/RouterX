# L03 · Installer lifecycle · after

[Transport 52108206507](https://github.com/devprogrmer/RouterX/actions/runs/52108206507) passed at 521cbd3. Exercised dry runs, repair, interruption, rollback and removal. A failed signed node upgrade restored its previous image and authorized route.

The controller test interrupted activation after switching versions. The fleet test interrupted rollback. The node test required both recovery messages, a private log without the wire key, the previous version and a working route. Across 30 native plans the fixture reported a median of 114.1732 ms and p95 of 114.3663 ms with zero provider calls.

Physical fleet and real recovery remain under E04.

| Boundary | Verified change | Evidence boundary |
|---|---|---|
| Integrity | Preserve invalid signature and altered bundle cases, add relay dry run | No activation during dry run |
| Recovery | Repair stopped relay, platform and node services. Reject a signed failing node upgrade and require restoration of its prior binary and route. | Separate killed controller and interrupted relay rollback fixtures. |
| Repeatability | Assert dynamic UID, no new privileges and strict filesystem protection for all services | Use noninteractive repair with closed stdin |
| Removal | Repeat uninstall and check current link, service unit and active state | Retain private data by design |
| Diagnostics | Require mode 0600 for the node failure log, check rollback events and reject the presence of the wire key. | New diagnostics include fixed roles and bounded outcomes. |
| Dry-run changes | Show only fixed revision and unit action labels and verify fresh and unchanged plans without a mutation | Dry run does not attempt live reconciliation or repair |
