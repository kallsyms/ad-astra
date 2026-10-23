#!/usr/bin/env python3
"""Seal and content-verify only this strike's final tested source."""
import difflib
import hashlib
import json
from pathlib import Path
import tarfile

source = Path('/tmp/d1-strike-second-pass-20261022/blighted-chalice/source')
base = Path('/tmp/d1-story-av-20261022/integration-final/source')
out = Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/blighted-chalice')

def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def manifest(root):
    return {str(path.relative_to(root)): sha(path) for path in sorted(root.rglob('*')) if path.is_file()}

files = manifest(source)
base_files = manifest(base)
changed = {name: digest for name, digest in files.items() if base_files.get(name) != digest}
removed = sorted(set(base_files) - set(files))
expected = {'v2/internal/game/scripts/blighted_chalice.js', 'v2/internal/bap/blighted_chalice_effects.go',
            'v2/internal/bap/blighted_chalice_music_test.go', 'v2/internal/bap/blighted_chalice_second_pass_test.go'}
assert set(changed) == expected, changed
assert not removed, removed
manifest_path = out / 'final-source-manifest.json'
manifest_path.write_text(json.dumps(files, indent=2) + '\n')
patch = []
for name in sorted(changed):
    old = (base / name).read_text().splitlines(keepends=True) if name in base_files else []
    new = (source / name).read_text().splitlines(keepends=True)
    patch.extend(difflib.unified_diff(old, new, fromfile='a/' + name if old else '/dev/null', tofile='b/' + name))
(out / 'owned-intake-to-final.patch').write_text(''.join(patch))
archive = out / 'final-tested-source.tar.gz'
with tarfile.open(archive, 'w:gz') as stream:
    stream.add(source, arcname='source')
restored_hashes = {}
with tarfile.open(archive, 'r:gz') as stream:
    for entry in stream:
        if entry.isfile():
            name = str(Path(entry.name).relative_to('source'))
            restored_hashes[name] = hashlib.sha256(stream.extractfile(entry).read()).hexdigest()
assert restored_hashes == files, 'Archive content did not match exact tested files'
receipt = {'format_version': 1, 'source': str(source), 'frozen_base': str(base),
           'changed': changed, 'removed': removed, 'file_count': len(files),
           'full_manifest': str(manifest_path), 'manifest_sha256': sha(manifest_path),
           'archive': str(archive), 'archive_sha256': sha(archive), 'archive_bytes': archive.stat().st_size,
           'archive_verification': 'Every archived regular file was read and SHA256-compared against the full tested-source manifest; exact equality',
           'production_binary': str(out / 'd1-v2-server'), 'production_binary_sha256': sha(out / 'd1-v2-server'),
           'scope': 'Frozen integration-final plus exactly four owned files; production files identical to plain build; permanent tests include passing queued-output controls; reused temporary audio driver removed before restored suite/build'}
(out / 'source-receipt.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(receipt, indent=2))
