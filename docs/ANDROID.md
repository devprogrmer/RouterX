# Android game routing

RouterX uses a foreground VpnService, Kotlin and Compose for the application, and Rust with JNI for the protected QUIC socket and TUN file descriptor. The service is private to the application. No full-device default route is requested.

## Connection lifecycle

1. The native verifier checks the signed mobile profile, expiry, catalog key, grant, device certificate digest, transport and canonical game socket. Android checks the installed package name, one signing certificate, enabled state and UID isolation. These checks repeat before establishing the interface and during the session.
2. After system consent, the service protects a UDP socket before QUIC connection setup. It adds only the approved application to the interface and one host route per distinct game IP. An unassigned address family remains outside the tunnel. There is no wildcard port, address range or DNS proxy.
3. A single approved UDP destination has four flow slots. A two-destination profile reserves two per destination. An invalid packet cannot claim a slot. By default the client authenticates four QUIC connections over one protected socket before opening TUN. The three extra handshakes share a six-second startup deadline. Each slot has a distinct socket at the egress. The protected transport sends keepalives after 12 seconds of inactivity to preserve the mapping across the 30-second transport timeout. These frames do not contain game payloads. Outages can still close connections. As long as another slot survives, a closed slot can be reopened on demand. A reopening slot holds at most the initial payload for 500 ms and drops further packets during that handshake. The client never duplicates one game packet across slots. A fifth socket may reclaim the least recently used slot only when it has seen no game traffic in either direction for 90 seconds. Otherwise the new flow is dropped. A replacement closes the old connection and authenticates a fresh one to isolate late replies. IPv4 uses the shared packet adapter. IPv6 requires a complete UDP packet with matching addresses, lengths, ports, hop limit and checksum. Fragments, extension headers and mismatched tuples are dropped. The signed destination alone receives game payloads.
4. A network change or manual path refresh requests a new protected socket on the existing QUIC endpoint. The app waits for return traffic before confirming the new path. Successful socket replacement alone does not demonstrate that a match survived.
5. Disconnect, platform revocation, expired permission or withdrawal of the signed profile stop forwarding. The native thread closes its owned descriptor. The app clears connection metrics. Production signing, independent trust review, physical Keystore and background lifecycle testing remain release requirements.

## Service recovery

Only an explicit boost starts forwarding. A restart after process death or a forced stop returns to idle and rechecks the installed build, current signed scope and system consent. A running service checks consent and background restrictions at the two-second identity check. If Android refuses foreground promotion or callback registration, setup ends. Notification 41 provides an immutable stop action when notifications are enabled. Android notification settings govern visibility. In-app disconnect remains available.

On network replacement the service rebinds each protected QUIC endpoint without opening a second TUN. Failed socket replacement retries after two and four seconds. The third failure stops the session. A lost default network has a 30-second recovery window, subject to earlier transport or grant expiry. No TCP payload is replayed. A refresh can restore a QUIC path but cannot migrate a broken TLS socket.

Deep idle defers scheduled managed network requests and path refresh. The grant clock still accounts for suspended time. System power saver selects on-demand connections on startup and reduces metric publication to once per five seconds. The app does not request wake locks or exemption from Doze.

## Data saver

In Details, enable Data saver before connecting. The app remembers this choice for future sessions. It starts with one authenticated connection per destination and opens the remaining slots as valid game sockets send traffic. Changing the setting while connected leaves the current session alone. In this mode an extra socket may lose its first burst during authentication. New handshakes run one at a time without stalling established slots. The initial packet for a cold slot can wait up to two seconds, including time queued for authentication. Later packets during setup are dropped. A reopened slot keeps the 500 ms deadline. Opened slots continue to use keepalives. The effect on bytes, battery and game loading times needs physical measurements.

## Measurements and preferences

Relay RTT, variation and QUIC loss describe the first assigned live slot, or the first connected slot before traffic. They can change source after a connection closes. The aggregate packet counters describe forwarded game datagrams and replies written back to the interface. An asymmetric game protocol can legitimately have different counts. Do not infer packet loss from their difference.

