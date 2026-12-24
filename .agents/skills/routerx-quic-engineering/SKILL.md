---
name: routerx-quic-engineering
description: "Review QUIC transport, UDP datagrams, connection migration, MTU, loss detection, congestion control, stream isolation and handshake latency. Follow RFC 9000, RFC 9002 and RFC 9221 where applicable."
---

# routerx-quic-engineering

## Objective

Review QUIC transport, UDP datagrams, connection migration, MTU, loss detection, congestion control, stream isolation and handshake latency. Follow RFC 9000, RFC 9002 and RFC 9221 where applicable.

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

Purpose: Review QUIC handshake, recovery, datagrams, connection migration and path MTU for RouterX.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-protocol-engine, routerx-tunnel-fabric. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Trace negotiated versions, TLS identity, transport parameters and the reliable versus unreliable application contract.
- Check DATAGRAM size against negotiated limits and path MTU; handle unsupported datagrams explicitly rather than silently changing semantics.
- Audit migration/path validation, idle timeout, pacing, 0-RTT replay exposure and connection shutdown; use the approved QUIC library.
- Test handshake failure, MTU changes, loss/reordering and version incompatibility with controlled peers.

### Verification and required evidence
- Verify protocol version and library configuration; report handshake and reconnect distributions.
- Verify invalid or oversized messages fail safely; no silent downgrade or certificate-validation bypass.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://www.rfc-editor.org/rfc/rfc9000.html
- https://www.rfc-editor.org/rfc/rfc9002.html
- https://www.rfc-editor.org/rfc/rfc9221.html
- https://www.rfc-editor.org/rfc/rfc8899.html

<!-- routerx-skill-pack-v1:end -->
