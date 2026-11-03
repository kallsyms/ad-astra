"""Stop only the exact owned helper, then independently attempt guarded restore."""
import argparse
import json
import os
from pathlib import Path
import signal
import subprocess
import time

p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--ready', type=Path, required=True)
p.add_argument('--output', type=Path, required=True)
a = p.parse_args()
if a.output.exists():
    raise RuntimeError('fresh cleanup receipt required')
result = {'time': time.time(), 'helper': None, 'restore': None}
try:
    meta = json.loads((a.ready / 'refresh-process.json').read_text())
    proc = Path('/proc') / str(meta['pid'])
    if proc.exists():
        stat = (proc / 'stat').read_text().rsplit(')', 1)[1].split()
        actual = {'pid': meta['pid'], 'state': stat[0], 'start_ticks': int(stat[19]),
                  'argv': (proc / 'cmdline').read_bytes().split(bytes([0]))[:-1]}
        actual['argv'] = [word.decode() for word in actual['argv']]
        result['helper'] = actual
        if actual['start_ticks'] != meta['start_ticks']:
            raise RuntimeError('PID replaced; no signal')
        if actual['state'] != 'Z':
            if actual['argv'] != meta['argv']:
                raise RuntimeError('argv differs; no signal')
            os.kill(meta['pid'], signal.SIGTERM)
            for _ in range(40):
                if not proc.exists() or (proc / 'stat').read_text().rsplit(')', 1)[1].split()[0] == 'Z':
                    break
                time.sleep(.05)
            else:
                raise RuntimeError('exact helper did not stop')
        result['helper']['status'] = 'stopped_or_zombie_exact_start'
    else:
        result['helper'] = {'pid': meta['pid'], 'status': 'already_absent'}
except BaseException as error:
    result['helper_error'] = type(error).__name__ + ': ' + str(error)
# A helper bookkeeping error must never bypass the separately guarded restore.
try:
    output = a.output.with_name(a.output.stem + '-vitality.json')
    cmd = ['python3', '/run/tools/rpcs3_vitality_assist.py', '--restore', str(a.ready / 'vitality100.json'), '--output', str(output)]
    process = subprocess.run(cmd, capture_output=True, text=True, timeout=10)
    result['restore'] = {'returncode': process.returncode, 'stdout': process.stdout, 'stderr': process.stderr,
                         'receipt': json.loads(output.read_text()) if output.exists() else None}
except BaseException as error:
    result['restore_error'] = type(error).__name__ + ': ' + str(error)
a.output.write_text(json.dumps(result, indent=2) + '\n')
print(json.dumps(result))