The connection details view reports QUIC loss from transport counters and absolute change between RTT samples when the sent count advances. A missing observation appears as a dash. The prior sample resets after socket replacement. The light theme and slower statistics refresh are local display preferences. The five-second display interval reduces telemetry updates without changing the packet path or grant checks. Pre-authentication reserves up to four relay slots per device. Its effects on connection setup, data cost and battery life require measurement.

## Game TCP

The explicit Android gameplay assignment accepts one TCP destination. Use the signed catalog library with a game build, publisher digest, numeric Android version code and installed APK set digest. A legacy signer alone cannot authorize a TCP route. The managed assignment endpoint delivers the signed profile and its device-bound TCP grant. The existing datagram picker continues to select UDP.

```text
routerx/android/tcp1 PACKAGE PUBLISHER:VERSION:APK_SET GAME_SOCKET RELAY_SOCKET RELAY_NAME EXPIRY
```

VpnService restricts capture to the approved package and host. Rust checks the source, destination, protocol and game port. The smoltcp stack handles the local handshake, checksums, retransmission and TCP windows. Each accepted flow opens a separate authenticated QUIC connection through the protected socket. The explicit stream-open message lets the remote game speak first. A failed connection resets that local flow. A fresh TCP connection gets a fresh stream. No application bytes are replayed.

The four slots each have 32 KiB receive and send windows and a 32 KiB pipe in each direction. QUIC flow control and the shared stream pump bound further buffering. Stream setup has a six-second deadline. Pending writes have a 15-second stall deadline and inactive bridges expire after 120 seconds. Closing either write half permits the opposite direction to drain. Stopping the service cancels remaining workers and closes the interface. TCP confirmation requires a relay reply. UDP packet counters do not describe TCP streams.

## Signed offline destination sets

Use the existing seven-field signed catalog record with a measured build identity. The comma-separated socket lists have the same length and order. The service accepts only canonical socket addresses and distinct game and relay tuples.

```text
routerx/android/set1 PACKAGE PUBLISHER:VERSION:APK_SET UDP_GAMES UDP_RELAYS RELAY_NAME EXPIRY
routerx/android/mix1 PACKAGE PUBLISHER:VERSION:APK_SET UDP_GAMES,TCP_GAME UDP_RELAYS,TCP_RELAY RELAY_NAME EXPIRY
```

Sign the first grant as `game.grant` and the subsequent grants as `route1.grant` through `route4.grant` in order. Each grant must bind the same device certificate and expiry. Only the last mix1 grant is TCP. A TCP grant cannot authorize a UDP destination. Use the existing trusted provisioning channel. Do not send private keys with a profile. These formats do not expand managed booking or authorize unsigned app choices.

One to four UDP destinations share four slots in round-robin order. Three destinations get two, one and one. A concurrent TCP destination has four separate bounded slots on its own protected endpoint. A full input queue drops the TCP frame for retransmission. Both protocols use the same app allowlist. The relay addresses must share an outer IP family.

## Limits to test before field use

Legacy UDP profiles target one or two approved game sockets with up to four flows in total. The outer relay can use a different address family. The IPv6 interface MTU is 1280 bytes. The current QUIC datagram payload bound remains 1150 bytes for both families. Larger datagrams are dropped. Use set1 or mix1 to combine IPv4 and IPv6 destinations. Extension headers and fragmentation remain unsupported. Other traffic to the selected host can be dropped because host routes do not distinguish ports. The service does not hide these limitations by adding a default route.

The hosted workflow uses disposable Android packages, private emulator profile data, two isolated test origins and an actual native relay. The controlled origin waits for all four payloads per round and returns them in reverse arrival order. The probe verifies each reply on its original socket and requires a distinct stable origin mapping per socket across endpoint replacement. Verify production app signatures, physical Wi-Fi and cellular changes, OEM power behavior, handshake delays, simultaneous sessions and real game traffic separately. A device accepting one debug profile does not establish support for other games.
## Disconnect verification

