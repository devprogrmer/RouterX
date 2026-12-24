# X01 · Desktop dependency qualification

X01 paired candidate 8f10623 passed 51668408335. Adopted Tauri 2.13.1 and JS API 2.13.0 with Desktop Rust 1.92.0. Service stays on 1.91.1. Await hosted full and target assurance, packaging, inventory and shared regressions. 85 engineering tasks remain (68 active, 17 future) and 8 external gates.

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
