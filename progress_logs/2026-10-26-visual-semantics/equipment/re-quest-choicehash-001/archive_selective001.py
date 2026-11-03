"""Copy only closed ChoiceHash originals and compact receipts to a new NAS capsule."""

import hashlib
import json
import shlex
import subprocess
from pathlib import Path


BASE = Path(__file__).resolve().parent
REMOTE_ROOT = "/home/nickgregory/d1-visual-semantics-20261026/equipment/quest-choicehash001"
ARCHIVE = "/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/trial-032/quest-choicehash001"

SOURCE = r'''
import hashlib, io, json, sys, tarfile
from pathlib import Path
root = Path(ROOT)
names = [
    'runtime002/evidence/server/traces/decrypted_bap.jsonl',
    'runtime002/server/before-choice.sqlite', 'runtime002/server/final.sqlite',
    'preparation/prepared.sqlite', 'runtime002/evidence/closure001.json',
    'runtime002/evidence/acquisition-observation001.json',
    'runtime002/evidence/client/acquire-input001.jsonl',
]
names += ['runtime002/evidence/client/' + name for name in [
    '017-Banshee-dialog.png', '018-hover-current.png',
    '019-Marshal-qualified.png', '020-before-acquire.png',
    '021-after-acquire-0.png', '022-after-acquire-1.png',
    '023-after-acquire-settled.png',
]]
names += [str(p.relative_to(root)) for p in sorted(
    (root / 'runtime002/evidence/preflight/native-admission001').iterdir())]
files = []
for name in names:
    p = root / name
    assert p.is_file() and not p.is_symlink(), name
    files.append({'path': name, 'bytes': p.stat().st_size,
                  'sha256': hashlib.sha256(p.read_bytes()).hexdigest()})
manifest = json.dumps({'source_host': 'a7950x', 'source_root': str(root),
    'scope': 'Closed selected originals only; excludes credentials, caches and binaries.',
    'files': files}, indent=2).encode() + b'\n'
with tarfile.open(fileobj=sys.stdout.buffer, mode='w|') as tar:
    for row in files:
        tar.add(root / row['path'], arcname=row['path'], recursive=False)
    info = tarfile.TarInfo('originals-manifest.json')
    info.size = len(manifest)
    tar.addfile(info, io.BytesIO(manifest))
'''.replace('ROOT', repr(REMOTE_ROOT))

SINK = r'''
import hashlib, json, sys, tarfile
from pathlib import Path
root = Path(ARCHIVE)
root.mkdir(parents=True, exist_ok=False)
with tarfile.open(fileobj=sys.stdin.buffer, mode='r|') as tar:
    for entry in tar:
        assert entry.isfile() and not Path(entry.name).is_absolute()
        assert '..' not in Path(entry.name).parts
        p = root / entry.name
        p.parent.mkdir(parents=True, exist_ok=True)
        data = tar.extractfile(entry).read()
        with p.open('xb') as out:
            out.write(data)
manifest = root / 'originals-manifest.json'
rows = json.loads(manifest.read_text())['files']
for row in rows:
    p = root / row['path']
    assert p.stat().st_size == row['bytes']
    assert hashlib.sha256(p.read_bytes()).hexdigest() == row['sha256']
print(json.dumps({'archive_host': 'a3950x', 'archive_root': str(root),
    'manifest': 'originals-manifest.json',
    'manifest_sha256': hashlib.sha256(manifest.read_bytes()).hexdigest(),
    'files_verified': len(rows), 'bytes': sum(r['bytes'] for r in rows),
    'source_originals_unchanged': True}))
'''.replace('ARCHIVE', repr(ARCHIVE))

source = subprocess.Popen(
    ['ssh', 'a7950x', 'python3 -c ' + shlex.quote(SOURCE)],
    stdout=subprocess.PIPE, stderr=subprocess.PIPE,
)
sink = subprocess.run(
    ['ssh', 'a3950x', 'python3 -c ' + shlex.quote(SINK)],
    stdin=source.stdout, capture_output=True, check=False,
)
source.stdout.close()
source_error = source.stderr.read().decode()
source_status = source.wait()
assert source_status == 0, source_error
assert sink.returncode == 0, sink.stderr.decode()
receipt = json.loads(sink.stdout)
receipt['archive_script_sha256'] = hashlib.sha256(Path(__file__).read_bytes()).hexdigest()
(BASE / 'archive-verification001.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(receipt))
