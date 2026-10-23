#!/usr/bin/env python3
"""Bounded registered-runtime/actual-writer queued projection discriminator."""
import hashlib
import json
import os
from pathlib import Path
import subprocess

source = Path('/tmp/d1-strike-second-pass-20261022/undying-mind/source')
out = Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/undying-mind')
path = source / 'v2/internal/bap/undying_mind.go'
original = path.read_bytes()
guard = b'\tif _, pending := state["checkpointTarget"].(map[string]any); state["interrupted"] == true && pending {\n\t\treturn nil\n\t}\n'
assert original.count(guard) == 1
command = ['go', 'test', './v2/internal/bap', '-run', '^TestUndyingMindSecondPassPendingProposalPreservesQueuedProjection$', '-count=1', '-v']
env = dict(os.environ, GOMAXPROCS='2', GOTMPDIR='/tmp/d1-strike-second-pass-20261022/undying-mind/go-tmp', GOCACHE='/home/nickgregory/.cache/go-build')
results = []

def run(name):
    result = subprocess.run(command, cwd=source, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    (out / (name + '.log')).write_bytes(result.stdout)
    results.append({'name': name, 'command': command, 'exit_code': result.returncode,
                    'source_sha256': hashlib.sha256(path.read_bytes()).hexdigest(),
                    'test_sha256': hashlib.sha256((source / 'v2/internal/bap/undying_mind_second_pass_test.go').read_bytes()).hexdigest()})
    return result

try:
    result = run('queued-candidate')
    assert result.returncode == 0, result.stdout.decode(errors='replace')
    path.write_bytes(original.replace(guard, b''))
    result = run('queued-old-projection')
    assert result.returncode != 0 and b'actual writer changed ascent during cancellable proposal' in result.stdout, result.stdout.decode(errors='replace')
finally:
    path.write_bytes(original)
    assert path.read_bytes() == original
result = run('queued-restored')
assert result.returncode == 0, result.stdout.decode(errors='replace')
(out / 'queued-control.json').write_text(json.dumps({'format_version': 1, 'results': results, 'restoration': 'Exact bytes restored in finally; restored registered-runtime/actual-writer test passed'}, indent=2) + '\n')
for row in results:
    print(row['name'], 'exit', row['exit_code'])
