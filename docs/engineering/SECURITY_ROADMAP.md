# RouterX security review plan

Owner-approved planning scope · SEC01–SEC40 · registered under J60–J99, pending evidence reconciliation.

Each SEC ID is a mandatory qualification task. Reconcile existing evidence and remediate uncovered work. Registration does not confer acceptance, approve release or supersede [existing gates](../../RELEASE_GATES.md). Existing IDs below are starting points to inspect, including J36–J43 on the Frame review branch. A verified parent only covers its tested scope. SEC02 is distinct from the historical dependency finding SEC-2.

## Execution order

1. Apply relevant safeguards during current work. Escalate suspected exposure, unauthorized access, traffic leakage or compromised signing immediately. Contain confirmed critical issues before affected work continues.
2. Immediately after U07, trace each Windows and Android action through native services, APIs, controller, relay and storage. Include public site and operator actions. Identify simulations, missing integrations and missing controls. Preserve the existing backend-first audit schedule.
3. Reconcile each row against the [register](REMAINING_WORK.md) and actual source. Classify each obligation as covered, partial, missing evidence, missing implementation or externally blocked. Split mixed rows. Reuse an existing task wherever possible.
4. Use the registered child for its covered behavior. Only create another numbered child for a distinct, uncovered behavior with owner, risk, prerequisites, affected platform, pass and rejection cases, rollback and evidence path. Resolve by risk, integrate with backend and multi-app work, then qualify the complete candidate. P0 protects trust, funds and traffic. P1 covers resilience and operational assurance. Escalate any critical finding regardless of row priority.
5. Record tested revision, hosted run, test path, result, limitations and applicable receipt per child. Only authorized free standard GitHub-hosted runners and disposable fixtures for engineering tests. Preserve separate physical, provider and independent review gates. No live traffic, payments or third-party scans.

## Review matrix

| ID | Priority | Scope and related work | Required evidence or decision |
|---|---|---|---|
| SEC01 | P0 | Architecture · X02, L01 | Map public ingress, admin, payments, AI, control, relay and data boundaries. Show which identities can cross each boundary. |
| SEC02 | P0 | Threat model · X02, E07 | Record protected assets, misuse cases, affected users, mitigations, residual risk and a responsible reviewer for every trust boundary. |
| SEC03 | P0 | Service trust · F02, X05 | Show authenticated service calls and rejection of expired, revoked or wrong-role peers. Keep relay identities separate from management authority. |
| SEC04 | P0 | Access · H01, H04 | Demonstrate least privilege, time-limited delegation and revocation. Reject self-grants and incompatible roles. |
| SEC05 | P0 | Secrets · X05, L04 | Rehearse rotation, compromise and recovery with disposable keys. Confirm old credentials stop working and logs omit secrets. |
| SEC06 | P0 | Hosts · L01–L03 | Verify minimal services, restricted administration, effective service permissions and update rollback after restart. |
| SEC07 | P0 | Segmentation · L01, L05 | Compare declared and effective ingress and egress for both IP families. Public paths must not expose management or database ports. |
| SEC08 | P1 | DDoS · X03, E04 | Separate HTTP controls from UDP relay admission. Record healthy-user latency and service under bounded synthetic pressure. Obtain provider coverage and escalation details separately. |
| SEC09 | P0 | Resource limits · X03, V05 | Verify per-identity and global limits, bounded queues and cleanup. Record memory, CPU and descriptor recovery. |
| SEC10 | P0 | Relay containment · F03, V02 | Withdraw an isolated fixture node and its credentials. Confirm other nodes retain service and revoked routes stay unavailable. |
| SEC11 | P0 | APIs · B01 | Inventory REST and gRPC operations with required scopes, versions and limits. Verify equivalent denials across transports. |
| SEC12 | P0 | Sign-in · B01, H01 | Verify throttling, recovery expiry, one-use recovery, generic errors and credential-change notifications. |
| SEC13 | P0 | Ownership · B01, H01 | Verify account, device, ticket and invoice isolation for reads, writes and exports. Require server-side checks. |
| SEC14 | P0 | Sessions · B02, D03 | Verify expiration, renewal, device removal, logout everywhere and rejection of superseded tokens. |
| SEC15 | P0 | Inputs · V03, G01 | Bound data size and nesting. Malformed files or requests must leave previous valid state intact. |
| SEC16 | P0 | Payments · B03, E06 | Match provider result, amount, order and account. Repeated callbacks must settle once. Keep real provider qualification separate. |
| SEC17 | P0 | Entitlements · B02, J37 | Verify server-side seats, expiry and cancellation under concurrency. Reconcile reservations after failures. |
| SEC18 | P0 | Credits · B04, B05 | Check referral, refund and relief eligibility, idempotency, reversal and audit history. |
| SEC19 | P0 | Devices · D03, H01 | Verify enrollment, replacement and remote revocation. Old devices must lose access without affecting others. |
| SEC20 | P0 | Administration · H01–H04 | Require privileged MFA, evaluate passkeys, and verify independent authorization for release and root key changes. Record reasons and protected history. |
| SEC21 | P0 | Transport · T04, X05 | Use established libraries. Confirm endpoint identity, expiry, replay rejection and authorized fallback only. |
| SEC22 | P0 | Multipath · M01, M02, J10 | Verify each leg belongs to the same permitted session. Reject obsolete backup paths and duplicate delivery. |
| SEC23 | P0 | Isolation · W02, D02, J36 | Check process, package, device and destination binding. Verify unrelated traffic remains direct. |
| SEC24 | P0 | Leak prevention · W02, D04, V01 | Check IPv4, IPv6 and scoped DNS during interruption and handoff. Require explicit prior consent for direct fallback. |
| SEC25 | P0 | Multi-app · J36–J43 | Independently account, revoke, recover and disconnect each approved app. Confirm direct entries consume no relay lease and a failed sibling cannot expand access. |
| SEC26 | P0 | Windows driver · W01, W02, E01, E02 | Review interface permissions, buffer ownership and cleanup. Require signed physical qualification with normal OS protections. |
| SEC27 | P0 | Windows service · X02, W06 | Check logon and IPC binding, least privilege and interrupted stop, repair and removal. |
| SEC28 | P0 | Tauri and WebView · U02, X02 | Review permitted origins, commands and storage. Untrusted content must not invoke privileged operations or read credentials. |
| SEC29 | P0 | Android · D01–D05, E03 | Verify Keystore, minimal permissions, JNI input limits and VPN consent revocation on emulator and authorized physical devices. |
| SEC30 | P0 | Updates · X05, H04, W06, D05 | Reject tampered, expired or unauthorized builds. Verify halt and independently authorized recovery without silent downgrade. |
| SEC31 | P0 | PostgreSQL · L01, L04 | Review scoped roles, protected sensitive fields, migration privileges and restoration without public database access. |
| SEC32 | P1 | Privacy · O02, B05, E07 | Map purpose, consent, retention, deletion and exports. Verify diagnostic redaction and absence of raw game payloads and unrelated app inventories. |
| SEC33 | P0 | AI · I01–I04 | Treat inputs and proposals as untrusted. Enforce action limits outside the model, cost caps, disable switch and rollback. Demonstrate forwarding during outage. |
| SEC34 | P0 | Catalog and media · G01, U06, E07 | Bound image dimensions, bytes and decoding. Verify integrity and withdrawal. Artwork must never grant platform eligibility or routing. Check distribution rights independently. |
| SEC35 | P1 | Recovery · L04, E04 | Restore encrypted independent backups, verify access separation and data consistency, and record recovery time and data loss against approved targets. |
| SEC36 | P0 | CI permissions · V06 | Inspect workflow permissions, immutable action references and untrusted contributions. Verify build jobs cannot publish or obtain production secrets. |
| SEC37 | P0 | Supply chain · X01, X04, E01, E07 | Reconcile dependencies, SBOM, provenance, notices, signatures and hashes to each distributable. Require independent artifact checks. |
| SEC38 | P1 | Detection · O01–O03, H03 | Confirm redacted alerts for access anomalies, failing nodes, expiring certificates and missing telemetry. Verify delivery and deduplication. |
| SEC39 | P1 | Incident response · H03, X05, L04 | Rehearse triage, isolation, credential revocation, stakeholder escalation, restore, rollback and review with synthetic incidents. |
| SEC40 | P0 | Final decision · V06, X04, E01–E08 | Reconcile all evidence against one candidate. Record remaining risks, owners, independent decisions and explicit release hold until requirements pass. |

