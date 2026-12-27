# I02 · Provider qualification

V · 2026-12-27. [Extended Transport](https://github.com/devprogrmer/RouterX/actions/runs/52032273406/job/160881360958) passed on 7b40266, including the installed Linux step. [Android](https://github.com/devprogrmer/RouterX/actions/runs/52030922668) passed mobile and all seven API 29–35 migration jobs. Separate CheckPlan and Verify passed. [Sanitized receipt](skill-evidence/I02-7b402663f17ff22c5335e29d4cc8b9301548e3c4-transport-52032273406-1f8914c44d4277278aafc307.json).

| Adapter | Baseline at a93c3bd | After 1f620b4 | Fixture contract |
|---|---|---|---|
| OpenAI-compatible | Chat request and single message | Discard wrong role, refusal, tool or function calls and unsuccessful finish codes | HTTPS, explicit opt-in, bearer fixture, choices/message/content |
| Anthropic | Messages and text extraction | Require one text block and reject non-final stop reasons when present | HTTPS, opt-in, API key and version headers, bounded max tokens |
| Gemini | JSON response mode | Require one candidate and one part. Reject thought, function call and non-STOP finish when present | HTTPS, opt-in, API key header, contents/parts |
| Local | Loopback chat endpoint | Strip supplied key and apply the chat contract | Literal IPv4 or IPv6 loopback, HTTP or HTTPS |
| Off or unavailable | Deterministic when provider nil or returns error | Missing provider file or invalid configuration leaves service in deterministic mode. HTTP 429 suppresses further attempts for one minute per adapter instance. | TestGuard, TestRecordedFailures |

The Provider interface returns untrusted bytes. The HTTP client denies redirects, caps reads at 16 KiB and limits requests to 1.5 seconds. Ambiguous JSON keys, excessive nesting, multiple alternatives and mixed adapter results fail. The inner canonical JSON allows only delta then confidence, up to 256 bytes, confidence 85–100 and a nonzero signed change of at most five points agreeing with independent scoring. A dead band holds the split. The deterministic alternative is three points before damping and clamps.

TestProviders covers successful disposable TLS and loopback responses. TestRecordedFailures plays synthetic recorded envelopes through the HTTP transport for all four kinds, including truncated JSON, excess bytes, injected text or fields, duplicate keys, blocked finishes, 429, 503 and cancellation. TestGuard covers confidence, direction and timeout. No real provider, billing, endpoint compatibility guarantee or live credentials. Arbitrary third-party adapters must honor the Go context.

## Evidence and scope

At commit 7b402663f17ff22c5335e29d4cc8b9301548e3c4, [Transport](https://github.com/devprogrmer/RouterX/actions/runs/52030922761/job/160877032187) passed the controller race suite, native TLS portal and network lab. Its installed build step was skipped. [Monitoring](https://github.com/devprogrmer/RouterX/actions/runs/52030922681/job/160876937315) verified Grafana panels and authenticated Prometheus scraping as a regression check. [Source assurance](https://github.com/devprogrmer/RouterX/actions/runs/52030922667) passed. The earlier 7f92764 and 926ab29 push Transport and Android jobs were superseded and cancelled.

M5C dependencies used here are the existing authenticated administrative session, transactions, migrations and audit, signed policy and lease controls. B02 is verified. Remaining B01 interface qualification, B03 payments, B04 lifecycle and B05 support do not supply missing interfaces for this scope. The deferred AI1 extension remains J27. J15–J18 and release work stay on hold.

## Skills and constraints

CheckPlan passed for 36 of 448 local entries. Provider engineering guidance covered review, architecture, documentation and testing strategy. Single-agent inspection and standard hosted runners supersede local test, delegated review, paid provider and deployment suggestions. Graphify refreshed offline. The optional SQL parser is absent, so schema and query checks used direct source review and hosted PostgreSQL. Existing parser warnings on Android inventory and a Windows driver header are unrelated.

routerx-ai-controller, routerx-architecture, routerx-autonomous-workflow, routerx-checkpoint, routerx-context-optimization, routerx-graphify, routerx-network-resource-exhaustion, routerx-network-testing, routerx-privacy-engineering, routerx-progress-tracking, routerx-project-memory, routerx-skill-enforcement, routerx-skill-security, routerx-smart-routing, agent-security, ai-data-privacy, api-and-interface-design, api-security, code-review-and-quality, documentation-and-adrs, git-workflow-and-versioning, golang-concurrency, golang-context, golang-error-handling, golang-safety, golang-security, golang-testing, incremental-implementation, llm-top-10, prompt-injection, rate-limiting-abuse-protection, secure-code-review, technical-writing, test-driven-development, review-agent, graphify.
