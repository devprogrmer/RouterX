# RouterX incremental release policy

The first final target is **0.0.1**. The existing 0.0.1-rc.1 package stays a candidate. No build, branch, test or calendar date advances the published version. Start from the last approved final version. Advance the patch by one after a final release. Carry 9 to the next minor and 9.9 to the next major. This is a RouterX planning convention. It does not imply API compatibility or authorize a milestone.

## Release sequence

| Series | Planned sequence and focus |
|---|---|
| 0.0.x | 0.0.1 core product and Q01–Q12 MCP, 0.0.2 field fixes (J19), 0.0.3 performance, 0.0.4 network stability, 0.0.5 UX, 0.0.6 resource usage, 0.0.7 operator improvements, 0.0.8 reporting, 0.0.9 stabilization |
| 0.1.x | 0.1.0 ISP baseline (J20–J21), 0.1.1 provider recognition, 0.1.2 map refinements, 0.1.3 regional detail, 0.1.4 route advice, 0.1.5 incidents, 0.1.6 peak hours, 0.1.7 prediction quality, 0.1.8 data quality, 0.1.9 stabilization |
| 0.2.0–0.2.9 | Network diagnostics and prediction (J22–J24) |
| 0.3.0–0.3.9 | Multiple connections and link control (J25–J26) |
| 0.4.0–0.4.9 | Dedicated model evaluation and support (J27–J28) |
| 0.5.0–0.5.9 | Team and commercial features (J29–J31) |
| 0.6.0–0.6.9 | Specialist profiles and review isolation |
| 0.7.0–0.7.9 | Learning and drift evaluation |
| 0.8.0–0.8.9 | Controlled staging automation |
| 0.9.0–0.9.9 | Reliability, security and readiness |
| 1.0.0 → 1.0.1 | J32 stability review, then maintenance |
| 1.9.9 → 2.0.0 | J33–J35 platform expansion after qualification |

Intermediate patches refine the baseline. Keep every existing acceptance requirement at its assigned version. Do not ship empty builds to reach a target or postpone urgent fixes to a thematic slot. Hold a proposed milestone until qualified. Escalate an urgent out-of-sequence release to the owner. Preserve the [future checklists](future-releases.md) and [MCP contract](mcp-agents.md).

## Release management contract

Q10 and H04 use the read-only [proposal helper](../tools/propose_version.py) as a reference. Given a final 0.0.2 the next target is 0.0.3. For a candidate supply an explicit stage. Optional alpha, beta and rc stages start at 1, increment on repetition and reset on advancement. Finalizing 0.0.1-rc.1 proposes 0.0.1, never 0.0.2. Reject regressions, malformed numbers and reused published labels. The release service must check uniqueness and recheck the current revision before approval.

The MCP and admin proposal must show current and proposed labels, reason, change list, bilingual notes, source SHA, target platform, artifact digest, test evidence, outstanding gates and rollback target. Reject concurrent stale proposals. Audit author, independent approval and outcome. Test cancellation, failed promotion, retries and rollback without consuming an unpublished number. No suggestion can sign, publish or change a user installation.

Keep signed Windows release sequences, Android versionCode and update trust floors independent and monotonic. Pass only canonical numeric triples to the existing Windows management comparator. Keep prerelease labels in candidate metadata and existing packaging flows. Never relax signature checks or downgrade protection. Keep published history immutable after recovery. Require [release gates](../RELEASE_GATES.md) and E08 for each publication.
