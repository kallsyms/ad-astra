#!/usr/bin/env python3
"""Immediately execute the fully prepared sequence after ordinary entry."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time
from runtime020 import ROOT, BUNDLE, environment

manifest = json.loads((BUNDLE / 'bundle-manifest029.json').read_text())
for name, digest in manifest['files'].items():
    assert hashlib.sha256((BUNDLE / name).read_bytes()).hexdigest() == digest, name

steps = (
    ('identity', 'identity-preflight021.py', ['--role', 'environment', '--output', str(ROOT / 'setup/identity-preflight023.json')], 10),
    ('ordinary-input-before', 'qualify-world023-before.py', [], 20),
    ('prepare-results', 'prepare-results028.py', [], 40),
    ('interval-block', 'world-ref-block029.py', [], 125),
    ('ordinary-input-after', 'qualify-world023-after.py', [], 20),
)
receipt = {'started_unix': time.time(), 'status': 'running', 'steps': [],
           'no_live_authoring_or_model_confirmation_between_steps': True}
try:
    for label, filename, arguments, timeout in steps:
        started = time.time()
        result = subprocess.run(['python3', str(BUNDLE / filename), *arguments],
                                env=environment(), capture_output=True, text=True, timeout=timeout)
        value = {'label': label, 'started_unix': started, 'finished_unix': time.time(),
                 'returncode': result.returncode, 'stdout': result.stdout, 'stderr': result.stderr}
        receipt['steps'].append(value)
        (ROOT / 'setup' / ('step-' + label + '023.json')).write_text(json.dumps(value, indent=2) + '\n')
        if result.returncode:
            raise RuntimeError(f'{label} refused; preserve evidence and close owned runtime')
        if label == 'interval-block':
            field = json.loads((ROOT / 'block-result028.json').read_text())
            if field['status'] != 'complete' or (field.get('interval_restored') is not True or field.get('reference_restored') is not True):
                raise RuntimeError('interval block did not completely restore the qualified100ms world')
    receipt['status'] = 'complete'
except Exception as error:
    receipt.update(status='refused_or_partial', error=repr(error))
finally:
    receipt['finished_unix'] = time.time()
    (ROOT / 'entry-result028.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps({'status': receipt['status'], 'steps': [row['label'] for row in receipt['steps']],
                  'entry_result': str(ROOT / 'entry-result028.json')}))
if receipt['status'] != 'complete':
    sys.exit(1)
