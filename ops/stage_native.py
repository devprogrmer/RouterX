"""Stage a pinned, independently signed RouterX archive for the Linux controller."""
import argparse
import fcntl
import hashlib
import io
import os
from pathlib import Path
import re
import stat
import subprocess
import tarfile
import tempfile

ROLES = ("routerx-control", "routerx-install", "routerx-link", "routerx-node-agent",
         "routerx-platform", "routerx-relay")
MIB = 1024 * 1024


def require(condition, message):
    if not condition:
        raise ValueError(message)


def read_file(path, maximum):
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    with os.fdopen(fd, "rb") as f:
        info = os.fstat(fd)
        require(stat.S_ISREG(info.st_mode) and 0 < info.st_size <= maximum, "invalid input size or type")
        data = f.read(maximum + 1)
        require(len(data) == info.st_size, "input changed during read")
        return data


def sha(data):
    return hashlib.sha256(data).hexdigest()


def unpack(blob, revision, installer_pin):
    files = {}
    allowed = {*ROLES, "SHA256SUMS", "revision"}
    total = 0
    with tarfile.open(fileobj=io.BytesIO(blob), mode="r:gz") as archive:
        for index, item in enumerate(archive):
            require(index <= len(allowed), "excess archive entries")
            if index == 0 and item.isdir() and item.name in (".", "./"):
                continue
            name = item.name.removeprefix("./")
            require(name in allowed and name not in files and item.isreg() and not item.issparse(),
                    "unexpected archive entry")
            total += item.size
            limit = 128*MIB if name in ROLES else 1024
            require(0 < item.size <= limit and total <= 256*MIB, "excess archive size")
            files[name] = archive.extractfile(item).read()
            require(len(files[name]) == item.size, "incomplete entry")
    require(files.keys() == allowed, "incomplete archive")
    require(files["revision"] == (revision+"\n").encode("ascii"), "unexpected revision")
    require(sha(files["routerx-install"]) == installer_pin, "installer pin mismatch")
    expected = {(sha(files[name])+"  "+name+"\n").encode("ascii") for name in (*ROLES, "revision")}
    lines = files["SHA256SUMS"].splitlines(keepends=True)
    require(len(lines) == len(expected) and set(lines) == expected, "manifest mismatch")
    return files


def stage(args):
    require(re.fullmatch("[0-9a-f]{40}", args.revision), "invalid revision")
    parent = args.parent
    info = parent.lstat()
    require(parent.is_absolute() and stat.S_ISDIR(info.st_mode) and info.st_uid == os.geteuid()
            and info.st_mode & 0o077 == 0, "use a private staging directory owned by this user")
    key = read_file(args.public_key, 32)
    require(len(key) == 32 and sha(key) == args.key_sha256, "authority pin mismatch")
    signature = read_file(args.signature, 64)
    require(len(signature) == 64, "invalid signature size")
    blob = read_file(args.archive, 256*MIB)
    require(sha(blob) == args.archive_sha256, "archive pin mismatch")
    files = unpack(blob, args.revision, args.installer_sha256)
    files["SHA256SUMS.sig"] = signature
    destination = parent / args.revision
    with tempfile.TemporaryDirectory(dir=parent, prefix=".prepare-") as tmp:
        # Ed25519 SubjectPublicKeyInfo prefix followed by the pinned raw public key.
        der = Path(tmp)/"authority.der"
        der.write_bytes(bytes.fromhex("302a300506032b6570032100") + key)
        candidate = Path(tmp)/"bundle"
        candidate.mkdir(mode=0o700)
        for name, data in files.items():
            path = candidate/name
            with path.open("xb") as stream:
                stream.write(data)
                stream.flush()
                os.fchmod(stream.fileno(),0o700 if name in ROLES else 0o600)
                os.fsync(stream.fileno())
        directory = os.open(candidate, os.O_DIRECTORY | os.O_NOFOLLOW)
        try:
            os.fsync(directory)
        finally:
            os.close(directory)
        subprocess.run(["/usr/bin/openssl","pkeyutl","-verify","-rawin","-pubin","-keyform","DER",
                        "-inkey",der,"-in",candidate/"SHA256SUMS","-sigfile",candidate/"SHA256SUMS.sig"],
                       check=True, timeout=15, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        # Serialize cooperating runs. Never replace a previously staged revision.
        directory = os.open(parent, os.O_DIRECTORY | os.O_NOFOLLOW)
        try:
            fcntl.flock(directory, fcntl.LOCK_EX)
            if os.path.lexists(destination):
                info = destination.lstat()
                require(stat.S_ISDIR(info.st_mode) and stat.S_IMODE(info.st_mode)==0o700 and
                        info.st_uid == os.geteuid() and
                        {p.name for p in destination.iterdir()} == files.keys(), "existing bundle differs")
                for name, data in files.items():
                    path = destination/name
                    st = path.lstat()
                    require(st.st_uid == os.geteuid() and st.st_nlink == 1 and
                            stat.S_IMODE(st.st_mode) == (0o700 if name in ROLES else 0o600) and
                            read_file(path, len(data)) == data, "existing bundle differs")
                return "Verified existing native bundle"
            candidate.rename(destination)
            os.fsync(directory)
            return "Prepared native bundle"
        finally:
            os.close(directory)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("parent", "archive", "signature", "public-key"):
        parser.add_argument("--"+name, type=Path, required=True)
    for name in ("revision", "archive-sha256", "installer-sha256", "key-sha256"):
        parser.add_argument("--"+name, required=True)
    args = parser.parse_args()
    try:
        print(stage(args))
    except subprocess.CalledProcessError:
        raise SystemExit("Native bundle rejected: invalid manifest signature")
    except (OSError, EOFError, ValueError, tarfile.TarError, subprocess.TimeoutExpired) as error:
        # Keep local paths out of automation logs.
        raise SystemExit("Native bundle rejected: "+(str(error) if isinstance(error, ValueError) else type(error).__name__))


if __name__ == "__main__":
    main()
