"""Reread every member of this case's real-NAS archive against source hashes."""
import hashlib
import json
from pathlib import Path
import tarfile

DIRECTORY = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/squad-candidate-visible203/closed241')
archive_path = DIRECTORY / 'runtime241.tar.gz'
manifest_path = DIRECTORY / 'closed-source241.private.json'
manifest_bytes = manifest_path.read_bytes()
manifest = json.loads(manifest_bytes)
expected = dict(manifest['entries'])
expected['closed-source241.private.json'] = dict(
    kind='file', bytes=len(manifest_bytes), sha256=hashlib.sha256(manifest_bytes).hexdigest())
seen = set()
regular = links = 0
with tarfile.open(archive_path, 'r|gz') as archive:
    for member in archive:
        assert member.name in expected and member.name not in seen, member.name
        seen.add(member.name)
        entry = expected[member.name]
        if member.issym():
            assert entry['kind'] == 'symlink' and member.linkname == entry['target']
            links += 1
        elif member.isdir():
            assert entry['kind'] == 'directory'
        else:
            assert member.isfile() and entry['kind'] == 'file'
            digest = hashlib.sha256()
            size = 0
            stream = archive.extractfile(member)
            for chunk in iter(lambda: stream.read(1024 * 1024), b''):
                digest.update(chunk)
                size += len(chunk)
            assert size == entry['bytes'] and digest.hexdigest() == entry['sha256'], member.name
            regular += 1
assert seen == set(expected)
digest = hashlib.sha256()
with archive_path.open('rb') as stream:
    for chunk in iter(lambda: stream.read(1024 * 1024), b''):
        digest.update(chunk)
receipt = dict(
    status='real_NAS_full_member_reread_verified', archive=str(archive_path),
    bytes=archive_path.stat().st_size, sha256=digest.hexdigest(),
    members=len(seen), regular_files=regular, symlinks=links,
    source_manifest_sha256=hashlib.sha256(manifest_bytes).hexdigest(),
    omitted=manifest['omitted'], omitted_unreadable=manifest['omitted_unreadable'],
    restore_map={'persistent/': '/home/nickgregory/d1-visual-semantics-20261026/actors/squad-candidate-visible203/',
                 'ram/': '/run/user/1000/d1-crota-candidate203-252/'},
    originals_deleted=False,
)
(DIRECTORY / 'archive241.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(receipt))
