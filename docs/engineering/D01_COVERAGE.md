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
