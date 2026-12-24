# X02 native boundary coverage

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
