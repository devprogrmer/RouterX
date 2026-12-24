# W06 Native maintenance

Baseline [8e71f58](https://github.com/devprogrmer/RouterX/commit/8e71f58).
[PLAN-DRIVER §3](../../tasks/windows-driver-001.md) and [WIN5](../../tasks/acceptance-map.md) govern.
V denotes verified within the named boundary, E awaits evidence, M means missing at audit and B denotes an external gate.

| Requirement | Baseline | Evidence and gap |
|---|---|---|
| Driver build and compatibility | V | [4b388c0](https://github.com/devprogrmer/RouterX/actions/runs/51544211985) built the primitive INF, SYS and unsigned CAT. W01 checks DriverStore location, version 0.0.1.1 and embedded trust. No combined Native admission. |
| Standard and predecessor | V | [fce42df](https://github.com/devprogrmer/RouterX/actions/runs/51544675004) ran desktop/qualify.ps1 with pinned 7826f00, independent inventory, rollback and installed controls. [Windows](https://github.com/devprogrmer/RouterX/actions/runs/51544674984) passed. Keep the existing NSIS and MSI fixtures. |
| Identity and migration | V for Standard | [165d53c](https://github.com/devprogrmer/RouterX/actions/runs/50922261825) covered MSI, local revocation and reinstall. The earlier client predates Native. Never relabel that binary as Native. |
| Native package and trust | M | Bind NSIS, final images and exact driver set to revision, profile, channel, release role, sequence, expiry and independent publisher policy. Reject mixed packages before mutation. |
| Native maintenance | M | Explicit install, upgrade, repair, removal and interrupted recovery. Require idle service, owned driver and clean filters. Preserve settings, trust and revocation. Distinguish reboot from completion. |
| Signing and machines | B | E01 approved signing, E02 physical Windows 10/11 and P02 evidence transition remain open. No promotion. |

[Source assurance](https://github.com/devprogrmer/RouterX/actions/runs/51544675027) failed the dependency advisory gate at fce42df.
