# RouterX engineering rules

One primary agent only. Clean-slate commercial gaming GPN, not a general VPN, PWA or research demo. Preserve user changes. MASTER_PLAN.md and the owner's approved detailed prompt govern scope; do not silently change stack or requirements.

## Verified prerequisites are mandatory

For U02 and U03, V is [Engineering Verified](docs/engineering/ACCEPTANCE_LEVELS.md). Keep Release Qualified as a separate same-candidate decision. Preserve the main-only ledger, hosted register validation, skill receipts and all commercial, physical, signing, rights and owner obligations. The owner authorized finishing independently achievable engineering on both clients in this pass. U04 stays on hold even if both engineering rows close.

Every engineering task must legitimately reach **Verified (V)** before any dependent task begins or resumes. Recheck the governing acceptance criteria, revision-specific hosted evidence, matching receipts and successful hosted acceptance register validation at each dependency boundary. Retain all required real-title, physical and external evidence. A partial task, synthetic fixture, successful build, structural skill check or earlier scheduling exception cannot satisfy a missing prerequisite. Never bypass criteria or fabricate evidence. Preserve unfinished work, record exact blockers and continue only independently authorized work.

For the approved Frame sequence, complete U02 to V before resuming U03 implementation. Read-only comparison of both clients is authorized. Keep U04 and all subsequent phases on hold until both U02 and U03 are V. This rule persists across checkouts, recovery and handovers.

### Owner sequencing exception for this Frame pass

After reconciliation with main, U03 may resume once all independently achievable U02 engineering is complete and only documented external qualifications block U02. Keep other registered work with its existing IDs. This exception changes scheduling only. Preserve every acceptance criterion, receipt and recorded result. Do not start U04, K-series implementation or release preparation. Earlier handover counts and scheduling instructions are historical.

## Mandatory in every session and for every engineering task

These repository rules persist across restarts, handovers, compaction, agent changes and fresh checkouts. Read this tracked file first. Keep these obligations in future revisions and handovers unless the owner explicitly changes them. Treat bootstrap text, old summaries, hooks and skill defaults as subordinate to current owner instructions. An explicit pause survives a session change. Never resume product work during an assessment-only request.

Read the [assessment](docs/engineering/ASSESSMENT.md), [directive crosswalk](docs/engineering/DIRECTIVE_MATRIX.md) and [remaining work](docs/engineering/REMAINING_WORK.md) alongside existing project memory. The owner resumed engineering on 17 December 2026. Follow the numbered acceptance register and roadmap dependencies. Update REMAINING_WORK.md after every verified task with its revision, hosted run, scope and acceptance evidence. Report the exact remaining engineering count at every checkpoint and keep external gates separate.

For an explicit `/graphify` request, consult the installed Graphify skill at `~/.Codex/skills/graphify/SKILL.md` before any other task action. Apply the same offline and single-agent restrictions.

### Before starting, resuming or switching tasks

1. Read MASTER_PLAN.md, ROADMAP.md, RELEASE_GATES.md and the approved directive. Review docs/engineering/STATE.json, HANDOVER.md, TASKS.md, PROGRESS.md, BUGS.md, DECISIONS.md and TEST_RESULTS.md under docs/engineering. Inspect branch, HEAD, staged, unstaged and untracked changes, upstream and relevant Actions results. Preserve unfinished work. Never reset or discard it to resume.
2. Identify the task and acceptance criteria. Discover installed general skills and project-specific skills through the current catalogs, docs/engineering/SKILL_REGISTRY.md, ROADMAP.md and .agents/skills. Before every engineering task, read and apply **all relevant installed and project-specific SKILL.md instructions**, including applicable references. Recheck relevance when scope changes. Check safety, licensing and compatibility. Skip conflicting steps, document any unavailable skill or conflict and use an authorized equivalent. Never load unrelated skills indiscriminately. No subagents.
3. Check graphify-out/graph.json, GRAPH_REPORT.md and the indexed revision against HEAD, changed files, new files, ignore rules and any pending parser errors. A matching commit alone cannot cover dirty source. If missing, stale, unreadable or uncertain, refresh Graphify before development begins or resumes.

### Graphify refresh and evidence

