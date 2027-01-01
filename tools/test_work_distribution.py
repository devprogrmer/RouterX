import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import ci_coverage as ci
import release_scope as scope
import work_register as work


class Distribution(unittest.TestCase):
    def test_auth_dependency_coverage(self):
        for path in (".github/dependabot.yml", ".github/workflows/auth-dependencies.yml",
                     "control/go.mod", "control/go.sum"):
            self.assertIn("auth-dependencies:modules", ci.validate([path]))
        self.assertIn("transport:verify", ci.owners("control/go.mod"))

    def test_scope_and_dependency_fanout(self):
        for path in ['desktop/src-tauri/hooks.nsh','Cargo.lock','windows/driver/x.c',
                     'control/internal/platform/renew_test.go','.github/workflows/updater.yml']:
            self.assertTrue(ci.affected([path]))
        for path in ("desktop/src/PlayerAccount.tsx", "control/internal/platform/renew_test.go"):
            self.assertTrue({"desktop:installed-player", "desktop:package", "desktop-quick:browser"} <= ci.owners(path))
        self.assertTrue(ci.affected(None))
        self.assertFalse(ci.affected(['docs/WINDOWS.md','android/app/build.gradle.kts']))
        with self.assertRaisesRegex(ValueError, 'No CI owner'):
            ci.owners('uncatalogued-service/main.go')

    def test_missing_workflow_or_optional_check_fails(self):
        self.assertIn('desktop:package',ci.validate(['desktop/qualify.ps1']))
        with tempfile.TemporaryDirectory() as tmp:
            with self.assertRaises(FileNotFoundError):
                ci.validate(['desktop/qualify.ps1'],Path(tmp))
        with patch.dict(ci.RULES, {'desktop':'desktop:missing'}):
            with self.assertRaisesRegex(ValueError,'Missing job'):
                ci.validate(['desktop/qualify.ps1'])

    def test_distribution_needs_producers_and_one_revision_per_task(self):
        evidence={k:{s:'a' for s in scope.ITEMS[k][2].split(',')} for k in ('K01','K02','K03','K04')}
        scope.validate_evidence(set(evidence),evidence)
        for key in ('K01','K02','K03'):
            with self.assertRaisesRegex(ValueError,'distribution prerequisite'):
                scope.validate_evidence(set(evidence)-{key},evidence)
        evidence['K02']['transport']='b'
        with self.assertRaisesRegex(ValueError,'inconsistent'):
            scope.validate_evidence(set(evidence),evidence)
        del evidence['K02']['transport']
        with self.assertRaisesRegex(ValueError,'inconsistent'):
            scope.validate_evidence(set(evidence),evidence)

    def test_receipt_requires_complete_same_revision_distribution_run(self):
        run = dict(head_sha="a"*40, head_branch="main", event="push", conclusion="success",
                   head_repository={"full_name":work.REPO}, run_attempt=1,
                   path=".github/workflows/ci-coverage.yml")
        names = ["coverage","required"] + [f"{key} / check" for key in ci.STAGES]
        jobs = [dict(name=name, conclusion="success", labels=["windows-2025"],
                     runner_group_name="GitHub Actions") for name in names]

        def accept(source, records):
            with patch.object(work,"git"), patch.object(work,"api",side_effect=[
                    source,dict(total_count=len(records),jobs=records)]):
                work.hosted("123", "a"*40, "ci-coverage", "success")

        accept(run,jobs)
        for incomplete in [jobs[:-1], jobs[:-1]+[jobs[0]],
                           [jobs[0] | {"conclusion":"skipped"}]+jobs[1:]]:
            with self.assertRaises(ValueError):
                accept(run,incomplete)
        for change in (dict(head_sha="b"*40),dict(event="pull_request"),dict(head_branch="dev"),
                       dict(conclusion="failure"),dict(path=".github/workflows/desktop.yml")):
            with self.assertRaises(ValueError):
                accept(run | change,jobs)
