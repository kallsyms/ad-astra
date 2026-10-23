"""Run bounded mutations only in the owned remote Dust source, restore exactly."""
from pathlib import Path
import hashlib
import json
import os
import subprocess

source = Path('/tmp/d1-strike-second-pass-20261022/dust-palace/source')
assets = Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/dust-palace')
script = source / 'v2/internal/game/scripts/dust_palace.js'
original = script.read_bytes()
sha = hashlib.sha256(original).hexdigest()
env = dict(os.environ, GOMAXPROCS='2', GOCACHE='/home/nickgregory/.cache/go-build',
           GOTMPDIR='/tmp/d1-strike-second-pass-20261022/dust-palace/go-tmp')
controls = [
    ('old-recovery-policy', b'function recoverUnavailableFlayers() {',
     b'function recoverUnavailableFlayers() { return;',
     '^TestDustPalaceSecondPassRequiredFlayerRecoveryActualIngress$'),
    ('music-omission', b'var musicEnabled = !configuredPolicy &&',
     b'var musicEnabled = false && !configuredPolicy &&',
     '^TestDustPalaceMusic(FullMissionRuntime|RegisteredLifecycleAndWriter)$'),
]
receipts = []
for name, needle, replacement, tests in controls:
    assert original.count(needle) == 1
    receipt = dict(name=name, original_sha256=sha, test_expression=tests)
    try:
        script.write_bytes(original.replace(needle, replacement))
        receipt['mutated_sha256'] = hashlib.sha256(script.read_bytes()).hexdigest()
        with (assets / (name + '.jsonl')).open('wb') as output:
            result = subprocess.run(['go', 'test', './v2/internal/bap', '-run', tests,
                                     '-count=1', '-json'], cwd=source, env=env,
                                    stdout=output, stderr=subprocess.STDOUT, check=False)
        receipt['exit_code'] = result.returncode
    finally:
        script.write_bytes(original)
        receipt['restored_sha256'] = hashlib.sha256(script.read_bytes()).hexdigest()
        assert receipt['restored_sha256'] == sha
        receipts.append(receipt)
        (assets / 'controls.json').write_text(json.dumps(receipts, indent=2) + '\n')
    assert result.returncode != 0, name + ' failed to discriminate'
print(json.dumps(receipts, indent=2))
