# Windows engineering profile

The hosted x64 NSIS bundle installs the Tauri desktop and the Windows service under Program Files. Per-machine installation needs elevation. The desktop is designed to run as the interactive user. The installer refuses a custom location and checks the registered service path before changing an existing service. Release signing, production migration and physical machine testing remain outstanding.

## Installed desktop check

The hosted package job installs the same NSIS binary that is uploaded for engineering review. After launch it adds a disposable signed game profile, credentials and a separate fixture executable to that fresh installation. Windows UI Automation invokes English, Boost game and Disconnect through WebView2. The fixture verifies the UDP reply through the service, WFP and authenticated QUIC. The listener must disappear before the still-valid grant is withdrawn. The job then requires normal window close and removal of the service and executable. Test credentials and the fixture stay outside the installer.

The service job tests the installed client path against a second executable with the same filename, a stale route revision and legacy controls 128 and 129. The last two must leave actual permission and listener state unchanged. SCM delivery status by itself cannot establish authorization. Both jobs use a single runner logon. Separate limited accounts and concurrent interactive sessions require additional coverage.

## Direct updates and downloads

In configured mode only the approved game's local listener carries game traffic. Keep update checks and bulk transfers on their ordinary destination sockets. Review [direct hosts](PLATFORM.md#keeping-downloads-direct) before provisioning. The hosted service fixture compares each client's source socket with the origin's observed peer for both the approved and excluded image, during four live UDP flows and again after teardown. It uses IPv4 and IPv6 loopback. Transparent driver operation requires separate qualification.

## From discovery to forwarding

