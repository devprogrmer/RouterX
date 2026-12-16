"""Exercise the packaged controller command on a standard disposable Actions VM."""
import hashlib
import io
import json
import os
from pathlib import Path
import subprocess as sp
import sys
import tarfile
import tempfile
import unittest


def digest(data):
    return hashlib.sha256(data).hexdigest()


class Staging(unittest.TestCase):
    def setUp(self):
        if os.environ.get("RUNNER_ENVIRONMENT") != "github-hosted" or os.environ.get("GITHUB_ACTIONS") != "true":
            self.fail("GitHub hosted test environment required")
        temp = Path(os.environ["RUNNER_TEMP"])
        self.dir = Path(self.enterContext(tempfile.TemporaryDirectory(dir=temp)))
        self.parent = self.dir/"staging"
        self.parent.mkdir(mode=0o700)
        key = self.dir/"disposable"
        sp.run(["openssl","genpkey","-algorithm","ED25519","-out",key],check=True)
        public = sp.check_output(["openssl","pkey","-in",key,"-pubout","-outform","DER"])[-32:]
        (self.dir/"public").write_bytes(public)
        sp.run(["openssl","pkeyutl","-sign","-rawin","-inkey",key,"-in",temp/"rx-native.sums",
                "-out",self.dir/"signature"],check=True)
        run = json.loads(Path("evidence/manifest.json").read_bytes())["runs"]["transport"]
        self.expected = run["native_sha256"]
        self.destination = self.parent/run["revision"]
        self.args = dict(parent=self.parent, archive=temp/"rx-native.tar.gz",
                         signature=self.dir/"signature", public_key=self.dir/"public",
                         revision=run["revision"], archive_sha256=run["files"]["routerx-linux-x86_64.tar.gz"],
                         installer_sha256=self.expected["routerx-install"], key_sha256=digest(public))

    def invoke(self, message, ok=False, **changes):
        argv = [sys.executable,"-I","evidence/operations/ops/stage_native.py"]
        for k,v in (self.args | changes).items():
            argv += ["--"+k.replace("_","-"),v]
        result = sp.run(argv, capture_output=True, timeout=30, text=True)
        self.assertEqual(result.returncode == 0,ok,result.stderr)
        self.assertIn(message,result.stdout if ok else result.stderr)
        self.assertFalse(any(self.parent.glob(".prepare-*")))

    def test_exact_native_bundle(self):
        self.invoke("Prepared native bundle",True)
        files = {f.name:digest(f.read_bytes()) for f in self.destination.iterdir()}
        self.assertEqual(files,self.expected | {"SHA256SUMS.sig":digest(self.args["signature"].read_bytes())})
        self.invoke("Verified existing native bundle",True)
        role = self.destination/"routerx-link"
        role.write_bytes(b"changed")
        self.invoke("existing bundle differs")
        self.assertEqual(role.read_bytes(),b"changed")

    def test_directory_permissions_and_extra_file(self):
        self.parent.chmod(0o755)
        self.invoke("private staging directory")
        self.parent.chmod(0o700)
        self.invoke("Prepared native bundle",True)
        self.destination.chmod(0o755)
        self.invoke("existing bundle differs")
        self.destination.chmod(0o700)
        extra = self.destination/"extra"
        extra.write_bytes(b"unexpected")
        self.invoke("existing bundle differs")
        self.assertEqual(extra.read_bytes(),b"unexpected")

    def test_bad_authority_and_revision(self):
        self.invoke("authority pin mismatch",key_sha256="0"*64)
        self.invoke("archive pin mismatch",archive_sha256="0"*64)
        self.invoke("installer pin mismatch",installer_sha256="0"*64)
        self.invoke("unexpected revision",revision="0"*40)
        signature = self.args["signature"]
        wrong = bytearray(signature.read_bytes())
        wrong[0] ^= 1
        signature.write_bytes(wrong)
        self.invoke("invalid manifest signature")
        self.assertFalse(list(self.parent.iterdir()))

    def test_unexpected_and_duplicate_roles(self):
        path = self.dir/"invalid.tar.gz"
        for names in [["other"],["routerx-link","routerx-link"]]:
            with tarfile.open(path,"w:gz") as archive:
                for name in names:
                    entry=tarfile.TarInfo(name)
                    entry.size=1
                    archive.addfile(entry,io.BytesIO(b"x"))
            self.invoke("unexpected archive entry",archive=path,archive_sha256=digest(path.read_bytes()))
        self.assertFalse(list(self.parent.iterdir()))


if __name__ == "__main__":
    unittest.main(verbosity=2)
