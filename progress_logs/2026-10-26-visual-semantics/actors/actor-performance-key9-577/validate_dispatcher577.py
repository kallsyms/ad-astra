#!/usr/bin/env python3
"""Sequential bounded checks of the frozen private key9 task source."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

ROOT = Path('/tmp/d1-performance577d')
SOURCE = ROOT / 'source577'
EVIDENCE = ROOT / 'evidence'
OUTPUT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/actors/actor-performance-key9-577/final577d')
STATICCHECK = '/home/nickgregory/.cache/go-build/75/754ae9c0a4a235b017a64858b0294b30854c885ff23f739c7a1a57f619c90a6c-d/staticcheck'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    manifest = json.loads((EVIDENCE / 'source577.json').read_text())
    for row in manifest['files']:
        path = SOURCE / row['path']
        if sha(path) != row['sha256'] or path.stat().st_size != row['bytes']:
            raise RuntimeError('frozen source changed: ' + row['path'])
    (OUTPUT / 'bin').mkdir(parents=True, exist_ok=True)
    (OUTPUT / 'tmp').mkdir(exist_ok=True)
    env = dict(os.environ, GOMAXPROCS='2', GOFLAGS='', CGO_ENABLED='0',
               GOCACHE='/dev/shm/d1-cooperative-patrol126/go-cache',
               GOTMPDIR=str(OUTPUT / 'tmp'), TMPDIR=str(OUTPUT / 'tmp'))
    env.update(D1_PERFORMANCE577_BEFORE='/tmp/d1-performance577/fixture/before577.sqlite',
               D1_PERFORMANCE577_WORKING=str(OUTPUT / 'canary-race577d.sqlite'),
               D1_PERFORMANCE577_OUTPUT=str(EVIDENCE / 'deployment-race577d.json'))
    steps = [
        ('dispatcher-race577d', ['taskset', '-c', '30,31', 'go', 'test', '-race', '-p', '2', '-count=1', '-json',
                      './v2/internal/bap', '-run', '^TestPerformance577DeploymentBootstrapAndAdmission$', '-timeout=180s'], {'CGO_ENABLED': '1'}),
        ('build577d', ['taskset', '-c', '30,31', 'go', 'build', '-p', '2', '-o',
                       str(OUTPUT / 'bin/d1-v2-server577'), './v2/cmd/d1-v2-server'], {}),
    ]
    receipt = []
    for name, argv, overrides in steps:
        log = EVIDENCE / (name + '.jsonl' if ('race' in name) else name + '.log')
        started = time.time()
        with log.open('xb') as stream:
            code = subprocess.run(argv, cwd=SOURCE, env=dict(env, **overrides), stdout=stream, stderr=subprocess.STDOUT).returncode
        receipt.append(dict(step=name, argv=argv, env_overrides=overrides, started_unix=started,
                            finished_unix=time.time(), exit_code=code, log=str(log), sha256=sha(log)))
        (EVIDENCE / 'execution577d.json').write_text(json.dumps(receipt, indent=2) + '\n')
        print(json.dumps(receipt[-1]), flush=True)
        if code:
            return code
    for row in manifest['files']:
        if sha(SOURCE / row['path']) != row['sha256']:
            raise RuntimeError('source changed during checks: ' + row['path'])
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
