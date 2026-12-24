# X04 redistribution and artifact evidence

## Before implementation

Baseline [fd46070](https://github.com/devprogrmer/RouterX/commit/fd46070). [PLAN-DRIVER §4](../../tasks/windows-driver-001.md) and [X04](REMAINING_WORK.md) cover every deliverable. This record separates inventory from authorization to distribute.

| Area | Evidence at baseline | Missing at baseline |
|---|---|---|
| Source | [Assurance](https://github.com/devprogrmer/RouterX/actions/runs/51612956805) produced Syft and Windows CycloneDX reports before SEC-2 failed. | Aggregate kit discarded the full source report. No cross-ecosystem notice set or resolved Android variant records. |
| Packages | [Prior inventory](https://github.com/devprogrmer/RouterX/actions/runs/49970302985) checked artifact digests, ELF, PE, DEX, JNI, Go build info, the Windows dependency tree, screenshots and operations checksums. | The Desktop step changed names. Transport has three jobs. Retry artifacts can have identical names. Linux archive missing and benchmark expired. |
| Windows | [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/51612956897) inspected installed images and fixtures. [Driver](https://github.com/devprogrmer/RouterX/actions/runs/51612956998) hashed the unsigned SYS, INF and CAT in a summary. | No machine-readable linkage between Standard, Native, fixture digests and installer payloads in the kit. |
| Android | [Mobile](https://github.com/devprogrmer/RouterX/actions/runs/51612956888) qualified debug APK and release AAB with two ABIs. | Runtime graph and package-level dependencies absent. |
| Assets | Desktop and web import both variable font families from the same npm lock. | No collected font notices or font byte evidence. |
| Verification | Existing checks covered the kit and archived subsets. | No independent re-download and comparison of the complete generated bundle against originating package bytes. |

Keep all release gates closed. Preserve the existing component checks and do not publish driver, MSI or MSIX payloads.
