# Directive crosswalk for RouterX 0.0.1

[Assessment](ASSESSMENT.md) · [Numbered remaining work](REMAINING_WORK.md) · [Repository excerpt](../REQUIREMENTS.md)

All 34 sections of the approved directive are represented below. Within each section the numbers follow the original dash bullets in order, including across subheadings. Each label occurs once per original occurrence. Prose, numbered process steps and conditions are summarized with their applicable section. URLs for the two comparison projects are represented by project name. These references are **not task counts**.

| Mark | Interpretation |
|---|---|
| V | Verified only within the hosted acceptance boundary described in this section and the assessment. Platform and packaging evidence is scoped to the listed fixtures. |
| P | Partial, implemented without full acceptance, or a requirement still needing qualification. |
| N | No working implementation located for this specific capability. Existing prerequisites may still be present. |
| Q | Conditional choice, optional enhancement or named evaluation. See assessment for current disposition. Required evaluation work is counted separately where applicable. |
| G | Standing instruction, process, comparison target or evidence definition. |

Each section links to the relevant work groups, whose headings identify roadmap phases, historical tasks and evidence keys. The full source directive takes precedence over this index. An entry does not authorize execution.

## 1. Final authorization and product direction

Build an independent, clean-slate, commercial gaming-only GPN for Iranian gamers and international destinations. All named competitors are targets for quality. No comparative performance or parity is verified. Preserve original architecture and experience, appropriately licensed libraries and the ban on prior product code, copying, generic VPN, browser substitute or demo scope.

