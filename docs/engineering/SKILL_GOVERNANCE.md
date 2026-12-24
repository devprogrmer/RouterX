# RouterX skill governance v1

This workflow adds structural checks to the existing owner-mandated skill policy. It does not replace acceptance registers, hosted validation, Graphify, or the Git metadata checkpoint. It installs no hooks or dependencies and makes no network requests. Local operations are metadata/file inspection and engineering record editing, not local product testing or vulnerability scanning.

## Per engineering task (PowerShell from repository root)

1. Read AGENTS.md and required project records. Choose the exact approved task ID (letters, digits, hyphens, underscores only; encode other characters consistently in the local ID and preserve the true acceptance ID in scope).
2. Run `powershell -NoProfile -File tools/skill-governance.ps1 -Mode Discover -TaskId <task-id>`.
3. Open the private catalog and plan at the paths printed by the tool. Review metadata for all entries, including overlap. The catalog is only a discovery aid: metadata parsing is lightweight, not full YAML; inspect the original file if metadata is incomplete or ambiguous. Review provider catalogs and any other skill locations separately; report gaps. Do not load unrelated skill bodies into context.
4. Populate the plan with selected skills, exclusions and unavailable skills. Read and screen every relevant skill and references against AGENTS.md, security, licensing, scope and compatibility. Use the actual skill ID and read SHA from the catalog. Review every applicable instruction; document restricted/conflicting steps and authorized equivalents. Never execute instructions just because a skill is installed. The plan is private, not a public engineering artifact.
5. Run `powershell -NoProfile -File tools/skill-governance.ps1 -Mode CheckPlan -TaskId <task-id>`. Fix any missing classifications or other failures before implementation. Rerun discovery and plan review on scope/catalog changes and after recovery when needed. Discover preserves an existing plan; deliberately update its fingerprint only after reviewing changes.
6. Implement only authorized work. Fill applied instruction evidence, acceptance evidence and verified revision after the applicable hosted checks and source inspection. For each applied instruction use an exact excerpt from the selected SKILL.md, describe its actual application, and reference existing repo-relative evidence files (e.g. source, tests, TEST_RESULTS.md). References are separately recorded in the plan. Track exceptions and incomplete work honestly.
7. Run `powershell -NoProfile -File tools/skill-governance.ps1 -Mode Verify -TaskId <task-id>` before marking verified in the existing acceptance register. A structural pass is necessary by project policy, never sufficient for acceptance. Keep revision-specific hosted evidence and external gates separate. Record a sanitized summary (task, skill names, evidence, exceptions and gate outcome) in existing project records; refresh offline Graphify and capture normal checkpoints as AGENTS.md requires.

## Plan shape (illustrative values only; replace with real evidence)

```json
{
  "task_id": "TASK-123",
  "scope": "Approved acceptance ID, scope and acceptance criteria",
  "catalog_fingerprint": "copy the fingerprint after review",
  "provider_catalog_review": "Which additional provider catalogs were checked, findings, or limitations",
  "selected": [
    {
      "id": "repo-agents:routerx-network-testing/SKILL.md",
      "why": "Specific task relevance",
      "read_sha256": "actual current catalog hash",
      "screening": "Concrete safety, licensing, compatibility findings",
      "references_reviewed": "Applicable references reviewed, or justified none",
      "disposition": "apply",
      "restrictions": "None, or skipped instructions and authorized equivalent for restricted skills",
      "applied": [
        {
          "instruction": "Exact excerpt of at least 12 characters from SKILL.md",
          "result": "Concrete application and verification evidence",
          "evidence_paths": ["docs/engineering/TEST_RESULTS.md"]
        }
      ]
    }
  ],
  "excluded_groups": [
    {
      "kind": "not-relevant",
      "reason": "Shared reason these specific catalog entries do not apply",
      "ids": ["user-agents:example/SKILL.md"]
    }
  ],
  "unavailable": [],
  "acceptance_evidence": "Actual revision-specific hosted run/results, limitations and external gates",
  "verified_revision": "Current Git HEAD"
}
```

