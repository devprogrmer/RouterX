"""Operator-side APK identity regressions using disposable files."""
import hashlib
import os
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

from apk_set import application


class ApkSetTest(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.base = Path(directory.name) / "base.apk"
        self.split = self.base.with_name("en.apk")
        self.base.write_bytes(b"base")
        self.split.write_bytes(b"english")

    def test_standalone_and_order_independent_splits(self):
        other = self.base.with_name("fr.apk")
        other.write_bytes(b"french")
        base = hashlib.sha256(b"base").hexdigest()
        splits = sorted(hashlib.sha256(data).hexdigest() for data in (b"english", b"french"))
        body = f"routerx/android-apks/1\n{base}\n{splits[0]}\n{splits[1]}\n"
        expected = hashlib.sha256(body.encode("ascii")).hexdigest()
        self.assertEqual(application(self.base, []), base)
        self.assertEqual(application(self.base, [self.split, other]), expected)
        self.assertEqual(application(self.base, [other, self.split]), expected)
        self.assertNotEqual(application(other, [self.split, self.base]), expected)

    def test_rejects_replacement_across_file_reads(self):
        # Replace an already hashed base or a not-yet-read split.
        original_open = Path.open
        for trigger, target in [(self.split, self.base), (self.base, self.split)]:
            with self.subTest(target=target.name):
                replacement = target.with_suffix(".new")
                replacement.write_bytes(b"x" * target.stat().st_size)

                def replace_on_open(path, *args, **kwargs):
                    if path == trigger:
                        replacement.replace(target)
                    return original_open(path, *args, **kwargs)

                with patch.object(Path, "open", replace_on_open):
                    with self.assertRaisesRegex(ValueError, "changed during review"):
                        application(self.base, [self.split])

    def test_rejects_different_open_file_even_if_path_is_unchanged(self):
        other = self.base.with_name("other.apk")
        other.write_bytes(b"fake")
        with other.open("rb") as stream, patch.object(Path, "open", return_value=stream):
            with self.assertRaisesRegex(ValueError, "changed during review"):
                application(self.base, [])

    def test_reads_full_multiblock_file_and_rejects_length_changes(self):
        data = b"abc" * 100_000
        self.base.write_bytes(data)
        self.assertEqual(application(self.base, []), hashlib.sha256(data).hexdigest())
        for length in (1, len(data) + 1):
            with self.subTest(length=length):
                self.base.write_bytes(data)
                original_fstat = os.fstat

                def resize_after_stat(fd):
                    before = original_fstat(fd)
                    os.truncate(self.base, length)
                    return before

                with patch("os.fstat", resize_after_stat):
                    with self.assertRaisesRegex(ValueError, "changed during review"):
                        application(self.base, [])

    def test_rejects_duplicate_empty_and_excess_splits(self):
        self.split.write_bytes(self.base.read_bytes())
        with self.assertRaisesRegex(ValueError, "duplicate APK"):
            application(self.base, [self.split])
        self.split.write_bytes(b"")
        with self.assertRaisesRegex(ValueError, "invalid APK size"):
            application(self.base, [self.split])
        with self.assertRaisesRegex(ValueError, "too many splits"):
            application(self.base, [self.split] * 129)
