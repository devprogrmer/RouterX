"""Synthetic unit tests for the structural receipt policy (hosted CI only in RouterX)."""
import json
import tempfile
import unittest
from pathlib import Path

try:
    from skill_receipt_gate import BASELINE_PATH, RECEIPT_DIR, receipt_name, require_skill_receipts
except ModuleNotFoundError:
    from tools.skill_receipt_gate import BASELINE_PATH, RECEIPT_DIR, receipt_name, require_skill_receipts


class SkillReceiptGateTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.register = 'docs/engineering/REMAINING_WORK.md'
        self.marker = '## Acceptance evidence'
        self.base = 'a' * 40
        self.rev = 'b' * 40
        self.old = self.marker + '\n| T01 | 2026-01-01 | success | old | transport | 10 | tests/old | historical |\n'
        self.row = f'| T03 | 2026-01-02 | success | {self.rev} | transport | 42 | tests/new | scope detail |\n'
        self.baseline = {'version': 1, 'revision': self.base}
        self.put(BASELINE_PATH, self.baseline)
        self.receipt_path = f'{RECEIPT_DIR}/' + receipt_name('T03', self.rev, 'transport', '42', 'tests/new')
        self.receipt = dict(version=1, task_id='T03', revision=self.rev, gate_revision=self.rev,
                            suite='transport', run_id='42', test_path='tests/new', gate='PASS_STRUCTURAL',
                            catalog_fingerprint='c'*64, plan_sha256='d'*64, catalog_count=3,
                            selected_count=1, excluded_count=2, unavailable_count=0,
                            selected=[dict(name='network-testing', id_sha256='e'*64,
                                           skill_sha256='f'*64, applied_count=1, disposition='apply')])

    def put(self, rel, data):
        path = self.root / rel
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps(data), encoding='utf-8')

    def git(self, *args):
        if args == ('diff', '--no-renames', '--name-only', '--diff-filter=a',
                    'prior', 'HEAD', '--', RECEIPT_DIR):
            return getattr(self, 'changed_receipts', '')
        if args[:2] == ('merge-base', '--is-ancestor'):
            return ''
        if args[:2] == ('ls-tree', '--name-only'):
            return BASELINE_PATH
        if args == ('show', f'prior:{BASELINE_PATH}'):
            return json.dumps(self.baseline)
        if args == ('show', f'{self.base}:{self.register}'):
            return self.old
        raise AssertionError(args)

    def gate(self, body):
        return require_skill_receipts(body, 'prior', self.git, self.register, self.marker, self.root)

    def test_historical_and_partial_unchanged(self):
        self.assertEqual(self.gate(self.old), 0)
        self.assertEqual(self.gate(self.old + self.row.replace('success', 'partial')), 0)

    def test_new_success_without_receipt_rejected(self):
        with self.assertRaisesRegex(ValueError, 'missing .*skill-evidence'):
            self.gate(self.old + self.row)

    def test_valid_receipt(self):
        self.put(self.receipt_path, self.receipt)
        self.assertEqual(self.gate(self.old + self.row), 1)

    def test_empty_incomplete_and_duplicate_receipts(self):
        for data in ({}, dict(self.receipt, selected=[]),
                     dict(self.receipt, selected=self.receipt['selected'] * 2,
                          selected_count=2, excluded_count=1),
                     dict(self.receipt, revision='0' * 40)):
            with self.subTest(data=data), self.assertRaises(ValueError):
                self.put(self.receipt_path, data)
                self.gate(self.old + self.row)

    def test_existing_receipt_cannot_be_replaced_with_valid_metadata(self):
        self.put(self.receipt_path, dict(self.receipt, plan_sha256='1' * 64))
        self.changed_receipts = self.receipt_path
        with self.assertRaisesRegex(ValueError, 'receipt history changed'):
            self.gate(self.old + self.row)

    def test_removed_receipt_rejected_even_without_new_success(self):
        self.changed_receipts = self.receipt_path
        with self.assertRaisesRegex(ValueError, 'receipt history changed'):
            self.gate(self.old)

    def test_bad_identity_and_counts_rejected(self):
        for field, value in [('run_id', '43'), ('excluded_count', 1), ('selected_count', 0)]:
            with self.subTest(field=field):
                self.put(self.receipt_path, dict(self.receipt, **{field: value}))
                with self.assertRaises(ValueError):
                    self.gate(self.old + self.row)

    def test_history_and_baseline_changes_rejected(self):
        with self.assertRaisesRegex(ValueError, 'history changed'):
            self.gate(self.old.replace('historical', 'rewritten'))
        self.put(BASELINE_PATH, {'version': 1, 'revision': '9'*40})
        with self.assertRaisesRegex(ValueError, 'baseline changed'):
            self.gate(self.old)


if __name__ == '__main__':
    unittest.main()