Work groups [A](REMAINING_WORK.md#a) · [Z](REMAINING_WORK.md#z) · [E](REMAINING_WORK.md#e)

| Mark | Original items |
|---|---|
| G | 1. ExitLag · 2. GearUP Booster · 3. NoPing · 4. LagoFast · 5. WTFast · 6. Mudfish · 7. UU Game Booster · 8. Other leading gaming network accelerators |

## 2. Existing development environment

Use the existing repository, workspace, infrastructure, Git configuration and memory. The owner’s directive governs conflicts. Prior local preflight suggestions do not authorize local product work.

Work groups [A](REMAINING_WORK.md#a)

| Mark | Original items |
|---|---|
| G | 1. AGENTS.md · 2. MASTER_PLAN.md · 3. ROADMAP.md · 4. RELEASE_GATES.md · 5. START_AGENT.txt · 6. docs/engineering/STATE.json · 7. docs/engineering/HANDOVER.md · 8. docs/engineering/TASKS.md · 9. docs/engineering/PROGRESS.md · 10. docs/engineering/DECISIONS.md · 11. docs/engineering/BUGS.md · 12. docs/engineering/TEST_RESULTS.md · 13. docs/engineering/SKILL_REGISTRY.md · 14. tools/checkpoint.ps1 · 15. tools/preflight.ps1 · 16. .agents/skills/ · 17. .graphifyignore · 18. Existing Git and Graphify configuration |

## 3. Mandatory use of installed skills

Discover and verify relevant installed and project skills, map by milestone, review third-party safety, license and compatibility, avoid needless reinstallations. These are skill domains, not separate features or a required installed count. See AGENTS.md and SKILL_REGISTRY.md. The single-agent restriction rules out delegated audit workflows.

Work groups [A](REMAINING_WORK.md#a)

| Mark | Original items |
|---|---|
| G | 1. Rust networking and systems programming · 2. Tokio and asynchronous programming · 3. Rust performance and memory optimization · 4. Rust security and unsafe-code auditing · 5. Go backend engineering · 6. Tauri 2 desktop development · 7. Native Android development · 8. Kotlin and Jetpack Compose · 9. Android JNI security · 10. Professional UI/UX · 11. Cinematic design · 12. Three.js and advanced 3D rendering · 13. Shader programming · 14. Blender asset creation · 15. Motion design · 16. GSAP animations · 17. Data visualization · 18. PostgreSQL · 19. Redis · 20. ClickHouse · 21. Grafana · 22. Prometheus · 23. OpenTelemetry · 24. Terraform · 25. Security engineering · 26. Fuzz testing · 27. Property-based testing · 28. Static analysis · 29. End-to-end testing · 30. CI/CD engineering · 31. Architecture documentation · 32. Performance optimization · 33. Release engineering |

## 4. Single-agent execution policy

Keep one primary agent. Ordinary CI concurrency is allowed. Avoid routine approvals. Sensitive, irreversible, financial, credential and live infrastructure actions retain owner controls. This assessment is the only authorized work now.

Work groups [A](REMAINING_WORK.md#a)

## 5. Absolute prohibition on local product builds

The first list forbids local toolchains, dependencies and caches. The second permits lightweight workstation work. Use only free standard GitHub-hosted runners for builds, tests, scans, fuzzing, packaging, benchmarks, infrastructure and release validation. Do not install heavyweight dependencies, download large artifacts, alter unrelated settings or use paid runners.

Work groups [A](REMAINING_WORK.md#a)

| Mark | Original items |
|---|---|
| G | 1. Rust or Cargo toolchains · 2. Visual Studio Build Tools · 3. MSVC · 4. Windows SDK · 5. Windows Driver Kit · 6. Android Studio · 7. Android SDK · 8. Android NDK · 9. Java JDK · 10. Gradle toolchains · 11. Android emulators · 12. Docker · 13. WSL · 14. Linux virtual machines · 15. Terraform · 16. Ansible · 17. CMake · 18. Ninja · 19. Large build dependency trees · 20. Large application dependency caches · 21. Source code editing · 22. Git operations · 23. GitHub CLI operations · 24. Graphify analysis · 25. Project documentation · 26. Checkpoint management · 27. Lightweight repository inspection · 28. Codex execution |

## 6. Professional planning and architecture

Existing specifications, threat table, roadmap dependencies and decision log cover portions of these deliverables. The complete product architecture, measurable risk and acceptance mapping, notices and release documentation remain open. Maintain ADRs and implementation links.

Work groups [A](REMAINING_WORK.md#a) · [X](REMAINING_WORK.md#x) · [V](REMAINING_WORK.md#v) · [Z](REMAINING_WORK.md#z)

| Mark | Original items |
|---|---|
| P | 1. Product requirements specification · 2. System architecture · 3. Technical specifications · 4. Threat model · 5. Network architecture · 6. Transport protocol specifications · 7. Multipath architecture · 8. Windows networking architecture · 9. Android networking architecture · 10. Control-plane architecture · 11. Data-plane architecture · 12. Infrastructure architecture · 13. Database architecture · 14. API specifications · 15. Deployment specifications · 16. Design system · 17. Performance requirements · 18. Testing strategy · 19. CI/CD architecture · 20. Dependency and licensing inventory · 21. Requirement traceability matrix · 22. Release qualification criteria |

## 7. Mandatory product architecture

The verified items identify technology actually built in the hosted profiles. Public service readiness, complete adapters, accessibility, unsafe review and distributed operations remain partial. Redis and ClickHouse require justification. Ansible is present, Terraform has no implementation located. Keep clients installable, web concerns distinct and avoid needless services.

Work groups [A](REMAINING_WORK.md#a) · [C](REMAINING_WORK.md#c) · [F](REMAINING_WORK.md#f) · [W](REMAINING_WORK.md#w) · [D](REMAINING_WORK.md#d) · [B](REMAINING_WORK.md#b) · [U](REMAINING_WORK.md#u) · [L](REMAINING_WORK.md#l) · [O](REMAINING_WORK.md#o)

| Mark | Original items |
|---|---|
| V | 1. Tauri 2 · 2. Rust native backend · 3. React · 4. TypeScript · 5. Tailwind CSS · 8. Dedicated privileged Windows networking service · 9. Native Kotlin · 10. Jetpack Compose · 11. Android VpnService · 12. Rust networking integration through JNI and NDK · 16. Rust · 17. Tokio · 21. Mature cryptographic libraries · 22. Go · 23. gRPC · 24. Protobuf · 26. PostgreSQL · 29. Native Linux binaries · 30. systemd · 35. Prometheus · 36. Grafana |
| N | 37. OpenTelemetry · 39. Distributed tracing |
| Q | 27. Redis where justified · 28. ClickHouse where justified |
| P | 6. Radix UI or appropriate accessible component primitives · 7. Secure native IPC · 13. Foreground service lifecycle · 14. Per-application traffic routing · 15. Android-specific battery and networking optimization · 18. Shared protocol and routing components · 19. Platform-specific networking adapters · 20. Carefully bounded unsafe code · 25. Secure public APIs · 31. Automated provisioning · 32. Terraform and Ansible where appropriate · 33. Secure node enrollment · 34. Centralized orchestration · 38. Structured logging · 40. Centralized incident detection |

## 8. RouterX Core — professional networking engine

L demonstrates real packets and authenticated grants. Two-hop and parity results apply only to the tested paths. Fixed packet caps and transport defaults do not establish dynamic MTU, MSS or game-aware pacing. Duplicate filtering does not guarantee ordered delivery. Use mature cryptography only.

Work groups [C](REMAINING_WORK.md#c) · [T](REMAINING_WORK.md#t) · [M](REMAINING_WORK.md#m) · [S](REMAINING_WORK.md#s) · [R](REMAINING_WORK.md#r) · [G](REMAINING_WORK.md#g)

| Mark | Original items |
|---|---|
| V | 1. TCP · 2. UDP · 3. IPv4 · 4. IPv6 · 8. Single-hop routing · 9. Multi-hop routing · 12. Redundant packet transmission · 13. Forward Error Correction · 23. Packet deduplication · 27. Flow expiration · 28. Secure session establishment · 30. Replay protection · 31. Packet authentication |
| N | 16. Dynamic MTU discovery · 18. TCP MSS handling where appropriate · 24. Controlled packet reordering |
| P | 5. Per-flow routing · 6. Application-specific traffic classification · 7. Direct routing · 10. Adaptive routing · 11. Multipath routing · 14. Session recovery · 15. Stable egress identity · 17. Path MTU handling · 19. NAT traversal and rebinding · 20. Adaptive keepalive · 21. Congestion-aware packet scheduling · 22. Packet pacing · 25. Bounded buffering · 26. Backpressure · 29. Key rotation · 32. Resource exhaustion protection · 33. Reliable cleanup after disconnect · 34. Crash recovery · 35. Network interface change recovery |

## 9. Advanced multi-protocol transport architecture

WireGuard is a constrained Fabric link. Secure native UDP separate from QUIC is still missing. TLS and QUIC stream tests do not establish automatic fallback. Validate all eight listed transport properties for each supported mechanism, with measured, session-safe selection. The evaluation families require a documented disposition, not automatic inclusion.

Work groups [T](REMAINING_WORK.md#t) · [F](REMAINING_WORK.md#f) · [V](REMAINING_WORK.md#v)

| Mark | Original items |
|---|---|
| V | 2. QUIC DATAGRAM · 4. TCP relay transport · 6. IPv4 and IPv6 transport |
| N | 3. Secure native UDP transport |
| Q | 7. MASQUE CONNECT-UDP · 8. CONNECT-IP where appropriate · 9. GRE and IP-in-IP for suitable trusted infrastructure links · 10. Other mature transport mechanisms when they demonstrate measurable advantages |
| P | 1. WireGuard · 5. Multipath-capable datagram transport · 11. Explicit purpose · 12. Security model · 13. Compatibility requirements · 14. Performance characteristics · 15. Failure handling · 16. Capability negotiation · 17. Automated tests · 18. Operational metrics |

## 10. RouterX Fabric — advanced server-to-server tunneling

Enrollment, signed leased reconciliation, two-hop routing, distribution and quarantine have bounded evidence. DECISIONS.md §3 records a license check and conceptual comparison only. Complete admission, loop and conflict prevention, multi-region mesh, resource limits, dynamic recovery, bounded backoff and full lifecycle without manual peer setup.

Work groups [F](REMAINING_WORK.md#f) · [T](REMAINING_WORK.md#t) · [S](REMAINING_WORK.md#s)

| Mark | Original items |
|---|---|
| V | 4. Secure node enrollment · 8. Desired-state reconciliation · 12. Multi-hop routes · 18. Configuration distribution · 21. Node quarantine |
| N | 6. Capability advertisement |
| P | 1. AminMGMT/BackPack · 2. B3hnamR/EZTunnel · 3. Automatic server discovery · 5. Node identity management · 7. Automatic topology construction · 9. Multi-region infrastructure · 10. Multiple ingress nodes · 11. Multiple egress nodes · 13. Multiple independent server-to-server paths · 14. Protocol negotiation · 15. Automatic tunnel establishment · 16. Tunnel health monitoring · 17. Automatic tunnel recovery · 19. Dynamic topology changes · 20. Connection draining · 22. Maintenance mode · 23. Automated rollback |

## 11. RouterX Adaptive Multipath

L and B support two-leg UDP sequencing, repair, loss-sensitive dispatch and common-loss suppression. Test all named signals, independent versus shared failures, cost and end-to-end advantage over one path. The four missing named modes require distinct policies. A low-data flag or adaptive primitive alone cannot qualify a full mode.

Work groups [M](REMAINING_WORK.md#m) · [S](REMAINING_WORK.md#s) · [R](REMAINING_WORK.md#r) · [V](REMAINING_WORK.md#v)

| Mark | Original items |
|---|---|
| V | 1. Primary and backup paths · 4. Selective packet duplication · 5. Adaptive redundancy · 6. Forward Error Correction · 9. Packet scheduling · 10. Packet sequencing · 11. Receiver-side deduplication · 18. RTT · 20. Packet loss · 27. Path correlation |
| N | 12. Bounded reordering · 29. Lowest latency · 30. Maximum stability · 31. Competitive gaming · 32. Balanced |
| P | 2. Active-active multipath · 3. Active-passive multipath · 7. Dynamic path weighting · 8. Per-flow path selection · 13. Path health tracking · 14. Path degradation detection · 15. Fast path recovery · 16. Graceful path removal · 17. Automatic path restoration · 19. Jitter · 21. Burst loss · 22. Latency spikes · 23. Available capacity · 24. Congestion · 25. Historical stability · 26. Relay utilization · 28. Game traffic characteristics · 33. Low data usage · 34. Automatic adaptive mode |

## 12. RouterX MatchShield

Verified mapping and warm-path results apply to surviving UDP egress and selector fixtures. Hysteresis in the selector does not demonstrate live match locking. Long-lived TCP failure transitions, NAT preservation, rollback and feasible state synchronization still require verification. Distinguish ingress failure from loss of the egress itself.

Work groups [S](REMAINING_WORK.md#s) · [M](REMAINING_WORK.md#m)

| Mark | Original items |
|---|---|
| V | 1. Stable egress IP and endpoint mapping · 2. Pre-established alternative paths · 5. Route hysteresis · 6. Failure detection |
| N | 10. Session state synchronization where appropriate |
| P | 3. Make-before-break transitions · 4. Session-aware route switching · 7. Fast failover · 8. Connection recovery · 9. NAT mapping preservation where technically possible · 11. Match-aware route locking · 12. Safe rollback after unsuccessful transitions |

## 13. Smart routing and ISP intelligence

The selector uses measured candidate windows and can prefer direct. UTC pair history is limited. End-to-end production discovery, passive measurement, switching, prediction, consent and actual Iranian ISP calibration are missing or partial. Never substitute relay-only RTT or synthetic carrier claims.

Work groups [R](REMAINING_WORK.md#r) · [T](REMAINING_WORK.md#t) · [S](REMAINING_WORK.md#s)

| Mark | Original items |
|---|---|
| V | 1. Median RTT · 2. P95 RTT · 3. P99 RTT · 4. Jitter · 5. Packet loss · 6. Burst loss · 15. Transport compatibility · 16. Bandwidth overhead · 19. Route scoring · 23. Direct connection comparison |
| N | 11. ISP behavior · 26. ISP-specific routing recommendations · 27. Automatic protocol selection · 28. Predictive degradation detection |
| P | 7. Stability · 8. Congestion · 9. Path diversity · 10. Relay capacity · 12. Time-of-day trends · 13. Game region · 14. Historical measurements · 17. Active measurements · 18. Passive session measurements · 20. Historical route analysis · 21. Adaptive metric weighting · 22. Candidate route discovery · 24. Intelligent route switching · 25. Per-game optimization · 29. Safe routing fallback |

## 14. RouterX AI Controller

[Hosted qualification at 7b40266](https://github.com/devprogrmer/RouterX/actions/runs/52032273406) covers [telemetry](I01_COVERAGE.md), [provider fixtures](I02_COVERAGE.md), [reviewed recommendations](I03_COVERAGE.md) and [controlled actions](I04_COVERAGE.md). Incident diagnosis means review codes from incident history and drift. Quarantine and recovery apply to one explicitly pinned scheduled egress. No unrestricted executor, real provider operation or paid access. The assessment remains the historical baseline.

Work groups [I](REMAINING_WORK.md#i) · [R](REMAINING_WORK.md#r) · [H](REMAINING_WORK.md#h)

| Mark | Original items |
|---|---|
| V | 1. OpenAI-compatible providers · 2. Anthropic · 3. Google Gemini · 4. Local or self-hosted models · 5. Additional providers through a standardized adapter interface |
| V | 6. Network telemetry · 7. Routing degradation · 8. Protocol performance · 9. Infrastructure health · 10. Capacity · 11. ISP behavior · 12. Historical incidents · 13. Tunnel failures · 14. Configuration inconsistencies |
| V | 15. Recommend alternative routes · 16. Adjust bounded routing weights · 17. Recommend transport changes · 18. Quarantine unhealthy nodes · 19. Initiate approved recovery procedures · 20. Recommend topology adjustments · 21. Recommend capacity changes · 22. Diagnose incidents |

## 15. Gaming-only traffic enforcement

Signed rules can represent gameplay, voice, authentication and matchmaking. Client identification, worldwide catalog coverage and independent enforcement across all classes remain incomplete. Exclude bulk and unrelated traffic. Custom requests are optional and must require controlled review. No general-purpose escape route.

Work groups [G](REMAINING_WORK.md#g) · [W](REMAINING_WORK.md#w) · [D](REMAINING_WORK.md#d)

| Mark | Original items |
|---|---|
| N | 2. Game launchers |
| P | 1. Installed games · 3. Gameplay executables · 4. Approved process identities · 5. Android game packages · 6. Game regions · 7. Required authentication endpoints · 8. Matchmaking endpoints · 9. Voice communication endpoints · 10. TCP and UDP requirements · 11. Gameplay traffic · 12. Matchmaking · 13. Authentication · 14. Voice communication · 15. Game updates · 16. Large downloads · 17. Unrelated application traffic |

## 16. Windows native application and networking

The verified scope is the installed configured endpoint, IPC, crash recovery, removal and NSIS. Service autostart is separate from player startup preferences. WFP gates and staged redirect tests do not prove live redirection. No driver loading, game tampering, OS or anti-cheat bypass. Preserve signing and real Windows 10/11 gates.

Work groups [W](REMAINING_WORK.md#w) · [G](REMAINING_WORK.md#g) · [S](REMAINING_WORK.md#s)

| Mark | Original items |
|---|---|
| V | 1. Rust · 2. Tauri 2 · 7. Windows services · 8. Secure named pipes or another appropriate authenticated IPC mechanism · 12. Native background service · 20. Service crash recovery · 21. Clean uninstall · 24. Installer packaging |
| N | 16. System tray · 19. Sleep and resume handling · 23. Signed update architecture |
| Q | 5. Wintun where appropriate · 6. WireGuardNT where appropriate |
| P | 3. Secure Windows APIs · 4. Windows Filtering Platform · 9. Automatic game detection · 10. Process-aware routing · 11. Application-specific TCP and UDP handling · 13. Privilege separation · 14. Secure service installation · 15. Windows startup behavior · 17. Connection lifecycle · 18. Network interface recovery · 22. Network restoration after disconnect |

## 17. Native Android application

A verified a native debug APK on API 35 and built the release-variant AAB. Consent, protected UDP and data saver have emulator evidence. Real handoff, battery, production settings and release signing are distinct. TCP is required by MASTER_PLAN even though this section lists only per-app routing.

Work groups [D](REMAINING_WORK.md#d) · [G](REMAINING_WORK.md#g) · [U](REMAINING_WORK.md#u)

| Mark | Original items |
|---|---|
| V | 1. Android VpnService · 2. Approved per-app routing · 3. Native networking integration · 4. Rust shared networking components · 5. JNI and NDK integration · 6. Foreground networking service · 10. Low-bandwidth mode |
| P | 7. Network switching recovery · 8. Wi-Fi and cellular transition handling · 9. Battery optimization · 11. Secure local storage · 12. Permission management · 13. Automatic game detection where supported · 14. Connection notifications · 15. Connection recovery · 16. Native settings · 17. Responsive mobile layouts |

## 18. Premium cinematic UI/UX

The first 13 items are system-wide requirements. The next 17 are required surfaces. The final ten are illustrative enhancements, with some existing visuals detailed in ASSESSMENT.md. Finish original premium identity, legibility, real data, adaptive quality and render suspension. Prefer offline Blender work when useful. Avoid imposing 3D cost or fabricated gains.

Work groups [U](REMAINING_WORK.md#u) · [W](REMAINING_WORK.md#w) · [D](REMAINING_WORK.md#d) · [H](REMAINING_WORK.md#h)

| Mark | Original items |
|---|---|
| N | 15. Game library |
| Q | 31. Cinematic transitions · 32. Interactive world maps · 33. Three-dimensional network topology · 34. Animated route visualization · 35. Multipath visualization · 36. GPU-efficient effects · 37. High-quality game artwork · 38. Professional connection animations · 39. Real-time network charts · 40. Premium micro-interactions |
| P | 1. Typography · 2. Colors · 3. Spacing · 4. Components · 5. Icons · 6. Motion · 7. Interaction patterns · 8. Accessibility · 9. Responsive layouts · 10. Visual hierarchy · 11. Persian RTL · 12. English LTR · 13. Light and dark themes · 14. Dashboard · 16. Game discovery · 17. Region selection · 18. Route explorer · 19. One-click Boost · 20. Live connection status · 21. Network analytics · 22. Diagnostics · 23. Connection history · 24. Session reports · 25. Subscription management · 26. Device management · 27. Settings · 28. Notifications · 29. Support · 30. Onboarding |

## 19. Commercial platform and administration

B01 through B05 are verified within the hosted store, account ingress and portal fixture scope. See [accounts](B01_AFTER.md), [seats](B02_COVERAGE.md), [gateways](B03_AFTER.md), [billing](B04_AFTER.md) and [support](B05_AFTER.md). E06 retains provider sandbox and merchant qualification. [H01](H01_COVERAGE.md) verifies scoped operator management, signed catalog controls and a redacted commercial journal. [H04](H04_COVERAGE.md) verifies staged WIN5 decisions and separate publishing authority in isolated fixtures. G01 commercial title evidence, client installation and production approval remain separate. The public commercial site remains a separate deliverable.

Work groups [B](REMAINING_WORK.md#b) · [H](REMAINING_WORK.md#h) · [U](REMAINING_WORK.md#u) · [I](REMAINING_WORK.md#i)

| Mark | Original items |
|---|---|
| V | 1. User registration and authentication · 2. Secure sessions · 3. Account recovery · 4. Device registration · 5. Device authorization · 6. Subscription plans · 7. Entitlement enforcement · 8. Concurrent connection limits · 9. Session management · 10. Usage accounting · 11. Billing architecture · 12. Discount codes · 13. Referral system · 14. Notifications · 15. Support workflows · 16. User management · 17. Subscription management · 18. Device management · 19. Game catalog management · 31. Release management · 33. Role-based access control |
| N | 24. ISP intelligence |
| P | 20. Server management · 21. Infrastructure topology · 22. Tunnel monitoring · 23. Route monitoring · 25. Traffic analytics · 26. Capacity monitoring · 27. Incident management · 28. Security audit logs · 29. Automated recovery status · 30. AI Controller status · 32. Configuration versioning |

## 20. Fully automated native binary deployment

The six native executables, integrated platform and systemd lifecycle passed on the supported Ubuntu fixture. Signatures used disposable authorities. Separate Fabric, routing and AI processes are illustrative. Keep installation noninteractive and independent of source, compilers and Docker. No unverified remote scripts. Protected inputs, perimeter security, complete TLS and main-server bootstrap remain open.

Work groups [L](REMAINING_WORK.md#l) · [F](REMAINING_WORK.md#f) · [O](REMAINING_WORK.md#o) · [Z](REMAINING_WORK.md#z)

| Mark | Original items |
|---|---|
| V | 1. routerx-control · 2. routerx-relay · 3. routerx-node-agent · 11. Relay nodes · 14. Operating system compatibility · 15. CPU architecture detection · 16. Dependency installation · 17. Native binary installation · 18. Service users and permissions · 19. Directory initialization · 20. Database initialization · 21. Database migrations · 26. systemd service installation · 27. Service startup · 28. Health checks · 32. Non-interactive installation · 33. Idempotent installation · 34. Dry-run mode · 35. Configuration validation · 37. Version pinning · 38. Artifact checksum verification · 39. Signature verification · 40. Upgrade support · 41. Automatic rollback · 42. Repair mode · 43. Health verification · 44. Safe uninstall |
| Q | 4. routerx-fabric · 5. routerx-routing-controller · 6. routerx-ai-controller where appropriate |
| P | 7. Other required services according to the final architecture · 8. Main control server · 9. Ingress nodes · 10. Egress nodes · 12. Monitoring components · 13. Required supporting services · 22. Configuration generation · 23. TLS configuration · 24. Secure secret storage · 25. Firewall configuration · 29. Administrator bootstrap · 30. Monitoring configuration · 31. Release verification · 36. Installation logs · 45. Backup and restoration |

## 21. Zero-touch infrastructure orchestration

One-time enrollment and signed desired state are demonstrated on controlled hosts. Manual membership, provisioning and signatures still constrain scale. Renewal refusal alone does not revoke a live credential. Zero-touch operation requires sustained monitoring, scheduling, recovery and updates. No billable provisioning.

Work groups [F](REMAINING_WORK.md#f) · [L](REMAINING_WORK.md#l) · [O](REMAINING_WORK.md#o)

| Mark | Original items |
|---|---|
| V | 1. Register the node · 2. Verify its identity · 6. Receive configuration · 9. Report health · 13. Desired-state management · 14. Automatic reconciliation · 15. Configuration drift detection · 16. Secure enrollment tokens |
| N | 3. Detect capabilities |
| P | 4. Assign its role · 5. Establish authorized tunnels · 7. Join the appropriate topology · 8. Start monitoring · 10. Receive routing policies · 11. Participate in recovery procedures · 12. Receive controlled software updates · 17. Certificate management · 18. Node credential rotation · 19. Node revocation · 20. Health-based scheduling · 21. Capacity awareness · 22. Automated recovery · 23. Safe maintenance · 24. Controlled updates · 25. Rollback · 26. Audit trails |

## 22. Enterprise-grade security

Verified tests cover scoped mTLS, signed artifacts and replay rejection. Complete threat coverage, unsafe boundaries, updates, credential lifecycle, negative tests, supply chain and operational audit are open. SEC-2 remains a failed gate. Keep secrets, private keys, personal and live infrastructure data outside Git, outputs and logs.

Work groups [X](REMAINING_WORK.md#x) · [W](REMAINING_WORK.md#w) · [D](REMAINING_WORK.md#d) · [F](REMAINING_WORK.md#f)

| Mark | Original items |
|---|---|
| V | 4. Mutual authentication · 5. Secure transport encryption · 10. Signed configuration distribution · 11. Replay protection |
| P | 1. Threat modeling · 2. Least privilege · 3. Privilege separation · 6. Certificate management · 7. Credential rotation · 8. Secrets management · 9. Secure update verification · 12. Authorization enforcement · 13. Rate limiting · 14. Resource exhaustion protection · 15. Input validation · 16. Dependency auditing · 17. Supply-chain security · 18. Static analysis · 19. Fuzz testing · 20. Security regression tests · 21. Audit logging |

## 23. Professional GitHub Actions CI/CD

Actions proves specific jobs. Retained screenshots or dimensions alone do not verify visual regression. Do not infer required branch protection from job names. Validate the full test matrix, reproducibility, cache safety, failure diagnostics and candidate tier without bypasses or unnecessary reruns.

Work groups [V](REMAINING_WORK.md#v) · [X](REMAINING_WORK.md#x) · [Z](REMAINING_WORK.md#z)

| Mark | Original items |
|---|---|
| V | 1. Windows builds · 2. Windows installer packaging · 3. Android builds · 4. Android APK and AAB packaging · 5. Linux binary builds · 6. Rust unit tests · 7. Go unit tests · 8. Frontend tests · 9. Android tests · 10. Integration tests · 11. End-to-end tests · 13. Multipath tests · 16. Installer tests · 17. Upgrade tests · 18. Rollback tests · 23. Performance benchmarks · 24. UI tests · 28. Dependency caching · 29. Build caching · 30. Path-based triggers · 31. Workflow concurrency · 33. Conditional execution · 34. Artifact retention · 41. Expanded integration checks for relevant changes |
| P | 12. Protocol interoperability tests · 14. Network impairment tests · 15. Chaos tests · 19. Security scanning · 20. Dependency auditing · 21. Fuzz testing · 22. Static analysis · 25. Visual regression tests · 26. Infrastructure validation · 27. Release qualification · 32. Job dependencies · 35. Failure reporting · 36. Required checks · 37. Matrix testing · 38. Reproducible toolchain configuration · 39. Release versioning · 40. Fast checks for routine changes · 42. Full qualification for release candidates |

## 24. Automated networking laboratory

Namespaces, controlled origins, selected outages and seeded frame cases have evidence. A seeded model is distinct from impairing a complete live route. Require multiple independent emulated paths, concurrent failure and measured interruption, cost, load and isolation. The lab remains internal.

Work groups [V](REMAINING_WORK.md#v) · [T](REMAINING_WORK.md#t) · [M](REMAINING_WORK.md#m) · [S](REMAINING_WORK.md#s) · [R](REMAINING_WORK.md#r)

| Mark | Original items |
|---|---|
| V | 1. Latency · 2. Jitter · 10. Path degradation · 11. Complete path failure · 18. Configuration failures · 20. Invalid enrollment · 21. Invalid protocol messages · 23. Direct connectivity · 24. Single-hop routing · 25. Multi-hop routing · 28. Stable egress · 32. RTT · 33. P95 and P99 latency · 34. Jitter · 41. Packet delivery correctness |
| N | 8. Bandwidth restriction · 9. Asymmetric routing · 16. DNS failures · 30. Transport switching |
| P | 3. Random packet loss · 4. Burst packet loss · 5. Packet duplication · 6. Packet reordering · 7. Congestion · 12. Relay crashes · 13. Control-plane failures · 14. NAT changes · 15. MTU changes · 17. Network interface transitions · 19. Certificate expiration · 22. Concurrent client activity · 26. Multiple independent emulated paths · 27. Multiple ingress nodes · 29. Node failure and recovery · 31. Session preservation · 35. Packet loss · 36. Recovery time · 37. Session interruption · 38. Bandwidth overhead · 39. CPU usage · 40. Memory usage · 42. Routing isolation |

## 25. Automated testing instead of premature manual-test blockers

The last five entries are evidence labels. Hosted cases, emulator cases, code without complete proof, hardware and external dependencies are identified separately. Full property, fuzz and chaos matrices remain open. Exhaust feasible remote automation before external trials and retain reusable harnesses. Do not weaken tests or use mock success to qualify product behavior.

Work groups [V](REMAINING_WORK.md#v) · [X](REMAINING_WORK.md#x) · [Z](REMAINING_WORK.md#z) · [E](REMAINING_WORK.md#e)

| Mark | Original items |
|---|---|
| V | 1. Unit tests · 2. Integration tests · 5. Deterministic fixtures · 6. Real binary interoperability tests · 7. Network emulation · 8. Fault injection · 10. Windows runner tests · 11. Android emulator tests · 12. Automated installer verification · 13. Automated systemd deployment tests · 14. Automated upgrade and rollback tests · 15. Performance regression tests · 16. Automated UI verification |
| G | 17. Implemented and verified · 18. Implemented but not yet verified · 19. Verified through emulation · 20. Requires unavailable hardware or production access · 21. Blocked by an external dependency |
| P | 3. Property-based tests · 4. Fuzz tests · 9. Chaos engineering |

## 26. Automated deployment qualification

Observed for specific native disposable scenarios including failure and interrupted activation. Automatic WireGuard adjacency was tested with preapproved assignments. The full clean multi-host sequence with independent trust, all roles and migrations has not passed as a release unit.

Work groups [L](REMAINING_WORK.md#l) · [F](REMAINING_WORK.md#f) · [V](REMAINING_WORK.md#v)

| Mark | Original items |
|---|---|
| V | 1. Fresh installation · 2. Native binary deployment · 3. Correct service configuration · 4. Database initialization · 5. Database migrations · 6. Control-plane startup · 7. Relay installation · 8. Node enrollment · 10. End-to-end traffic forwarding · 11. Service restart · 12. Upgrade · 13. Failed upgrade rollback · 14. Repair · 15. Uninstallation · 16. Recovery from interrupted installation |
| P | 9. Automatic tunnel creation |

## 27. Performance engineering

The proposed three-second startup goal needs defined hardware. Nine paired framing matrices and controlled packet tests are narrower than application latency, CPU, memory, bandwidth, recovery and cleanup budgets. Prioritize networking and use measured predecessor comparisons. No competitive superiority conclusion.

Work groups [V](REMAINING_WORK.md#v) · [U](REMAINING_WORK.md#u) · [M](REMAINING_WORK.md#m) · [S](REMAINING_WORK.md#s)

| Mark | Original items |
|---|---|
| P | 1. Application startup under three seconds on defined reference hardware · 2. Fast tunnel establishment under normal conditions · 3. Minimal packet processing overhead · 4. Low CPU consumption · 5. Low background memory usage · 6. Bounded memory growth · 7. Predictable failover behavior · 8. Minimal unnecessary bandwidth overhead · 9. Complete network cleanup · 10. Zero unrelated application traffic through the gaming tunnel in isolation tests |

## 28. Graphify and persistent project memory

Use offline code navigation, exclusions, hooks, targeted queries and persistent memory. At session start read rules, state and handover, inspect branch, dirty files, recent changes and CI, refresh missing or stale Graphify, identify the real open task and apply relevant skills before authorized work. Preserve interrupted changes and verify in source. See the graph audit for limitations.

Work groups [A](REMAINING_WORK.md#a)

## 29. Mandatory checkpoint and recovery discipline

These are required records and fields for ongoing work. Maintain existing memory, ledger, defects, decisions, tests, architecture and recovery checkpoints after meaningful increments. Preserve actual evidence and limitations. The assessment records current state without declaring a new implementation milestone.

Work groups [A](REMAINING_WORK.md#a)

| Mark | Original items |
|---|---|
| G | 1. STATE.json · 2. HANDOVER.md · 3. TASKS.md · 4. PROGRESS.md · 5. DECISIONS.md where appropriate · 6. BUGS.md · 7. TEST_RESULTS.md · 8. Relevant architecture documentation · 9. Current milestone · 10. Current task · 11. Completed requirements · 12. Remaining requirements · 13. Files changed · 14. Important technical decisions · 15. Current Git branch · 16. Relevant commit identifiers · 17. CI run identifiers · 18. Test outcomes · 19. Known failures · 20. Next exact engineering actions · 21. Recovery instructions |

## 30. Cost efficiency and engineering discipline

Retain the free, efficient, deterministic and privacy-preserving execution restrictions. Costs, services, infrastructure and external sharing require explicit permission. Correctness and security remain mandatory.

Work groups [A](REMAINING_WORK.md#a) · [V](REMAINING_WORK.md#v)

| Mark | Original items |
|---|---|
| G | 1. Open-source dependencies · 2. Native binaries · 3. Efficient resource usage · 4. Free standard CI resources where available · 5. Local deterministic Graphify extraction · 6. Efficient context usage · 7. Relevant skill loading · 8. Incremental development · 9. Focused CI runs · 10. Reproducible environments · 11. Automated recovery |

## 31. Mandatory release artifacts

Verified means produced engineering counterparts only. There is no production-signed set. Upgrade, rollback and migration capabilities are embedded or scripted, not all independent packages. Public site, provenance, licenses, deployment, troubleshooting and complete release documents remain open. Actions must produce the approved 0.0.1 candidate and release artifacts.

Work groups [Z](REMAINING_WORK.md#z) · [L](REMAINING_WORK.md#l) · [X](REMAINING_WORK.md#x) · [H](REMAINING_WORK.md#h)

| Mark | Original items |
|---|---|
| V | 1. Windows application installer · 2. Windows networking service · 3. Android APK · 4. Android AAB · 5. Linux control-plane binaries · 6. Linux relay binaries · 7. Node agent binaries · 8. Native deployment installer · 11. Configuration templates · 12. systemd service definitions · 13. Database migration tooling · 14. Monitoring configuration · 18. Checksums · 25. Test evidence · 26. Known limitations |
| N | 20. Relevant signatures where credentials are available |
| P | 9. Automated upgrade tooling · 10. Automated rollback tooling · 15. Administration platform · 16. Commercial website · 17. Release manifest · 19. SBOM · 21. Installation documentation · 22. Infrastructure documentation · 23. Troubleshooting documentation · 24. Security documentation · 27. Production deployment instructions |

## 32. Definition of done

The first six entries are invalid shortcuts. TCP and UDP forwarding is proven for the stated binary paths only. Every product-wide criterion must pass on the intended configuration. No field-ready claim, guarantee of zero defects or qualification while required checks fail.

Work groups [Z](REMAINING_WORK.md#z) · [X](REMAINING_WORK.md#x) · [E](REMAINING_WORK.md#e)

| Mark | Original items |
|---|---|
| G | 1. The source code exists · 2. The UI looks attractive · 3. A binary compiles · 4. A demonstration runs · 5. Some unit tests pass · 6. A mocked workflow succeeds |
| V | 11. TCP and UDP forwarding verified |
| P | 7. Approved architecture implemented · 8. Windows client implemented · 9. Android client implemented · 10. Networking core operational · 12. Supported protocols verified · 13. Multipath functionality verified · 14. Route selection verified · 15. Session recovery verified under supported failure scenarios · 16. Gaming-only traffic enforcement verified · 17. Server-to-server tunnel orchestration verified · 18. AI Controller integration verified · 19. Native binary installation verified · 20. Upgrade and rollback verified · 21. Administration functionality verified · 22. Security checks completed · 23. Required CI workflows passing · 24. Relevant performance benchmarks completed · 25. Documentation complete · 26. No known unresolved release-blocking defects within the qualified scope |

## 33. Execution sequence

All 16 phases are cross-referenced in REMAINING_WORK.md. Follow ROADMAP dependencies and document technical reasons for reordering. DECISIONS.md records early installation work. Earlier verified increments stand. No routine approvals are needed once development is authorized again.

Work groups [A](REMAINING_WORK.md#a) · [Z](REMAINING_WORK.md#z)

## 34. Final operating instructions

This list defines the eventual final engineering report. Current evidence, engineering downloads, deployment examples, topology estimates, field validation and limitations are in QUALIFICATION.md and the operations guide. Engineering resumed. Continue the verified baseline without rebootstrap, preserve checkpoints and address unblocked work.

Work groups [A](REMAINING_WORK.md#a) · [Z](REMAINING_WORK.md#z) · [E](REMAINING_WORK.md#e)

| Mark | Original items |
|---|---|
| P | 1. Implemented features · 2. Verified requirements · 3. GitHub Actions evidence · 4. Release artifacts · 5. Deployment commands · 6. Automated installation instructions · 7. Required production server specifications · 8. Recommended server topology · 9. External credentials or signing requirements · 10. Remaining field-validation requirements · 11. Known limitations · 12. Release readiness assessment |
