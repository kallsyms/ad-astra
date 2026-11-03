#!/usr/bin/env python3
"""Preserve the zero-field-action attempt, retaining the same warm owned pair."""
import json
from pathlib import Path
import shutil
import subprocess
import time

BASE = Path('/home/nickgregory/d1-visual-semantics-20261026/environment-interval023')
ROOT = BASE / 'world-clock019/evidence/world-clock019'
CLIENT = 'd1-env-interval023-client'
SERVER = 'd1-env-interval023-server'
closed = ROOT.with_name('world-clock025-caller.closed')
assert not closed.exists()
for name in (CLIENT, SERVER):
    state = json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]['State']
    assert not state['Running'] and state['Pid'] == 0
entry = json.loads((ROOT / 'entry-result023.json').read_text())
assert [row['label'] for row in entry['steps']] == ['identity', 'ordinary-input-before', 'prepare-results', 'interval-block']
assert not (ROOT / 'block-result023.json').exists()
assert not any(p.name in {'capture.json','control100.json','b200.json','a2100.json','c50.json','a3100.json','restore.json'} for p in (ROOT/'requests').iterdir())
ROOT.rename(closed)
ROOT.mkdir()
shutil.copytree(closed / 'bundle', ROOT / 'bundle')
for name in ('setup', 'requests', 'native019', 'originals', 'movie', 'server'):
    (ROOT / name).mkdir()
shutil.copy2(closed / 'setup/nvidia-stage023.json', ROOT / 'setup/nvidia-stage023.json')
pulse = BASE / 'world-clock019/pulse020'
assert not pulse.with_name('pulse025.closed').exists()
pulse.rename(pulse.with_name('pulse025.closed'))
pulse.mkdir()
receipt = dict(time_unix=time.time(), prior_attempt=str(closed), field_actions=0,
               same_owned_containers_profile_and_cache=True,
               caller_correction='Rename local recorder_load so the module loader remains callable',
               navigation_only_refusal_preserves_client=True)
(ROOT / 'setup/caller-retry026.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(receipt))
