# D01 · Android game TCP

Baseline main 0c85404. Android 51955788068 passed at 135635d with unchanged Android inputs. J11 register 51957270902 passed. 66 engineering tasks remain (49 active, 17 future) and eight external gates.

| Requirement | Before | Candidate evidence required |
|---|---|---|
| Scope | mobile.go and profile_bytes accept UDP only | Distinct signed TCP version and TCP grant, exact game and relay |
| Identity and exclusion | Signed.installed checks UID, signer and APK set. GameService.openTun uses package allowlist and host routes | Real app and excluded peer on identical TCP tuple |
| Stream | Core open_game_stream and relay pump exist. Android Flow handles datagrams only | Server greeting before client bytes, stream integrity, FIN in either order |
| Bounds and recovery | Four UDP slots, service tick and protected socket | TCP windows, connection cap, stalled peer timeout, reset and fresh connection |
| Cleanup | JNI owns TUN and checks lifetime and service state | Cancel pending work on stop, demonstrate direct traffic after disconnect |
| Regression | Existing dual, transit, IPv4, IPv6 and managed emulator fixtures | Keep the Android suite intact |

CheckPlan passed for 104 of 456. D01 remains unverified. E03 covers real devices. J12 unopened. Offline extraction retries still lack the SQL parser for 001.sql and 002.sql, with incomplete Gradle inventory and Windows stage header parsing. Use direct inspection for these files. No schema or Windows change planned.

## Candidate review

At 8621e26 the Android dependency resolution from 51958604631 introduced heapless 0.8.0. Assurance 51959445801 rejected RUSTSEC-2026-0574 through 0582. No suppression. Repeated discovery and CheckPlan for advisory triage selected 106/456. Native 51959955901 at bee5466 resolved smoltcp 0.14.0 (0BSD) and heapless 0.9.4 (MIT or Apache-2.0) and passed 14 tests including saturation, expiry and cancellation. The main candidate uses the reviewed hosted lock and adds the IPv6 filter case.

TCP uses explicit mobile assignment. The UDP-only game picker cannot authorize a TCP destination. The issuer verifies the signed library build and checks the TCP delivery target against the same rule. Kotlin retains the installed APK, publisher, version, UID and consent gates. The shared lease check rejects late renewal or scope replacement. The protected endpoint uses the existing Keystore client identity and requires the explicit TCP-open ALPN. Four smoltcp sockets use fixed 32 KiB windows and bounded duplex pipes. No packet chooses a relay. Worker failure aborts one flow and service exit drops all workers. The hosted probe uses fixed synthetic data with no production addresses, game processes or private payload logging.
