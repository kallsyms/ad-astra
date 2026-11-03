"""Run the finite actual-input qualifier on one explicitly leased CPU pair."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

ROOT = Path('/dev/shm/d1-solo-wipe109')


def main():
    source = ROOT / 'source109c'
    manifest = ROOT / 'source109c.json'
    source_sha = hashlib.sha256(manifest.read_bytes()).hexdigest()
    assert source_sha == '70ebf07775c12177cde909610c651f7dd2a512d4ca3f60d5b57c1ddbfb159fd8'
    for row in json.loads(manifest.read_text())['files']:
        assert hashlib.sha256((source / row['path']).read_bytes()).hexdigest() == row['sha256'], row['path']
    env = os.environ.copy()
    env.update(GOTOOLCHAIN='go1.26.3', GOMAXPROCS='2',
               GOCACHE='/dev/shm/d1-dread-target098b/go-cache', GOMODCACHE='/home/nickgregory/go/pkg/mod',
               TMPDIR=str(ROOT / 'tmp'), GOTMPDIR=str(ROOT / 'go-tmp'),
               F37_FIXTURE_DB='/tmp/d1-f37-walker111/arrived111.sqlite',
               F37_CALLER_OUTPUT=str(ROOT / 'evidence/caller109c'),
               SOLO109_ACTUAL_INPUT=str(ROOT / 'input/actual-primary-C06-109.json'),
               SOLO109_OUTPUT=str(ROOT / 'evidence/proof109c'))
    runs = [
        ('focused109c', ['test', '-p', '2', '-count=1', './v2/internal/bap', '-run',
                         '^(TestSolo109ActualStartupRetarget|TestSolo109ReadyProjectionGuards|TestF37ExactServingBindingModes|TestF37ColdReferenceRejectsTravelAndForeignContext)$', '-v']),
        ('race109c', ['test', '-race', '-p', '2', '-count=1', './v2/internal/bap', '-run',
                      '^(TestSolo109ActualStartupRetarget|TestSolo109ReadyProjectionGuards)$', '-v']),
    ]
    for name, arguments in runs:
        argv = ['taskset', '-c', '30,31', '/usr/local/go/bin/go', *arguments]
        start = time.monotonic()
        with (ROOT / 'evidence' / f'{name}.log').open('w') as output:
            process = subprocess.run(argv, cwd=source, env=env, stdout=output, stderr=subprocess.STDOUT)
        result = {'argv': argv, 'returncode': process.returncode, 'seconds': time.monotonic() - start,
                  'source_manifest_sha256': source_sha, 'GOCACHE': env['GOCACHE'],
                  'GOTMPDIR': env['GOTMPDIR'], 'TMPDIR': env['TMPDIR'], 'GOMAXPROCS': '2',
                  'source_worktree': 'RAM', 'native': False, 'serving_build': False}
        (ROOT / 'evidence' / f'{name}.json').write_text(json.dumps(result, indent=2) + '\n')
        print(name, process.returncode, round(result['seconds'], 3), flush=True)
        print((ROOT / 'evidence' / f'{name}.log').read_text()[-10000:], flush=True)
        if process.returncode:
            raise SystemExit(process.returncode)


if __name__ == '__main__':
    main()
