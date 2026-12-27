# W06 Native maintenance

**[Final hosted audit at 99cd5ea](NATIVE_INVENTORY_AUDIT.md#final-evidence-at-99cd5ea) · Partial.** Desktop 52186517435 completed both repairs in 2509 and 2493 ms and reached installed IPC at 7031 ms. The previously unobserved revoked rollback now proves original exit, replacement and continued denial before restart. The worker and installer wait limits preserve failure evidence. Neither intermittent symptom has a proven cause. E01 and E02 remain mandatory.

**Earlier reconciliation at f6ff7c1.** The December 24 entries below predate [P02](P02_COVERAGE.md) and SEC-2 resolution. Both are now qualified. E01 and E02 remain open. See the [joint audit](NATIVE_INVENTORY_AUDIT.md) for the later MSI repair regression.

The earlier single repair verified the resulting installation. At f6ff7c1 the [two-cycle fixture](../../desktop/qualify-msi.ps1) also checks each original handle, replacement PID and restored pair. [Attempt two](https://github.com/devprogrmer/RouterX/actions/runs/52175304075/attempts/2) passed at 2520 and 2470 ms. Both workers exited by MSI return. Startup reached native IPC at 6590 ms. Duplicate UI artifacts disqualified this run for candidate assembly. The earlier startup stall and historical 1921 service-stop failure remain separate unexplained observations.

**Partial, 24 December 2026.** Hosted qualification passed for the scope below. Official package trust, real kernel changes and physical recovery remain open. No signed release is available.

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

## What changed

The [operator procedure](../WINDOWS_UPDATES.md) covers release preparation, authorization, reboot handling and recovery. The shared NSIS payload contains no driver. The Native package adds a separate driver set and an independently authorized release record. MSI remains a Standard migration lab. Wintun and WireGuardNT suitability is recorded in the same procedure.

| Requirement | Implementation | Evidence boundary |
|---|---|---|
| Same-revision inventory | [Assembly](../../desktop/pack-native.ps1) and [policy](../../desktop/native-package.ps1) require setup, final app, service, INF, SYS and CAT. The manifest also pins the installed uninstaller. | The Desktop job builds both payloads from one checkout, independently extracts the app and service, checks their Standard digests and keeps the unsigned sidecar on the runner. |
| Authorization | [Signed messages](../../desktop/update-policy.ps1) distinguish Native and Standard. Separate update and recovery keys, expiry, sequence floor, version, revision and x64 driver ABI constrain authorization. Read locks cover the files. | Synthetic metadata is distinct from Windows publisher trust. Approved Authenticode, embedded kernel signature and catalog membership success require E01. |
| Installation and repair | [Operator](../../windows/driver/maintenance/native.ps1) and [Windows adapter](../../windows/driver/maintenance/windows.ps1) require an elevated x64 host, exclusive access, an idle service and known ownership. NewDev handles primitive packages. SCM orders the demand-start dependency. | Hosted NewDev declarations compile. No API installs a driver on CI. Production service still checks the exact running image and signed route under [W01](W01_CHECKLIST.md). |
| Upgrade and downgrade | [Journal](../../windows/driver/maintenance/journal.ps1) binds both release identities. It requires increasing version and sequence, retains a floor after removal and rejects a different release at the same sequence. | Distinct modeled driver releases exercise transfer of ownership. The real NSIS predecessor predates Native. A signed Native-to-Native transition remains an E01/E02 check. |
| Rollback and recovery | Flush the journal before mutation, verify the prior state on failure, fence the current boot around NewDev, resume a confirmed restart or roll back an interruption. Preserve the journal on unresolved failures. | A child process exits after writing the pending removal. Recovery reads the on-disk state. The boot identifier and driver changes are simulated. No power-loss durability or elapsed recovery guarantee is inferred. |
| Removal and isolation | [NSIS guards](../../desktop/src-tauri/hooks.nsh) require coordinated maintenance while managed. Check DriverStore hashes, SCM paths, app and uninstaller ownership, Standard gates and Native redirect objects. | Dynamic objects must be gone before mutation. Unknown objects block work. The [W02 matrix](W02_COVERAGE.md) remains the evidence for traffic isolation. Live unloading and driver-store deletion await E02. |
| Identity and preferences | Compare a profile digest across transitions. Keep trust files and the revocation marker in place. Check startup opt-in independently of service autostart. | No production identity or TPM was used. Hosted tests cover synthetic settings and the Windows startup preference. Interactive WebView profile persistence remains a physical check. |

## Hosted evidence

**Final Desktop evidence** · [7d5e09f64aaadeb5d02ec85758b1093e77eeba15, run 51606918452, job 159509234808](https://github.com/devprogrmer/RouterX/actions/runs/51606918452/job/159509234808) passed in 14 minutes 40 seconds. This is the duration of the entire job.

- [Package tests](../../desktop/qualify-native.ps1) accepted the matching synthetic roles and refused wrong role, stale or revoked metadata, altered fields, wrong profile or driver version, unsigned publisher evidence and mutated INF bytes. The [Standard suite](../../desktop/qualify.ps1) separately verified all nine NSIS entries, the real interrupted update, damaged-backup and replay refusal, three rollback cycles, installed controls, tray, MSI migration, revocation and driver-free removal.
- [Installed Native coordinator](../../desktop/installed-native.ps1) restored both actual pinned predecessor images and the enrolled identity after injected failure. After MSI revocation it installed real NSIS, rejected direct setup and uninstall with exit 74 and unchanged PID and hashes, repaired the missing service image while retaining startup opt-in and removed the app and service. The original software CNG identity and revocation survived. Routing, DNS and adapters matched the baseline. The fixture used BFE to exercise dependency registration on a disposable service. All driver operations were simulated.
- [Driver 51604253518](https://github.com/devprogrmer/RouterX/actions/runs/51604253518) covers the unchanged driver and journal sources at ba6116f. [Windows 51544674984](https://github.com/devprogrmer/RouterX/actions/runs/51544674984) remains the service baseline at fce42df. A future release needs matching signed-candidate evidence.

### Failure and revision history

- [a84099c Desktop 51601635327](https://github.com/devprogrmer/RouterX/actions/runs/51601635327/job/159491595171) passed same-revision packaging, negative trust checks and the modified MSI case. The run failed because the interruption fixture still searched upgrade.ps1 for the extracted verification call. The breakpoint now targets maintenance-common.ps1 and still requires child exit 73.
- [34c5f0d driver 51602286936](https://github.com/devprogrmer/RouterX/actions/runs/51602286936/job/159493743422) passed the initial journal exercise. [Register 51602286865](https://github.com/devprogrmer/RouterX/actions/runs/51602286865) passed.
- [ba6116ffc9f0b23cefa4c3b148473e3b384df1bb driver 51604253518](https://github.com/devprogrmer/RouterX/actions/runs/51604253518/job/159500310406) passed driver compilation, WFP and isolation fixtures, INF and CAT generation and the [maintenance suite](../../windows/driver/maintenance/qualify.ps1). The 19-second maintenance step covered the real protected directory and clean inventory, simulated failed first copy, wrong ownership, repair, failed upgrade, reboot fencing, interrupted removal, version downgrade and reinstall. The step duration includes fixture setup and assertions.
- [Source assurance 51604253469](https://github.com/devprogrmer/RouterX/actions/runs/51604253469) failed SEC-2 at ba6116f. The Desktop lockfile still includes chrono 0.4.46, glib 0.18.5 and proc-macro-error 1.0.4. No dependency or scanner rule changed.
- [ba6116f Desktop 51604253377](https://github.com/devprogrmer/RouterX/actions/runs/51604253377/job/159500310797) restored the pinned predecessor after a forced post-install failure, passed the interrupted Standard update and all three digest rollback cycles, then failed the direct NSIS exit check. The failing loop did not distinguish setup from uninstall. [Register 51604253486](https://github.com/devprogrmer/RouterX/actions/runs/51604253486) passed.
- [7d5e09f](https://github.com/devprogrmer/RouterX/commit/7d5e09f64aaadeb5d02ec85758b1093e77eeba15) requires a dedicated hook refusal code, unchanged service PID, app, service and uninstaller digests. The negative uninstall probe uses the [NSIS in-place option](https://nsis.sourceforge.io/Docs/Chapter3.html) to observe the uninstaller directly. Normal removal retains its standard invocation.
- [Register 51606918363](https://github.com/devprogrmer/RouterX/actions/runs/51606918363/job/159511592246) passed on unchanged attempt 2 after GitHub returned HTTP 502 for historical job inventory. [Source assurance 51606918578](https://github.com/devprogrmer/RouterX/actions/runs/51606918578) confirmed the same three SEC-2 entries. Only the Desktop hook and its hosted probe changed after ba6116f, so the driver evidence remains attached to ba6116f. No new Windows service run is claimed.

## Remaining gates and sequencing

W06 stays partial. The December 24 snapshot had 85 engineering tasks and eight external gates. See the [register](REMAINING_WORK.md) for current counts. X02 and the P02 transition have since passed. No W06 success entry or receipt.

- E01 requires protected signing, applicable Microsoft submission and actual publisher and kernel-policy acceptance for the exact release and recovery bundles.
- E02 requires authorized physical Windows 10 and 11 sessions. Qualify boot dependency ordering, fresh install, two genuine signed versions, failed setup, pending restart, interrupted upgrade, user settings, real game and anti-cheat compatibility, forwarding and complete removal under normal OS safeguards.
- Keep independent review and release approval separate. No distribution, paid service or production operation took place.

## Governance

W06 Verify passed at 7d5e09f for 37 selected skills. This is structural evidence only. Both Desktop failures remain in the register. E01 and E02 remain open. P02 has since passed.

[Register 51609709341](https://github.com/devprogrmer/RouterX/actions/runs/51609709341/job/159518679769) reconciled the five W06 failure and partial entries at 896a3aa. Review remains unconfirmed because the push had no PR context.

Single-agent review, free standard hosted runners, offline Graphify and direct inspection. The local matrix covers 456 files and 43 supplemental entries. CheckPlan initially passed with 35 selected skills and then 37 for NSIS hook work. Official Tauri and Microsoft documentation supplied the packaging references. No Context7 connector was available. No OTA plugin, external installation, local tests or third-party skill scripts were used. Tests traveled with changes instead of separate deliberately failing pushes.

Graphify could not parse control/internal/platform/001.sql or 002.sql without tree_sitter_sql. Retry offline when an approved parser is available. The package, image, signing, interruption and maintenance entry scripts can yield no symbols. Inspect those paths and NSIS hooks directly. Verified graph definitions for Open-NativePackage, Invoke-NativeChange and Sync-NativeHost against their source and callers.

Applied skills include routerx-anti-cheat-compatibility, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-cross-platform-testing, routerx-disaster-recovery, routerx-graphify, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-release-engineering, routerx-release-regression, routerx-secure-update, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, routerx-windows-driver-security, routerx-windows-networking, ci-cd-and-automation, code-review-and-quality, debugging-and-error-recovery, debugging-strategies, disaster-recovery, documentation-and-adrs, e2e-testing-patterns, github-actions-templates, git-workflow-and-versioning, incremental-implementation, security-and-hardening, source-driven-development, tauri-app-builder, tauri-app-updater, tauri-build, test-driven-development, using-agent-skills, graphify.
