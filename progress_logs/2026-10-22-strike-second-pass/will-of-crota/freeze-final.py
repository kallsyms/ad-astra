#!/usr/bin/env python3
"""Preserve and actually restore the exact tested tree; cleanup stays root-owned."""
import difflib
import gzip
import hashlib
import json
from pathlib import Path
import tarfile

source=Path('/tmp/d1-strike-second-pass-20261022/will-of-crota/source')
base=Path('/tmp/d1-story-av-20261022/integration-final/source')
out=Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/will-of-crota')
owned=['v2/internal/bap/will_of_crota.go','v2/internal/bap/will_of_crota_recovery.go','v2/internal/bap/will_of_crota_second_pass_test.go',
       'v2/internal/bap/will_of_crota_checkpoint_test.go','v2/internal/bap/will_of_crota_audio_presentation_test.go',
       'v2/internal/game/will_of_crota_definition.go','v2/internal/game/scripts/will_of_crota.js']
shared=['v2/internal/bap/strike_presentation.go','v2/internal/bap/testdata/strike-presentation-source.json','v2/internal/bap/strike_presentation_test.go','v2/internal/bap/story_generation.go']
files=sorted(p for p in source.rglob('*') if p.is_file())
hashes={str(p.relative_to(source)):dict(sha256=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size) for p in files}
(out/'final-source-hashes.json').write_text(json.dumps(dict(owned={p:hashes[p] for p in owned},approved_shared={p:hashes[p] for p in shared}),indent=2)+'\n')
delta=''.join(''.join(difflib.unified_diff((base/p).read_text().splitlines(True) if (base/p).exists() else [],(source/p).read_text().splitlines(True),fromfile='a/'+p,tofile='b/'+p)) for p in owned)
(out/'owned-delta.patch').write_text(delta)
archive=out/'final-tested-source.tar.gz'
if archive.exists():
    raise ValueError('refusing to overwrite a historical final snapshot')
with tarfile.open(archive,'w:gz',compresslevel=1) as bundle:
    for path in files:
        bundle.add(path,arcname=str(path.relative_to(source)),recursive=False)
verified={}
with tarfile.open(archive,'r:gz') as bundle:
    for member in bundle:
        if member.isfile():
            payload=bundle.extractfile(member).read()
            verified[member.name]=dict(sha256=hashlib.sha256(payload).hexdigest(),bytes=len(payload))
if verified!=hashes:
    raise RuntimeError('archive readback differs from tested tree')
restore=out/'restored-tested-source'
if restore.exists():
    raise ValueError('refusing to overwrite an existing restore')
restore.mkdir()
with tarfile.open(archive,'r:gz') as bundle:
    bundle.extractall(restore,filter='data')
restored={str(p.relative_to(restore)):dict(sha256=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size) for p in restore.rglob('*') if p.is_file()}
if restored!=hashes:
    raise RuntimeError('actual restored files differ from tested tree')
current={str(p.relative_to(source)):dict(sha256=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size) for p in source.rglob('*') if p.is_file()}
if current!=hashes:
    raise RuntimeError('tested tree changed during archive/restore')
with gzip.open(out/'final-tested-source-manifest.json.gz','wt') as handle:
    json.dump(dict(source=str(source),base=str(base),file_count=len(hashes),files=hashes),handle,indent=2)
receipt=dict(archive=str(archive),sha256=hashlib.sha256(archive.read_bytes()).hexdigest(),bytes=archive.stat().st_size,file_count=len(hashes),
             restored_source=str(restore),verification='All regular files hashed in tested source, tar readback, actual extracted tree and final unchanged source; every manifest entry matches.',
             source_manifest='final-tested-source-manifest.json.gz',production_binary_sha256=hashlib.sha256((out/'d1-v2-server-final').read_bytes()).hexdigest(),cleanup='Not performed; root acceptance and cleanup authority pending.')
(out/'final-snapshot-receipt.json').write_text(json.dumps(receipt,indent=2)+'\n')
print(json.dumps(receipt),flush=True)
