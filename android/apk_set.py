"""Compute the catalog Application pin for independently reviewed APK files."""
import argparse
import hashlib
import os
import stat
from pathlib import Path


def _check_file(expected: os.stat_result, current: os.stat_result) -> None:
    if (
        not os.path.samestat(expected, current)
        or expected.st_size != current.st_size
        or expected.st_mtime_ns != current.st_mtime_ns
        or expected.st_ctime_ns != current.st_ctime_ns
    ):
        raise ValueError("APK changed during review")


def _digest(path: Path, expected: os.stat_result) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        _check_file(expected, os.fstat(stream.fileno()))
        remaining = expected.st_size
        while remaining:
            block = stream.read(min(remaining, 256 * 1024))
            if not block:
                raise ValueError("APK changed during review")
            digest.update(block)
            remaining -= len(block)
        if stream.read(1):
            raise ValueError("APK changed during review")
        _check_file(expected, os.fstat(stream.fileno()))
    return digest.hexdigest()


def application(base: Path, splits: list[Path]) -> str:
    if len(splits) > 128:
        raise ValueError("too many splits")
    budget = 16 * 1024**3
    # Snapshot every input before reading any bytes. A file can be replaced
    # while a different member of the set is being hashed.
    inputs = []
    for path in [base, *splits]:
        before = path.stat()
        if not stat.S_ISREG(before.st_mode) or not 0 < before.st_size <= budget:
            raise ValueError("invalid APK size")
        budget -= before.st_size
        inputs.append((path, before))
    hashes = [_digest(path, before) for path, before in inputs]
    for path, before in inputs:
        _check_file(before, path.stat())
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
