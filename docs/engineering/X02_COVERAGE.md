# X02 native boundary coverage

## Verified at [d4e1def](https://github.com/devprogrmer/RouterX/commit/d4e1def6b869e8f22393e3ed4a5b01cc4cb9f03c)

[Source assurance](https://github.com/devprogrmer/RouterX/actions/runs/51668787544/job/159715714102) passed the full graph, Windows target, history and inventory. The [X01 update](X01_COVERAGE.md) changed the Desktop toolchain and dependencies. Compared with bae81e3, the reviewed service, driver, JNI, Tauri application code, permissions and CSP are unchanged. Rechecked the boundaries on the updated revision.

| Requirement | Same-revision evidence |
|---|---|
| IPC authorization and privilege transitions | [Windows](https://github.com/devprogrmer/RouterX/actions/runs/51668948751/job/159716257568) passed both controller fixtures, 22 default tests, Clippy and installed qualification. Two setup-dependent cases remain outside the default harness. The gate runs explicitly and the session fixture uses SCM. Stale and queued commands, denied booking and revocation exercise refusal paths. |
| Rust and driver interfaces | [Driver](https://github.com/devprogrmer/RouterX/actions/runs/51668953598/job/159716269062) passed policy, WDK compilation, isolated INF, unsigned catalog and simulated maintenance. No live driver or physical compatibility claim. |
| JNI, expiry and credentials | [Android](https://github.com/devprogrmer/RouterX/actions/runs/51668787476/job/159715714043) passed all 11 native tests including bounded enrollment, pre-copy signature checks, exact deadline and suspend handling, both NDK builds, packaging and API 35 qualification. |
| Replay and restrictive defaults | [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/51668787578/job/159715714351) rejected signed rollback from 10 to 9, malformed state and revoked identities. Installed service identity and unchanged network state passed. [Transport](https://github.com/devprogrmer/RouterX/actions/runs/51672103187) and [independent inventory](https://github.com/devprogrmer/RouterX/actions/runs/51672163951) passed. |

The [X02 receipt](skill-evidence/X02-d4e1def6b869e8f22393e3ed4a5b01cc4cb9f03c-assurance-51668787544-57cd77fdbf7a0447f44fcffa.json) records 67 selected skills after independent CheckPlan and Verify. Same hosted-only and offline restrictions as X01. Signing, physical testing, independent review and release authorization stay separate. Earlier partial results below are retained for traceability.

## Earlier partial result · 24 December 2026

**Partial.** The functional revision is [bae81e3](https://github.com/devprogrmer/RouterX/commit/bae81e3426cf5f98d82e51f38598ed33d4931582). Subsequent changes through [f3aad0a](https://github.com/devprogrmer/RouterX/commit/f3aad0abbb36176eba27f3aaff814f8621e907c8) affect assurance and engineering records only. 85 engineering tasks remain (68 active, 17 future) and 8 external gates. No success receipt or release approval.

| Boundary | Revision and hosted evidence | Result and limit |
|---|---|---|
| Privileged service and desktop IPC | bae81e3 [Windows](https://github.com/devprogrmer/RouterX/actions/runs/51662680182/job/159695513290) | 22 service tests passed. Two require separate setup. The installed script runs the gate explicitly and starts the session under SCM. Both controller tests, Clippy and installed qualification passed. The controller checks all 256 profile values, both snapshot forms, selection mismatch and disconnect, plus all 256 replies for each of 13 commands. The service retains the live process, revision and peer checks. |
| JNI, key custody and Rust ownership | bae81e3 [Android](https://github.com/devprogrmer/RouterX/actions/runs/51662680180/job/159695512921) | 11 native tests, both NDK targets, APK/AAB and API 35 emulator passed. The signer checks the fixed Java array length before copying. Rejected lengths exercise a callback that must never run. Unsupported signature schemes fail closed. No new unsafe block, key export, log field or persistent data. Physical keystore and OEM behavior require E03. |
| W01–W06 integration | bae81e3 [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/51662680263/job/159695513255) | First attempt passed Native payload build without loading, installed qualification, pinned rebuild and offline readiness after uninstall. Keep the prior intermittent startup report open. No new live driver claim. |
| Driver | 793ada6 [driver](https://github.com/devprogrmer/RouterX/actions/runs/51612956998/job/159529516682) | Historical pass only. Driver, native service sources and driver workflow unchanged since this test. E01 and E02 still required. |
| History and credentials | [bae81e3](https://github.com/devprogrmer/RouterX/actions/runs/51662680219/job/159695513967) and [33fe921](https://github.com/devprogrmer/RouterX/actions/runs/51663190234/job/159697201333) failed, then [f3aad0a](https://github.com/devprogrmer/RouterX/actions/runs/51663417009/job/159697946604) passed the history step | All three reviewed public matches must agree exactly with Git. Negative cases cover missing, duplicate, additional and altered records and source bytes. No change to scan rules or report privacy. |
| Release readiness | f3aad0a [assurance](https://github.com/devprogrmer/RouterX/actions/runs/51663417009/job/159697946604) **failed** | Source inventory and Windows target passed. Full Desktop lockfile still reports chrono 0.4.46, glib 0.18.5 and proc-macro-error 1.0.4. X01 owns resolution. Preserve X04 independent review hold and X05 and Z01–Z03 scope. |
| Records | [bae81e3](https://github.com/devprogrmer/RouterX/actions/runs/51662680141/job/159695512879), [33fe921](https://github.com/devprogrmer/RouterX/actions/runs/51663190214), [f3aad0a](https://github.com/devprogrmer/RouterX/actions/runs/51663417017/job/159697945857) | Register passed before this evidence update. Skill Verify passed at f3aad0a for 52 skills. Neither closes the failed assurance gate. |

Graphify resolved copy_reply and requests_bind_enabled_profiles_to_the_selected_game. Source inspection confirmed the callers. Platform migrations 001 and 002 remain outside the index because tree_sitter_sql is unavailable. Retry with an approved parser. The five pre-existing working tree changes were left outside these commits.

## Continuation from 500637c · before implementation

The original review and results below remain historical. X04 changed inventory and packaging evidence since 793ada6. The native source contracts reviewed here are unchanged at this baseline.

| Requirement | Production path and planned check | Qualification limit |
|---|---|---|
| Least privilege and IPC | Desktop library and controller call control_client.rs. Test the exact 37-byte request, all profile bytes, game selection and malformed snapshots before opening the pipe. Preserve disconnect, SCM peer checks and native control.cpp authorization. | The client cannot authorize itself. Installed Windows fixtures cover the service side. |
| JNI and credentials | GameService.kt delegates signHandshake to DeviceKey. Check the existing 8–72 byte envelope before copying the Java array in identity.rs. Exercise unsupported scheme and size rejection. | Length alone cannot validate a signature. Keep the platform key and TLS verification in place. No additional storage or logging. |
| Rust and driver | Keep owned TUN and game handles, fixed native buffers and W02 policy checks. Review the existing stale, expired and replay evidence below. | No driver source change. Reuse driver evidence only at its tested revision. |
| Release | Keep [W06 rollback](W06_COVERAGE.md), [X04 inventory](X04_COVERAGE.md) and X05 key recovery separate. | No signing or distribution. E01, E02, E03, E07 and E08 remain external. |

The 49 skills listed below plus routerx-secure-update cover this continuation. CheckPlan passed for 50 of 456 catalog files. The updater review uses existing rollback fixtures. No updater, key or release policy changes.

### Additional release check identified by 51662680219

The full history check reported a second match at 017d0c9, tools/notice_inputs.py line 175. The source uses this value to fetch a license. The GitHub commits API confirmed the exact [public upstream revision](https://github.com/napi-rs/napi-rs/commit/5b344c367eeed81d1917f7c4d8e65b1adc16de12). Run 51663190234 then flagged the classifier itself at 33fe921, assurance.yml line 71. It pairs the rule name with the full 017d0c9 Git revision. Require exactly three reviewed locations and original bytes. Reject altered, missing, duplicate and extra findings. Preserve redaction, the full scan and the independent advisory failure. Refreshed discovery and CheckPlan passed with pipeline-security and python-testing-patterns added (52 skills).

## Original baseline

Baseline [83a07b7](https://github.com/devprogrmer/RouterX/commit/83a07b7c65957de2f19b018a6c887095866d5e14). The [register](REMAINING_WORK.md) defines X02. [PLAN-DRIVER §4](../../tasks/windows-driver-001.md) also requires separate X04, X05 and Z01–Z03 evidence.

## Acceptance audit before implementation

| Boundary | Existing contract and evidence | Additional check |
|---|---|---|
| Rust and JNI | Android native lib.rs takes ownership of a detached TUN once. lifetime.rs checks the clock result before reading the initialized value and tests exact expiry and suspend. identity.rs delegates signing to the platform. [G02](https://github.com/devprogrmer/RouterX/actions/runs/50645767472) exercised replay, changed catalog, renewal and withdrawal. | Bound local enrollment reads before parsing. Check empty, exact limit, oversized and interrupted input without logging contents. Keep signature and grant checks on both managed and local paths. |
| Desktop to service | control_client.rs checks the running SCM PID before writing. Native control.cpp requires one 37-byte request, live game, matching client and per-channel instance. channel.rs owns the pipe and duplicated process handle. [Windows](https://github.com/devprogrmer/RouterX/actions/runs/51544674984) exercised installed qualification. | Test the reply contract separately from stale command, unauthorized path and queued retirement fixtures. Preserve explicit denial. |
| Service privilege | device.rs checks signing output length and verifies against the pinned public point. wfp.rs releases the engine on drop. bridge/redirect.rs owns the driver image and rechecks staged policy. Inventory and UDP adapters borrow buffers for native calls. [W01](https://github.com/devprogrmer/RouterX/actions/runs/51461885487) exercised withdrawal and truncation. | Re-run service, consent, session and teardown tests. No broader service rights or credential export. |
| Kernel policy | policy_test.c checks all protocol bytes and packing limits. lifecycle_test.c uses doubles. [W02](https://github.com/devprogrmer/RouterX/actions/runs/51544211985) covered five BFE conditions. | Exercise raw contexts independently of the packer and full-width caller PID comparison. Keep live execution separate. |
| Installer and release | [W06](W06_COVERAGE.md) records pinned rollback, refused entrypoints and simulated Native maintenance. | Preserve Standard and Native separation. Keep signing, provenance, SBOM, revocation and release qualification with their owning rows. |

This is a defensive contract and test review. It does not certify unsafe code, independent security review, production keys or physical behavior. Keep X02 partial. E01, E02, E03, E07 and the remaining external gates stay open.

## Contract checks at 793ada6

The tracked Rust sources contain 29 explicit unsafe blocks across ten files, including one Windows test block. This inventory excludes generated code, dependencies and native C/C++. Block counts describe review scope only.

| Rust location | Caller and ownership contract | Failure behavior |
|---|---|---|
| Android lib.rs and lifetime.rs (3) | GameService.openTun checks current approval, package and VPN consent before [detaching the descriptor](https://developer.android.com/reference/android/os/ParcelFileDescriptor#detachFd()). File takes ownership once. The clock output is read only after success. | Negative descriptor stops setup. The owner drops on registration error. Clock and grant tests cover suspend and the exact expiry boundary. |
| channel.rs and control_client.rs (8) | The service owns the channel and a distinct duplicate game handle. The first local message pipe grants the logon SID limited rights. The Tauri caller requires a positive response. | A stale instance, wrong client or exited game cannot approve. [PeekNamedPipe](https://learn.microsoft.com/en-us/windows/win32/api/namedpipeapi/nf-namedpipeapi-peeknamedpipe) measures bytes available at the peek. Accept only one buffered byte matching the request. Zero means explicit refusal. Other replies give no confirmation. This cannot predict later writes. |
| device.rs, inventory.rs and wfp.rs (6) | Fixed CNG hash and signature buffers, scoped UTF-16 paths and a drop-owned filter engine. Inventory runs as the invoking user. | Signature length and key match gate use. Discovery alone grants no live authorization. Engine ownership ends with the wrapper. |
| bridge/redirect.rs, redirect/udp.rs and redirect/gate_test.rs (12) | The service retains the driver file, checks process and route state, then finalizes the stage. UDP pairs its provider with the live socket and uses a fixed C layout. The test commits an empty transaction on an owned engine. | Reject invalid record size, payload length or source port before use. Hosted fixtures do not establish live callout behavior. |

Android now uses [Read::take](https://doc.rust-lang.org/std/io/trait.Read.html#method.take) with one sentinel byte. The profile and grant limits match existing validators at 2,048 and 384 bytes. Public keys allow 32 bytes. Local policy allows 64 KiB per DER certificate, 128 bytes for the platform socket address and 512 for the server name, including whitespace. Empty files, excess bytes and I/O errors stop processing. Existing parsers still decide meaning, identity and expiry. These are size limits, not file access deadlines.

The controller test checks all 256 response bytes against six representative commands and rejects four invalid byte counts. The driver fixture builds invalid raw contexts directly, including a reserved service identity, identical game and service, and a privileged port. It also checks that a different full-width PID cannot match by low bits alone.

## Skill evidence

Discover covered 456 files with 448 distinct hashes. The provider catalog and 43 supplemental plugin files were considered separately. CheckPlan passed for 44 distinct bodies before implementation and 49 after a second review for evidence reconciliation. One Graphify duplicate was counted once. No external source analysis, delegated review, local tests or plugin execution. The hosted runs exercised code and tests together without a separate failing baseline. Private catalog and plan stay outside version control.

| Application | Selected skills |
|---|---|
| Workflow and recovery | graphify, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-graphify, routerx-progress-tracking, routerx-project-memory, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, git-workflow-and-versioning, incremental-implementation, using-agent-skills |
| Platform contracts | routerx-android-networking, routerx-anti-cheat-compatibility, routerx-architecture, routerx-windows-driver-security, routerx-windows-networking, android-jni-security, android-permissions-security, tauri-ipc, tauri-security |
| Rust and credentials | rust-ecosystem, rust-error-handling, rust-mastery, rust-ownership, rust-review, rust-security, rust-testing, rust-unsafe, secret-serialization, secrets-management, security-and-hardening |
| Testing, release and documentation | routerx-cross-platform-testing, routerx-network-testing, routerx-privacy-engineering, routerx-release-engineering, routerx-release-regression, ci-cd-and-automation, code-review-and-quality, documentation-and-adrs, source-driven-development, technical-writing, test-driven-development |
| Supplemental evidence review | github-actions-templates, property-based-testing, security-requirement-extraction, spec-to-code-compliance, threat-mitigation-mapping |

## Acceptance trace

| Required behavior | Evidence and limits |
|---|---|
| Reject malformed input | The Android reader test checks consumption stops at limit plus one even with more input available. The Windows test checks explicit refusal, exactly one positive answer per command and no positive response for invalid byte counts. These are deterministic unit tests. |
| Reject expired authorization | Android lifetime tests cover suspend and the deadline. android/qualification.py exercises idle expiry. Windows Gate::open checks the image and expiry before passing the path to WFP. |
| Refuse replay and unauthorized access | windows/service/qualify.ps1 runs a second executable from an unapproved path, changes the instance and verifies that no endpoint appears. Queued commands must retire with the pipe. Android managed assignment tests and historical G02 cover reservation and replay handling. |
| Use restrictive defaults | Non-exported GameService requires BIND_VPN_SERVICE and checks consent again before establishing the TUN. Windows restricts the pipe to the game logon and SYSTEM, rejects remote clients, checks the process and accepts only known commands. The controller test runs with contents read only and the existing locked dependencies. |
| Preserve independent gates | tools/work_register.py permits only assurance and inventory as X-series ledger suites. Platform results support this review without closing X02. Do not treat a successful register run as a product test. The next PLAN-DRIVER §4 item is X04. Reconcile package_evidence.py's predecessor step name with desktop.yml and inventory.py's single-job assumption with the multi-job Transport workflow before relying on aggregate inventory. |

## Hosted evidence

Tested revision [793ada698041791bc91682199b4e0e725da7ce4d](https://github.com/devprogrmer/RouterX/commit/793ada698041791bc91682199b4e0e725da7ce4d). The Windows jobs used windows-2025. Android, Source assurance and the register used ubuntu-24.04.

| Workflow and job | Result |
|---|---|
| [Windows WFP driver](https://github.com/devprogrmer/RouterX/actions/runs/51612956998/job/159529516682) | Passed WDK compilation, policy and maintenance fixtures, INF and unsigned catalog. No kernel load. |
| [Windows service](https://github.com/devprogrmer/RouterX/actions/runs/51612956861/job/159529517669) | Passed 22 default tests, the new controller test, Clippy and installed qualification. The two ignored default fixtures require qualification setup. The script runs the gate test explicitly and starts the session fixture under SCM. |
| [Desktop attempt 1](https://github.com/devprogrmer/RouterX/actions/runs/51612956897/job/159529516630) | Failed after rollback and repair. The responsive window remained at Loading for 20 seconds with one WebView2 child. Installed control tests had not started. |
| [Source assurance](https://github.com/devprogrmer/RouterX/actions/runs/51612956805/job/159529516668) | Failed the dependency advisory step on the unchanged Desktop lockfile for chrono, glib and proc-macro-error. Keep SEC-2 open. |
| [Acceptance register](https://github.com/devprogrmer/RouterX/actions/runs/51612957001/job/159529517173) | Passed at the source revision, before the evidence update. |
| [Desktop attempt 2](https://github.com/devprogrmer/RouterX/actions/runs/51612956897/job/159538020984) | Passed the unchanged installer, installed controls and readiness comparison. The intermittent startup issue remains open. |
| [Android](https://github.com/devprogrmer/RouterX/actions/runs/51612956888/job/159529517098) | Passed all 10 native tests including bounded reads and both clock tests, two NDK builds, APK and AAB packaging and API 35 emulator qualification. No physical device. |

Verify initially rejected a short instruction excerpt. Correcting the excerpt produced a structural pass for 49 skills at the tested SHA. No success receipt or acceptance transition. Offline Graphify resolved enrolled and confirmation. SQL parsing remains pending for platform migrations 001 and 002 because tree_sitter_sql is unavailable. Retry with an approved parser. The native contracts were inspected directly.
