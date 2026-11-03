#!/usr/bin/env python3
"""Stage one private Count adapter from the pinned source archive; no native run."""
import hashlib
import json
from pathlib import Path
import subprocess
import tarfile

BASE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure')
ROOT = Path('/tmp/d1-visual-semantics-20261026/presentation-objective-count-source')
STAGE = Path('/tmp/d1-visual-semantics-20261026/presentation-objective-count-stage001')
OUT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/P09-count-preparation001')
GO = Path('/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin')

def sha(data):
    return hashlib.sha256(data).hexdigest()

assert not ROOT.exists() and not OUT.exists(), 'exclusive fresh source/evidence required'
archive = BASE / 'source-snapshot.tar'
manifest_bytes = (BASE / 'baseline-manifest.json').read_bytes()
assert sha(archive.read_bytes()) == '71bf5c665205439c8e6a76f5f939e146a218753a1150ad28ec2ddf7d28d885c5'
assert sha(manifest_bytes) == 'a6c52112a6d1f97cce767adb287ec0b5f8e60fb0ca2d3f8be9867149290f3985'
manifest = json.loads(manifest_bytes)
assert manifest['source_digest'] == 'c3faedefcc58f0a0f5ae0cef5f372ff08af4d67a7598bc02b76adf0d3bbd1659'
expected = {r['path']: r for r in manifest['files']}
assert len(expected) == 3489
ROOT.mkdir(parents=True)
OUT.mkdir(parents=True)
with tarfile.open(archive) as stream:
    members = {m.name.removeprefix('./'): m for m in stream.getmembers()}
    for name, record in expected.items():
        member = members[name]
        assert member.isfile() and not member.issym() and not member.islnk()
        assert not Path(name).is_absolute() and '..' not in Path(name).parts
        data = stream.extractfile(member).read()
        assert len(data) == record['bytes'] and sha(data) == record['sha256'], name
        dest = ROOT / name
        dest.parent.mkdir(parents=True, exist_ok=True)
        with dest.open('xb') as output:
            output.write(data)
        dest.chmod(member.mode & 0o777)
assert set(str(p.relative_to(ROOT)) for p in ROOT.rglob('*') if p.is_file()) == set(expected)
(OUT / 'pristine-manifest.json').write_bytes(manifest_bytes)
for name, digest in {
    'visual_semantics_probe.py': '3b12221171d75ac63d1bb74cf204d47ac34e23e9440be85e316922426beb5a71',
    'visual_semantics_probe.go.tmpl': 'b1d3689ca5100a993a5c4a62202ad72f68a972e7962de2873e23d8a0cd340a43',
    'visual_semantics_probe_test.go.tmpl': '525013f365f6b180d5e371007ac04d92bb17617317df933f1784eda92428d89d',
}.items():
    assert sha((STAGE / name).read_bytes()) == digest
import os
env = dict(os.environ, PATH=str(GO) + ':' + os.environ['PATH'])
subprocess.run(['python3', str(STAGE / 'visual_semantics_probe.py'), '--source-root', str(ROOT),
                '--source-digest', manifest['source_digest'],
                '--request-path', '/run/server/visual-probe-objective-count/request.json',
                '--receipt-path', '/run/server/visual-probe-objective-count/receipts.jsonl',
                '--manifest', str(OUT / 'common-install001.json')], env=env, check=True)
fixture = ROOT / 'v2/internal/bap/visual_semantics_probe_fixture.go'
original = fixture.read_text()
text = original.replace('type visualProbeFixture struct {',
                        'type visualProbeFixture struct {\n ObjectiveCounts map[string]*visualCountBaseline', 1)
anchor = '\tif request.Scope == "main" {'
assert text.count(anchor) == 1
text = text.replace(anchor, '\tif request.Domain == visualCountDomain {\n return fixture.applyObjectiveCount(request)\n }\n' + anchor, 1)
fixture.write_text(text)
for source, dest in [('P09-count-paired-helper001.go.txt', 'visual_objective_count.go'),
                     ('P09-count-paired-tests001.go.txt', 'visual_objective_count_test.go')]:
    (ROOT / 'v2/internal/bap' / dest).write_bytes((STAGE / source).read_bytes())
subprocess.run([str(GO / 'gofmt'), '-w', str(fixture), str(ROOT / 'v2/internal/bap/visual_objective_count.go'),
                str(ROOT / 'v2/internal/bap/visual_objective_count_test.go')], check=True)
# The only ordinary-source change is the common installer's NewRegistry hook.
subprocess.run(['diff', '-u', '--label', 'common-before.go', '--label', 'count-entry.go',
                '/dev/stdin', str(fixture)], input=original.encode(), stdout=(OUT / 'entry001.diff').open('wb'), check=False)
files = []
for path in sorted(ROOT.rglob('*')):
    if path.is_file():
        data = path.read_bytes()
        files.append({'path': str(path.relative_to(ROOT)), 'bytes': len(data), 'sha256': sha(data)})
changed = [r for r in files if r['path'] not in expected or r['sha256'] != expected[r['path']]['sha256']]
assert {r['path'] for r in changed} == {
 'v2/internal/bap/server.go', 'v2/internal/bap/visual_semantics_probe_fixture.go',
 'v2/internal/bap/visual_semantics_probe_fixture_test.go', 'v2/internal/bap/visual_objective_count.go',
 'v2/internal/bap/visual_objective_count_test.go'}
(OUT / 'source-before001.json').write_text(json.dumps({'files': files, 'changed_from_pristine': changed}, indent=2) + '\n')
print(json.dumps({'source_root': str(ROOT), 'evidence_root': str(OUT), 'files': len(files), 'changed': changed}))
