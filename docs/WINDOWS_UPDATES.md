# Windows release and recovery policy

Windows distribution is on hold. The driver-free 0.0.1 exercise uses disposable GitHub-hosted Windows machines. There is no public update feed. Do not deploy the engineering package or trust its test keys.

## Maintenance boundary

Use elevated x64 PowerShell 7.2 or later, close the desktop and games, and keep both NSIS packages in an administrator-controlled local directory outside the installation. Protect the script, parent directories, signed release records and independent policy against replacement. Retain the matching predecessor until the upgrade is verified.

The operator supplies Current and Candidate hashtables and an independently authenticated Trust hashtable. Migrate old digest-only records before running maintenance. The protected policy chooses the channel, minimum permitted sequence, verification keys and approved Windows publishers. Never accept a policy from an installer or its download location.

The service remains responsible for admission. The webview receives no installer, shell or signing capabilities. A failed upgrade remains a failure even when restoration succeeds. Stop rollout if restoration cannot be verified.
