#!/usr/bin/env python3
"""Preserve a tested consumer successor separately from its accepted predecessor."""
import difflib,gzip,hashlib,json,re,sys,tarfile
from pathlib import Path

kind=sys.argv[1]
if kind not in ['nexus','will-of-crota']:raise ValueError('unowned consumer')
source=Path('/tmp/d1-strike-second-pass-20261022')/kind/'source'
out=Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets')/kind/'passive-integration'
accepted=out.parent/'restored-tested-source'
relative=Path('progress_logs/2026-10-22-strike-second-pass')/kind/'passive-integration'
pins=json.loads((source/relative/'shared-overlay-pins.json').read_text())
validation=json.loads((out/'validation.json').read_text())
for path,digest in pins.items():
    if hashlib.sha256((source/path).read_bytes()).hexdigest()!=digest:raise RuntimeError('shared overlay differs '+path)
if (source/'v2/internal/bap/authored_strike_actor_availability_test.go').exists():raise RuntimeError('dependent Dust BAP fixture was imported')
for path,pin in validation['owned_source_pins'].items():
    if hashlib.sha256((source/path).read_bytes()).hexdigest()!=pin['sha256']:raise RuntimeError('tested owned source changed '+path)
(out/'source-pins.json').write_text(json.dumps(dict(owned=validation['owned_source_pins'],shared_overlay=pins,
    retained_admission_sha256=hashlib.sha256((source/'v2/internal/bap/story_generation.go').read_bytes()).hexdigest()),indent=2)+'\n')
delta=''.join(''.join(difflib.unified_diff((accepted/path).read_text().splitlines(True) if (accepted/path).exists() else [],
    (source/path).read_text().splitlines(True),fromfile='accepted/'+path,tofile='successor/'+path)) for path in validation['owned_source_pins'])
(out/'owned-successor-delta.patch').write_text(delta)
lines=(out/'candidate-checks.log').read_text().splitlines()
names=[re.search(r'^--- PASS: ([^( ]+)',line).group(1) for line in lines if line.startswith('--- PASS: ')]
summary=dict(top_level_passes=len(names),mission_passes=sum(('Nexus' if kind=='nexus' else 'Will') in x for x in names),
    tests=names,failures=[line for line in lines if '--- FAIL:' in line],accepted_owner_control_returncode=1,
    accepted_owner_control_command=['go','test','./v2/internal/bap','-run','^Test'+('Nexus' if kind=='nexus' else 'Will')+'PassiveAvailability','-count=1','-v'])
(out/'test-summary.json').write_text(json.dumps(summary,indent=2)+'\n')
outputs=[]
for line in lines:
    marker=('NEXUS' if kind=='nexus' else 'WILL')+'_PASSIVE_WRITER '
    if marker in line:outputs.append(json.loads(line.split(marker,1)[1]))
with gzip.open(out/'writer-output.json.gz','wt') as handle:json.dump(outputs,handle,indent=2)
for log in out.glob('*.log'):
    if log.stat().st_size>20000:(out/(log.name+'.gz')).write_bytes(gzip.compress(log.read_bytes(),mtime=0))
files=sorted(p for p in source.rglob('*') if p.is_file())
hashes={str(p.relative_to(source)):dict(sha256=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size) for p in files}
archive=out/'final-tested-source.tar.gz'
if archive.exists():raise RuntimeError('refusing to overwrite successor history')
with tarfile.open(archive,'w:gz',compresslevel=1) as bundle:
    for path in files:bundle.add(path,arcname=str(path.relative_to(source)),recursive=False)
readback={}
with tarfile.open(archive,'r:gz') as bundle:
    for member in bundle:
        if member.isfile():
            data=bundle.extractfile(member).read()
            readback[member.name]=dict(sha256=hashlib.sha256(data).hexdigest(),bytes=len(data))
if readback!=hashes:raise RuntimeError('archive readback differs')
restore=out/'restored-tested-source'
if restore.exists():raise RuntimeError('refusing to overwrite successor restore')
restore.mkdir()
with tarfile.open(archive,'r:gz') as bundle:bundle.extractall(restore,filter='data')
def current(root):return {str(p.relative_to(root)):dict(sha256=hashlib.sha256(p.read_bytes()).hexdigest(),bytes=p.stat().st_size) for p in root.rglob('*') if p.is_file()}
if current(restore)!=hashes or current(source)!=hashes:raise RuntimeError('actual restore or retained source differs')
with gzip.open(out/'final-tested-source-manifest.json.gz','wt') as handle:json.dump(dict(file_count=len(hashes),files=hashes),handle,indent=2)
receipt=dict(archive=str(archive),sha256=hashlib.sha256(archive.read_bytes()).hexdigest(),bytes=archive.stat().st_size,file_count=len(hashes),
    restored_source=str(restore),verification='All files match source, tar readback, actual extraction, and final unchanged retained source.',cleanup='No cleanup performed; root owns acceptance/cleanup.')
(out/'snapshot-receipt.json').write_text(json.dumps(receipt,indent=2)+'\n')
print(json.dumps(receipt),flush=True)
