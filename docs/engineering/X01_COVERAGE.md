# X01 · Desktop dependency qualification

**Verified** at [d4e1def](https://github.com/devprogrmer/RouterX/commit/d4e1def6b869e8f22393e3ed4a5b01cc4cb9f03c). The [assurance job](https://github.com/devprogrmer/RouterX/actions/runs/51668787544/job/159715714102) reported no issues on the recursive scan, including 380 Desktop Cargo packages, and no issues on the 219 third-party Windows runtime and build dependencies. History and source inventory also passed. The new workflow path triggers assurance on the Desktop compiler pin. Scanner versions, rules and coverage are unchanged.

| Input | Resolution in the complete lock |
|---|---|
| chrono | No remaining edge. Tauri utilities now request serde_with macros without its previous default features. |
| glib | GTK 0.19.0 resolves glib 0.22.11. No remaining 0.18 copy. |
| proc-macro-error | Neither GTK3 macros 0.19.0 nor GLib macros 0.22.11 requires this crate. No other parent retained it. |

### Same-revision qualification

| Job | Evidence |
|---|---|
| [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/51668787578/job/159715714351) | Rust 1.92.0 compiled Tauri 2.13.1. 11 UI and 7 Rust tests passed. Installed NSIS upgrade, repair, rollback, revoked-device denial, removal and offline readiness checks passed. |
| [Windows](https://github.com/devprogrmer/RouterX/actions/runs/51668948751) and [driver](https://github.com/devprogrmer/RouterX/actions/runs/51668953598) | Service, IPC and WDK fixtures passed. The driver was never loaded. |
| [Android](https://github.com/devprogrmer/RouterX/actions/runs/51668787476) and [Transport](https://github.com/devprogrmer/RouterX/actions/runs/51668787590) | Shared package input regressions passed, including API 35 and browser tests. |
| [Initial inventory](https://github.com/devprogrmer/RouterX/actions/runs/51668787457) | Failed because the push run skipped optional Linux assembly. No older artifact substituted. |
| [Transport packaging](https://github.com/devprogrmer/RouterX/actions/runs/51672103187) and [inventory](https://github.com/devprogrmer/RouterX/actions/runs/51672163951) | Explicit packaging passed. 29 notice drafts read back. Independent verification passed 37 kit files and 6 packages. 13 delivery profiles have text for all 403 distinct inputs. 26 still require specific review. The WDK and optional wasm-util text requests are outside these profiles. E07 remains open. |

CheckPlan and Verify passed. The [X01 receipt](skill-evidence/X01-d4e1def6b869e8f22393e3ed4a5b01cc4cb9f03c-assurance-51668787544-57cd77fdbf7a0447f44fcffa.json) lists the 55 selected skills from 456 discovered files. Reviewed 43 supplemental plugin entries separately. Used guidance only, no local product validation, delegated work, scanner exceptions or production signing. Offline Graphify lacks tree_sitter_sql for migrations 001 and 002 and reported partial parsing of android/inventory.gradle and windows/driver/stage.h. Checked those two partial locations and changed manifests directly. Retry when approved parser support is available.

## Baseline and acceptance criteria

The [previous resolution](https://github.com/devprogrmer/RouterX/actions/runs/50799525416) selected zero changes for Rust 1.91.1. [Tauri 2.13.1](https://github.com/tauri-apps/tauri/tree/tauri-v2.13.1) requires Rust 1.92. Its manifests change the GTK family and use serde_with macros. Resolve the real graph on the supported compiler before adopting any changes.

| Advisory | Locked at e5f0691 | Required outcome |
|---|---|---|
| [chrono](https://rustsec.org/advisories/RUSTSEC-2026-0543.html) | 0.4.46 via serde_with | Maintained upstream dependency path without the unmaintained crate |
| [glib](https://rustsec.org/advisories/RUSTSEC-2024-0429.html) | 0.18.5 via GTK and related bindings | All resolved copies in a supported patched line |
| [proc-macro-error](https://rustsec.org/advisories/RUSTSEC-2024-0370.html) | 1.0.4 via glib-macros and gtk3-macros | Maintained macro dependencies |

Keep the full recursive advisory scan, Windows target check and installed Desktop tests. Review compiler notices and dependency licenses. No changes to application permissions, signing, release profiles or scanner rules.

## Candidate review

[88a253e](https://github.com/devprogrmer/RouterX/actions/runs/51667765256/job/159712320686) resolved 55 new crate versions. The declarations were MIT, Apache-2.0, dual MIT and Apache alternatives, ISC and Apache-2.0 WITH LLVM-exception. The existing notice policy recognizes these declarations. This review does not authorize distribution.

[8f10623](https://github.com/devprogrmer/RouterX/actions/runs/51668408335) produced the identical Cargo lock and changed only the Tauri API in the npm lock. The CLI checks matching minor versions. Keep the existing tray feature and use Rust 1.92.0 in desktop only. Build the bundled service in windows/service so it still uses the root toolchain. Standard and Native require both Rust compiler notices. The earlier checkout retains its original compiler.
