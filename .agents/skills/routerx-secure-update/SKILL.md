---
name: routerx-secure-update
description: 'Review authentic Windows and Android release/update delivery, version transitions and recovery.'
---

# routerx-secure-update

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Review authentic Windows and Android release/update delivery, version transitions and recovery.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-release-engineering, tauri-app-updater. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Identify current update channel, signed metadata/artifact format, trusted keys and platform verification requirements.
- Verify authenticity and integrity before install; reject expired, tampered and unauthorized downgrade metadata under approved policy.
- Keep signing keys out of builds/logs; design key rotation, staged rollout and explicit approved recovery without weakening verification.
- Exercise valid, invalid, stale, interrupted and incompatible updates in disposable fixtures; do not publish releases.

### Verification and required evidence
- Tampered/untrusted update fixtures fail closed; interrupted update leaves recoverable state.
- Signing and production distribution remain external gates unless approved evidence exists.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://theupdateframework.github.io/specification/latest/
- https://slsa.dev/

<!-- routerx-skill-pack-v1:end -->
