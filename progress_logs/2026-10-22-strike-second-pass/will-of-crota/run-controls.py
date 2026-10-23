#!/usr/bin/env python3
"""Exclusive Will candidate controls; always restore exact frozen candidate bytes."""
import hashlib
import json
import os
from pathlib import Path
import subprocess

source = Path('/tmp/d1-strike-second-pass-20261022/will-of-crota/source')
out = Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/will-of-crota')
env = dict(os.environ, GOMAXPROCS='2', GOTMPDIR='/tmp/d1-strike-second-pass-20261022/will-of-crota/go-tmp', GOCACHE='/home/nickgregory/.cache/go-build')
paths = ['v2/internal/bap/will_of_crota.go', 'v2/internal/bap/will_of_crota_recovery.go', 'v2/internal/game/scripts/will_of_crota.js']
final = {path: (source/path).read_bytes() for path in paths}
results = []

def trial(label, path, candidate, regex):
    if candidate == final[path]:
        raise ValueError('control did not mutate intended source')
    target = source/path
    command = ['go', 'test', './v2/internal/bap', '-run', regex, '-count=1', '-v']
    try:
        target.write_bytes(candidate)
        with (out/f'{label}.log').open('wb') as log:
            result = subprocess.run(command, cwd=source, env=env, stdout=log, stderr=subprocess.STDOUT)
        row = dict(label=label, path=path, mutation_sha256=hashlib.sha256(candidate).hexdigest(), command=command,
                   returncode=result.returncode, expected_returncode=1, log=f'{label}.log')
        results.append(row)
        print(json.dumps(row), flush=True)
    finally:
        target.write_bytes(final[path])
        if target.read_bytes() != final[path]:
            raise RuntimeError('candidate restore failed')

old = final[paths[0]]
start = old.index(b'\tif interrupted {\n', old.index(b'func willOfCrotaMusicState'))
end = old.index(b'\tif state["completed"]', start)
old = old[:start] + old[end:]
trial('modern-stop-old-policy-control', paths[0], old, '^TestWillSecondPassModernProposalAndQueuedProjectionRetainMusic$')
trial('actor-recovery-omission-control', paths[2], final[paths[2]].replace(b'        recoverUnavailableFinalActor();\n', b''), '^TestWillSecondPassRequiredFinalActorObserverTwins$')
trial('published-ack-guard-control', paths[1], final[paths[1]].replace(b' && *published.Generation == generation', b''), '^TestWillSecondPassFinalRecoveryFrozenAndPublishedProof$')
trial('retry-stop-omission-control', paths[2], final[paths[2]].replace(b'        ctx.emit("encounter.activate", {id:"music-stop"});\n', b''), '^TestWillSecondPassModernSameCueRetryStartsNewOccurrence$')
omit = final[paths[2]].replace(b'            present("fallen-warning");\n', b'')
trial('warning-omission-control', paths[2], omit, '^TestWillSecondPassOutdoorWarningEarnedOnceWriter$|^TestWillAudioFullScriptSourceEvidence$')
misorder = omit.replace(b'            present("arrival");', b'            present("arrival");\n            present("fallen-warning");')
trial('warning-misorder-control', paths[2], misorder, '^TestWillSecondPassOutdoorWarningEarnedOnceWriter$')
receipt = dict(controls=results, restored_candidate_hashes={p:hashlib.sha256((source/p).read_bytes()).hexdigest() for p in paths})
(out/'controls-receipt.json').write_text(json.dumps(receipt, indent=2)+'\n')
print(json.dumps(receipt), flush=True)
if any(row['returncode'] != 1 for row in results):
    raise SystemExit(1)
