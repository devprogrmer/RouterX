# Release gates

0.0.1 requires [all 36 packages](tasks/future-releases.md) and [operator automation evidence](tasks/operator-automation.md) across every feature. This supersedes earlier scheduling only. Keep all independent gates. Native Windows requires [DR01–DR15](tasks/driver-acceptance.md) evidence mapped to W01, W02 and W06 at 0.0.1.

Use the [version proposal and approval policy](tasks/release-sequence.md) for Q10 and H04. Keep candidate labels separate from signed sequence counters and require independent publication approval.

0.0.1 requires Q01–Q12 acceptance, including the [controlled end-to-end development and release rehearsal](tasks/mcp-agents.md). Fail closed on missing authorization. The rehearsal does not grant production access or publication authority.

The [client acceptance policy](docs/engineering/ACCEPTANCE_LEVELS.md) separates Engineering Verified from Release Qualified. A verified U02 or U03 closes only the corresponding engineering row. All requirements below remain mandatory. Release qualification is specific to one tested candidate and never authorizes spending, signing, deployment or publication by itself.

For 0.0.1 require [PLAN-DRIVER](tasks/windows-driver-001.md) engineering. Keep J03 for Standard only. Native requires E01 official signing and package trust, E02 physical Windows and game isolation, rollback and independent review. Hold unqualified builds. No certificate purchase before explicit owner approval at pre-release. No automatic fallback release or promotion. E08 applies to each candidate.

- Reproducible Windows, Android, relay and control-plane builds; versioned artifacts, SBOM/license checks and dependency/secret scans.
- Relevant unit, integration, contract, fuzz, E2E and network impairment tests pass; no known blocking defects; record commit and actual outputs.
- Gaming-only isolation, authentication, key handling, rollback, failure recovery and stable egress tests pass under supported conditions.
- Native installer, update, uninstall, permissions, signed artifacts, physical-device and real game/ISP verification as applicable; pending external tests block claims of production readiness.
- UI FA/EN and RTL, accessibility, performance and real telemetry acceptance; documented baseline and limitations.
- No public deployment, release, spending or paid signing without owner approval. Distinguish local alpha, field-test candidate and production ready.

Before 0.0.1 operation, require the [J56 and J59 notification and recovery checks](tasks/site-admin-security.md) including separately authorized real adapter connection and delivery evidence. Synthetic receiver tests do not meet this prerequisite. No live send, service activation or purchase is authorized by this requirement. Keep E01 through E08 unchanged.
