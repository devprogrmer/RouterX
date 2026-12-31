"""Require sanitized skill evidence receipts for new RouterX acceptance successes.

This is a structural control, not an attestation of model behavior or skill safety.
Historical acceptance entries are preserved using a fixed Git revision.
"""
import hashlib
import json
import re
from pathlib import Path

BASELINE_PATH = 'docs/engineering/SKILL_RECEIPT_BASELINE.json'
RECEIPT_DIR = 'docs/engineering/skill-evidence'
HEX40 = re.compile(r'[0-9a-f]{40}')
HEX64 = re.compile(r'[0-9a-f]{64}')
TASK = re.compile(r'[A-Z][0-9]+')
SUITE = re.compile(r'[a-z][a-z0-9-]{0,40}')
SKILL = re.compile(r'[A-Za-z0-9][A-Za-z0-9._-]{0,127}')
FIELDS = {'version', 'task_id', 'revision', 'gate_revision', 'suite', 'run_id',
          'test_path', 'gate', 'catalog_fingerprint', 'plan_sha256', 'catalog_count',
          'selected_count', 'excluded_count', 'unavailable_count', 'selected'}
SKILL_FIELDS = {'name', 'id_sha256', 'skill_sha256', 'applied_count', 'disposition'}


def need(ok, message):
    if not ok:
        raise ValueError(f'Skill receipt gate: {message}')


def matches(pattern, value):
    return isinstance(value, str) and pattern.fullmatch(value) is not None


def integer(value, minimum=0):
    return type(value) is int and value >= minimum


def receipt_name(task, revision, suite, run, test):
    need(matches(TASK, task) and matches(HEX40, revision) and matches(SUITE, suite)
         and isinstance(run, str) and re.fullmatch(r'[0-9]+', run)
         and isinstance(test, str), 'invalid acceptance identity')
    digest = hashlib.sha256(test.encode('utf-8')).hexdigest()[:24]
    return f'{task}-{revision}-{suite}-{run}-{digest}.json'


def ledger_rows(body, marker):
    need(body.count(marker) == 1, 'missing or ambiguous acceptance ledger')
    return [line.strip() for line in body.split(marker, 1)[1].splitlines() if line.strip()]


def check_task_skills(task, selected):
    if not re.fullmatch(r'J(?:4[4-9]|[5-9][0-9])', task):
        return
    rules = json.loads(Path(__file__).with_name('required_task_skills.json').read_text(encoding='utf-8'))
    required = rules.get(task)
    need(isinstance(required, list) and len(set(required)) >= 2, f'{task}: missing skill policy')
    applied = {item['name'] for item in selected if item['disposition'] == 'apply'}
    missing = set(required) - applied
    need(not missing, f'{task}: missing required skills {sorted(missing)}')


def validate_receipt(data, task, revision, suite, run, test, git):
    need(isinstance(data, dict) and set(data) == FIELDS and type(data['version']) is int
         and data['version'] == 1, f'{task}: invalid receipt schema')
    need((data['task_id'], data['revision'], data['suite'], data['run_id'], data['test_path'])
         == (task, revision, suite, run, test), f'{task}: receipt identity mismatch')
    need(data['gate'] == 'PASS_STRUCTURAL' and matches(HEX40, data['gate_revision']),
         f'{task}: invalid gate result or revision')
    # The existing acceptance verifier independently verifies hosted runs at revision.
    git('merge-base', '--is-ancestor', revision, data['gate_revision'])
    git('merge-base', '--is-ancestor', data['gate_revision'], 'HEAD')
    need(matches(HEX64, data['catalog_fingerprint']) and matches(HEX64, data['plan_sha256']),
         f'{task}: invalid plan/catalog digest')
    need(integer(data['catalog_count'], 1) and integer(data['selected_count'], 1)
         and integer(data['excluded_count']) and integer(data['unavailable_count']),
         f'{task}: invalid classification counts')
    need(data['selected_count'] + data['excluded_count'] == data['catalog_count'],
         f'{task}: catalog not fully classified')
    selected = data['selected']
    need(isinstance(selected, list) and len(selected) == data['selected_count'],
         f'{task}: missing selected skills')
    seen = set()
    for item in selected:
        need(isinstance(item, dict) and set(item) == SKILL_FIELDS
             and matches(SKILL, item['name']) and matches(HEX64, item['id_sha256'])
             and matches(HEX64, item['skill_sha256']) and integer(item['applied_count'], 1)
             and item['disposition'] in ('apply', 'restricted'), f'{task}: invalid skill record')
        need(item['id_sha256'] not in seen, f'{task}: duplicate skill identity')
        seen.add(item['id_sha256'])
    check_task_skills(task, selected)


def require_skill_receipts(body, previous, git, register, marker, root=Path('.')):
    """Check every post-activation success and preserve prior receipt files."""
    # Exclude additions only. With rename detection off, moving a receipt
    # still exposes the deletion even if its replacement validates.
    changed = git('diff', '--no-renames', '--name-only', '--diff-filter=a',
                  previous, 'HEAD', '--', RECEIPT_DIR)
    need(not changed, 'receipt history changed')
    root = Path(root)
    baseline_path = root / BASELINE_PATH
    need(baseline_path.is_file() and not baseline_path.is_symlink(), 'baseline file missing')
    baseline = json.loads(baseline_path.read_text(encoding='utf-8'))
    need(isinstance(baseline, dict) and set(baseline) == {'version', 'revision'}
         and type(baseline['version']) is int and baseline['version'] == 1
         and matches(HEX40, baseline['revision']), 'invalid baseline')
    # Preserve the activation baseline once present in previous Git history.
    if git('ls-tree', '--name-only', previous, '--', BASELINE_PATH) == BASELINE_PATH:
        old_baseline = json.loads(git('show', f'{previous}:{BASELINE_PATH}'))
        need(baseline == old_baseline, 'activation baseline changed')
    git('merge-base', '--is-ancestor', baseline['revision'], 'HEAD')
    old = git('show', f"{baseline['revision']}:{Path(register).as_posix()}")
    historical = ledger_rows(old, marker)
    current = ledger_rows(body, marker)
    need(current[:len(historical)] == historical, 'pre-activation ledger history changed')
    checked = 0
    for line in current[len(historical):]:
        parts = [s.strip() for s in line.strip('|').split('|')]
        need(len(parts) == 8, 'invalid acceptance ledger row')
        task, _, result, revision, suite, run, test, _ = parts
        # Failed/partial work and owner-only external gates do not need a receipt.
        if result != 'success' or suite == 'owner':
            continue
        filename = receipt_name(task, revision, suite, run, test)
        path = root / RECEIPT_DIR / filename
        need(path.is_file() and not path.is_symlink(), f'{task}: missing {RECEIPT_DIR}/{filename}')
        data = json.loads(path.read_text(encoding='utf-8'))
        validate_receipt(data, task, revision, suite, run, test, git)
        checked += 1
    return checked
