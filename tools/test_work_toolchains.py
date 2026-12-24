"""Declared compatibility must agree with every packaging job."""
import re
import tomllib
import unittest
from pathlib import Path


def workflow(name):
    return Path(f".github/workflows/{name}.yml").read_text()


class BuildPolicy(unittest.TestCase):
    def test_native(self):
        self.assertEqual(tomllib.loads(Path("rust-toolchain.toml").read_text())["toolchain"]["channel"], "1.91.1")
        self.assertEqual(tomllib.loads(Path("desktop/rust-toolchain.toml").read_text())["toolchain"]["channel"], "1.92.0")
        self.assertIn("working-directory: windows/service", workflow("desktop"))
        for root in [".", "desktop/src-tauri", "windows/service", "android/native"]:
            self.assertTrue((Path(root) / "Cargo.lock").is_file())
        self.assertIn("10.0.26100.6584", workflow("driver"))
        self.assertIn("go 1.26.0", Path("control/go.mod").read_text())
        for name in ("inventory", "android", "transport", "dependency-review"):
            self.assertIn("go-version: '1.27.5'", workflow(name))

    def test_ui(self):
        for name in ("desktop", "transport", "android"):
            job = workflow(name)
            self.assertLess(job.index("node-version: '24.22.3'"), job.index("npm ci"))
            self.assertRegex(job, r"actions/setup-node@[0-9a-f]{40}\n")
        self.assertTrue(Path("desktop/package-lock.json").is_file())

    def test_android(self):
        job = workflow("android")
        for token in ["java-version: '17.0.21+2'", "gradle-version: '8.11.1'", "api-level: 35",
                      "build-tools/35.0.0", "ndk/27.3.13750724", "CARGO_NDK_PLATFORM=29",
                      "--version 4.1.2", "-t arm64-v8a -t x86_64"]:
            self.assertIn(token, job)
        for module in ("app", "probe"):
            script = Path(f"android/{module}/build.gradle.kts").read_text()
            for token in ['version "8.10.1"', "minSdk = 29", "targetSdk = 35", "compileSdk = 35",
                          'buildToolsVersion = "35.0.0"', 'ndkVersion = "27.3.13750724"']:
                self.assertIn(token, script)
            if module == "app":
                self.assertEqual(script.count('version "2.2.21"'), 2)
                self.assertIn("jvmToolchain(17)", script)
                self.assertIn("compose-bom:2025.05.01", script)

    def test_hosted_only(self):
        for path in Path(".github/workflows").glob("*.yml"):
            body = path.read_text()
            for image in re.findall(r"^\s*runs-on:\s*(.+)$", body, re.M):
                self.assertIn(image, ("ubuntu-24.04", "windows-2025"), path)
            for action in re.findall(r"^\s*-\s*uses:\s*(\S+)", body, re.M):
                self.assertRegex(action, r"^[\w./-]+@[0-9a-f]{40}$", str(path))
