# RouterX product requirements (functional excerpt)
## 6. Professional planning and architecture

Begin with a comprehensive engineering planning stage.

Produce and maintain:

- Product requirements specification
- System architecture
- Technical specifications
- Threat model
- Network architecture
- Transport protocol specifications
- Multipath architecture
- Windows networking architecture
- Android networking architecture
- Control-plane architecture
- Data-plane architecture
- Infrastructure architecture
- Database architecture
- API specifications
- Deployment specifications
- Design system
- Performance requirements
- Testing strategy
- CI/CD architecture
- Dependency and licensing inventory
- Requirement traceability matrix
- Release qualification criteria

Break the project into logically ordered milestones and executable engineering tasks.

Define dependencies, acceptance criteria, risk assessments, and test requirements for every significant feature.

Use Architecture Decision Records for important technical decisions.

Planning must be actionable and must lead directly to implementation.

Do not stop after producing documentation.

## 7. Mandatory product architecture

Use the approved architectural direction:

### Windows client

- Tauri 2
- Rust native backend
- React
- TypeScript
- Tailwind CSS
- Radix UI or appropriate accessible component primitives
- Secure native IPC
- Dedicated privileged Windows networking service

### Android client

- Native Kotlin
- Jetpack Compose
- Android VpnService
- Rust networking integration through JNI and NDK
- Foreground service lifecycle
- Per-application traffic routing
- Android-specific battery and networking optimization

### Networking core

- Rust
- Tokio
- Shared protocol and routing components
- Platform-specific networking adapters
- Carefully bounded unsafe code
- Mature cryptographic libraries

### Backend and control plane

- Go
- gRPC
- Protobuf
- Secure public APIs
- PostgreSQL
- Redis where justified
- ClickHouse where justified

### Infrastructure

- Native Linux binaries
- systemd
- Automated provisioning
- Terraform and Ansible where appropriate
- Secure node enrollment
- Centralized orchestration

### Observability

- Prometheus
- Grafana
- OpenTelemetry
- Structured logging
- Distributed tracing
- Centralized incident detection

Use modular architecture and clearly defined component boundaries.

Avoid unnecessary microservices, duplicated implementations, infrastructure complexity, and dependencies that provide little practical value.

The primary applications must be genuine installable Windows and Android applications.

The administration panel and commercial website are separate web components, not substitutes for the native client applications.

## 8. RouterX Core — professional networking engine

Design and implement a high-performance networking engine specifically for gaming traffic.

The networking core must support:

- TCP
- UDP
- IPv4
- IPv6
- Per-flow routing
- Application-specific traffic classification
- Direct routing
- Single-hop routing
- Multi-hop routing
- Adaptive routing
- Multipath routing
- Redundant packet transmission
- Forward Error Correction
- Session recovery
- Stable egress identity

Implement professional networking capabilities including:

- Dynamic MTU discovery
- Path MTU handling
- TCP MSS handling where appropriate
- NAT traversal and rebinding
- Adaptive keepalive
- Congestion-aware packet scheduling
- Packet pacing
- Packet deduplication
- Controlled packet reordering
- Bounded buffering
- Backpressure
- Flow expiration
- Secure session establishment
- Key rotation
- Replay protection
- Packet authentication
- Resource exhaustion protection
- Reliable cleanup after disconnect
- Crash recovery
- Network interface change recovery

Avoid custom cryptographic algorithms.

Do not rely on simulated networking behavior as the actual product implementation.

Real packets must traverse functional transport connections.

Prioritize low latency, predictable resource usage, safety, and correctness.

## 9. Advanced multi-protocol transport architecture

RouterX must not depend exclusively on WireGuard.

Create a modular transport abstraction allowing multiple production-quality transports to coexist.

Implement or integrate appropriate support for:

- WireGuard
- QUIC DATAGRAM
- Secure native UDP transport
- TCP relay transport
- Multipath-capable datagram transport
- IPv4 and IPv6 transport

Evaluate additional transport families and tunneling methods, including:

- MASQUE CONNECT-UDP
- CONNECT-IP where appropriate
- GRE and IP-in-IP for suitable trusted infrastructure links
- Other mature transport mechanisms when they demonstrate measurable advantages

Do not blindly add protocols solely to increase the feature count.

Each supported protocol must have:

