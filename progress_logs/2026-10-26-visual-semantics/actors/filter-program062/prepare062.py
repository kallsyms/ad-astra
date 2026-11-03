#!/usr/bin/env python3
"""Materialize the finite filter062 overlay over the frozen, fixed pure024 tree."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    inputs = Path(__file__).resolve().parent
    root = Path('/tmp/d1-filter-program062')
    source = root / 'source062'
    base = Path('/tmp/d1-crota-entrance-death024/source024')
    base_manifest = base.parent / 'evidence/source024.json'
    expected = 'd757a16760b85320764ff28a42f2e1938223fddebc37b0039b3b58dd0be4163f'
    if sha(base_manifest) != expected or source.exists():
        raise RuntimeError('base manifest differs or private destination already exists')
    original = json.loads(base_manifest.read_text())
    source.mkdir(parents=True)
    for entry in original['files']:
        old, new = base / entry['path'], source / entry['path']
        if old.stat().st_size != entry['bytes'] or sha(old) != entry['sha256']:
            raise RuntimeError('physical base input changed: ' + entry['path'])
        new.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(old, new)
    for name in ('testdata', 'captures', 'progress_logs'):
        path = base / name
        expected_target = Path(original['external_fixture_root']) / name
        if not path.is_symlink() or path.readlink() != expected_target:
            raise RuntimeError('external fixture link changed: ' + name)
        (source / name).symlink_to(expected_target, target_is_directory=True)
    provenance = dict(base_manifest_sha256=sha(base_manifest),
                      inputs={name: sha(inputs / name) for name in (
                          'visual_semantics_probe.py', 'visual_semantics_probe.go.tmpl',
                          'visual_semantics_probe_test.go.tmpl',
                          'private-filter062.go.txt', 'private-filter062-test.go.txt')})
    digest = hashlib.sha256(json.dumps(provenance, sort_keys=True).encode()).hexdigest()
    root.joinpath('evidence').mkdir()
    subprocess.run(['python3', str(inputs / 'visual_semantics_probe.py'), '--source-root', str(source),
                    '--source-digest', digest, '--request-path', '/run/probe062/request.json',
                    '--receipt-path', '/run/probe062/receipt.jsonl',
                    '--manifest', str(root / 'evidence/template062.json')], check=True)
    package = source / 'v2/internal/bap'
    fixture = package / 'visual_semantics_probe_fixture.go'
    text = fixture.read_text()
    anchor = '\tcommand := storySensorCommand{Role: 1, Registry: request.Registry, Name: request.SensorName, Family: request.Family}\n'
    if text.count(anchor) != 1:
        raise RuntimeError('canonical activity insertion point changed')
    hook = ('\tif request.Domain == filter062Domain {\n'
            '\t\treturn fixture.applyFilter062Locked(request, activity, session, core, contextRecord)\n'
            '\t}\n')
    fixture.write_text(text.replace(anchor, hook + anchor))
    for old, new in [('private-filter062.go.txt', 'visual_filter062.go'),
                     ('private-filter062-test.go.txt', 'visual_filter062_test.go')]:
        shutil.copy2(inputs / old, package / new)
    subprocess.run(['gofmt', '-w', str(fixture), str(package / 'visual_filter062.go'),
                    str(package / 'visual_filter062_test.go')], check=True)
    before = {entry['path']: entry for entry in original['files']}
    changed = []
    files = []
    for path in sorted(source.rglob('*')):
        if not path.is_file() or path.is_symlink():
            continue
        name = str(path.relative_to(source))
        entry = dict(path=name, bytes=path.stat().st_size, sha256=sha(path))
        files.append(entry)
        if entry != before.get(name):
            changed.append(name)
    expected_delta = ['v2/internal/bap/server.go', 'v2/internal/bap/visual_filter062.go',
                      'v2/internal/bap/visual_filter062_test.go',
                      'v2/internal/bap/visual_semantics_probe_fixture.go',
                      'v2/internal/bap/visual_semantics_probe_fixture_test.go']
    if sorted(changed) != expected_delta or len(files) != len(before) + 4:
        raise RuntimeError('unexpected source delta: ' + repr(changed))
    manifest = dict(source=str(source), provenance=provenance, source_digest=digest,
                    base_manifest=str(base_manifest), file_count=len(files), files=files,
                    exact_delta=changed, external_fixture_root=original['external_fixture_root'],
                    fixture='root218 synthetic typed checkpoint1; no earned progression claim',
                    scope='exact Player/Volume-only private F33 adapter; no production edit')
    output = root / 'evidence/source062.json'
    output.write_text(json.dumps(manifest, indent=2) + '\n')
    print(json.dumps(dict(source=str(source), manifest=str(output), sha256=sha(output), delta=changed)))


if __name__ == '__main__':
    main()