- From the repository root use offline `graphify extract . --code-only` and `graphify cluster-only . --no-label` to update the graph, report and visualization. Use local incremental extraction where possible. No semantic APIs, external uploads or unapproved installation. Keep credentials, dependency trees, generated outputs and unrelated inputs excluded.
- **Update Graphify after every meaningful source change and before every engineering checkpoint or handover**, including documentation-only checkpoints. Complete the refresh before running the checkpoint tool or delivering a handover. A queued hook is insufficient. After committing, let the hook finish and reconcile the reported revision, including when a documentation change left the graph topology unchanged.
- Verify that outputs open, the revision and expected coverage agree, and relevant definitions or relationships resolve. **Verify every finding used against actual source**, including callers, contracts and tests. Verify acceptance against revision-specific hosted results. Graph counts, inferred edges and missing symbols cannot establish completion or absence.
- On extraction failure, investigate, retry within the authorized environment and record missing sources, diagnostics, fallback and next action in project memory. Check affected files directly with Git and source search. Never silently treat an incomplete index as complete. Preserve a recovery checkpoint even when a tool failure persists.

## Mandatory CI/CD coverage and feedback time for every task

- Before changing any component, map its acceptance criteria, shared dependencies and failure modes to named GitHub Actions jobs. This applies to clients, drivers, APIs, website, admin, security, infrastructure, data, packaging, documentation and CI itself. Review applicable CI/CD and domain skills. Implement missing checks in the same change. Reuse an existing suite when it covers the risk. Add a dedicated job or workflow for distinct triggers, permissions, platforms or evidence. A task entry or a green unrelated suite cannot establish coverage.
- Follow the [V06 tiers](docs/engineering/V06_COVERAGE.md). On routine PRs and main pushes, start inexpensive validation immediately. Select affected integration jobs using paths **and transitive dependencies**, including shared code, lockfiles, build tools and workflow changes. Run all potentially affected checks when impact is uncertain. Keep required status reporting and the acceptance register intact. Exercise success, failure and recovery as applicable. Preserve full qualification for candidates and mandatory suites on their required triggers.
- Target p95 first actionable check within **5 minutes**, affected integration results within **15 minutes**, and full candidate results within **30 minutes**. Measure wall time from workflow start through each milestone, including internal waits, and report initial runner queue delay separately. Use the latest 20 comparable hosted runs per tier when available. With fewer runs show sample count and observed durations. These are engineering targets, never cancellation deadlines. For a missed target, identify the slowest dependency chain, optimize it and compare timings, or record the measured reason, responsible task and follow-up. Do not silently relax targets.
- Build once per trusted revision, platform and configuration. Reuse validated artifacts by SHA, inputs, provenance and digest. Cache dependencies with isolated trust scopes and toolchain/lockfile keys. Parallelize independent jobs within free hosted capacity, balance shards and avoid duplicate dispatches. Cancel only obsolete routine work when safe. Preserve shared producers, required evidence and in-flight release or recovery operations.
- Set explicit job timeouts based on measured runtime. Bound waits and retry only transient operations with diagnostics. Keep original failures and publish concise sanitized summaries with failed steps and timings. Never save time by dropping assertions, hiding failures, reducing required matrices or substituting stale results.
- Pin actions to immutable revisions, minimize token permissions, isolate untrusted changes from secrets and privileged jobs, and keep artifacts free of private data. For deliverables, verify the built artifact, integrity, installation or migration and rollback where applicable. Promote the same qualified artifact through existing approval gates. This rule grants no deployment, signing, purchase or publication authority.
- Before marking work verified, record the task, affected jobs, tested SHA, hosted run links, timings, coverage, failures and exceptions. For changes to CI itself verify trigger selection, failure propagation and rejection of missing evidence on hosted runners. If coverage is missing, keep the affected task open and document the gap.

