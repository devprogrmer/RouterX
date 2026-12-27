# L03 · Installer lifecycle · before

Source baseline 1b1c46f. [Historical Linux fixture](https://github.com/devprogrmer/RouterX/actions/runs/49967997589) at 7aa8ccb is background evidence only.

| Boundary | Existing coverage | Required extension |
|---|---|---|
| Integrity | Installer validates signed revision and bounded role files | Preserve invalid signature and altered bundle cases, add relay dry run |
| Recovery | Controller interruption and rollback plus platform failed activation | Repair stopped relay, platform and node services. Reject a signed failing node upgrade and require restoration of its prior binary and route. |
| Repeatability | Existing PID and Ansible change-count checks | Assert dynamic UID, no new privileges and strict filesystem protection for all services |
| Removal | Existing uninstall retains keys and history | Repeat uninstall and check current link, service unit and active state |
| Diagnostics | Installer emits errors and recovery status | Require mode 0600 for the node failure log, check rollback events and reject the presence of the wire key. |
| Dry-run changes | Verified bundles produced a generic success line | Show only fixed revision and unit action labels and verify fresh and unchanged plans without a mutation |
