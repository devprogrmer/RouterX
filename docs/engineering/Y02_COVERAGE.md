# Y02 Android account bootstrap

Y02 Android account bootstrap merged in PR 20 at 1fdc9bcfdf02f31077e789914f993e21b4e3e217. All nine main workflows passed including Android 53002846929, quick player 53002846874, Transport 53002846960 and Desktop 53002846779. CheckPlan and Verify passed structurally for 82 of 504 skills. Two receipts list skills. See Y02_COVERAGE.md for evidence and SQL parser limits. 129 engineering tasks and 8 external gates. 112 active, 17 future. 97 verified subject to hosted acceptance integration. Next Y03 PR 21. No release.

The trusted origin comes from the build input `RX_EMBEDDED_ACCOUNT_HOST` when no management policy is present. An omitted origin leaves account input disabled. No production value is supplied. Device restrictions take precedence. A present invalid or pending policy fails closed. The game relay cannot select an account destination.

The client compares both source and host before and after account requests. A policy broadcast discards the session and dialog. The protected no-backup record uses a separate Android Keystore AES-GCM key. It confirms an independently resolved binding and cannot supply a hostname. Corruption prevents sign-in. Passwords and session cookies are not restored. Existing HTTPS hostname and chain verification and redirect rejection remain in PlayerApi.

## Review evidence

PR 20 at be1a0a406d4dd83ba5caa332238c13731f7bb97c passed all nine workflows. Android quick UI 53000139235 installed the disposable player.example build on API 35, started it with airplane mode enabled, stopped the process and opened the guest dialog again. PlayerIntegrationTest also exercised source changes on the same host, a different host, malformed restrictions, record authentication failure and login against a disposable server. The test connection uses an isolated certificate and loopback endpoint. Production TLS is not replaced. The policy cases inject restriction bundles and do not establish physical enterprise-management qualification.

Android 53000139221 retained the unconfigured account regression, migration jobs and IPv4, IPv6 and dual-stack lanes. Transport 53000139211 covered platform regression. Android quick UI runs the tagged Android player integration. The Go fixture is not part of the untagged Transport suite.

CheckPlan and Verify passed structurally for 82 of 496 skills at PR review. The Compose state and effects review placed receiver cleanup in DisposableEffect. Android intent security and RouterX privacy engineering excluded intent-provided hosts and credential storage. RouterX Android networking preserved game identity and relay boundaries. The graph omitted five SQL sources due to an unavailable parser. No SQL changes in Y02. No local builds or tests. Physical E03, production host selection, signing and release remain independent.
