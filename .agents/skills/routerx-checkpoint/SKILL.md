---
name: routerx-checkpoint
description: "Save progress after a coherent change, before a long operation or task transition."
---

# routerx-checkpoint

Update HANDOVER.md and STATE.json before risky/long work and after each meaningful change; include next command, current branch, dirty files, actual test result and blocker. Use tools/checkpoint.ps1 to capture Git metadata; do not rely on shutdown hooks. Commit coherent verified work when authorized, not secrets or generated caches. Failed tests remain failed. On interruption recover from actual working tree plus last durable checkpoint.

Apply AGENTS.md and MASTER_PLAN.md. Record relevant acceptance evidence and remaining limitations before declaring a task verified.
