# Release gates

For 0.0.1 apply the [release profile](tasks/plan.md). Do not buy a commercial signing certificate or ship a RouterX driver. Check the package inventory, service, game isolation and actual publisher/update trust. An adapter signature does not sign the app. Hold any unsupported channel. Reconcile W01/W02/W06 and E01/E02 explicitly before promotion. Preserve independent Android signing, hardware, ISP and owner gates.

- Reproducible Windows, Android, relay and control-plane builds; versioned artifacts, SBOM/license checks and dependency/secret scans.
- Relevant unit, integration, contract, fuzz, E2E and network impairment tests pass; no known blocking defects; record commit and actual outputs.
- Gaming-only isolation, authentication, key handling, rollback, failure recovery and stable egress tests pass under supported conditions.
- Native installer, update, uninstall, permissions, signed artifacts, physical-device and real game/ISP verification as applicable; pending external tests block claims of production readiness.
- UI FA/EN and RTL, accessibility, performance and real telemetry acceptance; documented baseline and limitations.
- No public deployment, release, spending or paid signing without owner approval. Distinguish local alpha, field-test candidate and production ready.
