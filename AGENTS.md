# RouterX engineering rules

One primary agent only. Clean-slate commercial gaming GPN, not a general VPN, PWA or research demo. Preserve user changes. MASTER_PLAN.md and the owner's approved detailed prompt govern scope; do not silently change stack or requirements.

## Start or resume
1. Read MASTER_PLAN.md, docs/engineering/STATE.json and HANDOVER.md. Read TASKS.md for the active milestone. Inspect git status, branch and last commit (if any), including untracked work. Never reset or discard work to resume.
2. If source exists, use a fresh local Graphify graph for targeted navigation. Build with `graphify extract . --code-only` when missing or stale, or `graphify update .` for local refresh. Verify graph findings in source. No external semantic APIs or cloud uploads. Fall back to targeted Git/search if unavailable.
3. Load only relevant project and installed skills. Follow the next unfinished task; do not reread the entire repo or load every skill. No subagents.

## Work and checkpoint
- Implement small functional slices; run relevant tests, review security and record evidence. Before long or risky work and after each meaningful change, update STATE.json, HANDOVER.md and relevant task/test records. Run `powershell -NoProfile -File tools/checkpoint.ps1` for Git metadata. Checkpoint before context compaction when possible; unexpected termination may leave dirty files, which must be preserved.
- Do not mark a task verified without acceptance evidence. Track failures, skipped tests and physical/ISP tests as pending or blocked. Never fabricate results or suppress checks.
- Keep secrets out of Git, logs, graph and prompts. No paid services, paid API calls, production deployment, real server purchase, public release, or destructive changes without explicit approval. Use local fixtures and free tooling within authorized access. Do not bypass signing, anti-cheat or OS safeguards.
- Follow RELEASE_GATES.md; report exact evidence and residual risk. Continue unblocked work until the authorized scope is complete or blocked; no idle promises.
## Owner execution constraints (supersede bootstrap defaults)
Free standard GitHub-hosted runners only for compilation, testing, scans, packaging, benchmarks and infrastructure validation. Local work is limited to editing, inspection, Git, GitHub CLI, checkpoints and offline Graphify. Public source push authorized. Never publish credentials, personal information or live infrastructure data. Never import former product code. See ROADMAP.md for phase order.
