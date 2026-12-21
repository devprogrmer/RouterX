# RouterX skill receipt gate (v1)

This extends the local `SKILL_GOVERNANCE.md` process into the existing hosted acceptance register. It does not modify product code, runner permissions, existing acceptance tests, checkpoint recovery, scope, or release criteria.

- The fixed activation revision in `SKILL_RECEIPT_BASELINE.json` is the committed HEAD at installation. Existing ledger rows in that revision are grandfathered, not retroactively certified. Uncommitted new success rows are not grandfathered. Never move or delete the baseline to bypass the gate.
- Before each task: Discover, classify, read/screen relevant skills, and CheckPlan as already required. Preserve private plans in Git metadata. Recheck relevance when scope or catalog changes.
- After revision-specific hosted validation, update the private plan with actual instruction evidence and current `verified_revision`. In `acceptance_evidence`, include the exact tested Git SHA, numeric GitHub run ID, workflow suite and test path from the acceptance ledger. Report pending/failed checks honestly.
- Before adding any engineering `success` acceptance row, export a sanitized receipt with the existing PowerShell (example placeholders only; replace all values with real evidence):

```powershell
powershell -NoProfile -File tools/export-skill-receipt.ps1 -TaskId T03 -Revision <tested-sha> -Suite transport -RunId <real-run-id> -TestPath <actual-test-path>
```

The exporter runs the existing structural Verify gate, checks task identity/current HEAD and plan/catalog consistency, and writes one JSON receipt for the exact acceptance row identity. If the hosted revision precedes current HEAD, do not reset or discard work: review the revision gap against source and acceptance requirements. Only if still valid, record both SHAs and the rationale in private acceptance evidence and use `-ReviewedOlderRevision`. Otherwise run the required hosted validation for the relevant new revision. Both revisions are recorded; CI checks ancestry, not semantic equivalence.

Review the exported names and counts before staging the receipt together with the corresponding acceptance update. Never stage private catalogs/plans or personal paths. Keep sanitized engineering summaries and real hosted acceptance evidence as before. No commits or pushes are made by the exporter.

The existing `tools/work_register.py` now invokes `skill_receipt_gate.py` on hosted runs, after existing acceptance checks. Every engineering success row appended after activation requires a structurally valid matching receipt, including rows from earlier post-activation commits. A missing/malformed/mismatched receipt causes the register job to fail. Owner-only external gates and failure/partial rows retain their existing handling. Existing recovery checkpoints remain available even for incomplete tasks.

The receipt is not a signature, cannot prove that the model applied instructions truthfully, cannot detect every unsafe skill, and cannot prove that an older tested revision is semantically equivalent to current code. It contains hashes and counts of private evidence, not that evidence itself; independent review and existing hosted validation remain essential. Anyone authorized to edit the source or receipts could bypass/fabricate this structural control. Branch protection and required CI checks are separate settings not changed here. Do not mark a task verified based on a receipt alone. Keep the single-agent, free-hosted-only, no-unapproved-dependency, offline Graphify and owner-scope rules.

P02 preserves committed receipt files across the workflow comparison with PRIOR. Add a new receipt for new evidence. Modification, type change, removal or rename of an existing receipt fails the register even if the replacement would pass schema validation. This compares committed snapshots and does not attest intermediate commits or validate intent.
