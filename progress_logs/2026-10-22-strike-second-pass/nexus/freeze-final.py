#!/usr/bin/env python3
import gzip
import hashlib
import json
from pathlib import Path
import tarfile

source = Path('/tmp/d1-strike-second-pass-20261022/nexus/source')
out = Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/nexus')
archive = out / 'final-tested-source.tar.gz'
files = sorted(path for path in source.rglob('*') if path.is_file())
hashes = {str(path.relative_to(source)): dict(sha256=hashlib.sha256(path.read_bytes()).hexdigest(), bytes=path.stat().st_size) for path in files}
with tarfile.open(archive, 'w:gz', compresslevel=1) as bundle:
    for path in files:
        bundle.add(path, arcname=str(path.relative_to(source)), recursive=False)
verified = {}
with tarfile.open(archive, 'r:gz') as bundle:
    for member in bundle:
        if member.isfile():
            payload = bundle.extractfile(member).read()
            verified[member.name] = dict(sha256=hashlib.sha256(payload).hexdigest(), bytes=len(payload))
if verified != hashes:
    raise RuntimeError('source archive verification differs from frozen tested tree')
for path in files:
    if hashlib.sha256(path.read_bytes()).hexdigest() != hashes[str(path.relative_to(source))]['sha256']:
        raise RuntimeError('source mutated during archive')
manifest = dict(source=str(source), base='/tmp/d1-story-av-20261022/integration-final/source', file_count=len(hashes), files=hashes)
with gzip.open(out / 'final-tested-source-manifest.json.gz', 'wt') as handle:
    json.dump(manifest, handle, indent=2)
receipt = dict(archive=str(archive), sha256=hashlib.sha256(archive.read_bytes()).hexdigest(), bytes=archive.stat().st_size, file_count=len(hashes), verification='Every archived regular file matches source before/after; complete tar readback verified.', source_manifest='final-tested-source-manifest.json.gz', production_binary_sha256=hashlib.sha256((out/'d1-v2-server-final').read_bytes()).hexdigest())
(out / 'final-snapshot-receipt.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(receipt), flush=True)