The native adapter releases the interface before it asks the protected QUIC endpoint to close. It allows up to one second for transmission. The emulator checks 35 seconds in the lobby and 35 seconds after the first 20 replies. The relay must release four slots after play, one after an idle Data saver session and four more after profile withdrawal with normal startup restored. The four-flow exercise uses default startup for IPv4 and Data saver for IPv6. A missing close frame during an actual network outage may require remote idle timeout. Only an application close with code zero and the exact RouterX disconnect reason is classified as an orderly shutdown.

## Destination assignments

The original routerx/android/1 profile keeps its single game and relay pair. The signed routerx/android/2 profile keeps seven fields. It replaces the game and relay socket fields with two comma-separated canonical sockets each. Their positions pair the first destination with the first relay and the second destination with the second relay. Both paths use the same TLS server name, trust root and enrolled device. Game sockets must be distinct and share an IP family. The same constraint applies to the two relay sockets.

Provision game.grant and second.grant for the matching destinations in the same order. Withdrawal of either disables the combined profile. Each signed game socket has dedicated capacity, including during idle-slot replacement. The client requests only the distinct host routes and checks the exact UDP port before forwarding. Other traffic to a routed IP is dropped. Verify the approved title does not depend on other services there. The displayed RTT and loss describe one active connection. Packet totals on the main screen include both destinations. Details splits sent and received packet counts by signed destination order. Counts measure packets submitted to QUIC and delivered to the game interface. They do not measure end-to-end network loss.