1. SCM starts RouterXService. Every scan checks an Ed25519 image hint against the provisioned authority. The signed body contains the domain routerx/windows-image/1 with trailing NUL, big-endian expiry, SHA-256 digest and UTF-8 absolute image path. The service caches a verified process by image policy, PID and creation time.
2. Discovery alone enables no networking. The optional endpoint policy binds the hashes of the signed image hint and signed game grant, a loopback port, relay address and TLS name, expected origin, expiry and optional adaptive backup. The client certificate fingerprint must equal the peer in the grant. Keep all private material under a protected service identity. Engineering provisioning is limited to disposable fixtures pending a production credential broker.
3. The UI queries SCM and reads bounded state reports. Boost and Disconnect use the local pipe described below. An accepted request authorizes an attempt. Only the subsequent service status confirms that an endpoint is ready.
4. The service opens a dynamic WFP session with paired permit and block filters at ALE authorization for IPv4 and IPv6 loopback. Rules cover the configured game endpoint port and TCP or UDP. The signed executable is held read-only. Gate installation rechecks the live process application ID and derives a match descriptor from the [logon SID](https://learn.microsoft.com/en-us/windows/win32/api/winnt/ne-winnt-token_information_class) of the primary token. Configured mode permits another instance of the same image within that logon. The account SID alone is insufficient. The higher-priority app permit cannot override a firewall veto in another sublayer. The version 1 policy selects IPv4 loopback. Version 2 requires the literal family token v4 or v6 after the version and before the listener port. The service constructs the loopback address. The game, relay and listener families are independent.
5. The configured game must support that endpoint. Approved traffic travels to a mutually authenticated QUIC relay bound to one destination. Reported ready state means a listener exists. Neither discovery nor readiness is proof of lower latency. Close, expiry and policy changes tear down the worker.

## Concurrent configured game sockets

A signed single-relay policy supports up to four concurrent UDP source sockets or four TCP connections. The service authenticates one QUIC connection before reporting ready. Additional sockets authenticate independently. The approved loopback family, destination, game identity and WFP gate apply to all four. New TCP connections over the limit are closed. Excess UDP sources are dropped. An existing UDP source has a bounded queue of 16 packets during setup. Each flow has a separate remote socket. Queued replies carry a binding number, so they cannot move to another slot when a connection closes.

A configured TCP listener uses a separate relay handshake for readiness. When both ends negotiate the [explicit TCP open protocol](PROTOCOL.md), accepting a game connection opens its own relay stream immediately. A greeting from the server can arrive before the first player byte. A legacy relay requires a client-first game and permits up to two minutes to start sending locally. A negotiated explicit open cannot downgrade during a connection. QUIC keepalives run every twelve seconds on quiet single-relay links. These packets terminate at the relay. They do not reach the game or extend the signed deadline. A UDP mapping returns its slot after two minutes without game data in either direction. A TCP stream already carrying traffic remains subject to consent, process lifetime and route expiry.

The desktop displays one live QUIC observation. The adaptive two-path mode still binds one game source. Check game compatibility with these limits before field use. The Windows service workflow exercises four simultaneous sources on both loopback families, reverse-order responses, TCP half-close, excess traffic and route withdrawal.

## Desktop command boundary

A detected game and valid signed route are required before the service opens the first and only local pipe instance. Its [access list](https://learn.microsoft.com/en-us/windows/win32/ipc/named-pipe-security-and-access-rights) grants the game logon SID permission to exchange messages. Remote clients are rejected. The service checks the caller session, primary token logon SID and the path of its live process against the installed desktop under the protected installation directory. The desktop checks the server PID against the running service reported by SCM.

The 37-byte request contains one action byte, a little-endian game PID and a 32-byte consent identifier. For legacy profiles this is the SHA-256 digest of the signed route body. For library installations it also binds the exact signed projection and selected build, as described below. The caller cannot supply a network address, path, executable, alternate grant or arbitrary service command. An acknowledgement identifies the accepted action. The channel retains a handle to the game. A poll observing process exit or a PID mismatch revokes consent. The service closes the channel when detection or authorization changes. If a pipe name is already claimed, the service refuses to publish the route. The previous SCM boost and disconnect commands cannot authorize a session.

The service subscribes to Windows session changes. A notification for the game’s session invalidates active consent and wakes the worker to stop forwarding. The service discards the old pipe and queued requests on its next reconciliation. A new connection requires fresh consent, even after a rapid lock and unlock. While a pipe is bound, notifications for other session IDs leave it alone. During discovery with no bound session, any session change invalidates pending work. A session change cannot clear suspension.

The hosted test exercises the actual service and the shared request code with a fixture under the approved desktop path. Verify the signed installed application, Fast User Switching, RDP, cross-user access denial and controller process exit under load on real Windows machines. The path check depends on the protected installation directory. It does not authenticate a publisher independently.

## Outstanding enforcement

Transparent per-title redirection needs a signed and qualified interception path, process identity checks at classification, route restoration, IPv6 forwarding and cross-user isolation. Test driver interactions, reboots, sleep, launcher changes, update and anti-cheat compatibility on authorized devices. Never inject into a game or disable OS driver checks.

## Transparent redirect qualification boundary

The separate WDK build compiles two ALE connect-redirect callouts. Hosted Windows validates application ID, logon SID, protocol, destination address and port in temporary WFP transactions. The policy also checks the game PID, proxy PID, local port, loopback and prior redirection. The transaction test aborts every change and checks that no callout object remains. No unsigned driver is installed or loaded. Configured mode remains the qualified path.

Before field use, verify driver-originated records and filter replacement and driver removal under load. Qualify an approved driver package and signed update chain on authorized Windows machines. The workflow never disables Windows signature checks.

## Measured desktop data

The service writes the latest aggregate connection statistics to protected state. The IPC parser accepts at most two paths, checks ranges and drops stale reports. RTT change is the absolute difference from the previous observation when new QUIC packets were sent. Packet loss is cumulative at the QUIC layer. These values do not measure end-to-end gameplay latency. The desktop visual test supplies fixed example data. The separate Windows service test verifies runtime values and cleanup.

### Explicit redirect authorization

Only signed catalog choice bundles may request interception. Existing
`routerx/windows-endpoint/*` profiles retain configured listeners. The new
route body starts with the same two binary SHA-256 digests of the signed
image profile and game grant. Append this ASCII sequence with single spaces,
then sign the complete body with the existing route authority.

```text
routerx/windows-redirect/1 <v4|v6> <local-port> <relay> <tls-name> <origin> <expiry> <driver-sha256>
```

The final field is the nonzero lowercase hex digest of the final signed
routerx-wfp.sys. The listener family must match the game origin. For TCP
require a TLS game grant and both TCP and TLS catalog entries for that
origin, region and role. A changed pin changes the consent identifier.
There is no backup field, implicit promotion or automatic downgrade.

The service only queries a running RouterXWfp kernel service. It requires a
matching Driver Store path, an embedded signature accepted by
[WinVerifyTrust](https://learn.microsoft.com/en-us/windows/win32/api/wintrust/nf-wintrust-winverifytrust)
with cache-only revocation checking, and the digest of that same locked
file. Catalog-only signing does not satisfy this contract. The OS remains
responsible for kernel code integrity. This check is not an attestation of
kernel memory. The release gate must independently validate the final
package and loaded driver on supported physical systems.

The worker holds the original consent process handle. It checks the
registered callout and driver state before committing the dynamic filter
and rechecks them while active. No relay probe precedes redirect proof.
The TCP socket carries only its own records. A missing driver or failed
setup withdraws the endpoint and requires fresh consent. A rejected
connection never becomes a configured flow. No workflow loads a driver.

UDP requires a UDP grant and a matching catalog entry. Relay and game
must use the same address family. All routes in the choice must use the
same signed driver digest and distinct listener ports. The service binds
each listener before committing the redirect filters in one transaction.
Closing the owning dynamic session removes the filters as a group.

Each listener allows four active flows. For UDP, WSARecvMsg must supply
both the expected redirect context and bounded opaque records. A peer
cannot change records mid-flow. Its dedicated QUIC socket supplies the
records with each WSASendMsg to the signed relay, including handshake
traffic. Retiring the flow invalidates queued replies. TCP preserves
half-close in each direction. Both transports expire after 120 seconds
without application traffic, subject to earlier revocation or expiry.

Hosted tests cover synthetic ancillary data, actual rejection of ordinary
sockets and signed requests without a driver. A second Windows identity
exercises the user-mode admission gate. These checks cannot qualify a
kernel-originated flow or two simultaneous interactive desktop sessions.

## Driver package boundary

The driver targets Windows 10 version 2004 and newer x64. Windows CI validates the demand-start [primitive driver manifest](https://learn.microsoft.com/en-us/windows-hardware/drivers/develop/creating-a-primitive-driver) with InfVerif and runs [Inf2Cat](https://learn.microsoft.com/en-us/windows-hardware/drivers/devtest/inf2cat) for Windows 10 VB and Windows 11 GE. No driver binary or catalog enters the NSIS installer.

The [WFP redirect context](https://learn.microsoft.com/en-us/windows-hardware/drivers/network/using-bind-or-connect-redirection) carries the actual filter ID, process pair, listener, protocol and original peer. The TCP helper checks this 40-byte record against trusted expectations and transfers opaque records only to a separate outbound socket. The negative test changes each byte in turn and rejects an ordinary local TCP connection. No successful driver-originated connection has been tested. The service calls the helper before connecting a dedicated TLS socket. Live activation requires trusted signing and independent qualification. Never attach one game's redirect records to a shared QUIC endpoint.
## Service recovery

The installer configures [SCM failure actions](https://docs.rs/windows-service/0.8.1/windows_service/service/struct.Service.html#method.update_failure_actions) during registration. Unexpected exits request a restart after three seconds and then fifteen seconds. Further failures stop automatic recovery. The failure count resets after an hour without failure. An intentional stop or uninstall does not request recovery.

Startup clears stale discovery, command target, route, listener and metric records before announcing readiness. A valid signed route can be offered again. The player must request Boost again. A service crash interrupts the current game path. The hosted test verifies the first automatic restart under traffic and fresh consent. It does not establish match continuity during a service failure.
## Same-version installer repair

Registration checks the installed executable and rejects a reparse point for the image or the state directory. A missing state directory is recreated for both new and existing registrations. The hosted check replaces the directory with a file on an isolated runner and requires refusal. It then removes that obstruction, verifies automatic recreation, moves the stopped service image out of the installation, writes stale reports and runs the same installer again. Restored bytes must match the build. The service must return to inactive without stale metrics, a command target or a listener. Upgrade testing uses the separate operator workflow below.

## Operator-managed upgrade and rollback

Use [upgrade.ps1](../desktop/upgrade.ps1) from an elevated 64-bit PowerShell session on an idle machine. Close the desktop and all games first. Keep both NSIS installers in a local operator-controlled directory outside the application directory. The caller supplies one trusted record for the installed release and one for the candidate. Each hashtable contains the absolute Installer path, Version and three SHA-256 values named InstallerHash, AppHash and ServiceHash. AppHash identifies the final bundled routerx.exe and ServiceHash identifies routerx-service.exe. Never derive trusted production values from an unverified download. Signing, publisher verification and authenticated release metadata distribution remain prerequisites.

```powershell
./desktop/upgrade.ps1 -Current $InstalledRelease -Candidate $ApprovedRelease
```

The script locks both installers against modification and verifies their digests, the current version, both installed images, the service registration and idle state. Before running the candidate, it saves a digest-checked copy of the desktop in the protected installation directory. The shutdown helper waits up to ten seconds for exclusive write access to the stopped service image and allows a missing image during repair.

If installation or verification fails, the script restores and verifies the previous desktop before starting the previous installer. This matters because the installer runs the installed desktop to pause the service, and a silent downgrade can leave a newer desktop in place. The script checks both image digests, the version and the service again. A successful rollback still reports the failed upgrade. If rollback fails, both errors are reported. Stop rollout and recover from a trusted package. A power interruption, disk failure or killed installer can require manual recovery.

The hosted exercise builds the desktop and service from both the candidate and pinned predecessor 7826f00, giving the predecessor version 0.0.0. It rejects a bad installer digest and a bad predecessor desktop digest. Three forced rollback cycles use two incorrect desktop digests and one incorrect service digest. The fixture checks both restored images and temporary copy cleanup, then tests upgrade, configuration preservation, repair and interactive use. Production schema, service ABI and signing-key transitions still need separate evidence.

## Session reports

Expand Session reports below Game status. Each path displays relay RTT observations, median RTT, the nearest-rank 95th percentile once at least 20 measurements are available and the highest reported cumulative QUIC loss percentage. An absent path appears as a gap. Both charts scale to the highest relay RTT in the selected window and each column represents one check, regardless of elapsed time. The loss value is a transport counter. Neither statistic measures game-server ping or estimates an improvement.

The desktop polls every five seconds when automatic checking is enabled and the window is visible. A recovery count is the number of checks showing recovery. A single outage can span several checks. Hidden windows and disabled checks can miss state changes. Reports group consecutive observed connection states without tracking a player or game identifier. After disconnect the live panel clears and the past connection remains available only through the report.

Window memory holds the last five reports with up to 60 checks each. Clear reports removes that history. A future check during an active connection can start another report. Closing the window also clears the history. No report is sent to the platform or written to local storage.
## Comparing relay observations

Open Session reports and choose a connection. Select a bar, a recovery gap or a position on the keyboard-accessible slider. Both paths use the same observation index. The displayed RTT gap is the absolute difference between the two relay RTT readings in that observation. Missing paths never count as zero. Both paths share a scale, so equal-height bars represent equal RTT within the same report apart from the minimum visible bar height. Compare the numeric readings for the same observation.

Follow latest returns to the newest sample. A live selection stays on the selected reading until it leaves the 60-observation window. This comparison uses the existing in-memory measurements and adds no polling or game traffic. It cannot establish the end-to-end delay to a game server.

## Route timeline

The strip above the charts follows the observation slider. It reads service status separately from relay metrics. Cyan indicates two available paths, amber indicates one, gray indicates an endpoint waiting for a measurement, and stripes indicate recovery. The selected status is also shown in text. Previous state and Next state select the first retained check in the adjacent group. Check counts describe the selected group. They cannot establish the duration of a network outage or detect transitions between checks.

A missing measurement leaves an empty chart position. A missing measurement alone does not count as a service state change. When the oldest sample leaves the window, the report recomputes transitions from the remaining observations.
## Desktop status freshness

With automatic checks enabled, a visible desktop window requests status every five seconds when idle. A check waits up to four seconds for discovery and metrics together. The client hides live relay values after fifteen seconds without a current check and requires a fresh status before enabling Boost. A status timeout never counts as a confirmed disconnection. Disconnect remains available after losing the last active status. With automatic checks disabled use Check again to update readings. Reports keep their original timestamps in window memory.
- The relay path explorer uses current service observations. Select Path A or B with a mouse or keyboard. Missing telemetry leaves that path without a reading. The drawing covers the PC and relay only. Selection changes the view and never requests a route change.

### Installed-game inventory

Use `routerx-service.exe --installed-games [INSTALL_DIRECTORY ...]` as the
interactive user. This one-shot mode exits before service dispatch. It never
launches a game, starts a tunnel, requests elevation or registers a WFP filter.
Provision the [Windows discovery export](PLATFORM.md) as `library.signed`
beside the executable in a protected installation. Independently provision
the trusted 32-byte catalog public key as `library.pub` and the current decimal
revision as `library.version`. Keep these separate from live image approval.

Only executable basenames in the verified, unexpired export are looked up.
The reader checks literal default values in the per-user and machine
[App Paths](https://learn.microsoft.com/en-us/windows/win32/shell/app-registration)
registry views and exact children of up to 32 explicit absolute directories.
It skips remote, linked, inaccessible and nonmatching files. There is no
recursive search. The full image hash identifies the exact reviewed artifact,
including its embedded version and signature. Authenticode and publisher
review occur at enrollment. This command does not check certificate revocation.

Each output line gives the game ID, role, reviewed build version and regions.
Paths, hashes and nonmatches stay local. Launcher and helper rows are
informational. Empty output with exit zero means no matches. Invalid trust,
stale revision, expiry or a changed catalog during measurement returns a
failure and no inventory. Live process authorization still requires the
existing separate signed image, endpoint and service controls.

### Desktop selection and withdrawal

When any of the three protected library files is present, the service requires
a complete, current projection and an exact gameplay basename and image hash
match. Use a newer signed projection without the build to revoke it. Keep the
trust pin and expected revision provisioned. Before service route enrollment, removing all three files restores
legacy profile mode and is **not** a revocation procedure. A change of mode or
projection invalidates existing consent on service reconciliation.

The desktop calls the adjacent service executable with only `--desktop-games`
under the interactive token. It checks App Paths on initial library detection,
on a metadata change, when the user refreshes games and again before Boost.
The desktop limits each scan to 12 seconds and 2 MiB of output. Select a build,
launch the matching game, check the route and choose Boost. The regions shown
describe the reviewed build. Only the signed endpoint determines the route.
No arbitrary file picker, launcher invocation or inventory upload is involved.
Choices stay in memory and clear on refresh, expiry or a failed scan.

Each build ID hashes the 32-byte SHA-256 digest of the entire signed projection
followed by the 32-byte image digest. The service appends that ID to its local
36-byte target record for a managed route. The consent identifier is SHA-256
over the route digest followed by the build ID. With signed service routes,
first hash the original route digest followed by the signed routes digest. The desktop compares
the selection against the same target snapshot used for its pipe message.
Disconnect never depends on a scan or selection. The service independently
checks the library without accessing user registry entries. It rechecks active
routes on the normal service loop, including after desktop closure.

### Refresh and recovery for service routes

Install the [service export](PLATFORM.md) as `routes.signed` in the protected
service directory. Stage both signed files from the same catalog, replace
them and set `library.version` to that revision. Keep the public key pinned.
A partial update can interrupt a session. The service requires exactly one
matching region and category for the approved game image, endpoint and
transport. A TCP fallback also needs a TLS row for the same scope. Without a
protected `choices` directory, the original single-route layout applies.

For automatic gameplay selection, provision up to four bundles in `choices/0`
through `choices/3` under the protected service root. Each contains
`route.signed`, `client/game.grant`, any required `client/fallback.grant`
and its own optional `lease.signed`. The image, authority, client credentials
and catalog remain at the service root. Keep the directory in place during
updates and restrict writes to trusted provisioning. The first valid bundle
in numeric order matching a current gameplay row wins. An empty directory
or no eligible bundle disables Boost. Catalog updates can select another
preauthorized destination or protocol. They cannot issue new grants.
After a selection change, reselect the game and confirm Boost again.

### Authentication, matchmaking and voice

Inside a gameplay slot, add one subdirectory per required companion.
For example, `choices/1/voice` holds its own `route.signed` and
`client/game.grant`. The same layout applies to `authentication` and
`matchmaking`, including optional fallback grants and leases. Keep the
shared client identity at the service root. Each subdirectory must match
its signed category, the gameplay build, catalog revision and region.
Use distinct destination sockets and distinct loopback ports. Configure
the game to use the corresponding local ports.

An absent subdirectory leaves that category out. A present but invalid
companion disqualifies the whole slot. Stage complete bundles before
making them selectable. The next eligible slot needs fresh consent if
its signed routes differ. The service binds consent to the gameplay
route and each included companion in authentication, matchmaking,
voice order. A changed set invalidates the previous consent.

Each listener gets its own Windows Filtering Platform rules. Boost
reports readiness after all listeners bind. The earliest lease bounds
the group. A withdrawn grant stops the group on revalidation. Renew
each route before its deadline. Desktop metrics and optional direct
comparison cover gameplay only.

After the first authenticated pair, preserve the service-owned `catalog.floor`
across updates and restarts. Grant the scanner read access to that record.
It contains the highest accepted revision and the two signed file digests.
Discovery rejects older revisions and conflicting builds at the same revision.
The service also rejects missing or conflicting route files. Even an empty
pair advances the revision. Protect the record against replacement alongside
the exports. These checks cannot detect a rollback of the entire trusted disk.
Recover prior rules by signing and provisioning a higher revision. An interrupted
floor write can leave `catalog.floor.tmp`. Keep the service stopped during
operator recovery and reconcile with the trusted publication history before
restaging the current pair. Never lower or discard the committed floor.
