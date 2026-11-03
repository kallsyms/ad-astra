"""Full-A mode, its fresh B gate, and actual failed-B restoration controls."""

import importlib.util
import json
from pathlib import Path
import shutil
import subprocess
import sys
import types


root = Path('/out')
results = []


def run(mode, phase, receipt, expected_code, output=None):
    output = output or root / f'{mode}.json'
    argv = [
        sys.executable, '/new/P12-health-full-controls1264.py',
        '--wrapper-controls', '/p12/P12-wrapper-cli-preflight193.py',
        '--reader', '/p12/P12-direct-wrapper-read192.py',
        '--writer', '/new/P12-health-full1262.py',
        '--definition', '/p12/static248/80a6a11f_ref-80800861_type-10_subtype-00.bin',
        '--mode', mode, '--phase', phase, '--receipt', str(receipt),
        '--output', str(output),
    ]
    call = subprocess.run(argv, capture_output=True, text=True, timeout=15)
    assert call.returncode == expected_code, (mode, call.stdout, call.stderr)
    value = json.loads(output.read_text())
    results.append({'argv': argv, 'returncode': call.returncode,
                    'status': value['status'], 'write_attempted': value['write_attempted']})
    return output, value


prior = Path('/priorA/observedA.json')
full_path, full = run('full-A-valid', 'health-A-full-observe', prior, 0)
assert not full['write_attempted']
assert full['full_health_baseline']['cache_values'] == [8500, 8500, 0, 65]
assert full['endpoint_after']['scalars'][:2] == [0, 1]
assert full['endpoint_after']['recovery_fractions'][:2] == [0, 1]
for mode in ('full-A-partial', 'full-A-split', 'full-A-cache-stale',
             'full-A-no-refresh', 'full-A-not-registered', 'full-A-foreign-limit'):
    _, refused = run(mode, 'health-A-full-observe', prior, 2)
    assert not refused['write_attempted'] and not refused.get('journal_created')

b_path, b = run('full-B-valid', 'health-B', full_path, 0)
assert b['expected']['limits'] == [65, 65, 17000, 17000]
assert b['expected']['scalars'][:2] == [0, 0.5]
assert b['expected']['recovery_fractions'][:2] == [0, 0.5]
assert b['before']['limits'][3] * b['before']['scalars'][1] == 8500
assert b['expected']['limits'][3] * b['expected']['scalars'][1] == 8500
for mode in ('full-B-no-refresh', 'full-B-shield-recovered', 'full-B-health-partial'):
    _, refused = run(mode, 'health-B', full_path, 2)
    assert not refused['write_attempted'] and not refused.get('journal_created')
_, restored = run('restore-full-B', 'restore', b_path, 0)
assert restored['after']['limits'] == [65, 65, 85, 85]
assert restored['after']['scalars'] == restored['after']['recovery_fractions'] == [1] * 4
assert restored['cache_samples'][-1]['values'] == [85, 85, 65, 65]


def no_native(*args, **kwargs):
    raise AssertionError('Caller selector control must not enter native operations')


ctl = types.ModuleType('rpcs3ctl')
ctl.PineClient = no_native
assist = types.ModuleType('rpcs3_assist_probe')
assist.process_identity = no_native
assist.player_snapshot = no_native
sys.modules['rpcs3ctl'], sys.modules['rpcs3_assist_probe'] = ctl, assist
spec = importlib.util.spec_from_file_location('full1263', '/new/P12-health-full-block1263.py')
caller = importlib.util.module_from_spec(spec)
spec.loader.exec_module(caller)
partial = root / 'actual-partial-B'
partial.mkdir()
paths = caller.restoration_candidates(partial)
assert [p.name for p in paths] == [
    'notifier-A-prepare.json', 'notifier-A-observe.json',
    'health-A-full-observe.json', 'health-B.json',
]
shutil.copyfile('/priorA/prepared.json', paths[0])
shutil.copyfile(prior, paths[1])
shutil.copyfile(full_path, paths[2])
failed_path, failed = run('partial-first-limit', 'health-B', paths[2], 2, paths[3])
assert failed['write_attempted'] and failed['journal_created']
errors = []
assert caller.latest_write_receipt(paths, errors) == failed_path and not errors
_, recovered = run('restore-partial-first', 'restore', failed_path, 0)
assert recovered['before']['limits'] == [65, 65, 17000, 8500]
assert recovered['partial_restore_authority']['phase'] == 'health-B'
assert recovered['after']['limits'] == [65, 65, 85, 85]
assert recovered['after']['scalars'] == recovered['after']['recovery_fractions'] == [1] * 4

(root / 'result1265.json').write_text(json.dumps({
    'id': 'P12-health-full-validation1265', 'status': 'PASS', 'results': results,
    'scope': 'Full helper CLI and actual caller failed-journal selector/recovery; no native main, video, or visual acceptance.',
}, indent=2) + '\n')
print(f'PASS {len(results)} full-CLI outcomes plus real caller failed-B selection')
