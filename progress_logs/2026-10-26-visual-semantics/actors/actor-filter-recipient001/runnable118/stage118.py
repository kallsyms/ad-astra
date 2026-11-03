#!/usr/bin/env python3
"""EPYC-only private Actor157 adapter over exact pure normal566."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import time

BASE = Path('/tmp/d1-public-profile-icons566/source566')
MANIFEST = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/identity/public-profile-icons566/evidence/source566.json')
ROOT = Path('/dev/shm/d1-actor-reference118')
SOURCE = ROOT / 'source'
NAS = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/actors/actor-filter-recipient001/runnable118')


def pin(path):
    data = path.read_bytes()
    return dict(bytes=len(data), sha256=hashlib.sha256(data).hexdigest())


def main():
    inputs = Path(__file__).resolve().parent
    assert pin(MANIFEST)['sha256'] == 'e42087403e637daeb56d9a8308fe21064df183f20f84b2171dbf1ba22e55663d'
    original = json.loads(MANIFEST.read_text())
    assert not SOURCE.exists() and not NAS.exists()
    SOURCE.mkdir(parents=True)
    NAS.mkdir(parents=True)
    for entry in original['files']:
        old, new = BASE / entry['path'], SOURCE / entry['path']
        assert pin(old) == {name: entry[name] for name in ('bytes', 'sha256')}, entry['path']
        new.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(old, new)
    provenance = {name: pin(inputs / name) for name in (
        'visual_semantics_probe.py', 'visual_semantics_probe.go.tmpl',
        'visual_semantics_probe_test.go.tmpl', 'private_actor118.go.txt', 'private_actor118_test.go.txt')}
    source_digest = hashlib.sha256(json.dumps(provenance, sort_keys=True).encode()).hexdigest()
    subprocess.run(['python3', str(inputs / 'visual_semantics_probe.py'), '--source-root', str(SOURCE),
                    '--source-digest', source_digest, '--request-path', '/run/probe118/request.json',
                    '--receipt-path', '/run/probe118/receipt.jsonl', '--manifest', str(NAS / 'template118.json')],
                   check=True, stdout=(NAS / 'render118.stdout').open('x'))
    package = SOURCE / 'v2/internal/bap'
    fixture = package / 'visual_semantics_probe_fixture.go'
    text = fixture.read_text()
    anchor = '\tcommand := storySensorCommand{Role: 1, Registry: request.Registry, Name: request.SensorName, Family: request.Family}\n'
    assert text.count(anchor) == 1
    hook = ('\tif request.Domain == actor118Domain {\n'
            '\t\treturn fixture.applyActor118Locked(request, activity, session, core, contextRecord)\n\t}\n')
    fixture.write_text(text.replace(anchor, hook + anchor))
    for old, new in (('private_actor118.go.txt', 'visual_actor118.go'),
                     ('private_actor118_test.go.txt', 'visual_actor118_test.go')):
        shutil.copy2(inputs / old, package / new)
    changed = ['v2/internal/bap/' + name for name in (
        'server.go', 'visual_semantics_probe_fixture.go', 'visual_semantics_probe_fixture_test.go',
        'visual_actor118.go', 'visual_actor118_test.go')]
    subprocess.run(['gofmt', '-w', *changed], cwd=SOURCE, check=True)
    files = [dict(path=str(path.relative_to(SOURCE)), **pin(path))
             for path in sorted(SOURCE.rglob('*')) if path.is_file()]
    before = {entry['path']: entry for entry in original['files']}
    actual_delta = [entry['path'] for entry in files if before.get(entry['path']) != entry]
    assert sorted(actual_delta) == sorted(changed) and len(files) == len(before) + 4
    source_manifest = NAS / 'source118.json'
    source_manifest.write_text(json.dumps(dict(source=str(SOURCE), base_manifest=str(MANIFEST),
        base_manifest_pin=pin(MANIFEST), source_digest=source_digest, input_pins=provenance,
        files=files, exact_delta=actual_delta, method='Physical private RAM copy; pure base never mutated',
        scope='Only typed Actor37/null reference in Council F33:61. F2/F24/full player/lifetime held. No effect or pixel claim.'), indent=2) + '\n')
    (ROOT / 'tmp').mkdir()
    os.sched_setaffinity(0, {28, 29})
    for name in ('gocache', 'xdg-cache', 'staticcheck-cache'):
        (ROOT / name).mkdir()
    env = dict(os.environ, GOMAXPROCS='2', GOFLAGS='-p=2', TMPDIR=str(ROOT / 'tmp'),
               GOCACHE=str(ROOT / 'gocache'), XDG_CACHE_HOME=str(ROOT / 'xdg-cache'),
               STATICCHECK_CACHE=str(ROOT / 'staticcheck-cache'))
    jobs = [
        ('focused', ['go', 'test', '-json', './v2/internal/bap', '-run', '^TestActor118', '-count=1']),
        ('race', ['go', 'test', '-json', '-race', './v2/internal/bap', '-run', '^TestActor118', '-count=1']),
        ('staticcheck', ['go', 'run', 'honnef.co/go/tools/cmd/staticcheck@v0.8.1', './...']),
        ('build', ['go', 'build', '-o', str(NAS / 'server118'), './v2/cmd/d1-v2-server']),
    ]
    for label, argv in jobs:
        started = time.time()
        log = NAS / (label + '118.log')
        with log.open('x') as stream:
            result = subprocess.run(argv, cwd=SOURCE, env=env, stdout=stream, stderr=subprocess.STDOUT)
        receipt = dict(argv=argv, exit_code=result.returncode, start=started, end=time.time(),
                       affinity=[28, 29], source_manifest=pin(source_manifest), log=pin(log))
        (NAS / (label + '118.json')).write_text(json.dumps(receipt, indent=2) + '\n')
        print(label, result.returncode, flush=True)
        if result.returncode:
            return result.returncode
    for entry in files:
        assert pin(SOURCE / entry['path']) == {name: entry[name] for name in ('bytes', 'sha256')}
    assert all(pin(BASE / entry['path']) == {name: entry[name] for name in ('bytes', 'sha256')}
               for entry in original['files'])
    (NAS / 'binary118.json').write_text(json.dumps(pin(NAS / 'server118'), indent=2) + '\n')
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
