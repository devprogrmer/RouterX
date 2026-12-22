# PLAN-DRIVER · Windows 0.0.1

Owner decision, 22 December 2026. Supersedes the PLAN-001 driver deferral and the original P02 split. Complete the custom RouterX WFP driver for the first release. Only procurement waits until pre-release. Budget availability does not determine which engineering tasks to implement.

## Execution order

Preserve any in-flight work and record its evidence. At the next task boundary, review the existing driver, service, tests and open W01/W02/W06 criteria. Resume the first uncovered Windows driver requirement before optional enhancements. Work in small hosted-tested increments. Record each remaining item as actionable now or blocked by a specific external prerequisite, with a named next check. Never defer the whole driver because signing credentials are absent.

Build two profiles from one reviewed source revision. **Native** is the intended first public Windows candidate when qualified. **Standard** retains the configured endpoint for compatible games and the driver-free J03 inventory. Keep their manifests, update channels, eligibility and recovery policies distinct. No automatic profile switch, silent driver installation or implied compatibility. Standard requires its own approval and cannot satisfy Native criteria.

## Engineering checklist for 0.0.1

These are acceptance details under existing IDs. Do not renumber historical rows, double count work or inherit a pass from another profile.

1. **W01 · Driver and service.** Inspect windows/driver, windows/service/native and the Rust service. Complete package build, INF and catalog generation, WFP callout lifecycle, verified service-to-driver binding and version compatibility. Enforce least privilege, bounded inputs and authenticated policy scoped to game build, PID, logon, target, protocol and expiry. Reject missing, untrusted or mismatched components. Test startup failure, partial registration, revocation and cleanup.
2. **W02 · Traffic isolation.** Complete transparent TCP and UDP redirection for IPv4 and IPv6. Restore original destinations, prevent loops and isolate simultaneous users, reused ports and process replacement. Prove unrelated apps, downloads and updates remain direct even on shared destinations. Exercise malformed requests, crash, sleep, interface changes, stop and reboot. Retain W03–W05 consent, recovery and tray behavior. Never report acceleration without actual authorized forwarding.
3. **W06 · Installer and updates.** Implement the Native install, upgrade, repair, rollback and uninstall lifecycle, including service/driver compatibility, pending reboot, interrupted migration, downgrade refusal and removal of owned filters and artifacts. Restore the previous safe state on failure. Reject unsigned, tampered or cross-profile packages before activation. Re-run Standard negative inventory checks independently. Verify migrations preserve trust, revocation and user settings.
4. **X02/X04/X05 and Z01–Z03 · Readiness.** Prepare the signing and submission workflow, protected identities, provenance, SBOM, hashes, revocation, rollback runbook and reproducible candidate manifests now. Keep keys and credentials outside the repository. Test using permitted disposable fixtures on standard free GitHub-hosted runners. Record exact SHA, workflow, results and coverage limits for driver, Windows and Desktop. Compilation and simulated checks cannot establish live kernel behavior.
5. **P02 · Acceptance controls.** The existing mixed-row lock prevents premature closure. Before first closure, qualify a separate evidence-aware transition in the register with hosted rejection and rollback tests. Require matching profile, revision, applicable suite receipts and owner evidence for restricted checks. Reject missing suites, stale or wrong-profile evidence, false approval and changes to history. Keep the lock until that transition passes. It does not block implementation.

## Pre-release decision

- **E01** — Request explicit owner approval for any necessary certificate purchase only at pre-release. Verify the actual publisher, installer, updater and kernel signing requirements separately. A purchased certificate alone does not authorize driver loading. Complete the applicable official submission and signature validation on the exact candidate before distribution.
- **E02** — On authorized physical Windows 10/11 machines, verify the legitimately signed candidate, normal OS protections, interactive sessions, supported games and anti-cheat compatibility, power transitions, real forwarding, performance and full removal. No bypasses, test-mode workaround or weakening of system security. Preserve E07 independent review and all other applicable gates.
- **E08** — Require explicit release approval for the exact profile and build. If signing, hardware or compatibility blocks Native, keep it open. Present Standard for a separate decision only if independently qualified. Do not publish, spend or deploy under this planning directive.
