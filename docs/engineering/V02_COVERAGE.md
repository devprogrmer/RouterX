# V02 coordinated multi-node failure and recovery

## Before, main 59d372c

[Transport 51763062917](https://github.com/devprogrmer/RouterX/actions/runs/51763062917) at 5a7757b passed. Only acceptance records changed through 59d372c. Job 160022557759 exercised the following independent checks.

| Existing coverage | Remaining gap |
| --- | --- |
| lab/managed.sh delivered 160 echoes over five links, 192 during signed route repair, then 96 on surviving paths | Ended with the primary egress disconnected. No recovery interval or sustained session across failures. |
| lab/enrollment.sh rejected CSR substitution, replay and wrong assignment. It renewed a near-expiry leaf, restarted without bootstrap, refused a partitioned writer, retried failed distribution and restored generation 3 while rejecting generation 2 | Demonstrate a real NotAfter crossing and rejection while other clients continue. |
| lab/revocation.sh withdrew a healthy peer in 2519 ms, bounded a partitioned peer by its 24 s lease plus 3 s tolerance and verified CA replacement | Combine lost control, crashed node and a failed snapshot installation with real forwarding. |
| tests/forwarding/paired.rs delivered 4/4 echoes in both active modes across dual outage and rejoin. Mobility delivered 715/720 UDP replies | Measure persistent client interruption, isolation and resource restoration across the same multi-node fault sequence. |

## After, acceptance procedure

The existing hosted Transport job invokes lab/verify.sh and lab/managed.sh. The latter now sources lab/recovery.sh. No new dependencies, product changes or external peers. All addresses belong to a private bridge and six agent namespaces with no uplink. Disposable runner credentials remain in the private fixture directory. The old F04 and F05 checks remain active.

1. Keep three bound UDP clients open on nodes 1, 2 and 5. Check full source, destination, sequence and body. Both red clients prefer 3 and retry on 4 after 120 ms. Blue must use 6. Every phase tests a forbidden cross-pool send and requires an unreachable route.
2. Disable bridge leg 3. Require both red clients to use their alternative, then kill the controller and the isolated node's watch parent. Verify namespace and executable before signaling. Require the child to remove its link, routes and firewall table. Restore the physical leg while control is absent.
3. Require fresh pulls to fail with control offline and again with the listener up but snapshot missing. Restore the exact last signed snapshot. Require a successful pull with unchanged generation. The separate enrollment test covers forward-generation rollback and stale refusal.
4. Sign an eight-second client certificate for the same CSR. Verify it and pull successfully, then wait for actual expiry, require an expiry diagnostic and refuse a fresh pull. Denials must leave the generation file unchanged and no forwarding resources. Restore the valid credential and restart the agent.
5. Require 32 consecutive primary echoes per client, a different interface index, ten directed peer routes and no cross-pool reachability. Stop all owners. Check all six overlays for leaked devices, routes and tables. Drain and delete the seven namespaces.

The probe uses a fixed phase order, four consecutive observations per fault barrier, 40 ms spacing after completion, a 75 s overall probe limit and monotonic timestamps. First fallback must occur within 3 s of the partition marker and first restored echo within 12 s of the restart marker. These are fixture bounds. Primary gap spans the last good primary reply to the first restored one, including deliberate downtime. Service gap includes polling and fallback delay. Counts depend on scheduling. Late primary responses cannot earn delivery credit. Retry selection here belongs to the test client. Production failover is checked separately by the paired forwarding suite. No physical ISP, production SLA or real game performance inference.

## Hosted results

[Transport 51766221717](https://github.com/devprogrmer/RouterX/actions/runs/51766221717) passed all three jobs on attempt 1 at 089a3e18026c4e81698723fbf47c58da21fba7da. [Source assurance](https://github.com/devprogrmer/RouterX/actions/runs/51766221763) and the [implementation register](https://github.com/devprogrmer/RouterX/actions/runs/51766221638) passed.

[Managed mesh, job 160032689536](https://github.com/devprogrmer/RouterX/actions/runs/51766221717/job/160032689536) recorded these observations. Times are milliseconds. A dash means the client did not undergo that transition.

| Ingress | Logical replies | Primary | Alternate | First fallback | Max service gap | Primary gap | Restore |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 121/121 | 38 | 83 | 141.8 | 163.5 | 13374.9 | 2104.5 |
| 2 | 121/121 | 38 | 83 | 135.7 | 162.9 | 13381.1 | 2104.5 |
| 5 | 367/367 | 367 | 0 | — | 42.3 | — | — |

The three clients received 609 replies for 609 logical requests. They sent 775 datagrams for these requests because 166 primary attempts timed out and required an alternate. No late replies were observed. Cross-pool negative probes and the existing 160, 192 and 96 echo checks are separate. The primary outage includes the intentional certificate wait.

- Crash cleanup took 198 ms. The interval from initiating controller failure through a successful pull after snapshot restoration was 1894 ms, including deliberate fault phases. Offline, missing snapshot and expired identity attempts failed with unchanged generation and no newly installed routes or devices.
- The same short-lived client identity succeeded before expiry and failed after it. The restored credential recovered both red paths. Each of three clients completed at least 32 consecutive primary echoes. Six agents and ten directed peer routes were restored. Shutdown took 402 ms through withdrawal of all six devices, tables and overlay route sets. All seven owned namespaces drained and were deleted afterward.
- The enrollment suite rejected mismatched CSR, replay and wrong assignment. Automatic renewal and restart passed. The issuer recovered identical bytes after three failed deliveries and rolled back the approved configuration at generation 3, refusing stale distribution. Revocation withdrew the reachable peer in 2575 ms and removed the partitioned worker within the 24 s lease plus 3 s tolerance. CA replacement and stale issuer rejection passed.
- Native paired active-active and active-passive forwarding each delivered 4/4 unique echoes through failover, dual outage and rejoin. NAT rebind passed. The separate mobility test lost 5 of 720 UDP replies and saw a maximum interval of 300 ms. Same-mapping reconnect passed and terminal loss rejected ten changed mappings.
- [Fabric comparison job 160032689200](https://github.com/devprogrmer/RouterX/actions/runs/51766221717/job/160032689200) measured median managed repair at 2907.903 ms and partition repair at 4913.594 ms over four rounds each. Those timings include MTU drift detection and the partition fixture's deliberate four-second hold where applicable.
- V01 seed 22017 reproduced 56/80, 56/80 and 80/80 unique direct, single and dual deliveries. Asymmetric IPv6 again returned 32/32 in 513 ms at 511 kbit/s. Original V01 records remain unchanged.

## Governance and boundaries

CheckPlan and Verify passed for 75 selected skill files out of 456, with 381 exclusions. The [sanitized receipt](skill-evidence/V02-089a3e18026c4e81698723fbf47c58da21fba7da-transport-51766221717-022b1e8a7c7417e339b96f55.json) lists all entries including the two Graphify installations. The separate provider review covered 43 cached plugin skill files. Applied relevant instructions through single-agent source review, offline Graphify and existing hosted CI. No local test runs, new tooling, production credentials or external network targets. Graphify still reports missing SQL parsing for platform 001 and 002 and partial Android inventory and Windows stage parsing. The lab, agent, actuator and sync sources were inspected directly. No V03 work was started.
