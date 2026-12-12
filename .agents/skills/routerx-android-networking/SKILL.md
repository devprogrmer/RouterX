---
name: routerx-android-networking
description: "Implement Android VpnService, Kotlin service lifecycle, NDK or Rust JNI."
---

# routerx-android-networking

Use official Android VpnService, foreground service, NDK and JNI documentation. Require user consent and approved package allowlist; protect transport sockets from VPN recursion. Validate package identity, lifecycle, network switching, DNS/IPv6 and MTU. Keep JNI boundary narrow; explicit ownership and error mapping. Test emulator plus physical device, process death, Doze, reconnect, battery and unrelated app exclusion. Do not claim Android works solely from desktop tests.

Apply AGENTS.md and MASTER_PLAN.md. Record relevant acceptance evidence and remaining limitations before declaring a task verified.