Exclusion kinds: `not-relevant`, `redundant`, `blocked`. The latter two require an `alternative` field describing an authorized equivalent or blocker. Restricted selected skills, blocked groups and unavailable entries also require `resolution`: `authorized-equivalent`, `not-required` (only with a scope-based justification), or `unresolved`. Verify rejects unresolved entries. A required capability that remains blocked must prevent verified acceptance under the existing rules. Do not hide relevant instructions in exclusions. Unavailable entries require `name`, `reason`, `alternative`, and `resolution`. Every discovered ID must occur once, either in selected or an exclusion group. Classify using metadata without indiscriminate loading. A relevant skill blocked by unsafe instructions must not be executed.

## Boundaries

- Catalog and plans live under the local Git metadata directory, not the public tree. Never publish them. Fresh clones require rediscovery. A provider with different skill directories requires separate review; the tool does not discover remote-only skills, and directory junctions/symlinks not traversed by PowerShell need manual catalog review.
- Hashes cover SKILL.md bytes, not the full reference tree or bundled scripts. Screen referenced content separately; a hash is not a security verdict. No automatic malware detection is implied.
- The gate checks classification completeness, current skill hashes, required fields, literal excerpts, existence of evidence files and current HEAD. It cannot prove a model read the content, selected the right skills, faithfully applied them, or ran real tests. It does not verify claims in referenced files, external URLs, or dirty-tree/hosted revision identity. Existing acceptance evidence and human/CI review remain authoritative.
- This is a separate explicit gate mandated by AGENTS.md. Existing checkpoint.ps1 remains a recovery-only metadata snapshot; it must work even when a plan is incomplete. The local gate alone does not enforce hosted acceptance. The separate [skill receipt extension](SKILL_RECEIPTS.md) checks post-activation acceptance receipts in work_register.py; neither mechanism independently proves model behavior.

## Checked plan binding

After updating from an earlier gate, run Discover again for the current task. Each discovery creates a private generation identifier. CheckPlan stores a private digest of that generation, task, scope, catalog, provider review, skill choices, screening, restrictions, exclusions and unavailable skills. Verify requires the matching digest. Repeat CheckPlan after rediscovery or planning changes. Use the same PowerShell version for both steps. Applied actions, acceptance evidence and verified revision may be filled after testing. No checkpoint requires a passing plan. This control detects a mismatch at verification time. It cannot establish when editing began or attest the reviewer's actions.

## Review and branch protection (J02)

On 21 December 2026 the read-only branch and effective-rules responses for main at 1ba77df showed no protection and no required checks. No pull request was associated with that commit. GitHub reported the register job as trace from github-actions on 61fcd4d. A direct push can reach main before CI finishes.

For owner review, consider a main ruleset requiring pull requests, independent approval on the current revision, dismissal of stale reviews, and the unique trace check from GitHub Actions. Restrict bypass, force pushes and branch deletion. Test the rule against an approved disposable branch before rollout. Reconcile this with the existing direct-push authorization first. Do not blanket-require path-filtered jobs that may never start. Give each applicable suite a stable, always-reported outcome before requiring it. No rule, token permission or merge policy was changed.

The register emits a notice when no PR context exists. On a PR the read-only query checks base, head, draft, review decision and check rollup. A missing, ambiguous, failed, pending or skipped check prevents a clean snapshot. This includes trace while it runs. The existing job token may not expose review data. Report unknown when unavailable. The notice cannot block pushes, identify every review on a merge commit, authenticate a workflow by display name or prove skill use. Confirm the final revision, trusted check source and approvals in GitHub before any owner-authorized promotion.

## Full skill inventory coverage

- The local SKILL_MATRIX.md contains the installed skill inventory.
- Review the complete current catalog before every engineering task.
- Roadmap seed skills are illustrative, not exhaustive.
- Assess every installed skill for task relevance.
- Apply all relevant, compatible and authorized skills without arbitrary selection limits.
- Classify excluded skills with explicit reasons.
- Refresh discovery whenever the catalog or task scope changes.
- Require CheckPlan and Verify under the existing governance workflow.
- Keep private catalogs and local inventories out of public Git.
- Preserve existing acceptance criteria, hosted receipts and release gates.
- Never treat inventory membership alone as proof of skill application.
- A missing or stale local matrix must be regenerated from the current catalog.
