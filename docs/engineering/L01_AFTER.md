# L01 · Protected bootstrap · after

[Transport 52108206507](https://github.com/devprogrmer/RouterX/actions/runs/52108206507) passed at 521cbd3. Rejected an invalid CA pin, duplicate administrator and conflicting ProtectSystem drop-in. All four roles passed effective privilege checks.

[Run 52104390875](https://github.com/devprogrmer/RouterX/actions/runs/52104390875) stopped at preactivation. [Run 52106176574](https://github.com/devprogrmer/RouterX/actions/runs/52106176574) confirmed that systemd reported passing effective settings despite a weaker declaration. The installer now checks the unit and drop-ins alongside the merged policy. TestDeclaredUnitPolicy covers eight conflicting declarations and accepts an environment-only override. The hosted override left no active service or current link.

Physical fleet and real recovery remain under E04.

| Boundary | Verified change | Evidence boundary |
|---|---|---|
| Trust and TLS | Validate two CA pins, server purpose, hostname, certificate lifetime and key match. Publish root-owned staged files only after nftables validation. | The invalid CA pin left neither an installed directory nor firewall state. |
| Administrator | Generate a private initial password with deploy/administrator.sh, reject a second initialization and exercise the native exclusive recovery path. | No real operator account or public handoff. |
| Ingress | Use a loopback-only bind. Require an isolated controller-port drop rule on non-loopback input before staging completes. | No public listener or physical firewall test. |
| Privilege and lifecycle | Validate mode and owner. Inspect systemd's merged user and sandbox settings before activation. Reject a less restrictive drop-in and check effective UID after startup. | Node certificate renewal and platform issuer retirement are exercised separately. No public trust distribution, firewall persistence across reboot or physical rotation claim. |
