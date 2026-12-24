---
name: routerx-packet-analysis
description: "Analyze authorized synthetic packet captures, RTT, jitter, loss, reordering, retransmissions, MTU and tunnel overhead. Protect sensitive traffic and correlate findings with actual source and tests."
---

# routerx-packet-analysis

## Objective

Analyze authorized synthetic packet captures, RTT, jitter, loss, reordering, retransmissions, MTU and tunnel overhead. Protect sensitive traffic and correlate findings with actual source and tests.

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

Purpose: Analyze authorized synthetic captures to diagnose loss, reordering, fragmentation and tunnel overhead.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-network-testing, routerx-protocol-engine, wireshark-analysis. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Define the question and capture points; use synthetic endpoints and minimize recorded fields to what is necessary.
- Correlate packet direction, sequence identifiers, clocks and application logs; distinguish observed capture drops from network drops.
- Check MTU, encapsulation overhead, retransmissions, out-of-order delivery and timing; avoid inferring one-way delay from unsynchronized clocks.
- Produce sanitized summaries and short reproducible fixture descriptions; do not upload captures or inspect unrelated user traffic.

### Verification and required evidence
- Document capture point, filters, clock limitations and sample size.
- Cross-check conclusions against source and controlled experiments; omit secrets, payloads and identifiers from committed evidence.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://www.rfc-editor.org/rfc/rfc8899.html
- https://www.wireshark.org/docs/

<!-- routerx-skill-pack-v1:end -->
