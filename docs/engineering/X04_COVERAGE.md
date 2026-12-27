# X04 redistribution and artifact evidence

**[Final hosted audit at 99cd5ea](NATIVE_INVENTORY_AUDIT.md#final-evidence-at-99cd5ea) · Partial.** Inventory 52188625926 verified 44 kit files and six packages, with 29 draft readbacks and 13 delivery profiles. The 421 delivery inputs still include 26 holds. Approval remains false. E07 review, E01 final signing and E08 recipient evidence remain mandatory.

**Earlier reconciliation at f6ff7c1.** See the [joint audit](NATIVE_INVENTORY_AUDIT.md) for current counts and holds. The earlier 742-record inventory and SEC-2 failure below are historical. SEC-2 passed at d4e1def. Independent redistribution approval remains open.

At 2608126 the prior kit had 421 distinct delivery inputs, 395 conditional and 26 held. The [exact-version collector](../../tools/notice_inputs.py) now pins the nonstandard xxhash license filename and digest. The review still distinguishes build-only records, measured files, protected drafts and approved recipient materials.

**X01 dependency refresh at d4e1def.** [Inventory](https://github.com/devprogrmer/RouterX/actions/runs/51672163951) supersedes older package counts for this revision. It verified 13 profiles with 403 distinct delivery inputs, 377 conditional and 26 on specific hold. Both Windows installer profiles now include the Rust 1.92.0 Desktop and 1.91.1 service notices. The service-only scope retains 1.91.1. Reconcile this candidate with E07 before relying on earlier commercial decisions. No change to distribution approval.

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
| Notices | redistribution.json retains declaration, integrity, text references, package URL, affected scopes and review actions. THIRD-PARTY-NOTICES.txt is a review index. The initial private draft covers Cargo, npm and Go. Final per-target text files also include applicable runtime, installer, Maven and nested archive notices. | The private draft expires with the runner. The index cannot substitute for complete verbatim notices. See [commercial decisions and external evidence](X04_COMMERCIAL_REVIEW.md). |
| Provenance | provenance.json binds repository, revisions, jobs, attempts, workflows, artifact digests and operations. candidate.json records component revisions, exact hashes, source helpers, profile separation and lab-only inputs without retention dates. | Independent builds can have different revisions with unchanged relevant inputs. This is unsigned evidence. Z01 requires one final release tree. |
| Verification | A fresh runner downloads the kit and original producer archives. It compares all kit members, checks graph closure, re-reads both NSIS payloads with 7z, checks INF conversion, JNI, Linux, fonts, profile roles and operations without executing applications. | Same repository and Actions trust domain. E07 independent human review and E01 protected signing remain external. |

## Redistribution review procedure

1. Use the exact component version and artifact digest. Separate shipped code, embedded assets, optional inputs, build tools and experimental packages. Review both browser and Desktop font sets against the locked WOFF2 files.
2. Resolve each declaration against upstream license files and modifications. Record the selected alternative and combined obligations using [SPDX expression semantics](https://spdx.github.io/spdx-spec/v2.3/SPDX-license-expressions/). Hold unidentified terms. A declaration is evidence of a claim, not permission from the project owner.
3. Retain the applicable copyright, license and attribution texts. Check changes and NOTICE handling against [Apache 2.0 §4](https://www.apache.org/licenses/LICENSE-2.0). For OFL-covered fonts verify copyright, license inclusion and any reserved names against [the SIL text](https://openfontlicense.org/open-font-license-official-text/). Review linking, modifications, corresponding source and any delivery offer separately. Confirm Windows SDK, WDK, installer and runtime rights for the exact shipped files.
4. On an approved private release channel assemble the reviewed notice package, include it in each applicable installer, app, portal or archive, and verify readback. Regenerate checksums and SBOMs after packaging and signing. Preserve an approval record tied to that exact set. No blanket commercial clearance is inferred.

The workflow uses [CycloneDX](https://cyclonedx.org/docs/1.5/json/) incomplete compositions to report limits. A successful inventory job can coexist with a failed advisory gate and never promotes artifacts.

## Skill evidence

Discover found 456 catalog files with 448 distinct hashes. Reviewed the provider catalog, plugin metadata for 43 supplemental files, system, global and project registries. CheckPlan passed for the initial 49 selections and again for 51 after adding planning-and-task-breakdown and rust-security to the commercial review. The identical Graphify copy was counted once. Local compilation, external analysis, delegated review and deployment instructions were excluded. Existing hosted commands replace local wrappers. No private catalog or plan is committed.

| Application | Count | Selected skills |
|---|---:|---|
| Recovery, graph and governance | 12 | graphify, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-graphify, routerx-progress-tracking, routerx-project-memory, routerx-session-recovery, routerx-skill-enforcement, routerx-skill-security, git-workflow-and-versioning, using-agent-skills |
| RouterX platforms and release | 10 | routerx-architecture, routerx-cross-platform-testing, routerx-privacy-engineering, routerx-release-engineering, routerx-release-regression, routerx-secure-update, routerx-windows-driver-security, routerx-anti-cheat-compatibility, routerx-benchmark-integrity, routerx-windows-networking |
| Licensing, supply chain and controls | 8 | rust-security, security-and-hardening, spec-to-code-compliance, license-auditor, sbom-analysis, pipeline-security, dependency-scanning, supply-chain-risk-auditor |
| Hosted delivery and packaging | 11 | ci-cd-and-automation, rust-ecosystem, github-actions-templates, golang-dependency-management, deployment-pipeline-design, bash-defensive-patterns, monorepo-management, tauri-build, tauri-config, gradle-run, golang-continuous-integration |
| Implementation and evidence | 10 | planning-and-task-breakdown, code-review-and-quality, documentation-and-adrs, incremental-implementation, source-driven-development, technical-writing, test-driven-development, modern-python, python-testing-patterns, debugging-and-error-recovery |

## Hosted build history

| Producer | Tested revision and scope |
|---|---|
| Desktop | [ceead45](https://github.com/devprogrmer/RouterX/actions/runs/51627804067/job/159579338486) passed installed qualification and captured Standard payloads, unsigned Native driver inputs, MSI, MSIX and bundled fonts. |
| Windows service and WFP | [Windows](https://github.com/devprogrmer/RouterX/actions/runs/51612956861) and [driver](https://github.com/devprogrmer/RouterX/actions/runs/51612956998) passed at 793ada6. Inventory checks the producer workflow and relevant source diff before reuse. Driver digests belong to the Desktop build. |
| Android | [ceead45](https://github.com/devprogrmer/RouterX/actions/runs/51627804204) stopped on a repeated Gradle input. [5697d0e](https://github.com/devprogrmer/RouterX/actions/runs/51628453738/job/159581522587) required identical bytes for repeats and passed packaging and API 35 qualification. Its cache provided 84 coordinates and zero POMs. Keep supplemental repository declarations distinct from original measurements. |
| Transport | [fd46070](https://github.com/devprogrmer/RouterX/actions/runs/51627442611) reached the 12-minute limit during clean packaging. [6a0218c](https://github.com/devprogrmer/RouterX/actions/runs/51629578370) passed all three jobs with a 22-minute budget. It compared two canonical packs of the same files, captured portal assets and produced a separate native UDP relay. |
| Benchmark | [fd46070 attempt 1](https://github.com/devprogrmer/RouterX/actions/runs/51627448099/attempts/1) measured 831 ns against 826 ns for economy-64 and shared-64 median cost. [Attempt 2](https://github.com/devprogrmer/RouterX/actions/runs/51627448099/attempts/2) passed unchanged. No performance claim. |
| Assurance | [5697d0e](https://github.com/devprogrmer/RouterX/actions/runs/51628453766) delivered source and target reports but failed the existing Desktop advisory check. Preserve SEC-2 for chrono, glib and proc-macro-error. |
| Inventory | [7946d0a](https://github.com/devprogrmer/RouterX/actions/runs/51629154965) exposed six npm bundled entries without a standalone integrity field. [0040d69](https://github.com/devprogrmer/RouterX/actions/runs/51629725975) checked parent membership and archive integrity, then independently verified 36 kit files and five packages. [9422e9d](https://github.com/devprogrmer/RouterX/actions/runs/51632578360) added the UDP package, source helpers and profile manifest. Its verifier passed 37 kit files and six packages. |
| Maven metadata | [68b3f7e](https://github.com/devprogrmer/RouterX/actions/runs/51633077439/job/159596955366) resolved 84 of 84 POMs and matched 58 archives. [Independent verification](https://github.com/devprogrmer/RouterX/actions/runs/51633077439/job/159597955292) checked 37 kit files and six packages. Its subset check allowed missing matches. |

## Android archive completeness

[3ee092f inventory](https://github.com/devprogrmer/RouterX/actions/runs/51651005257/job/159656733325) passed 13 package tests and 11 distribution tests. The new cases cover metadata-only coordinates, shared and distinct variant digests, missing coordinates, missing downloads, duplicates, omissions and substitutions. Collection resolved 84 POMs and matched 58 archives. [Independent verification](https://github.com/devprogrmer/RouterX/actions/runs/51651005257/job/159657657470) passed 37 kit files and six packages.

The collector now fails if a measured runtime file has an unsupported extension, is unavailable or differs from its Gradle digest. The independent job compares the coordinate list with the union of the debug and release dependency graphs. Each package must report exactly the measured digests for its coordinate, once each. A dependency with no measured archive still needs a package record. The verifier compares android-inputs.json with the downloaded Android producer file.

The two counts measure different things. A POM describes a coordinate. An AAR or JAR supplies bytes. Matching those bytes does not establish that embedded notices cover all shipped code or that the final app contains the notices. See the per-profile notice evidence below. Keep distribution on hold.

Offline Graphify indexed the verifier and tests. The SQL parser remained unavailable after retry for control/internal/platform/001.sql and 002.sql. Both migrations were inspected directly and are outside the changed Python path.

## Redistribution evidence progression

| Revision | Hosted evidence and result |
|---|---|
| ec00b54 | [Inventory 51652817615](https://github.com/devprogrmer/RouterX/actions/runs/51652817615) and [register 51652817535](https://github.com/devprogrmer/RouterX/actions/runs/51652817535) passed. Private text drafts traced notices across 16 targets. Of 738 inputs, 660 had text. Three Cargo entries, 74 npm entries and the proprietary WDK input remained. |
| e31d8bb | [51653715439](https://github.com/devprogrmer/RouterX/actions/runs/51653715439) rejected the inventory command nested under the environment mapping. No inventory jobs ran. |
| 05a7aa4 | [51653834251](https://github.com/devprogrmer/RouterX/actions/runs/51653834251) passed the fixtures and Maven checks, then stopped because the minimal Rust installation lacked the expected root license files. No delivered notice evidence credited. |
| 48f3be9 | [51654244354](https://github.com/devprogrmer/RouterX/actions/runs/51654244354) and [register 51654244408](https://github.com/devprogrmer/RouterX/actions/runs/51654244408) passed. The compiler reported Rust 1.91.1 at ed61e7d7e242494fb7057f2657300d9e77bb4fcb. Retrieved missing license files at that exact commit. Read back 29 drafts, checked 13 delivery profile bindings, 37 kit files and six packages. |
| 017d0c9 | [51655085194](https://github.com/devprogrmer/RouterX/actions/runs/51655085194) passed private ZIP and source readback, license conjunction and alternative checks, Cargo and npm integrity comparison, archive validation and independent package reconciliation. The original delivery scopes contained 406 unique inputs, including the installer stub and plugin. 62 Maven records had only the standard Apache text. [Register 51655085219](https://github.com/devprogrmer/RouterX/actions/runs/51655085219) passed. |
| 33e28e3 | [51655656181](https://github.com/devprogrmer/RouterX/actions/runs/51655656181/job/159673126967) rejected a shared digest for the AndroidX lifecycle-common-java8 2.8.7 source and runtime JARs. The collector obtained 81 source JARs. No acceptance credited. |

[Commercial review](X04_COMMERCIAL_REVIEW.md) documents the proposed terms, version and package boundaries, external decisions and required evidence. Existing Gradle, Windows, Desktop, driver, Transport, monitoring, assurance and benchmark jobs were reused by revision and workflow comparison. No unrelated suite was dispatched. The inventory workflow retains its own mandatory regression checks. Tests accompanied the changes on hosted runners. No separate pre-fix red run is claimed for each fixture. Public logs, manifests and this record do not carry private third-party contact data.

## Delivery evidence at 70cb0c5a8ebba29d061af1debc67eb8d2c8c0dae

The [inventory job](https://github.com/devprogrmer/RouterX/actions/runs/51656159075/job/159673930959) generated the private files and verified their contents. The [independent job](https://github.com/devprogrmer/RouterX/actions/runs/51656159075/job/159674782472) reconciled the public records against the producer downloads, target membership, license choices and notice offsets. It has no access to private runner files. The [register](https://github.com/devprogrmer/RouterX/actions/runs/51656159025) checks the engineering ledger separately.

Each count below includes shared inputs. The same library may belong to multiple scopes. The last column is the digest of the private notice and source ZIP. A hold indicates a decision for review. Even a conditional item needs the recorded obligations fulfilled.

| Delivery scope | Inputs | Holds | Bundle SHA-256 |
|---|---:|---:|---|
| android/debug | 149 | 14 | `6c4d1f98a8fb595615fa06b49743c063c29e17079289718775234adde0866fea` |
| android/release | 148 | 14 | `41cea60d295c89fdd9c287720907c24f055d6416cfe5e390b80f67f431e3a039` |
| linux/routerx-control | 12 | 1 | `d417f09d66abce0c6abee89efe774a3588ec4178ea076a9ed319c168686508bc` |
| linux/routerx-install | 7 | 1 | `d06549574898fbfcdfd42b09adaab08068029d807e81c5c9a5428db6b68d6d69` |
| linux/routerx-link | 2 | 1 | `ddc221a07e3227c46a55c985e02ca3ec79841c7331bb27ef7e4fad08d69652d3` |
| linux/routerx-node-agent | 12 | 1 | `abd1b723c81cdbbe991ca9a845f5a9f9d61007feff0cb4ca8504e676a53d985f` |
| linux/routerx-platform | 20 | 3 | `5b9d218da5a9a7ccff2ce2ebce89cbf5c3cc8fbbd02e0fd46613cf1098591472` |
| linux/routerx-relay | 52 | 4 | `070a581b8a57f484b9daaaa6c597acae31c8432c87d0f1c9c802167326a21190` |
| native | 276 | 14 | `b616525ee86fa9090dc3b31dfd6875c091e89c746eb72822df017373f9d447af` |
| native-udp | 88 | 4 | `1caea28e2cb979d1d80566d59a87b972dcb72888e8923a1bffb4555ce3cdbc5e` |
| portal | 7 | 2 | `e0d7a4b6caf739ca843de0141093e77d7ed313b4560cf114190b4474f3382d64` |
| standard | 276 | 14 | `892588650d9649a01cddd69c97dd196cbc241da5484f9be3aa29ca1cf4a60f0d` |
| windows | 71 | 4 | `4fb330e1565a58771d0d14bc5cb72c2805c5350aca645bcf1c0a52d4905054de` |

### Review kit file identity

These hashes can be checked against KIT.SHA256 even after the hosted download expires. Retain the sanitized kit with the reviewed revision. Regenerate the private files in the approved environment before recording final decisions.

~~~text
fa5a27476d00e119cfbcbd8add61e388b0c5a99bd98a33bf18d55f8709e50b08  THIRD-PARTY-NOTICES.txt
135846450f4a979c4f7839e704803ac8815b2d3e0af629d0b8a5897ae2ecda0d  binary.cdx.json
dd740351ba7fde14f4b291f32722ab3a17ca30d29da3c89c2bd5007f4c23d752  candidate.json
a93aea27777c8475c32fd5194e5eab31bdf91d7f14e161c66182490cadd8cabd  manifest.json
6b269084cf920c307975ab5dff8ce09cc13fa68064e28359251c678c9a4051c9  provenance.json
5ec9cee58a41c64a4a4804c4e6ac6be0711042f6894e41bca7eea424cf3b8bcc  redistribution.json
0c0f1daf449f2668eb2ac822a3840bd2b798e54e94413ec7d967d7b0790f04b4  routerx.cdx.json
c610ed900f52a87a09c7c72e9ff60f76c519aee770a35317532a0875327162e6  source-inputs.cdx.json
624fc24618d4f99e7e2aadd3cdd6c64e79f701670efd64d58c4fa0a4c04bcac5  windows-licenses.json
3073601105f5adc61e0838d4b5fcc60480bef558b95c45e83dd0d32dd585a572  windows.cdx.json
~~~

### Acceptance boundary

- Hosted jobs passed 13 package tests, 17 distribution tests, four native staging tests and five measurement comparison tests. The inventory read 84 POMs, 58 measured runtime archives and 81 supplemental Maven source archives. Of the latter, 74 yielded notices or copyright headers. For AndroidX lifecycle-common-java8 2.8.7, the independent reader downloaded both URLs and checked the pinned digest, identical bytes and two metadata entries. Other unexpected classifier matches are rejected.
- The engineering source-input SBOM has 771 components comprising 742 package records and 29 scopes. The binary SBOM has 373 components. The checker reconciled 37 kit files, six packages and the 13 delivery profiles. A private content readback and independent public verification cover different evidence. Neither is a signed release attestation.
- All 406 distinct delivery inputs have one or more texts. 381 have conditional proposals and 25 have specific holds. Counts overlap across profiles. An upstream standard text may still require additional attribution. Across all 742 records, 625 are conditional and 117 are held. Neither of the two missing exact texts belongs to a delivery profile. The WDK is a proprietary build input. The later wasm-util text does not establish a copyright notice for 0.10.3.
- Both skill gates passed for 51 selections from 456 catalog files. These are structural checks. The register records partial evidence only. No success receipt or release approval. The [external decision list](X04_COMMERCIAL_REVIEW.md) identifies the E07 review, E01 signed inputs and E08 final approval still needed. SEC-2 was resolved separately at d4e1def.

## Kit digests at 99cd5ea

From the independent hosted kit manifest for 52188625926. These identify the engineering files only.

    11d86856fb9c32f5c1ae8c08107a33012297abce0b300998792a5a83487c45ff  binary.cdx.json
    cedb6de5bbf70a48a0636de7e4460532e36806045d8d9b98624ae4835b3d2b40  provenance.json
    8de24ac40f6cda07fe98e4e68f82756fb6a17fa940730237a3ee66eee451a2f4  redistribution.json
    046c8a4396571630c230bf52ace1d4c9915022fcab7f2ca050a95db378552ef4  source-inputs.cdx.json
