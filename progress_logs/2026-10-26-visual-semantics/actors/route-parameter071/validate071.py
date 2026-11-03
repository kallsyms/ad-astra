#!/usr/bin/env python3
"""Sequential bounded checks of the frozen private route071 source."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

ROOT = Path('/tmp/d1-route-parameter071')
SOURCE = ROOT / 'source071b'
EVIDENCE = ROOT / 'evidence'
STATICCHECK = '/home/nickgregory/.cache/go-build/75/754ae9c0a4a235b017a64858b0294b30854c885ff23f739c7a1a57f619c90a6c-d/staticcheck'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    manifest = json.loads((EVIDENCE / 'source071b.json').read_text())
    for row in manifest['files']:
        path = SOURCE / row['path']
        if sha(path) != row['sha256'] or path.stat().st_size != row['bytes']:
            raise RuntimeError('frozen source changed: ' + row['path'])
    (ROOT / 'bin').mkdir(exist_ok=True)
    env = dict(os.environ, GOMAXPROCS='2', GOFLAGS='', CGO_ENABLED='0')
    steps = [
        ('focused071b', ['go', 'test', '-p', '2', '-count=1', '-json', './v2/internal/bap', '-run', '^(TestRoute071|TestVisualProbe)'], {}),
        ('race071b', ['go', 'test', '-race', '-p', '2', '-count=1', '-json', './v2/internal/bap', '-run', '^TestRoute071(WholeWriterAndMatchedFreshAllocations|ExpiredQueueWritesNothing|ExpiredCreateQueueWritesNothing)$'], {'CGO_ENABLED': '1'}),
        ('staticcheck071b', [STATICCHECK, './v2/internal/bap'], {}),
        ('build071b', ['go', 'build', '-p', '2', '-o', str(ROOT / 'bin/d1-v2-server071'), './v2/cmd/d1-v2-server'], {}),
    ]
    receipt = []
    for name, argv, overrides in steps:
        log = EVIDENCE / (name + '.jsonl' if name.startswith(('focused', 'race')) else name + '.log')
        started = time.time()
        with log.open('xb') as stream:
            code = subprocess.run(argv, cwd=SOURCE, env=dict(env, **overrides), stdout=stream, stderr=subprocess.STDOUT).returncode
        receipt.append(dict(step=name, argv=argv, env_overrides=overrides, started_unix=started,
                            finished_unix=time.time(), exit_code=code, log=str(log), sha256=sha(log)))
        (EVIDENCE / 'sequence071b.json').write_text(json.dumps(receipt, indent=2) + '\n')
        print(json.dumps(receipt[-1]), flush=True)
        if code:
            return code
    for row in manifest['files']:
        if sha(SOURCE / row['path']) != row['sha256']:
            raise RuntimeError('source changed during checks: ' + row['path'])
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