- Explicit purpose
- Security model
- Compatibility requirements
- Performance characteristics
- Failure handling
- Capability negotiation
- Automated tests
- Operational metrics

The transport selection engine must automatically choose an appropriate protocol based on measured network behavior, game requirements, endpoint capabilities, route quality, and resource constraints.

Implement automatic fallback when the selected transport becomes unhealthy.

Do not switch transports in a way that unnecessarily disrupts active game sessions.

## 10. RouterX Fabric — advanced server-to-server tunneling

Develop an independent server networking and tunnel orchestration subsystem named RouterX Fabric.

Evaluate these projects for architectural inspiration and engineering comparison:

- https://github.com/AminMGMT/BackPack
- https://github.com/B3hnamR/EZTunnel

The objective is to build a more professional, reliable, scalable, observable, and automated tunneling platform.

Review licensing before studying or reusing implementations.

Do not copy incompatible licensed code into RouterX.

RouterX Fabric must support:

- Automatic server discovery
- Secure node enrollment
- Node identity management
- Capability advertisement
- Automatic topology construction
- Desired-state reconciliation
- Multi-region infrastructure
- Multiple ingress nodes
- Multiple egress nodes
- Multi-hop routes
- Multiple independent server-to-server paths
- Protocol negotiation
- Automatic tunnel establishment
- Tunnel health monitoring
- Automatic tunnel recovery
- Configuration distribution
- Dynamic topology changes
- Connection draining
- Node quarantine
- Maintenance mode
- Automated rollback

The administrator must not need to manually configure dozens of tunnels between servers.

Nodes should automatically establish and maintain authorized connections based on centrally controlled desired state.

Detect configuration drift and reconcile it safely.

Prevent routing loops, invalid topology, conflicting configuration, uncontrolled route changes, and resource exhaustion.

Infrastructure failures must be handled through bounded retries, backoff, health checks, and recovery policies.

## 11. RouterX Adaptive Multipath

Multipath must be a real production feature rather than a marketing label.

Design and implement an advanced multipath scheduler supporting multiple genuinely independent transport paths.

Support:

- Primary and backup paths
- Active-active multipath
- Active-passive multipath
- Selective packet duplication
- Adaptive redundancy
- Forward Error Correction
- Dynamic path weighting
- Per-flow path selection
- Packet scheduling
- Packet sequencing
- Receiver-side deduplication
- Bounded reordering
- Path health tracking
- Path degradation detection
- Fast path recovery
- Graceful path removal
- Automatic path restoration

Evaluate network-path independence and correlated failures.

Avoid assuming that two logical tunnels necessarily represent two independent physical network routes.

The system must adapt based on:

- RTT
- Jitter
- Packet loss
- Burst loss
- Latency spikes
- Available capacity
- Congestion
- Historical stability
- Relay utilization
- Path correlation
- Game traffic characteristics

Implement bandwidth-aware policies to avoid excessive packet duplication.

Support different optimization modes:

- Lowest latency
- Maximum stability
- Competitive gaming
- Balanced
- Low data usage
- Automatic adaptive mode

Build real integration tests demonstrating packet delivery over multiple independent emulated paths.

Measure whether multipath provides an improvement compared with single-path delivery.

## 12. RouterX MatchShield

Implement a dedicated session stability and match protection subsystem.

Its objective is to preserve gameplay connectivity during recoverable network failures.

Support:

- Stable egress IP and endpoint mapping
- Pre-established alternative paths
- Make-before-break transitions
- Session-aware route switching
- Route hysteresis
- Failure detection
- Fast failover
- Connection recovery
- NAT mapping preservation where technically possible
- Session state synchronization where appropriate
- Match-aware route locking
- Safe rollback after unsuccessful transitions

Distinguish between ingress-path failures and complete egress-node failures.

Do not claim transparent egress failover unless the required address and session continuity mechanisms actually exist and have been verified.

Test session continuity with long-lived TCP connections and UDP game-like traffic.

Prevent unnecessary route switching during active gameplay.

## 13. Smart routing and ISP intelligence

Build an advanced routing engine that evaluates complete end-to-end network quality.

Never select a route exclusively because it has the lowest ping.

Consider:

