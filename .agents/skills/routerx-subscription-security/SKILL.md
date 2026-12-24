---
name: routerx-subscription-security
description: 'Protect server-side entitlement checks and subscription lifecycle against unauthorized access.'
---

# routerx-subscription-security

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Protect server-side entitlement checks and subscription lifecycle against unauthorized access.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-anti-abuse, routerx-payment-integrity. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Map plan, entitlement, account, tenant, device and subscription state transitions in the existing contract.
- Make server-side authorization authoritative; reject cross-account access and untrusted client entitlement assertions.
- Define expiry, revocation, grace periods, cache invalidation and failure policy from approved business rules.
- Test synthetic active/expired/revoked states, concurrent requests and stale caches with no real payments.

### Verification and required evidence
- No unauthorized entitlement is granted in negative fixtures; transitions are deterministic and auditable.
- Report business-rule ambiguities and avoid inventing billing features.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://api-security.owasp.org/editions/2023/en/0x11-t10/

<!-- routerx-skill-pack-v1:end -->