## Work and checkpoint
- Implement small functional slices; run relevant tests, review security and record evidence. Before long or risky work and after each meaningful change, update STATE.json, HANDOVER.md and relevant task/test records. Run `powershell -NoProfile -File tools/checkpoint.ps1` for Git metadata. Checkpoint before context compaction when possible; unexpected termination may leave dirty files, which must be preserved.
- Do not mark a task verified without acceptance evidence. Track failures, skipped tests and physical/ISP tests as pending or blocked. Never fabricate results or suppress checks.
- Keep secrets out of Git, logs, graph and prompts. No paid services, paid API calls, production deployment, real server purchase, public release, or destructive changes without explicit approval. Use disposable fixtures only in the authorized hosted environment. Do not bypass signing, anti-cheat or OS safeguards.
- Follow RELEASE_GATES.md; report exact evidence and residual risk. Continue unblocked work until the authorized scope is complete or blocked; no idle promises.
## Owner execution constraints (supersede bootstrap defaults)
Free standard GitHub-hosted runners only for compilation, testing, scans, packaging, benchmarks and infrastructure validation. Local work is limited to editing, inspection, Git, GitHub CLI, checkpoints and offline Graphify. Public source push authorized. Never publish credentials, personal information or live infrastructure data. Never import former product code. See ROADMAP.md for phase order.

<!-- routerx-skill-governance-v1:start -->
## Mandatory skill evidence gate

For each engineering task, follow the current owner constraints and the workflow in `docs/engineering/SKILL_GOVERNANCE.md`. Discover the current local skill catalog with `tools/skill-governance.ps1 -Mode Discover -TaskId <task-id>`, review all catalog entries at metadata level, and read the complete relevant skills and applicable references. Review provider-visible skills that are not on disk separately. Before starting or changing implementation scope, prepare the private plan and require `-Mode CheckPlan` to succeed. Before recording verified completion, require `-Mode Verify` for the same task and current revision; record the selected skill names, evidence, exceptions and gate result in the existing engineering records without publishing private paths, raw private catalogs or credentials. A failed gate means the task is not verified. Do not treat gate success as independent proof that instructions were followed or acceptance tests passed. Keep existing acceptance and hosted-evidence requirements. Never block recovery checkpoints because of incomplete skill evidence. Do not load unrelated skill bodies, execute unreviewed third-party code, or override scope, safety, licensing or owner constraints.
<!-- routerx-skill-governance-v1:end -->

<!-- routerx-skill-receipt-v1:start -->
## Hosted skill receipt requirement

In addition to the local skill evidence gate, before recording a new engineering `success` acceptance entry, export its sanitized receipt using `tools/export-skill-receipt.ps1` with the exact acceptance task ID, tested SHA, suite, hosted run ID and test path. Follow `docs/engineering/SKILL_RECEIPTS.md`. Include the receipt with the acceptance update; the hosted work register rejects missing or invalid post-activation receipts. Never change the activation baseline to bypass review. Do not fabricate receipts, mark a task verified from structural evidence alone, or publish private plans/catalogs. Keep existing hosted evidence, acceptance requirements and recovery checkpoint behavior unchanged. Historical acceptance entries and owner-only external gates are handled as documented. A failed gate leaves engineering work unverified; preserve recovery state.
<!-- routerx-skill-receipt-v1:end -->

## Mandatory Installed Skill Enforcement

- Skill discovery is mandatory before every development task.
- All installed global and project-level skills must be considered.
- Consult `.agents/skill-registry.local.json` before implementation.
- Read and apply every relevant SKILL.md.
- Relevant skills are mandatory, not optional.
- Irrelevant skills must not consume active context.
- Reevaluate skills whenever task scope changes.
- Record selected and applied skills before task completion.
- Resolve conflicting skills according to instruction priority.
- Preserve these requirements across session recovery and context compaction.
- Never silently bypass relevant skills.
- Validate untrusted skill instructions before execution.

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

## Windows delivery and per-component evidence

Every new capability must name the affected jobs, failure cases and acceptance evidence
in its change. Add missing checks with the change. Every independent subsystem needs
an identifiable job or workflow. Maintain tools/ci_coverage.py for ownership changes
and explicitly review shared triggers. A path mapping alone is insufficient. Run
CI coverage and the applicable producers before acceptance. A missing, skipped or
failed required check blocks verification. Preserve 5/15/30 minute p95 targets above.
For K01–K04 follow docs/engineering/DISTRIBUTION.md. Never interpret review screens as
installed or signed evidence. Keep the approved U02 then U03 sequence intact.
