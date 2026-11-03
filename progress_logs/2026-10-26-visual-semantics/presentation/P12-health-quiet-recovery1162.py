"""Actual partial quiet-restore and later B recovery using the real caller list."""
from pathlib import Path
import importlib.util
import json
import shutil
import subprocess
import sys
import types


def no_native(*args, **kwargs):
    raise AssertionError('CPU recovery control must not enter native operations')


ctl = types.ModuleType('rpcs3ctl')
ctl.PineClient = no_native
assist = types.ModuleType('rpcs3_assist_probe')
assist.process_identity = no_native
assist.player_snapshot = no_native
sys.modules['rpcs3ctl'] = ctl
sys.modules['rpcs3_assist_probe'] = assist
spec = importlib.util.spec_from_file_location('quiet1160', '/new/P12-health-quiet-block1160.py')
caller = importlib.util.module_from_spec(spec)
spec.loader.exec_module(caller)
ROOT = Path('/out')
results = []


def run(phase, mode, receipt, output, code):
    argv = [sys.executable, '/new/P12-health-quiet-controls1161.py',
            '--wrapper-controls', '/p12/P12-wrapper-cli-preflight193.py',
            '--reader', '/p12/P12-direct-wrapper-read192.py',
            '--writer', '/new/P12-health-dual1062.py', '--definition',
            '/p12/static248/80a6a11f_ref-80800861_type-10_subtype-00.bin',
            '--mode', mode, '--phase', phase, '--receipt', str(receipt),
            '--output', str(output)]
    call = subprocess.run(argv, capture_output=True, text=True, timeout=15)
    assert call.returncode == code, (call.stdout, call.stderr)
    row = json.loads(output.read_text())
    results.append({'argv': argv, 'returncode': call.returncode,
                    'status': row['status'], 'write_attempted': row['write_attempted']})
    return row


partial = ROOT / 'partial-quiet'
partial.mkdir()
paths = caller.restoration_candidates(partial)
shutil.copyfile('/priorA/prepared.json', paths[0])
shutil.copyfile('/priorA/observedA.json', paths[1])
failed = run('restore', 'partial-quiet-restore', paths[0], paths[2], 2)
assert failed['write_attempted'] and failed['journal_created']
errors = []
selected = caller.latest_write_receipt(paths, errors)
assert selected == paths[2] and not errors
restored = run('restore', 'recover-quiet-prefix', selected, partial / 'recovered.json', 0)
assert restored['before']['limits'] == [65, 65, 85, 8500]
assert restored['partial_restore_authority']['phase'] == 'restore'
assert restored['after']['limits'] == [65, 65, 85, 85]
assert restored['after']['scalars'] == restored['after']['recovery_fractions'] == [1] * 4
foreign = run('restore', 'recover-quiet-foreign', selected, partial / 'foreign.json', 2)
assert not foreign['write_attempted'] and not foreign.get('journal_created', False)

late = ROOT / 'late-B'
late.mkdir()
paths = caller.restoration_candidates(late)
for source, target in [('/priorA/prepared.json', paths[0]),
                       ('/priorA/observedA.json', paths[1]),
                       (str(partial / 'recovered.json'), paths[2]),
                       ('/priorA/prepared.json', paths[3]),
                       ('/priorA/observedA.json', paths[4]),
                       ('/priorB/partial_first_B.json', paths[5])]:
    shutil.copyfile(source, target)
errors = []
selected = caller.latest_write_receipt(paths, errors)
assert selected == paths[5] and not errors
restored = run('restore', 'restore-partial-first', selected, late / 'recovered.json', 0)
assert restored['before']['limits'] == [65, 65, 17000, 8500]
assert restored['partial_restore_authority']['phase'] == 'health-B'
assert restored['after']['limits'] == [65, 65, 85, 85]
assert restored['after']['scalars'] == restored['after']['recovery_fractions'] == [1] * 4
assert restored['cache_samples'][-1]['values'] == [85, 85, 65, 65]
(ROOT / 'result1162.json').write_text(json.dumps({
    'id': 'P12-health-quiet-recovery1162', 'status': 'PASS', 'results': results,
    'scope': 'Real caller candidate-list and selector plus actual full-CLI mid-batch failures/restoration. No native main, motion, video or pixel test.'}, indent=2) + '\n')
print('PASS partial quiet-restore and late B select their actual failed journals; foreign9000 refuses')
