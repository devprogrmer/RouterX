---
name: routerx-anti-abuse
description: 'Protect accounts, APIs, subscriptions and network capacity against abusive use without blocking legitimate customers.'
---

# routerx-anti-abuse

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Protect accounts, APIs, subscriptions and network capacity against abusive use without blocking legitimate customers.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-anti-ddos, routerx-subscription-security. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Map abuse-sensitive actions and trust boundaries; identify authenticated principal, tenant, device and global budget dimensions.
- Use server-side authorization and bounded rate/concurrency controls; account for shared IPs and avoid relying solely on IP reputation.
- Define retry/backoff semantics, privacy-preserving logging, appeal or recovery paths and safe handling of limiter failures.
- Test synthetic normal, burst, concurrent and unauthorized traffic including recovery after limits expire.

### Verification and required evidence
- Verify legitimate flows work within documented budgets and excess requests are bounded.
- Record false-positive risks, enforcement metrics and ownership; no real user profiling or invasive collection.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://api-security.owasp.org/editions/2023/en/0x11-t10/

<!-- routerx-skill-pack-v1:end -->
