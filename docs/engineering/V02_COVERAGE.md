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
