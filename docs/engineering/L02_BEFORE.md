# L02 · Native dependencies · before

Source baseline 1b1c46f. [Historical Linux fixture](https://github.com/devprogrmer/RouterX/actions/runs/49967997589) at 7aa8ccb is background evidence only.

| Boundary | Existing coverage | Required extension |
|---|---|---|
| Packages | deploy/native.yml selected package names only | Require a role-specific version map and compare installed dpkg status before activation |
| Roles | Installer supports control, platform, relay and node-agent | Exercise locked control, relay, platform and node-agent playbook paths using the authenticated native archive or signed binary directory. |
| Monitoring | monitoring/scrape.yml pins tools and configure.yml provisions Grafana | Retain native observer and platform metrics checks |
| Fleet | F04 run 50308394962 demonstrated two pools | Exercise signed roles with one temporarily misconfigured node |