- Median RTT
- P95 RTT
- P99 RTT
- Jitter
- Packet loss
- Burst loss
- Stability
- Congestion
- Path diversity
- Relay capacity
- ISP behavior
- Time-of-day trends
- Game region
- Historical measurements
- Transport compatibility
- Bandwidth overhead

Implement:

- Active measurements
- Passive session measurements
- Route scoring
- Historical route analysis
- Adaptive metric weighting
- Candidate route discovery
- Direct connection comparison
- Intelligent route switching
- Per-game optimization
- ISP-specific routing recommendations
- Automatic protocol selection
- Predictive degradation detection
- Safe routing fallback

RouterX must be able to recommend direct connectivity when acceleration would not improve network quality.

Optimize specifically for Iranian ISPs, including mobile, fixed-line, and regional providers.

Use privacy-preserving and consent-based telemetry.

Do not invent measured ISP performance values.

## 14. RouterX AI Controller

Implement an actual AI-assisted network management subsystem as part of RouterX.

This is not merely the Codex development agent.

The production AI Controller must support provider-independent integrations, including:

- OpenAI-compatible providers
- Anthropic
- Google Gemini
- Local or self-hosted models
- Additional providers through a standardized adapter interface

The AI Controller should analyze:

- Network telemetry
- Routing degradation
- Protocol performance
- Infrastructure health
- Capacity
- ISP behavior
- Historical incidents
- Tunnel failures
- Configuration inconsistencies

It should be capable of generating validated recommendations and authorized control actions.

Potential actions include:

- Recommend alternative routes
- Adjust bounded routing weights
- Recommend transport changes
- Quarantine unhealthy nodes
- Initiate approved recovery procedures
- Recommend topology adjustments
- Recommend capacity changes
- Diagnose incidents

AI must never become an uncontrolled privileged shell executor.

Use structured actions, schema validation, deterministic policy enforcement, authorization boundaries, audit logs, rollback, rate limits, and safety constraints.

Critical packet forwarding must not depend on external LLM availability.

The deterministic networking and routing systems must remain fully operational when AI services are unavailable.

Provide a free local deterministic operating mode.

Do not purchase AI credits or use paid external APIs without authorization.

Test AI integration through deterministic fixture providers and recorded responses, including malformed output and provider failure.

## 15. Gaming-only traffic enforcement

RouterX is a gaming network accelerator, not a general-purpose VPN.

Implement a remotely managed, versioned, signed game catalog.

Support automatic identification of:

- Installed games
- Game launchers
- Gameplay executables
- Approved process identities
- Android game packages
- Game regions
- Required authentication endpoints
- Matchmaking endpoints
- Voice communication endpoints
- TCP and UDP requirements

Game profiles must distinguish between:

- Gameplay traffic
- Matchmaking
- Authentication
- Voice communication
- Game updates
- Large downloads
- Unrelated application traffic

Do not route unrelated applications through the gaming network.

Do not provide unrestricted arbitrary application tunneling.

If custom game requests are implemented, require appropriate verification and controlled approval before routing them as supported games.

Implement both client-side and server-side enforcement.

Prevent accidental full-device tunneling and unauthorized use of relay infrastructure.

Build automated isolation tests proving that unrelated traffic does not enter the gaming tunnel.

## 16. Windows native application and networking

Build a professional installable Windows 10 and Windows 11 application.

Use:

- Rust
- Tauri 2
- Secure Windows APIs
- Windows Filtering Platform
- Wintun where appropriate
- WireGuardNT where appropriate
- Windows services
- Secure named pipes or another appropriate authenticated IPC mechanism

Implement:

- Automatic game detection
- Process-aware routing
- Application-specific TCP and UDP handling
- Native background service
- Privilege separation
- Secure service installation
- Windows startup behavior
- System tray
- Connection lifecycle
- Network interface recovery
- Sleep and resume handling
- Service crash recovery
- Clean uninstall
- Network restoration after disconnect
- Signed update architecture
- Installer packaging

Avoid game process injection, game memory modification, anti-cheat bypasses, and unsafe game manipulation.

Where custom Windows drivers are required, implement the necessary driver architecture, tests, and signing workflow.

Do not claim public driver-signing readiness without legitimate signing credentials and verified artifacts.

## 17. Native Android application

Build a genuine native Android application using Kotlin and Jetpack Compose.

