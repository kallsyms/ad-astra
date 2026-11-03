#!/usr/bin/env python3
"""Start the frozen block after visually confirmed Restoration entry; close ownership."""
import json
from pathlib import Path
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment-world-ref028/world-clock019/evidence/world-clock019')
CLIENT = 'd1-env-world-ref028-client'
SERVER = 'd1-env-world-ref028-server'
BUNDLE = '/run/world-clock019/evidence/world-clock019/bundle'
receipt = dict(started_unix=time.time(), navigation_completed_separately=True,
               expected_start='Restoration visibly loaded; native Current56 remains required')
try:
    result = subprocess.run(['docker', 'exec', CLIENT, 'python3', BUNDLE + '/in-world-entry028.py'],
                            capture_output=True, text=True, timeout=220)
    receipt.update(status='complete' if result.returncode == 0 else 'refused_or_partial',
                   returncode=result.returncode, stdout=result.stdout, stderr=result.stderr)
except Exception as error:
    receipt.update(status='failed_or_uncertain', error=repr(error))
finally:
    receipt['closure'] = []
    for arguments in (['pad', 'clear', '--all'], ['stop'], ['status']):
        try:
            result = subprocess.run(['docker', 'exec', CLIENT, 'python3', BUNDLE + '/control020.py', *arguments],
                                    capture_output=True, text=True, timeout=15)
            receipt['closure'].append(dict(arguments=arguments, returncode=result.returncode,
                                           stdout=result.stdout, stderr=result.stderr))
        except Exception as error:
            receipt['closure'].append(dict(arguments=arguments, error=repr(error)))
    for name in (CLIENT, SERVER):
        subprocess.run(['docker', 'stop', '--timeout', '10', name], capture_output=True, timeout=15)
    states = []
    for name in (CLIENT, SERVER):
        value = json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]['State']
        states.append(dict(container=name, status=value['Status'], pid=value['Pid']))
    receipt.update(finished_unix=time.time(), container_states=states,
                   gpu_released=all(row['pid'] == 0 for row in states))
    (ROOT / 'run-result-and-closure028.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps({key: receipt[key] for key in ('status', 'gpu_released', 'container_states')}))
