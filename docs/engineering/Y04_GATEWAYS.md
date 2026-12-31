# Y04 gateway operations for disposable hosted environments

Real merchant keys and provider connections remain closed until E06. The service binary has no merchant transports. Only test code supplies synthetic endpoints. A successful file read alone cannot make a gateway ready. No service purchase, production deployment or live transaction is part of this procedure.

## Provision

Use a dedicated Linux service identity and a private, absolute service directory. The operator must ensure only the provisioning identity can replace files in the service mount. Mount the directory read-only to the service. The service must own the gateway-credentials directory with mode 0700 or 0500 and each file with mode 0400. Use a trusted parent chain with no symlinks, no untrusted writers and no hard links to files. A root-owned sticky temporary ancestor is allowed for hosted fixtures. Other platforms cannot resolve these files.

The database generates only the opaque references b03-zarinpal, b03-zibal, b03-idpay, b03-payping, b03-nextpay and b03-vandar. Each reference is the fixed basename under gateway-credentials. Never supply file paths or material through SQL, arguments, HTTP, logs or the console.

Use the disposable fixture writer in TestGatewayFileCredentials as the format reference. The synthetic file contains the RX-FIXTURE-1/ prefix, the matching reference, one LF, an eight-byte big-endian Unix expiry in seconds and 32 random nonzero-as-a-group bytes. Never encode real credentials in this format. The hosted transport must independently approve the material.

## Rotate and check

1. Generate fresh fixture material privately. Write a new, exclusive staging file on the same filesystem. Set ownership and mode before publishing. Flush it, close it and atomically rename it over the reference. Sync the directory. Never truncate the active file or replace the containing directory.
2. In Gateways, an owner selects a reason and requests reload. Check credential validity, the last successful reload time and readiness separately. The journal records the owner and reference provider. The service checks every 20 seconds. Health cannot outlive the earlier of expiry or 60 seconds.
3. Enable and prioritize only a qualified synthetic endpoint. Lower numbers take priority. Check that a failed provider is excluded from new reservations. A failed reload leaves the previous successful time visible. Every send reads the current credential anew.

## Revoke and recover

Disable the gateway, remove the file from the provisioning side, sync the directory and request reload. Verify the unavailable state and event history. Stop the affected fixture if a request is in flight. Removal prevents new reads and cannot recall a request already sent. Never redispatch an uncertain payment. Reconcile independently before any retry.

For recovery, check the service identity, directory, ownership, modes, expiry and reference without displaying file contents. Replace with a newly issued fixture through the rotation procedure. Do not restore revoked material. Check the unaffected gateways and the operator journal before re-enabling.