Do not substitute a mobile website, PWA, or browser wrapper.

Implement:

- Android VpnService
- Approved per-app routing
- Native networking integration
- Rust shared networking components
- JNI and NDK integration
- Foreground networking service
- Network switching recovery
- Wi-Fi and cellular transition handling
- Battery optimization
- Low-bandwidth mode
- Secure local storage
- Permission management
- Automatic game detection where supported
- Connection notifications
- Connection recovery
- Native settings
- Responsive mobile layouts

Build APK and AAB artifacts in GitHub Actions.

Implement automated Android emulator testing and lifecycle verification.

Respect Android platform restrictions.

Do not claim that emulator tests independently verify every physical device or mobile carrier behavior.

## 18. Premium cinematic UI/UX

RouterX must have a proprietary premium gaming visual identity.

The visual quality should compete with or exceed leading gaming accelerators.

Use the installed UI/UX, cinematic, Three.js, Blender, Motion, GSAP, Android design, and visualization skills where appropriate.

Create a complete design system covering:

- Typography
- Colors
- Spacing
- Components
- Icons
- Motion
- Interaction patterns
- Accessibility
- Responsive layouts
- Visual hierarchy
- Persian RTL
- English LTR
- Light and dark themes

Design professional screens for:

- Dashboard
- Game library
- Game discovery
- Region selection
- Route explorer
- One-click Boost
- Live connection status
- Network analytics
- Diagnostics
- Connection history
- Session reports
- Subscription management
- Device management
- Settings
- Notifications
- Support
- Onboarding

Advanced visual capabilities may include:

- Cinematic transitions
- Interactive world maps
- Three-dimensional network topology
- Animated route visualization
- Multipath visualization
- GPU-efficient effects
- High-quality game artwork
- Professional connection animations
- Real-time network charts
- Premium micro-interactions

Use actual networking data in production UI.

Do not display fake ping reductions, fabricated connection status, or placeholder performance statistics as real results.

Avoid generic AI-generated SaaS interfaces.

The desktop application must feel like professional gaming software, not a website embedded in a window.

Use Blender primarily for offline asset creation.

Do not impose unnecessary 3D runtime dependencies.

Implement reduced-motion settings, lightweight graphics mode, adaptive visual quality, and rendering suspension when appropriate.

Gaming performance takes priority over expensive visual effects.

## 19. Commercial platform and administration

Implement the commercial product infrastructure:

- User registration and authentication
- Secure sessions
- Account recovery
- Device registration
- Device authorization
- Subscription plans
- Entitlement enforcement
- Concurrent connection limits
- Session management
- Usage accounting
- Billing architecture
- Discount codes
- Referral system
- Notifications
- Support workflows

Design Iranian payment integration through appropriate provider adapters.

Support Toman-based presentation and Persian localization.

Use test payment providers and fixture integrations until legitimate production credentials are available.

Build a professional administration panel providing:

- User management
- Subscription management
- Device management
- Game catalog management
- Server management
- Infrastructure topology
- Tunnel monitoring
- Route monitoring
- ISP intelligence
- Traffic analytics
- Capacity monitoring
- Incident management
- Security audit logs
- Automated recovery status
- AI Controller status
- Release management
- Configuration versioning
- Role-based access control

The administration panel must be operationally useful, not merely a visual dashboard.

## 20. Fully automated native binary deployment

Production deployment must use native binaries and systemd.

Docker and Docker Compose must not be required for installing or operating RouterX production services.

Do not make containers the production deployment architecture.

GitHub Actions may use isolated ephemeral containers as test fixtures where appropriate, but production installation must remain native and container-independent.

Build appropriate Linux release artifacts for supported architectures.

Produce binaries for components such as:

- routerx-control
- routerx-relay
- routerx-node-agent
- routerx-fabric
- routerx-routing-controller
- routerx-ai-controller where appropriate
- Other required services according to the final architecture

Avoid unnecessary service fragmentation.

Implement automated installation for:

- Main control server
- Ingress nodes
- Egress nodes
- Relay nodes
- Monitoring components
- Required supporting services

The main server installation process must automatically handle:

- Operating system compatibility
- CPU architecture detection
- Dependency installation
- Native binary installation
- Service users and permissions
- Directory initialization
- Database initialization
- Database migrations
- Configuration generation
- TLS configuration
- Secure secret storage
- Firewall configuration
- systemd service installation
- Service startup
- Health checks
- Administrator bootstrap
- Monitoring configuration
- Release verification

