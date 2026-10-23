#!/usr/bin/env python3
"""Execute exclusive-source controls; restore exact final bytes after every trial."""
import hashlib
import json
import os
from pathlib import Path
import subprocess

source = Path('/tmp/d1-strike-second-pass-20261022/nexus/source')
base = Path('/tmp/d1-story-av-20261022/integration-final/source')
out = Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/nexus')
env = dict(os.environ, GOMAXPROCS='2', GOTMPDIR='/tmp/d1-strike-second-pass-20261022/nexus/go-tmp', GOCACHE='/home/nickgregory/.cache/go-build')
paths = ['v2/internal/bap/story_generation.go', 'v2/internal/game/scripts/nexus.js', 'v2/internal/bap/nexus_recovery.go']
final = {path: (source / path).read_bytes() for path in paths}
results = []

def trial(label, path, candidate, command):
    target = source / path
    try:
        target.write_bytes(candidate)
        with (out / f'{label}.log').open('wb') as log:
            result = subprocess.run(command, cwd=source, env=env, stdout=log, stderr=subprocess.STDOUT)
        row = dict(label=label, path=path, mutation_sha256=hashlib.sha256(candidate).hexdigest(), command=command, returncode=result.returncode, expected_returncode=1, log=f'{label}.log')
        results.append(row)
        print(json.dumps(row), flush=True)
    finally:
        target.write_bytes(final[path])
        if hashlib.sha256(target.read_bytes()).digest() != hashlib.sha256(final[path]).digest():
            raise RuntimeError('candidate restore failed')

trial('old-readmission-order-control', paths[0], (base / paths[0]).read_bytes(),
      ['go', 'test', './v2/internal/bap', '-run', '^TestNexusRequiredActorRecoveryWaitsForActualC03Started$', '-count=1', '-v'])
trial('old-nexus-policy-control', paths[1], (base / paths[1]).read_bytes(),
      ['go', 'test', './v2/internal/bap', './v2/internal/game', '-run', 'TestNexusMusicEarnedStagesAndLifecycleThroughSelectedWriter|TestNexusRequiredActorObserverRecoveryPreservesSurvivors|TestNexusRequiresItsThreeServitorsAndSixArenaGuards', '-count=1', '-v'])
mutation = final[paths[2]].replace(b' && *published.Generation == generation', b'')
if mutation == final[paths[2]]:
    raise RuntimeError('published-only control did not mutate the intended predicate')
trial('unpublished-ack-control', paths[2], mutation,
      ['go', 'test', './v2/internal/bap', '-run', '^TestNexusRequiredActorRecoveryRetainsFailedWriteAndRejectsObsoleteIntent$', '-count=1', '-v'])
with (out / 'production-build-final.log').open('wb') as log:
    build = subprocess.run(['go', 'build', '-o', str(out / 'd1-v2-server-final'), './v2/cmd/d1-v2-server'], cwd=source, env=env, stdout=log, stderr=subprocess.STDOUT)
receipt = dict(controls=results, restored_candidate_hashes={p:hashlib.sha256((source/p).read_bytes()).hexdigest() for p in paths}, production_build_returncode=build.returncode)
(out / 'controls-receipt.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(receipt), flush=True)
if any(r['returncode'] != 1 for r in results) or build.returncode:
    raise SystemExit(1)
