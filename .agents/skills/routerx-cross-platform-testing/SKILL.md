---
name: routerx-cross-platform-testing
description: "Validate interoperability across Windows, Android, Rust, Go, backend APIs and relay nodes. Cover protocol compatibility, reconnect, failover, authentication, version upgrades and end-to-end acceptance."
---

# routerx-cross-platform-testing

## Objective

Validate interoperability across Windows, Android, Rust, Go, backend APIs and relay nodes. Cover protocol compatibility, reconnect, failover, authentication, version upgrades and end-to-end acceptance.

## Mandatory workflow

1. Read AGENTS.md and the relevant project documentation.
2. Identify the current implementation and acceptance criteria.
3. Apply all relevant existing general and RouterX skills.
4. Verify findings against actual source code.
5. Establish measurable baselines before optimization.
6. Preserve existing functionality and unfinished user changes.
7. Use only authorized free GitHub-hosted runners for validation.
8. Do not bypass security, signing or operating-system safeguards.
9. Record verified results, regressions and remaining blockers.
10. Update Graphify and project memory as required by AGENTS.md.

## Evidence requirements

- Source files and affected components.
- Relevant tests and acceptance criteria.
- Before and after measurements where applicable.
- Hosted CI evidence and exact revision.
- Remaining limitations and external validation gates.

Never fabricate results or claim unverified completion.
Never expand the approved project scope automatically.

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Verify interoperability across Windows, Android, backend, relay and shared protocol versions.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-network-testing, routerx-release-engineering. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Build a matrix of supported versions, architectures, transport modes and API/protocol contracts using the approved roadmap.
- Use shared golden fixtures and deterministic synthetic identities; exercise old/new compatible peers, reconnect, auth expiry, failover and malformed input.
- Include platform lifecycle differences and error propagation; run hosted jobs only where the platform is available.
- Record unsupported combinations, skipped physical-device tests and exact revision-specific CI artifacts.

### Verification and required evidence
- Each required matrix cell has pass/fail/blocked evidence; incompatible versions fail explicitly.
- Do not treat a Rust unit test as Android or Windows end-to-end evidence.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://protobuf.dev/programming-guides/proto3/
- https://www.rfc-editor.org/rfc/rfc9000.html

<!-- routerx-skill-pack-v1:end -->
