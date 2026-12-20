"""Compute the catalog Application pin for independently reviewed APK files."""
import argparse
import hashlib
from pathlib import Path


def application(base: Path, splits: list[Path]) -> str:
    if len(splits) > 128:
        raise ValueError("too many splits")
    budget = 16 * 1024**3
    hashes = []
    for path in [base, *splits]:
        before = path.stat()
        if not path.is_file() or not 0 < before.st_size <= budget:
            raise ValueError("invalid APK size")
        budget -= before.st_size
        with path.open("rb") as stream:
            digest = hashlib.file_digest(stream, "sha256").hexdigest()
        after = path.stat()
        if (before.st_size, before.st_mtime_ns, before.st_ino) != (
            after.st_size, after.st_mtime_ns, after.st_ino
        ):
            raise ValueError("APK changed during review")
        hashes.append(digest)
    if len(set(hashes)) != len(hashes):
        raise ValueError("duplicate APK")
    if not splits:
        return hashes[0]
    lines = ["routerx/android-apks/1", hashes[0], *sorted(hashes[1:])]
    return hashlib.sha256(("\n".join(lines) + "\n").encode("ascii")).hexdigest()


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("base", type=Path)
    parser.add_argument("splits", nargs="*", type=Path)
    args = parser.parse_args()
    print(application(args.base, args.splits))
