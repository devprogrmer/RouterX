# T04 · Client transport selection

## Before 0380147 and target behavior

| Contract | Baseline at 0380147 | T04 target |
|---|---|---|
| Windows signed TCP | 7826f00 Windows 50119157664 allowed a second grant on setup timeout. 87b302d Windows 50298795791 measured 405 versus 1204 ms after two successful fallbacks. | Retain static v3 and measured v4, exact signed floor and limit, active sockets and fresh probes. |
| Android | D01 explicit tcp1 used QUIC only. Managed RXM1 advertises quic-datagram/1. | Keep these contracts. Add an explicit offline tcp2 profile with two independently verified grants and a protected TLS socket. |
| Datagram and fabric | Windows UDP and adaptive routes, Android UDP, relay DTLS and redundant modes have different capabilities. | Preserve single assignments and existing adaptive path handling. No datagram conversion, unsupported adapters, direct retry, PAIR scores or fabric permissions. |
| Failure | Only Windows could use measured fallback. | Share pre-open selection and bounded history. A completed error is terminal. A timeout does not establish filtering. Never retry open or replay game bytes. |

Hosted comparison and final status pending.
