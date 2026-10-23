"""Temporarily restore hash-qualified intake producers, execute, and restore."""
import hashlib
import json
import os
import shutil
import subprocess
from pathlib import Path

ROOT = Path('/tmp/d1-story-av-20261022/restoration')
SOURCE = ROOT / 'source'
SEED = Path('/tmp/d1-story-av-seed-20261022')
FILES = [
    'v2/internal/bap/restoration_mission.go',
    'v2/internal/bap/story_effect_commands.go',
    'v2/internal/game/restoration_definition.go',
    'v2/internal/game/scripts/restoration.js',
]
PINS = json.loads((ROOT / 'intake-hashes.json').read_text())
digest = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
backup = ROOT / 'candidate-before-control-overlay'
before = {name: digest(SOURCE / name) for name in FILES}
assert all(digest(SEED / name) == PINS[name] for name in FILES)
for name in FILES:
    target = backup / name
    target.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(SOURCE / name, target)
command = ['go', 'test', '-json', './v2/internal/bap', '-run',
           'TestRestorationRetailNetworkTargetAcknowledgment|TestRestorationAVNetworkFeedbackExport', '-count=1', '-v']
try:
    for name in FILES:
        shutil.copyfile(SEED / name, SOURCE / name)
    intake = {name: digest(SOURCE / name) for name in FILES}
    env = dict(os.environ, GOCACHE='/home/nickgregory/.cache/go-build',
               GOTMPDIR=str(ROOT / 'go-tmp'), GOMAXPROCS='4')
    with (ROOT / 'final-intake-producer-control.jsonl').open('w') as out, (ROOT / 'final-intake-producer-control.stderr').open('w') as err:
        result = subprocess.run(command, cwd=SOURCE, env=env, stdout=out, stderr=err)
finally:
    for name in FILES:
        shutil.copyfile(backup / name, SOURCE / name)
after = {name: digest(SOURCE / name) for name in FILES}
assert before == after
(ROOT / 'final-intake-producer-control-receipt.json').write_text(json.dumps({
    'control': 'Exact intake producer overlay, not an entire historical repository tree',
    'command': command, 'expected_exit_code': 1, 'actual_exit_code': result.returncode,
    'candidate_before': before, 'intake_during': intake, 'candidate_restored': after,
    'shared_role_lookup_note': 'New role-qualified publication helper remains in both trees; it does not alter original premature producer policy.'
}, indent=2) + '\n')
assert result.returncode == 1
