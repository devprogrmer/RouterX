# RouterX 0.0.1 toolchain and support policy

This matrix covers engineering builds. [Release gates](../RELEASE_GATES.md) and [the live register](engineering/REMAINING_WORK.md) define the additional qualification required before support claims.

| Target | Build baseline | Supported engineering scope and outstanding qualification |
|---|---|---|
| Linux x86-64 | ubuntu-24.04, Rust 1.91.1 minimal plus rustfmt and clippy, Go 1.27.5 with module language floor 1.26.0 | Native relay, controller, platform, node, link and installer. Keep systemd, kernel tools, nftables and PostgreSQL native. Repeat on authorized inventory before rollout. |
| Windows x64 | windows-2025, Rust 1.91.1 MSVC, WDK 10.0.26100.6584, Tauri 2 and NSIS | Desktop and service packaging and separate WDK compilation. Signed Windows 10 and 11 interoperability, WebView2, upgrades, removal and driver loading remain W and E work. |
| Android | ubuntu-24.04, Temurin 17.0.21+2, Gradle 8.11.1, AGP 8.10.1, Kotlin and Compose plugin 2.2.21, Compose BOM 2025.05.01 | minSdk 29, target and compile 35, Build Tools 35.0.0, NDK 27.3.13750724, cargo-ndk 4.1.2, Rust 1.91.1, arm64-v8a and x86_64. Test API 35 x86_64 emulator. Distribution policy, other API levels, 16 KiB page support, device power and physical arm64 remain separate gates. |
| Web and embedded UI | Node 24.22.3 with bundled npm, TypeScript 5.9.3 and the desktop lock | Share the reviewed lock across native desktop and embedded web builds. Test both the desktop WebView and operator browser paths before release. |

The [Android plugin matrix](https://developer.android.com/build/releases/past-releases/agp-8-10-0-release-notes) specifies Gradle 8.11.1 and JDK 17. [Kotlin compatibility](https://kotlinlang.org/docs/gradle-configure-project.html) puts AGP 8.10.1 outside the tested range of Kotlin 2.1.21. Both plugins move together to 2.2.21. The native compiler uses the named side-by-side NDK. Installing an arbitrary newer SDK or relying on a runner default could change generated binaries.

## Reproduction and upgrade policy

1. Use the same Git SHA on the listed standard hosted image with pinned action commits. Restore each Cargo.lock in its own tree and require locked builds. Use go.sum and read-only Go module resolution for packaged binaries. Regenerate dependency proposals only in the review job. Never use its output as an automatic upgrade. Use npm ci against the committed lock. Keep Gradle plugin and catalog coordinates exact.
2. Treat image contents outside these pins, including MSVC servicing versions, kernel, system libraries and emulator images, as mutable. Preserve image version, build logs, resolved dependencies, package hashes and SBOM with each candidate. A passing matrix verifies declared tool selection. Repeated binary and dependency comparison, license review and signing are independent release gates. A tool update invalidates the affected build evidence.
3. Review new advisories immediately and toolchain updates monthly. Upgrade one compatible set at a time, refresh affected caches and locks on hosted runners and attach the change rationale, license delta and upstream compatibility references. Keep minimum OS changes explicit. Require emulator, desktop, service, native transport, driver and source assurance where relevant. Revert the entire set on a regression. Keep release blocked if reverting restores a security defect.
4. Maintain platform targets in this document, the build manifests, and the [hosted drift checks](../tools/test_work_toolchains.py) together. Alternate architectures or unsupported SDK levels require new jobs and field evidence before promotion.
