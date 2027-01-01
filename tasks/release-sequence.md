# RouterX incremental release policy

The first final target is **0.0.1**. The existing 0.0.1-rc.1 package stays a candidate. No build, branch, test or calendar date advances the published version. Start from the last approved final version. Advance the patch by one after a final release. Carry 9 to the next minor and 9.9 to the next major. This is a RouterX planning convention. It does not imply API compatibility or authorize a milestone.

## Release sequence

0.0.1 → 0.0.2 → 0.0.3 → … → 0.0.9 → 0.1.0 → 0.1.1. All existing features, [J19–J35](future-releases.md), Q01–Q12 and [panel automation](operator-automation.md) ship together subject to every applicable gate. Subsequent versions cover maintenance and newly approved changes. Preserve upgrade, regression, rollback, signed artifact, compatibility and field evidence at every step.

## Release management contract

Q10 and H04 use the read-only [proposal helper](../tools/propose_version.py) as a reference. Given a final 0.0.2 the next target is 0.0.3. For a candidate supply an explicit stage. Optional alpha, beta and rc stages start at 1, increment on repetition and reset on advancement. Finalizing 0.0.1-rc.1 proposes 0.0.1, never 0.0.2. Reject regressions, malformed numbers and reused published labels. The release service must check uniqueness and recheck the current revision before approval.

The MCP and admin proposal must show current and proposed labels, reason, change list, bilingual notes, source SHA, target platform, artifact digest, test evidence, outstanding gates and rollback target. Reject concurrent stale proposals. Audit author, independent approval and outcome. Test cancellation, failed promotion, retries and rollback without consuming an unpublished number. No suggestion can sign, publish or change a user installation.

Keep signed Windows release sequences, Android versionCode and update trust floors independent and monotonic. Pass only canonical numeric triples to the existing Windows management comparator. Keep prerelease labels in candidate metadata and existing packaging flows. Never relax signature checks or downgrade protection. Keep published history immutable after recovery. Require [release gates](../RELEASE_GATES.md) and E08 for each publication.
