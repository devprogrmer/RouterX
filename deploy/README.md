# Native installation on existing dedicated hosts

This playbook accepts an out-of-tree inventory with a routerx group. It has no hosting provider, billing or resource creation operations. Use one role per authorized target and keep SSH host verification enabled. The controller needs Ansible Core and a protected deployment workspace. Each target needs Ubuntu 24.04 x86-64, Python for system automation, sudo, systemd and a configured authenticated package source. No source tree or build tools are installed.

Pass these variables from private inventory or a protected deployment environment.

| Variable | Required input |
| --- | --- |
| rx_role | platform, control, relay or node-agent |
| rx_revision | Approved 40-character lowercase Git revision |
| rx_bundle | Absolute controller directory with native binaries, SHA256SUMS and detached SHA256SUMS.sig |
| rx_identity | Absolute per-host controller directory with release.pub and a role subdirectory matching role_files in native.yml |
| rx_installer_sha256 | Independent trust pin for routerx-install |
| rx_key_sha256 | Independent trust pin for the raw 32-byte Ed25519 release public key |

Use ansible-playbook with native.yml and the protected inventory. The controller and host independently verify the two pins. Obtain pins separately from the transferred bundle. The native installer verifies the release signature and the service checksum before switching versions. Only the ephemeral qualification environment creates test signatures. Unsigned engineering downloads cannot be activated with this playbook.

The platform role uses a local PostgreSQL peer database. Application listeners are loopback-only. The node agent needs an isolated, routed routerx-fabric namespace. Credential changes require coordinated rotation and fail the playbook on mismatch. Use a protected controller with no fact cache or command tracing. Never commit inventory, TLS inputs, keys, signed grants, control endpoint data or recovery material.

Serial rollout stops on first error. The installer automatically reverts failed binary activation where a prior version exists. Database reversal is separate. This does not provision an Internet-facing edge, sign production software, create a fleet identity authority or authorize deployment. Hosted acceptance targets only disposable VMs.
