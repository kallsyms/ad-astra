#!/usr/bin/env python3
"""EPYC-only exact pure566 clone and bounded private109 validation job."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import time

BASE = Path('/tmp/d1-public-profile-icons566/source566')
BASE_MANIFEST = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/identity/public-profile-icons566/evidence/source566.json')
ROOT = Path('/tmp/d1-device-channels110')
SOURCE = ROOT / 'source'


def pin(path):
    data = path.read_bytes()
    return dict(bytes=len(data), sha256=hashlib.sha256(data).hexdigest())


def atomic(path, data):
    temporary = path.with_name(path.name + '.private110')
    temporary.write_bytes(data)
    os.replace(temporary, path)


def main():
    assert pin(BASE_MANIFEST)['sha256'] == 'e42087403e637daeb56d9a8308fe21064df183f20f84b2171dbf1ba22e55663d'
    assert not SOURCE.exists()
    shutil.copytree(BASE, SOURCE, copy_function=os.link, symlinks=True)
    overlay = Path(__file__).parent / 'source'
    changes = []
    for path in sorted(overlay.glob('*.go.txt')):
        target = SOURCE / 'v2/internal/bap' / path.name.removesuffix('.txt')
        assert not target.exists()
        atomic(target, path.read_bytes())
        changes.append(str(target.relative_to(SOURCE)))
    path = SOURCE / 'v2/internal/bap/server.go'
    before = path.read_bytes()
    needle = b'func NewRegistry() *Registry {\n\treturn &Registry{\n\t\tsessions:  make(map[string]*Session),\n\t\tstartedAt: time.Now(),\n\t}\n}'
    replacement = b'func NewRegistry() *Registry {\n\tregistry := &Registry{\n\t\tsessions: make(map[string]*Session),\n\t\tstartedAt: time.Now(),\n\t}\n\tstartVisualSemanticsProbe(registry)\n\treturn registry\n}'
    assert before.count(needle) == 1
    atomic(path, before.replace(needle, replacement))
    changes.append(str(path.relative_to(SOURCE)))
    subprocess.run(['gofmt', '-w', *changes], cwd=SOURCE, check=True)
    files = {str(path.relative_to(SOURCE)): pin(path) for path in sorted(SOURCE.rglob('*')) if path.is_file()}
    (ROOT / 'source110.json').write_text(json.dumps(dict(base_manifest=str(BASE_MANIFEST), base_manifest_pin=pin(BASE_MANIFEST),
        method='hardlink pure566 then atomically replace only private additions and NewRegistry hook; no base inode mutated',
        changed=changes, files=files), indent=2) + '\n')
    env = dict(os.environ, GOMAXPROCS='2', GOFLAGS='-p=2',
        DEVICE_CHANNELS_FIXTURE_DB='/tmp/d1-actor-f4-immediate001/prepared004.sqlite')
    os.sched_setaffinity(0, {4, 5})
    checks = [('focused', ['go','test','-json','./v2/internal/bap','-run','^TestDeviceChannels','-count=1']),
              ('race', ['go','test','-json','-race','./v2/internal/bap','-run','^TestDeviceChannels','-count=1']),
              ('staticcheck', ['go','run','honnef.co/go/tools/cmd/staticcheck@v0.8.1','./...']),
              ('build', ['go','build','-o',str(ROOT/'server110'),'./v2/cmd/d1-v2-server'])]
    for label, argv in checks:
        first = time.time()
        with (ROOT/(label+'110.log')).open('x') as stream:
            result = subprocess.run(argv,cwd=SOURCE,env=env,stdout=stream,stderr=subprocess.STDOUT)
        receipt = dict(argv=argv,exit_code=result.returncode,start_unix=first,end_unix=time.time(),
                       source_manifest=pin(ROOT/'source110.json'),log=pin(ROOT/(label+'110.log')),affinity=[4,5])
        (ROOT/(label+'110.json')).write_text(json.dumps(receipt,indent=2)+'\n')
        print(label,result.returncode,flush=True)
        if result.returncode: return result.returncode
    assert all(pin(SOURCE/path) == expected for path, expected in files.items())
    assert before == (BASE/'v2/internal/bap/server.go').read_bytes()
    (ROOT/'binary110.json').write_text(json.dumps(pin(ROOT/'server110'),indent=2)+'\n')
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
