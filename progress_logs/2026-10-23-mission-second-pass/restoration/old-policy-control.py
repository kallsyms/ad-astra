"""Reproduce the bounded old-policy control under a coordinator build lease.

Run on a3950x. The two source files are restored even when the test fails.
This never changes an original capture, expected output or audio oracle.
"""
from pathlib import Path
import hashlib
import os
import subprocess

SOURCE = Path('/tmp/d1-mission-second-pass-20261023/restoration/source')
BASELINE = Path('/tmp/d1-strike-second-pass-20261022/integration-final/source')
PATHS = ['v2/internal/game/scripts/restoration.js',
         'v2/internal/bap/story_effect_commands.go']
saved = {name: (SOURCE / name).read_bytes() for name in PATHS}
try:
    for name in PATHS:
        (SOURCE / name).write_bytes((BASELINE / name).read_bytes())
    environment = dict(os.environ, GOCACHE='/home/nickgregory/.cache/go-build',
                       GOTMPDIR=str(SOURCE.parent / 'go-tmp'), GOMAXPROCS='2')
    with (SOURCE.parent / 'old-policy-context-tests.jsonl').open('w') as output:
        with (SOURCE.parent / 'old-policy-context-tests.stderr').open('w') as errors:
            result = subprocess.run([
                'go', 'test', '-json', './v2/internal/bap', '-run',
                '^TestRestoration(SecondPassOriginalContext|MusicOriginalRiksisClearPrecedesSupportingCompletion)$',
                '-count=1'], cwd=SOURCE, env=environment, stdout=output, stderr=errors)
    print('old-policy exit', result.returncode)
finally:
    for name, data in saved.items():
        (SOURCE / name).write_bytes(data)
assert all(hashlib.sha256((SOURCE / name).read_bytes()).digest() ==
           hashlib.sha256(data).digest() for name, data in saved.items())