Keep update and bulk-download hosts separate from every captured host. Record them in the [signed direct list](PLATFORM.md#keeping-downloads-direct). The hosted emulator checks a UDP update and two TCP downloads after consecutive DNS answers for the same name. The excluded app, the connected game and the disconnected game must each reach the ordinary network. These checks use a fixed lab DNS server and isolated origins.

## Managed profile retrieval

A protected managed installation supplies platform.addr as a numeric socket, platform.name as its TLS server name, and platform-ca.der as the dedicated CA, alongside the device identity, relay trust, issuer and mobile signing pins. The mobile signer pin occupies catalog.pub on the device. Provision these independently of the online reply. The presence of platform.addr selects managed mode. Do not mix it with an offline mobile.signed installation.

The client requests the current admission at startup, on Check again and before a new game connection. It checks the signed mobile profile, installed package, application signer, grant scope and certificate binding. The received assignment stays in memory. An active managed session checks the platform again twelve seconds after each completed request. A withdrawal stops forwarding on the next local identity check. A temporary outage cannot create a session or extend signed expiry. Changing the approved profile requires a fresh connection. Only pre-enrolled identities and existing Android admissions are supported. An operator can enroll either a managed or a personal phone.
## Releasing a reserved seat

Disconnect stops the local tunnel and leaves the reservation available for reconnection until expiry. On an enrolled phone with a current reservation, select Release seat while disconnected and confirm to end it early. The subscription and enrolled identity remain active. A new assignment is required to resume play. A successful response clears the in-memory assignment and triggers a new check. If confirmation fails, verify the current state before retrying. An older platform without reservation tags supports retrieval only.
## Start a managed game

With an enrolled phone and a paid plan, open Devices in the player portal. Check the device fingerprint, select **Approve Android start** and keep the portal session open. Tap **Check again** on the phone and select **Choose game**. Select the game and region, review the package and traffic types, then confirm **Reserve seat**. **Boost game** still requires Android VPN consent. Cancellation in the picker leaves the approval available. Use **Cancel approval** or sign out in the originating portal session to withdraw an unused approval.

Each managed UDP profile supports gameplay and at most one companion for authentication, matchmaking or voice. The picker shows the combination for the signed catalog revision. If the catalog changes before reservation, refresh and review the new choice. Both destinations need valid grants for the same approved build and region. Disconnect and release the current seat before reserving another combination.

Only matching installed packages with the expected signer and their own UID appear. No app inventory is uploaded. An approval lasts up to five minutes. It cannot add an unsupported game. The resulting reservation lasts up to two minutes before the first active extension. If confirmation is interrupted, check the current assignment before retrying. Managed enrollment and operator assignments are prerequisites.

## Keeping a match connected

Boost renews a managed seat while the game interface is open, including the lobby. With 95 seconds or less remaining, the next poll submits the current reservation and signed expiry. Each successful extension lasts at most five minutes, bounded by the player entitlement, device certificate and catalog. The app always retrieves the signed result. The phone requires the same reservation, signer, package, game and relay sockets, with matching expiry on every signed proof. Offline profiles keep their original deadline. Disconnect stops renewal. Release seat ends the reservation immediately at the platform.

## Enroll a personal phone

1. On a clean installation, tap **Save device public key**. Open **Phone requests** in your signed-in player portal. Submit only the exported public key. If you selected the wrong phone, cancel its request before submitting a replacement. A request expires after 24 hours. Confirm its fingerprint independently with the operator. Keep the same app installation and Android user throughout setup.
2. Ask the operator to issue a personal profile for that public key using [platform enrollment](PLATFORM.md#managed-phone-enrollment). Signing, account verification and game assignment still require an operator.
3. In the authenticated player portal, open **Devices** for that phone and choose **Download phone setup**. Save `routerx-phone.json` privately. Use only the 32-character verification code displayed in that signed-in portal. Close the setup display when finished. If it disappears, download again before the deadline. The file and code must match. A code supplied alongside an unsolicited file cannot authenticate the source.
4. In RouterX, choose **Add this phone**, then **Select file**. Use Android's file picker to select the original unmodified download. Enter the portal code and tap **Verify phone**. Delete the download after import. A failed verification leaves the existing identity untouched. Check the phone clock, account, file and code before retrying.
5. Approve a start in Devices. In the app, select **Choose game**, confirm the region and reserve a seat. The platform withdraws the setup download at the first successful reservation. The file's import deadline is separate from the client certificate lifetime and gameplay authorization.
6. Revoke a lost device immediately. A different phone, a cleared app or a replacement key requires a new enrollment. Personal setup cannot overwrite an installed profile or replace a managed policy.

## Enroll a managed phone

1. Open a clean installation and select **Save device public key**. Deliver the DER SubjectPublicKeyInfo file through an authenticated channel to the operator. The phone generates a P-256 signing key in Android Keystore. It uses this key for TLS 1.3 client authentication on both the HTTPS and QUIC paths. RouterX does not request the private key bytes from a file. Hardware backing is device dependent.
2. Confirm ownership and the public key fingerprint independently. Issue a client certificate using the trusted device authority. Assign the certificate fingerprint to the approved gameplay and companion routes. See [platform enrollment](PLATFORM.md#managed-phone-enrollment).
3. Deliver the returned JSON as the Android managed application setting `routerx_device_v1` for `net.routerx.mobile`. Tap **Check again** on the phone. Policy activation compares the certificate with the local public key, checks the certificate lifetime and stages the complete public trust set before activation. An unsigned change or removed policy disables use on the next sync. Restore the exact policy if it remains authorized.

   To renew, disconnect and deliver the exact [signed replacement](PLATFORM.md#managed-phone-enrollment) from the operator. Choose **Check again** while idle. The app verifies the pinned signer, previous leaf digest, local key, new certificate lifetime and complete trust set. Interrupted activation recovers the prior directory before retrying. An active session cannot adopt the new identity. A new approval and connection are required. No Android permission is granted by installation.
4. Approve a game in Devices, choose it on the phone and verify both directions.
5. For a lost phone or Keystore key, revoke the device in Devices first. Withdraw the old managed setting. A missing key with an installed profile blocks setup and forwarding. For an owner-approved reset, clear RouterX app storage in Android settings on the recovered phone, or enroll a new phone. Clearing storage removes local settings. Verify the new public key independently, issue a new certificate and repeat enrollment. Do not send the old replacement to a new key. For a personal profile, repeat the portal file and code exchange.

The emulator injects the public configuration through a debug-only file provider. The release variant reads Android managed settings. Test the actual policy delivery channel, device management permissions and key lifecycle on enrolled hardware before distribution. Existing file-key installations require re-enrollment.

### Registry-backed installed games

The mobile issuer resolves each gameplay selector against the current verified
catalog, including title, region, Android package, artifact and game role. Choices
use the authenticated device exchange. Their identity field is identical to
the third token in the signed mobile assignment and is rechecked at admission,
delivery and renewal. For a populated library it is
`publisherSHA256:longVersionCode:applicationSHA256`. Use a decimal Android long version
code in the registry. Legacy policies without a library retain a single
certificate digest. A missing build in a library never selects that fallback.

PackageManager checks only eligible device assignments. The client checks the
current sole signer, isolated UID, enabled state, version and bytes of the
base APK and every installed split. A small in-memory digest cache uses package,
UID, version, update time and every source path, size and modification time.
Before accepting a measurement the client checks the package snapshot again.
Missing, changed or additional splits require a separately approved set. No installed inventory is
sent to the platform. A choice alone cannot start forwarding. The existing
signed profile and grant checks remain mandatory.

### Measuring Android builds

Review the signing certificate, package, version, compatibility and source of
each APK independently. Keep the approved artifacts and review records private.
Use Python 3.11 or newer on the offline review host to compute the Application
field with `python3 android/apk_set.py base.apk config.en.apk config.arm64_v8a.apk`.
Pass the base first and include exactly the installed splits. Use a private,
read-only copy of the reviewed files. The tool checks all file identities,
sizes and timestamps before and after measuring the set and checks each open
file against its initial metadata. If a check fails, restore a consistent
copy and repeat the entire review. These checks do not lock the files, verify
publisher identity or authorize an installation.

For a standalone build use SHA-256 of the APK unchanged. For a split build
hash each complete APK including its signed manifest. Encode one ASCII line
per field, terminated with LF including the last line. Start with
`routerx/android-apks/1`, then the base digest, then the split digests sorted
lexicographically. Use lowercase SHA-256 hex throughout. Application is the
SHA-256 of these lines. Duplicate digests are invalid. Allow at most 128 splits
and 16 GiB total. Filenames and device paths do not enter the signed selector.
Publish each supported combination with matching regional rules. Dynamic
delivery of another split changes the identity at the next package check.
Tunnel setup and ongoing JNI checks require the previously measured snapshot.
A cache miss stops admission or forwarding. Recheck the installed build and
choose Boost again after restoring an approved set.

## Release preparation and recovery

The candidate uses version code 2 with product version 0.0.1-rc.1. The supported packaging targets are arm64-v8a and x86_64, minimum API 29 and target API 35. Keep the application ID, Keystore alias and private data paths stable. The [D05 matrix](engineering/D05_COVERAGE.md) describes the disposable checks.

1. Match the workflow revision to the reviewed source and archive the unsigned APK and AAB digests, dependency inventory, license notices and assurance results. Inspect ABI membership, native load segment alignment and the absence of the debug provisioning provider.
2. Keep the one-day migration inputs separate from candidate promotion. Never install a fixture over a production app. The hosted jobs sign temporary copies and discard the keys. Never reuse their certificates for distribution.
3. At E01, verify the approved signing identity, lineage, expiry, version code and final artifact digests through the protected release channel. Verify the APK with apksigner and the bundle with JAR signing tools. Validate any store-generated split set against the actual distribution certificate and approved device configuration. An upload key alone cannot establish the installed signer.
4. Stop rollout on signature mismatch, invalid payload, missing ABI, unexpected consent or lost state. Retain the last working package and investigate. For an authorized recovery, rebuild the reviewed working source with a higher unused code, check storage compatibility and repeat candidate qualification and signing review. Do not force a downgrade or clear player data to make an update succeed.
5. Keep physical E03 evidence and final approval separate. No workflow in this procedure publishes to a store.

See the Android guidance for [app signing](https://developer.android.com/studio/publish/app-signing), [version codes](https://developer.android.com/studio/publish/versioning), [16 KiB page sizes](https://developer.android.com/guide/practices/page-sizes), [VPN consent](https://developer.android.com/develop/connectivity/vpn) and [Doze](https://developer.android.com/training/monitoring-device-state/doze-standby).
