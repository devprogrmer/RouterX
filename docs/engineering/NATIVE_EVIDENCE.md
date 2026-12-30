# Windows hosted evidence for W01, W02 and W06

[Collector 6960c5d](https://github.com/devprogrmer/RouterX/actions/runs/52826570581) read the three completed main producers for `69fe75e665ea8e19c7990ef617620c6bb8672a0b`. The [sanitized report](https://github.com/devprogrmer/RouterX/actions/runs/52826570581/artifacts/18272093038) records the collector and tested revisions separately. One sample took 30 seconds including a 2 second initial wait, 10 seconds of policy checks and 15 seconds of collection. This measures evidence reuse only.

| Task | Successful hosted evidence | Still unproven |
| --- | --- | --- |
| W01 | [Driver](https://github.com/devprogrmer/RouterX/actions/runs/52790907739) version checks, unsigned trust rejection, context rejection, filter rollback and simulated unload | Signed kernel load and integration with the installed service |
| W02 | [Windows](https://github.com/devprogrmer/RouterX/actions/runs/52790907511) configured relay for TCP and UDP, IPv4 and IPv6, ten same-endpoint direct peer observations, direct updates and downloads during and after forwarding | Transparent interception of selected processes on a real signed stack and concurrent interactive logons |
| W06 | [Desktop](https://github.com/devprogrmer/RouterX/actions/runs/52790907585) real NSIS install, repair, rollback and removal with simulated driver, matching inventory checks | Signed package lifecycle, physical upgrade, restart and recovery |

## Run again

After integration into the default branch, run **Windows native engineering evidence** from main. Select a full main SHA with completed Windows service, Windows WFP driver and Desktop workflows. A blank revision uses the workflow SHA. All three must cover the same revision and still have live evidence. Use the existing producer workflows to refresh missing results for the target revision. A push on the lab branch replays the historical candidate above and fails when its required evidence expires. PRs and routine main pushes touching the listed policy files run policy checks only.

The read-only job validates repository, main branch, event, workflow paths, latest attempts, runner labels, job sets, steps, artifact digests and expiry. It reads completed logs without executing downloaded artifacts or saving raw logs. Negative controls reject missing evidence including individual address-family and active/stopped observations. The separate [KVM probe](KERNEL_LAB.md) boots Linux only.

## Acceptance boundary

The report grants no acceptance. Retain the P02 same-revision checks in tools/release_scope.py, individual receipts, Windows prerequisites, E01 signing and E02 approval. Never treat a Linux boot or simulated lifecycle as a successful Windows kernel run. The independent U02/U03 policy does not apply here.

CheckPlan used 45 selections per task across 504 discovered entries with the same scoped runner, source and documentation guidance listed in [the lab review](KERNEL_LAB.md). Offline graph coverage retains the known SQL parser omissions. No SQL changed.
