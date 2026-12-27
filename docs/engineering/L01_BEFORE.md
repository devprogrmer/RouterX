# L01 · Protected bootstrap · before

Source baseline 1b1c46f. [Historical Linux fixture](https://github.com/devprogrmer/RouterX/actions/runs/49967997589) at 7aa8ccb is background evidence only.

| Boundary | Existing coverage | Required extension |
|---|---|---|
| Trust and TLS | lab/pki.sh issued ephemeral credentials, systemd.sh copied them directly | Validate two CA pins, server purpose, hostname, certificate lifetime and key match. Publish root-owned staged files only after nftables validation. |
| Administrator | routerx-platform bootstrap reads a pipe and writes exclusive recovery data | Generate a private initial password with deploy/administrator.sh, reject a second initialization and exercise the native exclusive recovery path. |
| Ingress | Installer restricts binds to loopback | Use a loopback-only bind. Require an isolated controller-port drop rule on non-loopback input before staging completes. |
| Privilege and lifecycle | DynamicUser, systemd credentials and enrolled leaf renewal | Validate mode and owner. Inspect systemd's merged user and sandbox settings before activation. Reject a less restrictive drop-in and check effective UID after startup. |