Design a professional installer interface supporting commands conceptually equivalent to:

    sudo ./routerx-install install --role control --config /path/to/config.toml

    sudo ./routerx-install install --role relay --control-url <CONTROL_URL> --enrollment-token-file <TOKEN_FILE>

The final installer interface may differ if a better architecture is justified.

Provide:

- Non-interactive installation
- Idempotent installation
- Dry-run mode
- Configuration validation
- Installation logs
- Version pinning
- Artifact checksum verification
- Signature verification
- Upgrade support
- Automatic rollback
- Repair mode
- Health verification
- Safe uninstall
- Backup and restoration

Use atomic or transactional upgrade mechanisms where practical.

Do not execute unverified remote installation scripts.

The production server must not require the entire Git repository, source code compilation, or development toolchains.

Do not access or modify real production servers before explicit authorization and infrastructure credentials are provided.

## 21. Zero-touch infrastructure orchestration

After the initial control-server bootstrap, adding a new node should require minimal manual work.

Implement a secure enrollment workflow.

Once an authorized node is enrolled, RouterX should automatically:

- Register the node
- Verify its identity
- Detect capabilities
- Assign its role
- Establish authorized tunnels
- Receive configuration
- Join the appropriate topology
- Start monitoring
- Report health
- Receive routing policies
- Participate in recovery procedures
- Receive controlled software updates

The administrator should manage infrastructure through the control plane rather than manually editing configurations on every server.

Implement:

- Desired-state management
- Automatic reconciliation
- Configuration drift detection
- Secure enrollment tokens
- Certificate management
- Node credential rotation
- Node revocation
- Health-based scheduling
- Capacity awareness
- Automated recovery
- Safe maintenance
- Controlled updates
- Rollback
- Audit trails

Never automatically purchase servers, provision billable infrastructure, or consume paid resources without authorization.

## 22. Enterprise-grade security

Security must be included throughout development rather than added at the end.

Implement:

- Threat modeling
- Least privilege
- Privilege separation
- Mutual authentication
- Secure transport encryption
- Certificate management
- Credential rotation
- Secrets management
- Secure update verification
- Signed configuration distribution
- Replay protection
- Authorization enforcement
- Rate limiting
- Resource exhaustion protection
- Input validation
- Dependency auditing
- Supply-chain security
- Static analysis
- Fuzz testing
- Security regression tests
- Audit logging

Never commit credentials, private keys, access tokens, personal information, or production secrets into the repository.

Keep privileged networking components isolated from UI processes.

Review unsafe Rust code and FFI boundaries carefully.

Generate software bills of materials and release provenance where appropriate.

Document third-party licenses and comply with their obligations.

## 23. Professional GitHub Actions CI/CD

GitHub Actions is the mandatory engineering verification environment.

Design efficient workflows covering:

- Windows builds
- Windows installer packaging
- Android builds
- Android APK and AAB packaging
- Linux binary builds
- Rust unit tests
- Go unit tests
- Frontend tests
- Android tests
- Integration tests
- End-to-end tests
- Protocol interoperability tests
- Multipath tests
- Network impairment tests
- Chaos tests
- Installer tests
- Upgrade tests
- Rollback tests
- Security scanning
- Dependency auditing
- Fuzz testing
- Static analysis
- Performance benchmarks
- UI tests
- Visual regression tests
- Infrastructure validation
- Release qualification

Use appropriate Windows and Linux runners.

Implement efficient:

- Dependency caching
- Build caching
- Path-based triggers
- Workflow concurrency
- Job dependencies
- Conditional execution
- Artifact retention
- Failure reporting
- Required checks
- Matrix testing
- Reproducible toolchain configuration
- Release versioning

Avoid unnecessary workflow duplication and excessive CI consumption.

Use appropriate test tiers:

- Fast checks for routine changes
- Expanded integration checks for relevant changes
- Full qualification for release candidates

Inspect actual workflow results using GitHub CLI and available GitHub integrations.

Do not repeatedly launch expensive full workflows for unrelated changes.

Do not bypass failing required checks.

## 24. Automated networking laboratory

