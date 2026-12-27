# L02 · Native dependencies · after

[Transport 52108206507](https://github.com/devprogrmer/RouterX/actions/runs/52108206507) passed at 521cbd3. Reconciled exact direct packages for four native roles. Checked two relay profiles, six logical agents and monitored services with signed inputs.

[Run 52047610631](https://github.com/devprogrmer/RouterX/actions/runs/52047610631) exposed private-file mode drift. Relay and node inputs now use 0600. [Run 52106176574](https://github.com/devprogrmer/RouterX/actions/runs/52106176574) showed an expired static relay grant during package reconciliation. The harness issues the one-minute grant at first use, then reconciles the relay before controller package work. The grant lifetime and identity checks are unchanged.

Physical fleet and real recovery remain under E04.

| Boundary | Verified change | Evidence boundary |
|---|---|---|
| Packages | Require a role-specific version map and compare installed dpkg status before activation | Disposable lock values come from runner package state and signed apt metadata. These are direct dependency pins. |
| Roles | Exercise locked control, relay, platform and node-agent playbook paths using the authenticated native archive or signed binary directory. | A single Ubuntu host emulates dedicated roles. The controller and relay used reconciliation against existing installations. No separate physical hosts. |
| Monitoring | Retain native observer and platform metrics checks | [Native monitoring](https://github.com/devprogrmer/RouterX/actions/runs/52104897686) passed at 1f34f32. Package pins, 8 panels, 12 query results and mTLS scrape recovery passed. Monitoring inputs are unchanged through 521cbd3. No Docker. |
| Fleet | Exercise signed roles with one temporarily misconfigured node | Logical nodes on a single disposable runner |

## Source-free operations kit

[Inventory 52111238577](https://github.com/devprogrmer/RouterX/actions/runs/52111238577) and independent verification passed at 0d220e7. The kit includes the bootstrap, administrator, reconciliation, vault and package staging scripts and both SQL directions. The workflow checked packaged Bash syntax, Ansible syntax, archive staging and integrity. Grafana 13.4.1 and Prometheus 2.45.3 ran on the disposable observer. The staging helper refuses an incorrect pin before publishing either package.

Inventory 52105457758 correctly rejected failed Transport. Inventory 52110275367 exposed two missing portal capture names. Inventory 52110694101 exposed the obsolete single-job benchmark assumption. Exact matching now requires all 16 captures and both successful benchmark jobs. Android 52106176661 missed the preference on two emulators. All seven migration levels passed unchanged in [Android 52108296335](https://github.com/devprogrmer/RouterX/actions/runs/52108296335).
