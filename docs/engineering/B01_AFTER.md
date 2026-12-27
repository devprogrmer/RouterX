# B01 commercial ingress

| Boundary | Contract | Hosted coverage |
|---|---|---|
| Version | GET /v1 advertises stable v1. Add optional fields only. Breaking changes require a parallel major and client migration before retirement. | TestCommercialV1 checks method inventory and unknown RPC rejection |
| Identity | TLS HTTP/2, protobuf BytesValue containing v1 JSON. Login returns rx-session metadata. Send authorization with Bearer and the session. Never log either value. Browser clients retain strict cookies. | TestCommercialV1 crosses transports, checks recovery replay, logout and role denial |
| Devices | Verified peer leaf only. Account-scoped revoke. | TestCommercialV1 exercises missing certificate, foreign revoke and reuse denial |
| Upgrade | Run migrate before traffic. Keep v1 tables and sessions. Older instances ignore the additive index. | TestCommercialV1 recreates the index twice with an active session |
| Limits | Shared 8192 byte JSON limit, duplicate keys rejected. InvalidArgument for shape, PermissionDenied for authorization or business refusal, ResourceExhausted for throttling. | Existing TestAccounts and TestPlatformHTTP plus RPC fixture |

The service covers the methods listed in accounts.proto. Node provisioning and specialized relay protocols keep their existing endpoints.

## Skill review

CheckPlan passed. Applied within the single-agent, offline inspection and hosted-only testing constraints. SQL reviewed directly because the Graphify SQL parser is unavailable.

access-review, api-and-interface-design, api-security, auth-implementation-patterns, code-review-and-quality, constraint-driven-development, coverage-analysis, deprecation-and-migration, documentation-and-adrs, git-workflow-and-versioning, golang-concurrency, golang-context, golang-database, golang-error-handling, golang-grpc, golang-safety, golang-security, golang-testing, graphify, incremental-implementation, mtls-configuration, owasp-security-code-review, owasp-top-10-web, planning-and-task-breakdown, postgresql-best-practices, postgresql-table-design, protobuf, rate-limiting-abuse-protection, rbac-design, routerx-anti-abuse, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-graphify, routerx-network-resource-exhaustion, routerx-network-testing, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-protocol-interoperability, routerx-skill-enforcement, routerx-skill-security, routerx-subscription-security, secret-serialization, secure-code-review, security-and-hardening, security-review, sharp-edges, spec-driven-development, spec-to-code-compliance, technical-writing, test-driven-development, using-agent-skills.

B01 verified at 12409dc in Transport 52036116807. CheckPlan and Verify 55/456, one receipt. TestCommercialV1 covered TLS gRPC and HTTPS sessions, recovery, role and device denial, v1 migration and replay. 51 engineering tasks and 8 external gates. 34 active, 17 future. B02 verified. J15-J18 and release held.
