# Fabric pair lifecycle comparison · F01

## Scope and license review

On 18 December 2026 GitHub identified both repositories as AGPL-3.0. The comparison uses the projects' public descriptions after checking license metadata. RouterX uses its own workers for every sample. No external implementation, binary, configuration or benchmark result was imported. These experiments cannot rank the named products.

| Reference and pinned license | Design question | RouterX baseline |
|---|---|---|
| [BackPack](https://github.com/AminMGMT/BackPack) · [license](https://github.com/AminMGMT/BackPack/blob/3a25f42378f5d34c06c4f606e5e6880659681656/LICENSE) · blob 0ad25db4 | What does a throughput-oriented pair cost when both endpoints have prior authorization? | Start both standalone link workers concurrently. |
| [EZTunnel](https://github.com/B3hnamR/EZTunnel) · [license](https://github.com/B3hnamR/EZTunnel/blob/d717094cb0dfa6237e8cf87ed65cfc83fbb40a8a/LICENSE) · blob fe6b9036 | How much does guided two-server setup add when one endpoint must report ready first? | Wait for egress readiness before starting ingress. Exclude operator typing and decision time. |

These are conceptual controls. The common data plane holds the carrier, payload, endpoints and authorization policy fixed. The managed alternative starts both native agents concurrently. They pull the signed allocation over mTLS and supervise their own link workers. We expect independent setup and supervised reconvergence to have different costs. Only the managed profiles may repair automatically. A fourth profile isolates the effect of losing the controller during managed recovery.

## Reproduction and interpretation

Run the Transport workflow at the tested revision on a standard GitHub-hosted Ubuntu 24.04 runner. The fabric-comparison job builds the pinned Go toolchain targets and runs [the harness](../lab/fabric_compare.py). No secrets or external servers are needed. The job summary and logs include each observation and the median per profile.

- Four rounds rotate the initial order concurrent, guided, managed, partition by one place each round. Each profile occupies each position once. Traffic is deterministic with no random seed. Each sample has fresh ephemeral keys and two new namespaces with only a veth underlay, loopback and the leased link. The managed controller listens in the egress namespace.
- Setup runs from first peer launch through a verified 1,024-byte UDP echo. It includes local readiness polling, probe launch and handshake. It excludes key generation, prior signing, namespace provisioning and bringing the controller online.
- The first echo warms the link. Then 4,096 numbered 1,024-byte messages travel in windows of eight with exact echo verification, tolerating reordering within each window. Goodput counts the outbound application bytes once, in decimal Mbit/s over the full exchange interval. It includes Python and scheduling overhead. The same test follows recovery.
- Change ingress MTU from 1,320 to 1,280. Recovery starts immediately before the change and ends at the first correct echo after a new interface index, expected MTU and route are observed. For standalone workers the harness waits for withdrawal and immediately relaunches the ingress worker. Human response delay is excluded. Managed agents must repair unaided. In the partition profile only controller TCP is rejected for four seconds. The ingress interface must be absent before connectivity returns. The recovery interval includes this fault.
- Every run must complete all 16 samples. Keep outliers. Any failed echo, wrong link, missing withdrawal, lingering interface or process, or timeout fails qualification. Socket timeout is four seconds, link polling is bounded at 16 seconds and the job has a ten-minute limit. A failed run cannot supply a passing comparison.
- A shared virtual CPU, kernel scheduling, subprocess launches, polling intervals and four samples per condition limit interpretation. These numbers characterize a hosted synthetic workload. Capacity, tail latency, ISP behavior and product comparisons require separate evidence.

## Hosted observations

[Transport 50300313368, job 155152430579](https://github.com/devprogrmer/RouterX/actions/runs/50300313368/job/155152430579) passed on b0495fc5bf6d9cf209528c58ebff73a3d30f39b1. The log retains all 16 observations. The table shows medians across the four positions.

| RouterX profile | Setup ms | Payload Mbit/s | Recovery ms | Recovered Mbit/s |
|---|---:|---:|---:|---:|
| Concurrent | 147.866 | 536.843 | 1016.563 | 517.383 |
| Guided | 157.698 | 525.286 | 1065.265 | 504.329 |
| Managed | 148.092 | 546.949 | 2919.480 | 524.545 |
| Managed with controller partition | 146.586 | 544.630 | 4887.691 | 508.918 |

The guided readiness barrier added about 10 ms to the median setup in this run. Initial goodput ranges overlap across profiles. Standalone repair benefited from immediate harness intervention. The managed agent waited for reconciliation, with a median recovery near its three-second polling period. Across the four partition samples, recovery took 4,883.890–4,901.141 ms including the four-second outage. The observed tradeoff favors supervision for unattended repair while exposing a measurable wait for fresh authorization. Shortening that wait needs separate retry and control-load qualification.
