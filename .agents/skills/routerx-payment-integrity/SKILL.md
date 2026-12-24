---
name: routerx-payment-integrity
description: 'Verify payment state and webhook processing for the already approved billing architecture.'
---

# routerx-payment-integrity

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Verify payment state and webhook processing for the already approved billing architecture.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-subscription-security, billing-automation. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Map trusted payment events, local state transitions and reconciliation; use only approved provider contracts.
- Verify webhook signatures over the provider-defined payload, timestamp/replay policy and server-side amount/currency/order binding.
- Use idempotent processing and atomic state transitions; handle duplicate, late, out-of-order and partial failures.
- Test sandbox/synthetic events, invalid signatures and concurrent delivery; never make real charges or access real payment data.

### Verification and required evidence
- No fixture grants entitlement from invalid, mismatched or duplicate payment events.
- Record reconciliation and recovery evidence; provider production validation remains pending.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://api-security.owasp.org/editions/2023/en/0x11-t10/

<!-- routerx-skill-pack-v1:end -->
