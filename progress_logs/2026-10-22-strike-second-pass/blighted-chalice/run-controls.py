#!/usr/bin/env python3
"""Isolated harmful-policy controls, with exact byte restoration."""
import hashlib
import json
import os
from pathlib import Path
import subprocess

source = Path('/tmp/d1-strike-second-pass-20261022/blighted-chalice/source')
out = Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/blighted-chalice')
env = dict(os.environ, GOMAXPROCS='2', GOTMPDIR='/tmp/d1-strike-second-pass-20261022/blighted-chalice/go-tmp', GOCACHE='/home/nickgregory/.cache/go-build')
script = 'v2/internal/game/scripts/blighted_chalice.js'
projector = 'v2/internal/bap/blighted_chalice_effects.go'
controls = [
    ('removed-script-proposal-guard', script,
     '        if (ctx.state.interrupted && ctx.state.checkpointTarget) return;\n', '',
     '^TestBlightedChaliceSecondPassCancellationBeforeOutboxDrainDoesNotClose$',
     'cancellable proposal released actual F11 handle'),
    ('old-unprepared-projector', projector,
     '\t\t\tif _, pending := snapshot["checkpointTarget"].(map[string]any); snapshot["interrupted"] == true && pending {\n\t\t\t\treturn nil, nil\n\t\t\t}\n', '',
     '^TestBlightedChaliceSecondPassPendingProposalRetainsEarlierUnpreparedChoice$',
     'wrong actual F11 music publication'),
    ('removed-committed-close', script,
     '        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;\n        music(0);\n',
     '        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;\n',
     '^(TestBlightedChaliceSecondPassCommittedRetryClosesBeforeReselect|TestBlightedChaliceRequiresEarnedDepositsAndBoundBossDeath)$',
     'committed retry lacked actual F11 close before reselect'),
]
results = []
for name, relative, old, new, pattern, expected in controls:
    path = source / relative
    original = path.read_bytes()
    assert original.count(old.encode()) == 1, name
    changed = original.replace(old.encode(), new.encode())
    command = ['go', 'test', './v2/internal/bap', './v2/internal/game', '-run', pattern, '-count=1', '-v']
    try:
        path.write_bytes(changed)
        process = subprocess.run(command, cwd=source, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        (out / (name + '.log')).write_bytes(process.stdout)
        assert process.returncode != 0 and expected.encode() in process.stdout, process.stdout.decode(errors='replace')
        results.append({'name': name, 'source': relative, 'candidate_sha256': hashlib.sha256(original).hexdigest(),
                        'control_sha256': hashlib.sha256(changed).hexdigest(), 'command': command, 'exit_code': process.returncode,
                        'expected': expected, 'result': 'expected invariant failure'})
    finally:
        path.write_bytes(original)
        assert path.read_bytes() == original
    print(name, 'expected failure; exact candidate restored', flush=True)
(out / 'controls.json').write_text(json.dumps({'format_version': 1, 'controls': results, 'restoration': 'Exact bytes restored in finally after each isolated mutation; restored suite and plain build run separately'}, indent=2) + '\n')
