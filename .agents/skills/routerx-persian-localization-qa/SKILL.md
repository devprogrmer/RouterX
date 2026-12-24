---
name: routerx-persian-localization-qa
description: 'Verify natural Persian text, fa/en localization, RTL, mixed-direction strings and accessible UI.'
---

# routerx-persian-localization-qa

<!-- routerx-skill-pack-v1:start -->
## RouterX specialization checklist (v1)

Purpose: Verify natural Persian text, fa/en localization, RTL, mixed-direction strings and accessible UI.

Use when the task directly concerns this specialization. Do not use for unrelated work. Read the active AGENTS.md and approved acceptance criteria first.

Coordinate with: routerx-premium-design, persian-writing, rtl-design. Read only applicable skills; existing approved contracts and owner constraints take precedence.

### Technical workflow
- Read existing glossary and locale files; use consistent Persian Yeh/Kaf in human-facing Persian copy, correct ZWNJ where appropriate, and natural concise wording; preserve identifiers verbatim.
- Check language/direction metadata, logical layout, bidi isolation for IPs/URLs/game names, font fallback, truncation, pluralization and localized number/date formats.
- Keep protocol values, tokens, IPs and machine-readable IDs unchanged; do not apply blanket Unicode normalization to source or user data.
- Test fa/en screenshots, narrow widths, keyboard/screen-reader behavior, errors and long mixed-direction strings; request human review for disputed copy.

### Verification and required evidence
- No missing translations, broken interpolation, clipped critical text or direction corruption in required fixtures.
- Record visual and accessibility evidence; human language review remains separate if unavailable.

- Record revision, changed files, hosted evidence, limitations and exceptions. Preserve unfinished work and project memory. Follow AGENTS.md for offline Graphify and checkpoints.
- Compilation, tests, scans and benchmarks are for authorized free GitHub-hosted runners only. No subagents, paid APIs, unapproved dependencies, external data uploads, production changes or security bypasses.

### Reference material (consult only as needed)
- https://www.w3.org/International/questions/qa-html-dir.en.html
- https://www.w3.org/TR/WCAG22/

<!-- routerx-skill-pack-v1:end -->
