"""Contract drift checks. Semantic review and executable suites remain separate."""
from pathlib import Path
import re
import unittest

import work_register as work


def source(name):
    return Path(name).read_text(encoding="utf-8")


DOC = source("docs/IMPLEMENTATION.md")
PLATFORM = "control/internal/platform/"


class ContractTests(unittest.TestCase):
    def test_installed_player_windows_powershell_encoding(self):
        # powershell.exe 5.1 interprets an unmarked script using the ANSI code page.
        script = source("desktop/installed-player.ps1")
        self.assertTrue(script.startswith("\ufeff"), "Keep the UTF-8 BOM for Windows PowerShell")
        self.assertIn("Resume · Subscription", script)
        self.assertIn("ورود و مدیریت حساب", script)

    def test_ownership_and_tests(self):
        ids = []
        for line in DOC.splitlines():
            if re.match(r"^\| [A-Z]\d\d ", line):
                tasks, owner, dependency, risk, rollback, entry = map(str.strip, line.strip("|").split("|"))
                self.assertTrue(all([owner, dependency, risk, rollback]))
                self.assertTrue(Path(entry).is_file(), entry)
                ids.extend(tasks.split())
        self.assertCountEqual(ids, list(work.criteria(work.git("show", f"{work.BASE}:{work.REGISTER}"))))
        for link in re.findall(r"\]\(([^)]+)\)", DOC):
            self.assertTrue((Path("docs") / link).is_file(), link)

    def test_platform(self):
        handlers = source(PLATFORM + "api.go")
        self.assertCountEqual(re.findall(r'mux\.Handle(?:Func)?\(\s*"([^"]+)"', handlers),
                              re.findall(r"^(?:GET|POST|DELETE|PATCH|PUT) /.*$", DOC, re.M))
        actions = {action for line in re.findall(r'^\s*case (.*?):', handlers, re.M)
                   for action in re.findall(r'"([^"]+)"', line)}
        self.assertEqual(actions, set(DOC.split("The action set is ")[1].split(".")[0].split()))
        schema = "\n".join(file.read_text() for file in sorted(Path(PLATFORM).glob("*.sql")))
        self.assertCountEqual(re.findall(r"CREATE TABLE (?:IF NOT EXISTS )?(rx_\w+)", schema, re.I),
                              re.findall(r"\brx_\w+", DOC))

    def test_protocol(self):
        kinds = re.search(r"pub enum Kind\s*\{([^}]+)", source("src/grant.rs"))[1]
        self.assertCountEqual(re.findall(r"\w+", kinds), DOC.split("current kind set is ")[1].split(".")[0].split())
        alpn = source("src/tunnel.rs") + source("src/stream.rs")
        self.assertCountEqual(re.findall(r'const \w+: &\[u8\] = b"(routerx/[^"]+)";', alpn),
                              DOC.split("negotiation identifiers are ")[1].split(".")[0].split())
        proto = source("api/routerx/v1/fabric.proto")
        self.assertIn("rpc Sync(NodeReport) returns (Assignment)", proto)
        for name, number in re.findall(r"(\w+)\s*=\s*(\d+);", proto):
            self.assertIn(f"{name} {number}", DOC)
        pipe = source("windows/service/native/control.cpp")
        self.assertIn("RouterX.Game.v1", pipe)
        self.assertIn("BYTE message[37]", pipe)
        self.assertIn("message[0]==128 || message[0]==129", pipe)
