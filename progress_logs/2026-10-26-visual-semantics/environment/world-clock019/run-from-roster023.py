#!/usr/bin/env python3
"""Known roster route, immediate prepared comparison, unconditional owned handback."""
import json
from pathlib import Path
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment-interval023/world-clock019/evidence/world-clock019')
CLIENT = 'd1-env-interval023-client'
SERVER = 'd1-env-interval023-server'
BUNDLE = '/run/world-clock019/evidence/world-clock019/bundle'


def client(arguments, timeout):
    started = time.time()
    result = subprocess.run(['docker', 'exec', CLIENT, 'python3', BUNDLE + '/control020.py', *arguments],
                            capture_output=True, text=True, timeout=timeout)
    return dict(started_unix=started, finished_unix=time.time(), returncode=result.returncode,
                stdout=result.stdout, stderr=result.stderr)


receipt = {'started_unix': time.time(), 'starting_precondition': 'settled sole-Titan roster visually confirmed', 'steps': []}
try:
    route = client(['flow', BUNDLE + '/restoration-launch023.yml', '--full-screen',
                    '--output-dir', '/run/world-clock019/evidence/world-clock019/navigation023'], 120)
    receipt['steps'].append(dict(label='known-roster-restoration-route', **route))
    assert route['returncode'] == 0
    started = time.time()
    entry = subprocess.run(['docker', 'exec', CLIENT, 'python3', BUNDLE + '/in-world-entry023.py'],
                           capture_output=True, text=True, timeout=220)
    receipt['steps'].append(dict(label='immediate-in-world-entry', started_unix=started, finished_unix=time.time(),
                                returncode=entry.returncode, stdout=entry.stdout, stderr=entry.stderr))
    receipt['status'] = 'complete' if entry.returncode == 0 else 'refused_or_partial'
except Exception as error:
    receipt.update(status='failed_or_uncertain', error=repr(error))
finally:
    for arguments in (['pad', 'clear', '--all'], ['stop'], ['status']):
        try:
            value = client(arguments, 12)
            receipt['steps'].append(dict(label='closure-' + arguments[0], **value))
        except Exception as error:
            receipt['steps'].append(dict(label='closure-' + arguments[0], error=repr(error)))
    for name in (CLIENT, SERVER):
        subprocess.run(['docker', 'stop', '--timeout', '10', name], capture_output=True, text=True, timeout=15)
    states = []
    for name in (CLIENT, SERVER):
        value = json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]
        states.append(dict(container=name, status=value['State']['Status'], pid=value['State']['Pid']))
    receipt.update(finished_unix=time.time(), container_states=states, gpu_released=all(row['pid'] == 0 for row in states))
    (ROOT / 'run-result-and-closure023.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps({'status': receipt['status'], 'gpu_released': receipt['gpu_released'], 'container_states': states}))
