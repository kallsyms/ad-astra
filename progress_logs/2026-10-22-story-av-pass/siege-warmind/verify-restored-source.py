"""Actually restore the owned archive and compare every file before cleanup."""
from pathlib import Path
import gzip
import hashlib
import json
import tarfile

ROOT = Path('/tmp/d1-story-av-20261022/siege-warmind')
ASSETS = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/siege-warmind')
receipt = json.loads((ASSETS / 'source-archive-receipt.json').read_text())
archive = Path(receipt['archive'])
if hashlib.sha256(archive.read_bytes()).hexdigest() != receipt['archive_sha256']:
    raise ValueError('Archive hash differs from the frozen receipt')
expected = json.loads(gzip.decompress(Path(receipt['manifest']).read_bytes()))
restore = ROOT / 'restore-verification'
restore.mkdir(exist_ok=False)
with tarfile.open(archive, 'r:gz') as stream:
    stream.extractall(restore,filter='data')
actual = {}
for path in sorted((restore / 'source').rglob('*')):
    name = str(path.relative_to(restore / 'source'))
    if path.is_symlink():
        actual[name] = dict(type='symlink',target=str(path.readlink()))
    elif path.is_file():
        actual[name] = dict(type='file',bytes=path.stat().st_size,sha256=hashlib.sha256(path.read_bytes()).hexdigest())
if actual != expected:
    raise ValueError('Actual restored contents differ from the full source manifest')
report = dict(archive=str(archive),archive_sha256=receipt['archive_sha256'],restore_root=str(restore),
              manifest_sha256=receipt['manifest_sha256'],files_verified=len(actual),
              actual_restore_verified=True,cleanup='Source and restored duplicate retained until parent acceptance; bulk evidence/media preserved.')
(ASSETS / 'source-restore-verification.json').write_text(json.dumps(report,indent=2)+'\n')
print(json.dumps(report))
