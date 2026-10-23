"""Remove the earned presentation output only in scratch, then restore bytes."""
import hashlib
import json
import os
import subprocess
from pathlib import Path

ROOT = Path('/tmp/d1-story-av-20261022/restoration')
source = ROOT / 'source'
path = source / 'v2/internal/bap/restoration_presentation.go'
original = path.read_bytes()
start = original.index(b'func restorationNetworkAcknowledgedCommands() []storySensorCommand {')
replacement = original[:start] + b'func restorationNetworkAcknowledgedCommands() []storySensorCommand { return nil }\n'
command = ['go', 'test', '-json', './v2/internal/bap', '-run',
           'TestRestorationRetailNetworkTargetAcknowledgment|TestRestorationAVNetworkFeedbackExport', '-count=1', '-v']
try:
    path.write_bytes(replacement)
    env = dict(os.environ, GOCACHE='/home/nickgregory/.cache/go-build',
               GOTMPDIR=str(ROOT / 'go-tmp'), GOMAXPROCS='4')
    with (ROOT / 'final-presentation-removed-control.jsonl').open('w') as out, (ROOT / 'final-presentation-removed-control.stderr').open('w') as err:
        result = subprocess.run(command, cwd=source, env=env, stdout=out, stderr=err)
finally:
    path.write_bytes(original)
assert path.read_bytes() == original
(ROOT / 'final-presentation-removed-control-receipt.json').write_text(json.dumps({
    'command': command, 'expected_exit_code': 1, 'actual_exit_code': result.returncode,
    'candidate_sha256': hashlib.sha256(original).hexdigest(),
    'control_sha256': hashlib.sha256(replacement).hexdigest(),
    'restored_sha256': hashlib.sha256(path.read_bytes()).hexdigest(),
    'scope': 'Removal of the acknowledged presentation effect in isolated source only; immutable fixture and assertions unchanged.'
}, indent=2) + '\n')
assert result.returncode == 1
