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

## Engineering changes

| Area | After implementation | Limit |
|---|---|---|
| Dependency inputs | Preserve routerx.cdx.json and windows.cdx.json. Generate source-inputs.cdx.json for Cargo lockfiles and target trees, npm lock entries, Go modules, Android runtime variants and the WDK build input. Compare a second offline collection against the first. | A resolved dependency can be optional or build-only. SDK licensing, transitive vendored code and exact static linkage still require review. |
| Binary inventory | binary.cdx.json links the NSIS installer to its application, service and uninstaller. Native references the same installer and separate driver files. Record lab fixtures, fonts, portal assets, operations, JNI, Maven inputs, Linux roles and embedded Go modules. | Measurement does not qualify a driver. The SYS and CAT, uninstaller and lab fixtures are producer measurements. No unsigned driver, MSI or MSIX upload. |
| Notices | redistribution.json retains declaration, integrity, text references, package URL, affected scopes and review actions. THIRD-PARTY-NOTICES.txt is a review index. The hosted collector creates a private NOTICE-DRAFT.txt from available Cargo, npm and Go documents and records its hash. Android records POM declarations and embedded notice digests separately. | The private draft expires with the runner. The index cannot substitute for complete verbatim notices. Missing documents, dual-license choices, font credits and source obligations stay open. |
| Provenance | provenance.json binds repository, revisions, jobs, attempts, workflows, artifact digests and operations. candidate.json records component revisions, exact hashes, source helpers, profile separation and lab-only inputs without retention dates. | Independent builds can have different revisions with unchanged relevant inputs. This is unsigned evidence. Z01 requires one final release tree. |
| Verification | A fresh runner downloads the kit and original producer archives. It compares all kit members, checks graph closure, re-reads both NSIS payloads with 7z, checks INF conversion, JNI, Linux, fonts, profile roles and operations without executing applications. | Same repository and Actions trust domain. E07 independent human review and E01 protected signing remain external. |

## Redistribution review procedure

1. Use the exact component version and artifact digest. Separate shipped code, embedded assets, optional inputs, build tools and experimental packages. Review both browser and Desktop font sets against the locked WOFF2 files.
2. Resolve each declaration against upstream license files and modifications. Record the selected alternative and combined obligations using [SPDX expression semantics](https://spdx.github.io/spdx-spec/v2.3/SPDX-license-expressions/). Hold unidentified terms. A declaration is evidence of a claim, not permission from the project owner.
3. Retain the applicable copyright, license and attribution texts. Check changes and NOTICE handling against [Apache 2.0 §4](https://www.apache.org/licenses/LICENSE-2.0). For OFL-covered fonts verify copyright, license inclusion and any reserved names against [the SIL text](https://openfontlicense.org/open-font-license-official-text/). Review linking, modifications, corresponding source and any delivery offer separately. Confirm Windows SDK, WDK, installer and runtime rights for the exact shipped files.
4. On an approved private release channel assemble the reviewed notice package, include it in each applicable installer, app, portal or archive, and verify readback. Regenerate checksums and SBOMs after packaging and signing. Preserve an approval record tied to that exact set. No blanket commercial clearance is inferred.

The workflow uses [CycloneDX](https://cyclonedx.org/docs/1.5/json/) incomplete compositions to report limits. A successful inventory job can coexist with a failed advisory gate and never promotes artifacts.

## Skill evidence

Discover found 456 catalog files with 448 distinct hashes. Reviewed the provider catalog, plugin metadata for 43 supplemental files, system, global and project registries. CheckPlan passed for 49 selected skill bodies. The identical Graphify copy was counted once. Local compilation, external analysis, delegated review and deployment instructions were excluded. Existing hosted commands replace local wrappers. No private catalog or plan is committed.

| Application | Count | Selected skills |
|---|---:|---|
| Recovery, graph and governance | 12 | graphify, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-graphify, routerx-progress-tracking, routerx-project-memory, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, git-workflow-and-versioning, using-agent-skills |
| RouterX platforms and release | 10 | routerx-architecture, routerx-cross-platform-testing, routerx-privacy-engineering, routerx-release-engineering, routerx-release-regression, routerx-secure-update, routerx-windows-driver-security, routerx-anti-cheat-compatibility, routerx-benchmark-integrity, routerx-windows-networking |
| Licensing, supply chain and controls | 7 | security-and-hardening, spec-to-code-compliance, license-auditor, sbom-analysis, pipeline-security, dependency-scanning, supply-chain-risk-auditor |
| Hosted delivery and packaging | 11 | ci-cd-and-automation, rust-ecosystem, github-actions-templates, golang-dependency-management, deployment-pipeline-design, bash-defensive-patterns, monorepo-management, tauri-build, tauri-config, gradle-run, golang-continuous-integration |
| Implementation and evidence | 9 | code-review-and-quality, documentation-and-adrs, incremental-implementation, source-driven-development, technical-writing, test-driven-development, modern-python, python-testing-patterns, debugging-and-error-recovery |
