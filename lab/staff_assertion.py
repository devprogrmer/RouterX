"""Hosted-only assertion for the local relay TLS fixture."""
import base64
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys


def staff_assertion(work, actor, options):
    if os.environ.get("RUNNER_ENVIRONMENT") != "github-hosted" or os.environ.get("GITHUB_ACTIONS") != "true":
        raise RuntimeError("hosted fixture required")
    if actor not in ("operator", "mobile-reviewer"):
        raise ValueError("unknown fixture")
    # Independent, disposable relay fixture. Never log proof material.
    origin = "https://relay.routerx.test:39502"
    key = json.loads((work/(actor+".fixture")).read_text())
    def encode(data):
        return base64.urlsafe_b64encode(data).decode().rstrip("=")
    client = json.dumps(dict(type="webauthn.get",origin=origin,challenge=options["publicKey"]["challenge"],
                             crossOrigin=False),separators=(",",":")).encode()
    counter = work/(actor+".counter")
    count = int(counter.read_text())+1 if counter.exists() else 10
    counter.write_text(str(count))
    auth = hashlib.sha256(b"relay.routerx.test").digest()+bytes([5])+count.to_bytes(4,"big")
    import tempfile
    with tempfile.NamedTemporaryFile(dir=work) as signer:
        signer.write(base64.b64decode(key["privateKey"]))
        signer.flush()
        signature = subprocess.check_output(["openssl","dgst","-sha256","-keyform","DER","-sign",signer.name],
                                            input=auth+hashlib.sha256(client).digest())
    key_id = encode(base64.b64decode(key["credentialId"]))
    return dict(id=key_id,rawId=key_id,type="public-key",clientExtensionResults={},
                response=dict(authenticatorData=encode(auth),clientDataJSON=encode(client),signature=encode(signature)))


if __name__ == "__main__":
    json.dump(staff_assertion(Path(sys.argv[1]), sys.argv[2], json.load(sys.stdin)), sys.stdout)
