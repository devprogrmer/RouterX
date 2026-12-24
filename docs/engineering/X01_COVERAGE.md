# X01 · Desktop dependency qualification

X01 candidate 88a253e passed dependency review 51667765256. Tauri 2.13.1 selected glib 0.22.11, no chrono or proc-macro-error. Resolve matching JS API before adopting. CheckPlan passed for 55 skills. 85 engineering tasks remain (68 active, 17 future) and 8 external gates.

The [previous resolution](https://github.com/devprogrmer/RouterX/actions/runs/50799525416) selected zero changes for Rust 1.91.1. [Tauri 2.13.1](https://github.com/tauri-apps/tauri/tree/tauri-v2.13.1) requires Rust 1.92. Its manifests change the GTK family and use serde_with macros. Resolve the real graph on the supported compiler before adopting any changes.

| Advisory | Locked at e5f0691 | Required outcome |
|---|---|---|
| [chrono](https://rustsec.org/advisories/RUSTSEC-2026-0543.html) | 0.4.46 via serde_with | Maintained upstream dependency path without the unmaintained crate |
| [glib](https://rustsec.org/advisories/RUSTSEC-2024-0429.html) | 0.18.5 via GTK and related bindings | All resolved copies in a supported patched line |
| [proc-macro-error](https://rustsec.org/advisories/RUSTSEC-2024-0370.html) | 1.0.4 via glib-macros and gtk3-macros | Maintained macro dependencies |

Keep the full recursive advisory scan, Windows target check and installed Desktop tests. Review compiler notices and dependency licenses. No changes to application permissions, signing, release profiles or scanner rules.
