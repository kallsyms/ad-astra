"""Exercise the bounded preparation delta through the real helper CLI."""

import json
from pathlib import Path
import subprocess
import sys


root = Path('/out')
results = []


def run(mode, phase, receipt, expected_code):
    output = root / f'{mode}.json'
    argv = [
        sys.executable, '/new/P12-health-recovery-controls1214.py',
        '--wrapper-controls', '/p12/P12-wrapper-cli-preflight193.py',
        '--reader', '/p12/P12-direct-wrapper-read192.py',
        '--writer', '/new/P12-health-recovery1213.py',
        '--definition', '/p12/static248/80a6a11f_ref-80800861_type-10_subtype-00.bin',
        '--mode', mode, '--phase', phase, '--receipt', str(receipt),
        '--output', str(output),
    ]
    call = subprocess.run(argv, capture_output=True, text=True, timeout=15)
    assert call.returncode == expected_code, (mode, call.stdout, call.stderr)
    value = json.loads(output.read_text())
    results.append({
        'argv': argv, 'returncode': call.returncode,
        'status': value['status'], 'write_attempted': value['write_attempted'],
        'output': str(output),
    })
    return output, value


original = Path('/priorA/original.json')
prepared_path, prepared = run('prepare-captured-regen', 'health-A-prepare', original, 0)
assert prepared['status'] == 'prepared_source_pending_notification'
assert prepared['after']['scalars'][:2] == [0, 0.7604166865348816]
assert prepared['after']['recovery_fractions'][:2] == [0, 0.7604166865348816]
assert prepared['cache_not_yet_qualified']['values'] == [85, 85, 65, 65]
assert prepared['preparation_recovery_observation']['requested_health_fraction'] == 0.75
run('prepare-at-cap', 'health-A-prepare', original, 0)
for mode in (
    'prepare-excess', 'prepare-damage', 'prepare-split', 'prepare-shield',
    'prepare-full', 'prepare-slow', 'prepare-foreign-limit', 'prepare-owner-drift',
):
    _, refused = run(mode, 'health-A-prepare', original, 2)
    assert refused['write_attempted'] and refused['journal_created']
    assert refused['status'] == 'refused_or_incomplete'

observed_path, observed = run('observe-fresh', 'health-A-observe', prepared_path, 0)
assert observed['observed_sample']['coherent_source_cache_bracket']
assert observed['observed_sample']['normalized_cache'][0] != 0.75
assert not observed['write_attempted']
b_path, b = run('B-measured-current', 'health-B', observed_path, 0)
assert b['expected']['limits'] == [65, 65, 17000, 17000]
assert b['expected']['scalars'][1] == b['before']['scalars'][1] / 2
assert b['expected']['recovery_fractions'][1] == b['expected']['scalars'][1]
assert b['before']['limits'][3] * b['before']['scalars'][1] == (
    b['expected']['limits'][3] * b['expected']['scalars'][1])
_, restored = run('restore-original', 'restore', b_path, 0)
assert restored['after']['limits'] == [65, 65, 85, 85]
assert restored['after']['scalars'] == restored['after']['recovery_fractions'] == [1] * 4
assert restored['cache_samples'][-1]['values'] == [85, 85, 65, 65]

(root / 'result1215.json').write_text(json.dumps({
    'id': 'P12-health-recovery-validation1215', 'status': 'PASS', 'results': results,
    'scope': 'Actual full helper CLI with injected native recovery and guard failures. No native game, motion, video, or field grade.',
}, indent=2) + '\n')
print(f'PASS {len(results)} full-CLI outcomes; measured A authorizes fresh B and original restore')
