#!/usr/bin/env python3
"""Exclusive small overlay checks on epyc2; no source-base or runtime mutation."""
from pathlib import Path
import difflib
import hashlib
import json
import os
import sqlite3
import subprocess
import time

BASE = Path('/tmp/d1-visual-semantics-20261026/helmet-check-source')
OUT = Path('/tmp/d1-visual-semantics-20261026/identity-clan-links-overlay001')
CENSUS = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/baseline-manifest.json')
SOURCE_DB = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/identity/trial-001/emblem-display001/setup/baseline-source.sqlite')
GO = Path('/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/go')


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def save(name, data):
    with (OUT / name).open('x') as stream:
        json.dump(data, stream, indent=2)
        stream.write('\n')


def base_check():
    assert digest(CENSUS) == 'a6c52112a6d1f97cce767adb287ec0b5f8e60fb0ca2d3f8be9867149290f3985'
    census = json.loads(CENSUS.read_bytes())
    assert len(census['files']) == 3489
    expected = {row['path']: row['sha256'] for row in census['files']}
    changed = [name for name, value in expected.items() if digest(BASE / name) != value]
    extra_go = [str(path.relative_to(BASE)) for path in BASE.rglob('*.go')
                if str(path.relative_to(BASE)) not in expected]
    assert not changed and not extra_go, (changed, extra_go)
    return dict(paths=len(expected), changed=changed, extra_Go=extra_go,
                manifest_sha256=digest(CENSUS), source_digest=census['source_digest'])


def db_summary(path):
    for suffix in ('-wal', '-journal'):
        sidecar = Path(str(path) + suffix)
        assert not sidecar.exists() or sidecar.stat().st_size == 0, str(sidecar)
    connection = sqlite3.connect(f'file:{path}?mode=ro&immutable=1', uri=True)
    try:
        assert connection.execute('PRAGMA quick_check').fetchone() == ('ok',)
        assert not connection.execute('PRAGMA foreign_key_check').fetchall()
        tables = [row[0] for row in connection.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name")]
        assert len(tables) == 59
        summary = {}
        for table in tables:
            quoted = '"' + table.replace('"', '""') + '"'
            rows = sorted(repr(row) for row in connection.execute('SELECT * FROM ' + quoted))
            summary[table] = dict(count=len(rows), rows_sha256=hashlib.sha256('\n'.join(rows).encode()).hexdigest())
        schema = connection.execute('SELECT type,name,tbl_name,sql FROM sqlite_master ORDER BY type,name').fetchall()
        return dict(tables=summary, schema_sha256=hashlib.sha256(repr(schema).encode()).hexdigest())
    finally:
        connection.close()


before = base_check()
save('base-before.json', before)
assert digest(SOURCE_DB) == 'e63e8f21a3e5baee7105a9b1bd6a24a1550707147ae5281ce611e91c8e3c91a9'
original = db_summary(SOURCE_DB)
db_path = OUT / 'builder-fixture.sqlite'
with db_path.open('xb') as stream:
    stream.write(SOURCE_DB.read_bytes())
os.chmod(db_path, 0o600)
assert db_summary(db_path) == original
save('fixture-before.json', dict(source=str(SOURCE_DB), source_sha256=digest(SOURCE_DB), **original))

source_path = BASE / 'v2/internal/bap/resource_lifecycle.go'
assert digest(source_path) == 'd394014588dcc152e9e6fd33f6483a92780f8f4fad31cf00999b9aadc2046ca5'
preimage = source_path.read_text()
needle = '\tdisplay := storedCharacterDisplay(state.Character, progress, state.Items)\n'
assert preimage.count(needle) == 1
replacement = ('\tlinks, err = privateIdentityClanLinks(account, state.Character, progress, state.Items, links)\n'
               '\tif err != nil {\n\t\treturn list, err\n\t}\n' + needle)
private_source = OUT / 'resource_lifecycle.go'
with private_source.open('x') as stream:
    stream.write(preimage.replace(needle, replacement))
paths = ['resource_lifecycle.go', 'visual_identity_clan.go', 'visual_identity_clan_test.go']
subprocess.run([str(GO.parent / 'gofmt'), '-w', *[str(OUT / name) for name in paths]], check=True)
overlay = {'Replace': {str(BASE / 'v2/internal/bap' / name): str(OUT / name) for name in paths}}
save('overlay.json', overlay)
delta = []
for name in paths:
    original_path = BASE / 'v2/internal/bap' / name
    old = original_path.read_text() if original_path.exists() else ''
    new = (OUT / name).read_text()
    delta.append(dict(path=str(original_path.relative_to(BASE)), baseline_sha256=digest(original_path) if old else None,
                      private_sha256=digest(OUT / name), diff=''.join(difflib.unified_diff(old.splitlines(True), new.splitlines(True), fromfile='baseline/' + name, tofile='clan/' + name))))
save('source-delta001.json', delta)

temp = OUT / 'go-tmp'
temp.mkdir()
env = dict(os.environ, GOMAXPROCS='2', GOTOOLCHAIN='local', GOCACHE='/home/nickgregory/.cache/go-build', GOTMPDIR=str(temp),
           VISUAL_CLAN_DB=str(db_path), VISUAL_CLAN_OUTPUT=str(OUT / 'actual-builder-outputs.json'))
command = [str(GO), 'test', '-p', '2', '-overlay=' + str(OUT / 'overlay.json'), './v2/internal/bap', '-run', '^TestVisualClan', '-count=1', '-timeout=120s', '-json']
started = time.monotonic()
with (OUT / 'focused001.jsonl').open('xb') as log:
    result = subprocess.run(command, cwd=BASE, env=env, stdout=log, stderr=subprocess.STDOUT)
save('focused001.json', dict(command=command, exit_code=result.returncode, seconds=time.monotonic()-started,
                            GOMAXPROCS=2, Go=str(GO), log_sha256=digest(OUT / 'focused001.jsonl')))
after = base_check()
save('base-after.json', after)
assert digest(SOURCE_DB) == 'e63e8f21a3e5baee7105a9b1bd6a24a1550707147ae5281ce611e91c8e3c91a9'
current = db_summary(db_path)
assert current == original
save('fixture-after.json', dict(source_unchanged=True, all59tables_and_schema_unchanged=True, **current))
print(json.dumps(dict(exit_code=result.returncode, base_unchanged=before == after, fixture_unchanged=current == original)))
raise SystemExit(result.returncode)