## Cross-cutting proposals to assess

- **Per-game interruption policy** under SEC24–25. Define strict stop, authorized recovery and opt-in direct fallback. Test each during path loss with a second session and unrelated direct traffic. Preserve OS safeguards and gaming-only scope.
- **Security Center** under SEC20, SEC38–39. Reuse H01–H04 and O01–O03. Inventory health, anomalies, authentication, devices, certificates, API limits, incidents, backups, audit, updates and AI. Separate read access from scoped, recorded actions for quarantine, session or device revocation, release halt, AI pause and recovery. No arbitrary commands or key disclosure.
- **Security CI** under SEC36–37. Evaluate existing coverage before adding tooling. Target fast change checks, full PR checks, daily advisory review, weekly isolated regression and candidate evidence. Evaluate CodeQL, Semgrep, Gitleaks, Trivy, OSV-Scanner, cargo-audit, cargo-deny, govulncheck, gosec, Android Lint, zizmor, Syft, Cosign and Checkov for fit, licensing, overlap and runner cost. No installations or paid services authorized here.
- **Candidate criteria for review** under SEC40. Seek zero unresolved critical findings, exploitable high findings, exposed active secrets, privileged accounts without MFA, unverified outputs, uncovered protected operations, unauthorized fixture admissions or observed protected leaks. Require recovery and key rotation rehearsals, independent review and performance comparisons against approved budgets. These proposals do not replace formal release gates.

## Traceability

Use one row per obligation when auditing.

| SEC ID | Surface and action | Existing task or gap | Classification | Owner and dependencies | Revision, suite, test and receipt | Residual risk and next action |
|---|---|---|---|---|---|---|
| SEC25 | Group connect | J36–J43 on Frame branch | Missing end-to-end implementation evidence | Client and relay maintainers, signed identity and seat policy | Preview simulations only | Qualify independent grants and revocation before real routing |

Reference frameworks for future reviews include [NIST CSF](https://www.nist.gov/cyberframework), [ASVS](https://owasp.org/www-project-application-security-verification-standard/), [MASVS](https://mas.owasp.org/MASVS/), [Microsoft driver guidance](https://learn.microsoft.com/en-us/windows-hardware/drivers/driversecurity/driver-security-checklist) and [GitHub Actions security](https://docs.github.com/en/actions/reference/security/secure-use).
