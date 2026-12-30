import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

import ci_coverage as ci
import release_scope as scope


class Distribution(unittest.TestCase):
    def test_scope_and_dependency_fanout(self):
        for path in ['desktop/src-tauri/hooks.nsh','Cargo.lock','windows/driver/x.c',
                     'control/internal/platform/renew_test.go','.github/workflows/updater.yml']:
            self.assertTrue(ci.affected([path]))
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
