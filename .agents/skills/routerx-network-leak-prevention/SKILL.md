---
name: routerx-network-leak-prevention
description: 'Verify that RouterX routes only intended traffic and honors approved fail-open or fail-closed behavior.'
---

# routerx-network-leak-prevention

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Verify that RouterX routes only intended traffic and honors approved fail-open or fail-closed behavior.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-windows-networking, routerx-android-networking. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Read the gaming GPN traffic policy: intended bypass traffic is not automatically a leak; identify protected game flows and DNS behavior explicitly.
- Trace IPv4/IPv6 routes, DNS, adapter changes, service startup/shutdown and tunnel reconnect boundaries.
- Check policy consistency on Windows/Android and cleanup on crash or permission loss; do not expand into full-device VPN behavior.
- Use synthetic addresses and traffic to test selected and excluded flows under failure, reconnect and route changes.

### Verification and required evidence
- Protected and bypass fixtures follow the approved policy; unexpected traffic paths are reported without exposing payloads.
- Do not silently change failure policy or claim zero leaks without required platform evidence.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://developer.android.com/develop/connectivity/vpn
- https://learn.microsoft.com/en-us/windows-hardware/drivers/network/windows-filtering-platform

<!-- routerx-skill-pack-v1:end -->
