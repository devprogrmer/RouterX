# RouterX engineering rules

One primary agent only. Clean-slate commercial gaming GPN, not a general VPN, PWA or research demo. Preserve user changes. MASTER_PLAN.md and the owner's approved detailed prompt govern scope; do not silently change stack or requirements.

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

## Work and checkpoint
- Implement small functional slices; run relevant tests, review security and record evidence. Before long or risky work and after each meaningful change, update STATE.json, HANDOVER.md and relevant task/test records. Run `powershell -NoProfile -File tools/checkpoint.ps1` for Git metadata. Checkpoint before context compaction when possible; unexpected termination may leave dirty files, which must be preserved.
- Do not mark a task verified without acceptance evidence. Track failures, skipped tests and physical/ISP tests as pending or blocked. Never fabricate results or suppress checks.
- Keep secrets out of Git, logs, graph and prompts. No paid services, paid API calls, production deployment, real server purchase, public release, or destructive changes without explicit approval. Use disposable fixtures only in the authorized hosted environment. Do not bypass signing, anti-cheat or OS safeguards.
- Follow RELEASE_GATES.md; report exact evidence and residual risk. Continue unblocked work until the authorized scope is complete or blocked; no idle promises.
## Owner execution constraints (supersede bootstrap defaults)
Free standard GitHub-hosted runners only for compilation, testing, scans, packaging, benchmarks and infrastructure validation. Local work is limited to editing, inspection, Git, GitHub CLI, checkpoints and offline Graphify. Public source push authorized. Never publish credentials, personal information or live infrastructure data. Never import former product code. See ROADMAP.md for phase order.