Build a comprehensive automated networking test environment inside GitHub Actions.

The laboratory is an internal engineering component, not the consumer-facing application.

Use suitable isolated Linux network environments, network namespaces, virtual interfaces, controlled routers, traffic impairment mechanisms, synthetic game endpoints, and real RouterX binaries.

Simulate:

- Latency
- Jitter
- Random packet loss
- Burst packet loss
- Packet duplication
- Packet reordering
- Congestion
- Bandwidth restriction
- Asymmetric routing
- Path degradation
- Complete path failure
- Relay crashes
- Control-plane failures
- NAT changes
- MTU changes
- DNS failures
- Network interface transitions
- Configuration failures
- Certificate expiration
- Invalid enrollment
- Invalid protocol messages
- Concurrent client activity

Create realistic multi-node topologies covering:

- Direct connectivity
- Single-hop routing
- Multi-hop routing
- Multiple independent emulated paths
- Multiple ingress nodes
- Stable egress
- Node failure and recovery
- Transport switching
- Session preservation

Use real packet transmission between actual RouterX components.

Do not substitute fake success responses for network functionality.

Collect measurable evidence including:

- RTT
- P95 and P99 latency
- Jitter
- Packet loss
- Recovery time
- Session interruption
- Bandwidth overhead
- CPU usage
- Memory usage
- Packet delivery correctness
- Routing isolation

The automated laboratory must cover normal operation and adverse conditions.

## 25. Automated testing instead of premature manual-test blockers

Do not stop development simply because production servers or real gaming devices are not available yet.

Do not repeatedly tell me that manual testing is required while substantial automated verification remains possible.

Implement every reasonable automated verification mechanism first.

Use:

- Unit tests
- Integration tests
- Property-based tests
- Fuzz tests
- Deterministic fixtures
- Real binary interoperability tests
- Network emulation
- Fault injection
- Chaos engineering
- Windows runner tests
- Android emulator tests
- Automated installer verification
- Automated systemd deployment tests
- Automated upgrade and rollback tests
- Performance regression tests
- Automated UI verification

Where a GitHub-hosted runner has a genuine capability restriction, investigate legitimate alternatives that remain within the authorized remote execution model.

Build reusable test automation for restricted environments and future production staging.

Do not downgrade required features into mock implementations merely to obtain green CI.

Clearly distinguish:

- Implemented and verified
- Implemented but not yet verified
- Verified through emulation
- Requires unavailable hardware or production access
- Blocked by an external dependency

Real-world game compatibility, anti-cheat certification, physical mobile network behavior, and measured Iranian ISP performance cannot honestly be declared verified solely from synthetic tests.

However, these limitations must not prevent you from completing and testing all other engineering work.

The final release-candidate stage should leave only external-environment validation and genuinely unavailable external approvals where technically unavoidable.

## 26. Automated deployment qualification

Test the production installation process before declaring it ready.

GitHub Actions must automatically verify, where the runner supports it:

- Fresh installation
- Native binary deployment
- Correct service configuration
- Database initialization
- Database migrations
- Control-plane startup
- Relay installation
- Node enrollment
- Automatic tunnel creation
- End-to-end traffic forwarding
- Service restart
- Upgrade
- Failed upgrade rollback
- Repair
- Uninstallation
- Recovery from interrupted installation

Use suitable isolated remote environments for systemd integration tests.

Do not assume that a successful binary build proves that installation or deployment works.

The objective is to deliver a deployment system that is already automated and thoroughly qualified before production servers are purchased.

## 27. Performance engineering

Establish measurable performance budgets from the beginning.

Proposed targets include:

- Application startup under three seconds on defined reference hardware
- Fast tunnel establishment under normal conditions
- Minimal packet processing overhead
- Low CPU consumption
- Low background memory usage
- Bounded memory growth
- Predictable failover behavior
- Minimal unnecessary bandwidth overhead
- Complete network cleanup
- Zero unrelated application traffic through the gaming tunnel in isolation tests

Define realistic benchmark conditions.

Compare results against previous verified RouterX versions.

Implement regression thresholds.

Do not fabricate competitive benchmark results.

Do not claim RouterX is faster than another commercial product without appropriate comparative evidence.

Optimize networking first, UI overhead second, and unnecessary architectural complexity third.

## 31. Mandatory release artifacts

