# RouterX Kernel Virtual Lab

Run the [workflow](../../.github/workflows/kernel-lab.yml) for a W02 infrastructure check. On the default branch choose **Actions → RouterX Kernel Virtual Lab → Run workflow**. Until integration, use the linked branch run or its **Re-run all jobs** control. A change to the lab workflow, guest, aggregator or lab tests also triggers a run on the lab branch, main and pull requests. An unrelated change does not trigger the lab. Run the lab manually after changing a reusable Windows producer if combined evidence is needed.

## What a green run demonstrates

| Job | Evidence and limits |
| --- | --- |
| policy | Static dispatch and CI mapping checks, ShellCheck, refusal of failed, skipped, missing and cancelled jobs, invalid host measurements and absent or mismatched boot markers. |
| guest | Isolated ephemeral Linux x86-64 guest using KVM, Q35, 2 vCPUs, 4 GiB RAM, UEFI, a temporary TPM 2.0 and a blank sparse 64 GiB disk. No network device. The initramfs checks guest architecture, EFI and the TPM version, prints the revision, then powers down. A sparse disk does not reserve space or demonstrate installed OS compatibility. |
| driver / compile | Pinned WDK, Windows WFP policy and rollback, package validation and simulated maintenance. This run never loads the SYS. |
| service / verify | Existing Windows service suite, including authenticated loopback relay fixtures and independent direct traffic. The [excluded-process checks](../../windows/service/examples/ports/direct.rs) compare the socket bound in the child with the peer observed at the destination. |
| summary | Requires all four jobs to succeed on this workflow and the guest marker to match the run SHA. See the job summary and seven-day kernel-lab JSON artifact for provenance, available disk MiB and explicit unverified fields. The report is diagnostic. No Windows VM or credentials are exported. |

Use the existing [synthetic game suite](GAME_QUALIFICATION.md) for multi-node transport and failure tests. The Linux probe and Windows producers run on separate hosted machines. They do not form a live tunnel between guests.

## Remaining W02 work

Nested virtualization is [experimental on GitHub](https://docs.github.com/en/actions/concepts/runners/github-hosted-runners). The first observed capacity cannot guarantee the next runner. An unavailable accelerator, firmware, TPM or guest proof fails this lab. Check the guest log before requesting another run. No software emulation fallback or change to host boot protections is allowed.

A Windows experiment still needs a Windows image licensed for this CI use, private provisioning outside Git, and an authorized matching driver package suitable for the guest. No image, key, remote URL input, license workaround or driver-loading step is included. Before reporting native isolation, demonstrate simultaneous selected and excluded processes sharing a destination, verify relay and origin observations and original destinations over TCP and UDP in both families, then check teardown and recovery. Keep E01 signing, E02 physical qualification and commercial compatibility independent. Never promote W02 from this report.

## Hosted record

[First attempt](https://github.com/devprogrmer/RouterX/actions/runs/52822424202) booted Linux, but UEFI console escape sequences shared the marker line. The exact-line check failed and the summary rejected the attempt. The superseding push cancelled the unfinished Windows service job. Preserve this result. The guest now starts the marker on a fresh line and checks TPM 2.0.

[Hosted run 52822873648](https://github.com/devprogrmer/RouterX/actions/runs/52822873648) on `d074ecb7ecfa01891db09ede751d30f2c70d174f` passed all five jobs. Initial wait 22 s. The first policy result arrived at 27 s, and the workflow finished in 589 s including the wait. One complete sample, no p95 claim. [Guest](https://github.com/devprogrmer/RouterX/actions/runs/52822873648/job/163513035729) took 23 s with QEMU 8.2.2 and measured 86,742 MiB free before boot. [WDK job](https://github.com/devprogrmer/RouterX/actions/runs/52822873648/job/163513036188) took 65 s. [Service](https://github.com/devprogrmer/RouterX/actions/runs/52822873648/job/163513036212) took 552 s. Logs contain ten same-endpoint direct checks plus four active/stopped UDP update and 64 KiB TCP download confirmations on IPv4 and IPv6 loopback. [Report](https://github.com/devprogrmer/RouterX/actions/runs/52822873648/artifacts/18271437593) retained for seven days.

## Review scope

W02 remains partial. This change creates no acceptance receipt. CheckPlan selected 45 files from 504 local entries, including overlapping sources. Provider metadata was reviewed separately. Guidance applied to restricted runner permissions, exact boot evidence, controlled subprocess lifetime, existing Windows contracts, negative tests and revision-linked results. Offline Graphify still reports five SQL parser omissions. No SQL changes. Direct workflow and source inspection supplement indexing.

bash-defensive-patterns, ci-cd-and-automation, code-review-and-quality, coverage-analysis, debugging-and-error-recovery, debugging-strategies, documentation-and-adrs, gha-security-review, git-workflow-and-versioning, github-actions-templates, graphify, incremental-implementation, linux-hardening, linux-network-admin, linux-troubleshooting, modern-python, pipeline-security, python-testing-patterns, routerx-anti-cheat-compatibility, routerx-architecture, routerx-autonomous-workflow, routerx-benchmark-integrity, routerx-checkpoint, routerx-context-optimization, routerx-cross-platform-testing, routerx-graphify, routerx-network-leak-prevention, routerx-network-resource-exhaustion, routerx-network-testing, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-release-engineering, routerx-release-regression, routerx-skill-enforcement, routerx-skill-security, routerx-windows-driver-security, routerx-windows-networking, security-preflight, shellcheck-configuration, supply-chain-risk-auditor, technical-writing, test-driven-development, windows-hardening.

The structural Verify check passed for W02 at the tested revision. The check validates the evidence format only.
