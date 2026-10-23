"""Archive the closed owned source and verify every regular file/symlink."""
import gzip
import hashlib
import json
import tarfile
from pathlib import Path

ROOT = Path('/tmp/d1-story-av-20261022/speaker')
SOURCE = ROOT / 'source'
OUT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/speaker')


def digest(path):
    h = hashlib.sha256()
    with path.open('rb') as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b''):
            h.update(block)
    return h.hexdigest()


manifest = {}
for path in sorted(SOURCE.rglob('*')):
    relative = str(path.relative_to(SOURCE))
    if path.is_symlink():
        manifest[relative] = {'type': 'symlink', 'target': str(path.readlink())}
    elif path.is_file():
        manifest[relative] = {'type': 'file', 'bytes': path.stat().st_size, 'sha256': digest(path)}
pins = {row['path']: row for row in json.loads((OUT / 'durable/source-hashes.json').read_text())['files']}
assert all(manifest[name]['sha256'] == value['sha256'] for name, value in pins.items())
archive = OUT / 'source-candidate-final-v2-20261022.tar.gz'
if archive.exists():
    raise ValueError('Final archive already exists; do not overwrite a closed receipt.')
with tarfile.open(archive, 'w:gz', compresslevel=3) as tar:
    tar.add(SOURCE, arcname='source', recursive=True)
verified = {}
with tarfile.open(archive, 'r:gz') as tar:
    for member in tar:
        relative = str(Path(member.name).relative_to('source'))
        if member.issym():
            verified[relative] = {'type': 'symlink', 'target': member.linkname}
        elif member.isfile():
            h = hashlib.sha256()
            stream = tar.extractfile(member)
            for block in iter(lambda: stream.read(1024 * 1024), b''):
                h.update(block)
            verified[relative] = {'type': 'file', 'bytes': member.size, 'sha256': h.hexdigest()}
assert manifest == verified
manifest_path = OUT / 'source-manifest-final-v2.json.gz'
manifest_path.write_bytes(gzip.compress((json.dumps(manifest, indent=2) + '\n').encode(), mtime=0))
receipt = {'source': str(SOURCE), 'immutable_seed': '/tmp/d1-story-av-20261022/integration-25/source',
           'archive': str(archive), 'archive_sha256': digest(archive), 'archive_bytes': archive.stat().st_size,
           'manifest': str(manifest_path), 'manifest_sha256': digest(manifest_path),
           'regular_files': sum(row['type'] == 'file' for row in manifest.values()),
           'symlinks': sum(row['type'] == 'symlink' for row in manifest.values()),
           'all_files_and_symlink_targets_verified': True, 'owned_source_hashes': pins,
           'runtime': 'Speaker permanent focused writer test and unchanged generic film lifecycle; no environment output flag or separate simulator.',
           'cleanup': 'Source retained pending parent acceptance; only future verified regenerable scratch removal is authorized.'}
(OUT / 'source-archive-receipt-v2.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps({key: value for key, value in receipt.items() if key != 'owned_source_hashes'}))