For the initial engineering-qualified release candidate, prepare:

- Windows application installer
- Windows networking service
- Android APK
- Android AAB
- Linux control-plane binaries
- Linux relay binaries
- Node agent binaries
- Native deployment installer
- Automated upgrade tooling
- Automated rollback tooling
- Configuration templates
- systemd service definitions
- Database migration tooling
- Monitoring configuration
- Administration platform
- Commercial website
- Release manifest
- Checksums
- SBOM
- Relevant signatures where credentials are available
- Installation documentation
- Infrastructure documentation
- Troubleshooting documentation
- Security documentation
- Test evidence
- Known limitations
- Production deployment instructions

Artifacts must be produced through GitHub Actions.

Do not require the user to build them locally.

Prepare the initial version as 0.0.1 with an appropriate release-candidate designation until all applicable release gates are satisfied.

## 32. Definition of done

Do not consider the project completed merely because:

- The source code exists
- The UI looks attractive
- A binary compiles
- A demonstration runs
- Some unit tests pass
- A mocked workflow succeeds

A requirement is complete only when its applicable acceptance criteria and verification requirements are satisfied.

Before declaring the engineering-qualified release candidate ready, ensure:

- Approved architecture implemented
- Windows client implemented
- Android client implemented
- Networking core operational
- TCP and UDP forwarding verified
- Supported protocols verified
- Multipath functionality verified
- Route selection verified
- Session recovery verified under supported failure scenarios
- Gaming-only traffic enforcement verified
- Server-to-server tunnel orchestration verified
- AI Controller integration verified
- Native binary installation verified
- Upgrade and rollback verified
- Administration functionality verified
- Security checks completed
- Required CI workflows passing
- Relevant performance benchmarks completed
- Documentation complete
- No known unresolved release-blocking defects within the qualified scope

Never hide failures or fabricate verification.

Do not claim guaranteed zero bugs.

Do not declare unavailable external tests completed.

Distinguish an engineering-qualified release candidate from a fully field-qualified production release.

## 33. Execution sequence

Begin immediately with:

Phase 1: Repository and installed-skill verification.

Phase 2: Final product architecture, engineering specifications, and actionable implementation planning.

Phase 3: GitHub Actions foundation and remote toolchain provisioning.

Phase 4: Networking core and transport implementations.

Phase 5: Relay infrastructure and automated network test laboratory.

Phase 6: RouterX Fabric and automatic server orchestration.

Phase 7: Adaptive Multipath and MatchShield.

Phase 8: Smart Routing and ISP Intelligence.

Phase 9: Windows networking integration and native application.

Phase 10: Native Android networking and application.

Phase 11: Control plane, authentication, subscriptions, and commercial functionality.

Phase 12: AI Controller.

Phase 13: Premium cinematic design and complete application experience.

Phase 14: Administration platform and commercial website.

Phase 15: Native binary deployment, installer, upgrade, and rollback automation.

Phase 16: Comprehensive automated verification, security, performance, and release qualification.

Adjust implementation order when architectural dependencies justify it, and document the reason.

Do not wait for separate approval after each phase.

## 34. Final operating instructions

You are responsible for implementing RouterX, not merely suggesting how it could be implemented.

Proceed with actual coding, repository changes, CI workflows, automated tests, failure investigation, fixes, and verified engineering progress.

Do not stop after creating a roadmap.

Do not stop after scaffolding the repository.

Do not stop after producing the first interface.

Do not stop after producing the first successful build.

Do not repeatedly ask me whether you should continue.

Continue through the approved milestones while the execution environment permits.

Preserve progress continuously so that development can resume efficiently after any interruption.

Whenever an external dependency is genuinely unavailable, document the blocker, implement and test everything that does not depend on it, and continue with other productive work.

The expected final engineering report must include:

- Implemented features
- Verified requirements
- GitHub Actions evidence
- Release artifacts
- Deployment commands
- Automated installation instructions
- Required production server specifications
- Recommended server topology
- External credentials or signing requirements
- Remaining field-validation requirements
- Known limitations
- Release readiness assessment

The ultimate objective is that when I provide the authorized production servers, RouterX already has a professional automated deployment system, functional installable applications, a thoroughly tested networking platform, and a qualified initial release candidate.

Start actual implementation now.
