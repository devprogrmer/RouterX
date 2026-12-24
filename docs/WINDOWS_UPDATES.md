# Windows release and recovery policy

Windows distribution is on hold. The driver-free 0.0.1 exercise uses disposable GitHub-hosted Windows machines. There is no public update feed. Do not deploy the engineering package or trust its test keys.

## Maintenance boundary

Use elevated x64 PowerShell 7.2 or later, close the desktop and games, and keep both NSIS packages in an administrator-controlled local directory outside the installation. Protect the script, parent directories, signed release records and independent policy against replacement. Retain the matching predecessor until the upgrade is verified.

The operator supplies Current and Candidate hashtables and an independently authenticated Trust hashtable. Migrate old digest-only records before running maintenance. The protected policy chooses the channel, minimum permitted sequence, verification keys and approved Windows publishers. Never accept a policy from an installer or its download location.

The service remains responsible for admission. The webview receives no installer, shell or signing capabilities. A failed upgrade remains a failure even when restoration succeeds. Stop rollout if restoration cannot be verified.

## Distribution decision

| Channel | Evidence and decision |
|---|---|
| NSIS | Current Tauri target. Its per-machine hooks install, pause and remove the automatic service. Retain the tested operator path. Untrusted engineering builds stay on disposable runners. |
| MSI | The [Windows migration job](https://github.com/devprogrmer/RouterX/actions/runs/50868340486/job/157008301553) passed with two real lab packages and native Windows Installer service actions. Production migration remains on hold. [Tauri’s WiX target](https://v2.tauri.app/distribute/windows-installer/) remains separate from the configured NSIS release. Do not install both formats side by side. |
| Store EXE or MSI | [Microsoft requires publisher signing](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/code-signing-options) for these installers. The existing unsigned NSIS bundle cannot use this path. No certificate purchase is authorized. |
| Store MSIX | Store signing follows certification. The lab uses a synthetic identity and packages the real x64 files without installing them. [Packaged services](https://learn.microsoft.com/en-us/windows/msix/packaging-tool/convert-an-installer-with-services) need Windows 10 version 2004 or later and administrator installation. The LocalSystem service needs both [restricted service capabilities](https://learn.microsoft.com/en-us/windows/apps/package-and-deploy/app-capability-declarations) in addition to desktop full trust. Microsoft says approval is uncommon. No approval, reserved Store identity or package runtime evidence exists. |

The Store experiment checks what the SDK can package. It does not migrate the service. The installer helper expects Program Files under RouterX and a writable sibling state directory. An MSIX conversion must separate protected mutable state from immutable package files, preserve service ACLs and device identity, and test upgrade, removal and rollback through package management. Do not run NSIS maintenance against an MSIX install or treat a change to the service account as a packaging-only edit.

### Hosted MSI migration

Run the following batches in order in one Desktop job. They share the original enrollment, extracted images and package digests. Only the last batch revokes the device.

| Batch | Required observations | Entry point |
|---|---|---|
| Package and migration | Compare both NSIS payloads, refuse changed MSI bytes before execution and hold the verified file open during setup. Reject overlap. Recover from process loss between formats, then migrate. | [MSI qualification](../desktop/qualify-msi.ps1) |
| Maintenance and recovery | Roll back a failed upgrade, upgrade successfully, reject downgrade, repair a missing image and verify the service restart policy. Check identity, route consent and network state before returning to NSIS. | [Service recovery](../desktop/msi-lab/service-recovery.ps1) and [identity](../desktop/msi-lab/device-continuity.ps1) |
| Revoked device | Verify the initial offer, revoke once and require continued denial through repair, failed upgrade, restart, successful upgrade and reinstall. Retain the marker on final removal. | [Revocation](../desktop/msi-lab/revocation.ps1) |

The package digests only detect changes since the hosted build. Publisher trust remains a separate requirement. The operator NSIS suite covers signed record verification, role and key rotation, version floors, publisher checks for each artifact, interrupted updates and predecessor restoration. The MSI lab does not replace that release channel.

Under [PLAN-DRIVER](../tasks/windows-driver-001.md), W06 includes Native packaging and update recovery in 0.0.1. J03 and the NSIS lab below cover Standard only. E01 requires actual signed candidate verification and E02 requires authorized physical sessions. Store approval and production signing remain open.

## Native operator procedure

This is the engineering procedure for an approved candidate. Current hosted packages are unsigned and ineligible. Use the [coverage report](engineering/W06_COVERAGE.md) for evidence limits. Keep the existing Standard NSIS payload driver-free. Native adds a separate driver package and an elevated coordinator outside the WebView. Never launch the inner installer directly for Native.

### Prepare and authorize

1. Use a single reviewed x64 revision. Build the user-mode payload and driver independently. Check the final NSIS inventory and extract the exact embedded app and service. Obtain the final uninstaller from an isolated reference installation. The driver directory must contain the matching routerx-wfp INF, SYS and CAT. Follow the [Microsoft primitive driver model](https://learn.microsoft.com/en-us/windows-hardware/drivers/develop/creating-a-primitive-driver). Complete publisher and kernel signing under E01 before authorizing any release.
2. On the controlled release host use [pack-native.ps1](../desktop/pack-native.ps1) with a new Destination, Setup, Payload, Driver, Uninstaller, full lowercase Revision, Version, increasing Sequence, UTC Unix Expires and native-preview or native-stable Channel. Store its returned hashtable outside the six-file directory. Directory is a local locator. The release identity binds the content hashes, revision, profile, ABI, platform, channel, sequence and version. Expiry and role are signed but may change on reauthorization.
3. Keep the operator scripts, SDK and payloads in separate administrator-controlled local directories outside the install tree. Authenticate the scripts independently. Provision Trust out of band with Channel, decimal string Floor, distinct update and recovery RSA public moduli (canonical base64, exponent 65537, at least 3072 bits), InstallerPublisher, AppPublisher, ServicePublisher, SysPublisher and CatPublisher certificate SHA-256 pins, absolute SignTool and uppercase SignToolHash. Require embedded SYS trust and [kernel policy catalog membership](https://learn.microsoft.com/en-us/windows-hardware/drivers/devtest/signtool) for INF and SYS. Reject revoked signers and advance the policy floor after withdrawing a release.
4. Use [sign-release.ps1](../desktop/sign-release.ps1) with the appropriate protected signer handle. Attach the returned Signature to a copy of the record for each authorized role. Never package private material. Retain the previously approved immutable bundle and recovery authorization separately. Rotate by reauthorizing the same content with the replacement authority and removing old trust. A recovery authorization cannot install a different release.

### Operate and recover

Use elevated 64-bit PowerShell 7.4 or newer on Windows x64 build 19041 or newer. Close the UI, end active routing and require an idle service. Supply Trust and the following records to [native.ps1](../windows/driver/maintenance/native.ps1). Use a new process for recovery.

| Action | Current (recovery role) | Candidate (update role) |
|---|---|---|
| Install | Omit | Authorized bundle |
| Upgrade | Exact installed bundle | Higher sequence and version |
| Repair or Remove | Exact installed bundle | Omit |
| Recover | Same as interrupted operation | Same as interrupted operation |

The coordinator holds the payloads open, checks ownership and writes a journal under Program Files outside the NSIS tree. It stops the service before changing the driver, uses NewDev without force flags and verifies the installed hashes and idle state. [SCM starts the demand-start dependency](https://learn.microsoft.com/en-us/windows/win32/services/automatically-starting-services) before the automatic service. Dynamic WFP objects must disappear through owner teardown. Never remove unrelated filters or services.

If NewDev requests reboot, keep the machine out of service, restart normally and use Recover. An interrupted NewDev call with uncertain outcome also requires a fresh boot. Confirmed reboot requests resume the operation. Other interrupted work restores the prior state. If restoration fails, retain the journal, preserve the original authorized bundles and inspect the failed check before retrying. Renew expired authorization only for still-approved content. Never lower Floor, clear revocation, delete the journal or use test signing. Escalate revoked or ambiguous ownership to release security.

After removal verify no service, driver, package, executable or owned filter remains. Retain profile, device revocation and the last accepted sequence and version to prevent rollback through reinstall. An explicit clean removal is required before changing profiles. No automatic fallback or production recovery-time target is authorized.

The [migration test](../desktop/qualify-msi.ps1) uses WiX 3.14 on the disposable Windows runner. It builds two x64 packages from the extracted NSIS images with synthetic versions 0.0.1 and 0.0.2 and lab-only product codes. The packages share an upgrade code. Windows Installer owns the service and both images. No MSI is uploaded.

The test rejects overlap, removes the NSIS predecessor, installs the first MSI and exercises a failed and a successful major upgrade. It also checks downgrade refusal, missing-file repair, removal and return to the pinned NSIS installer. The handoff across formats is an explicit remove and reinstall. Only the MSI major upgrade uses a Windows Installer transaction. A preserved configuration marker does not establish device credential continuity. Production identities, signing, power loss across formats and migration of real profiles require separate qualification.

#### Synthetic device continuity

The [hosted identity test](../desktop/msi-lab/device-continuity.ps1) enrolls one disposable software CNG key on the current NSIS build. The pinned predecessor predates enrollment and only carries the files forward. The test checks the seven profile files, authority pin, machine key identity and signing-only, non-exportable policy across the handoff, rollback, upgrade, repair, service recovery and removal. It reopens the key and verifies a fresh signature against the original certificate. The runner keeps the baseline in memory and uploads no profile or key material.

The repaired MSI service must offer the synthetic game route without starting an endpoint. Withholding the public relay trust file must withdraw that offer. Restoring it must require fresh consent. The test retires the fixture grant before returning to NSIS. Installed controls reuse the original enrollment. This covers same-machine retention on a disposable runner. Hardware-backed keys, real customer data and permanent device deprovisioning remain separate.

#### Local device revocation

The [final hosted test](../desktop/msi-lab/revocation.ps1) first confirms a live consent offer for a signed synthetic game. It then runs `Device.ps1 -Revoke` and keeps that same game running through missing-file repair, an interrupted major upgrade and rollback, and a service restart. Both MSI versions use the current service because the historical predecessor predates device authorization.

The test requires the original profile and key to remain present, the local marker to remain intact, and the service to detect the game without offering a route. It also checks that a new certificate request is denied. The marker remains after MSI removal. This test does not revoke a device on the platform or establish remote enforcement.

#### Service recovery

Windows Installer owns service installation, startup, stop and removal. On install and repair the lab MSI runs the same checked `--register-service` helper used by NSIS after the service starts. The helper applies the crash policy to the existing service and rejects an unexpected service image path.

The outgoing MSI schedules a rollback action before stopping the service during a major upgrade. Rollback runs in reverse order, so the predecessor helper reapplies its policy after Windows restores the files and service. Restoring the service alone lost the policy in [the initial rollback test](https://github.com/devprogrmer/RouterX/actions/runs/50903711821/job/157130464671).

The [hosted service test](../desktop/msi-lab/service-recovery.ps1) reads the Service Control Manager settings for both formats, including after MSI rollback and repair. It checks crash-only recovery, a one-hour reset, restarts after 3 and 15 seconds, and no further action. On the repaired MSI it also exercises a clean stop, two restarts and a third crash followed by 18 seconds of observation and a manual start. The [passing Windows run](https://github.com/devprogrmer/RouterX/actions/runs/50906065257/job/157138463293) observed restarts at 3.340 and 15.399 seconds. The reset interval is checked as configuration only.

#### Interrupted handoff

The [hosted recovery fixture](../desktop/msi-lab/handoff.ps1) saves a copy of the predecessor installer and flushes a pending record before removal. The child exits immediately after the NSIS uninstaller succeeds, before launching the first MSI. A fresh PowerShell process restores the predecessor using hashes supplied separately by the test harness. It checks the configuration marker, package ownership, installed images and running service before consuming the record. The harness then retries the complete migration.

The test covers process loss on a disposable runner. It assumes the original test harness still has the expected hashes. It does not cover a reboot, a running installer, power loss, or production authorization. A damaged record, changed installer or conflicting registration must stop recovery. Do not use the fixture on customer systems.

### Adapter decision

Keep the configured endpoint for Standard in 0.0.1. [Wintun](https://www.wintun.net/) provides a layer-three interface for user-mode packet handling. [WireGuardNT](https://git.zx2c4.com/wireguard-nt/about/) supplies a kernel WireGuard implementation and its own peer and interface lifecycle. Neither identifies the process that owns traffic to a shared destination. Neither is a replacement for the installed user-mode WFP admission checks.

For any later proposal use the official signed binary distribution, inspect the license shipped with the exact archive, verify publisher, architecture and Windows build compatibility, and obtain approval before adding a driver. Both projects distinguish prebuilt redistribution terms from source licensing. The service would have to track adapter ownership, competing installations, routes, DNS, MTU and teardown across interface changes. Require signed lifecycle tests and evidence that unrelated applications remain direct. No live adapter trial or license clearance is claimed.

## Signed record format

Each record uses string fields. The signature input is ASCII with a single pipe between fields and no trailing newline.

```text
routerx-release-v1|role|Channel|Platform|Version|Sequence|Expires|InstallerHash|AppHash|ServiceHash
```

Use role `recovery` for the exact installed version and `update` for the candidate. Use `windows-x64`, canonical SemVer without build metadata, positive decimal sequence numbers, UTC Unix expiry seconds and three 64-character hexadecimal SHA-256 digests. The file paths `Installer`, `App` and `Service` are local inputs. The latter two must be the exact final bundled images. Moving files does not change the signed bytes. Re-signing or otherwise changing a binary requires new metadata.

The independent policy selects `Channel` (`preview` or `stable`), `Floor` (the minimum permitted predecessor sequence as a string), and separate `update` and `recovery` public keys. Each public value is a canonical Base64 unsigned big-endian RSA modulus of at least 3072 bits with exponent 65537. The signature is Base64 RSA-PSS with SHA-256. The publisher certificate pins `InstallerPublisher`, `AppPublisher` and `ServicePublisher` are SHA-256 fingerprints. Each released image needs a valid Windows Authenticode signature and its matching pin. Both versions must satisfy the active publisher policy. Hold publisher migrations until separately qualified.

Use [sign-release.ps1](../desktop/sign-release.ps1) on the protected signing host with an approved RSA handle. It returns only the detached signature. Keep private material outside this repository and CI. Signing an update record cannot replace Windows code signing. The lab channel uses disposable in-memory keys and is restricted to the hosted test harness.

```powershell
$InstalledRelease.Signature = ./desktop/sign-release.ps1 -Record $InstalledRelease -Role recovery -Signer $RecoveryHandle -Trust $Policy
$ApprovedRelease.Signature = ./desktop/sign-release.ps1 -Record $ApprovedRelease -Role update -Signer $UpdateHandle -Trust $Policy
```

Distribute the verification policy independently through protected administration. To rotate, prepare the next authority off-host, verify its identity through the approved channel, replace the affected public key and reissue pending records. For emergency revocation halt rollout and remove the compromised authority before issuing replacements. When an installed release becomes the new safe baseline advance the managed floor. The updater does not deliver policy, persist a global sequence counter or protect against a rollback of the whole trusted machine. Never lower the floor to force recovery.

## Maintenance and interruption

Before upgrade or restoration, the NSIS updater checks both machine uninstall registry views. It requires a single RouterX entry under the RouterX key. A second entry named RouterX, including a [Windows Installer product-code entry](https://learn.microsoft.com/en-us/windows/win32/msi/uninstall-registry-key), blocks maintenance even at the same version. Recovery accepts only the predecessor or candidate version. If setup removed the registration or left conflicting entries, keep the rollback copy and have the operator establish package ownership before proceeding. Do not delete registry entries to force a retry.

This check covers machine registrations with the current product name. It cannot identify hidden or renamed MSI products, per-user installs or Store packages. It does not authorize an MSI migration. The hosted fixture adds temporary uninstall entries alongside a real NSIS installation without installing an MSI.

```powershell
./desktop/upgrade.ps1 -Current $InstalledRelease -Candidate $ApprovedRelease -Trust $Policy
```

Wait for maintenance to finish. If the updater terminated unexpectedly, first establish that the installer has exited, the desktop and games are closed, and the service is stopped or idle. Retain the exact authenticated package pair. In a fresh elevated host run the same command with `-Recover`. Both roles must still be authorized. The script accepts only a matching pending backup in the protected install directory. It verifies the saved desktop before executing any predecessor helper, runs the pinned prior installer and checks both images, registered version, service and idle reports. Successful verification consumes the backup.

If a package expired or its authority was revoked, request fresh authorization for the same known-safe pair. Missing, ambiguous or corrupt backups, disk failure, an in-flight installer, and an unverified restoration require operator intervention. Do not delete the pending marker to resume rollout. The hosted interruption is a process exit after the candidate installer completes, not a power-loss test.
