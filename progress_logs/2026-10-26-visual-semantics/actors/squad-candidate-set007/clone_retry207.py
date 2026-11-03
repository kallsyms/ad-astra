"""Clone only the archived, stopped owned Candidate142 warm profile."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import time

OLD = Path('/run/user/1000/d1-crota-candidate142-252')
NEW = Path('/run/user/1000/d1-crota-candidate203-252')
ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/squad-candidate-visible203')
EXCLUDED = {'RPCS3.log', 'RPCS3.log.gz', 'tty.log', '__pycache__', '.lock'}

def snapshot(root):
    rows = []
    for path in sorted(root.rglob('*')):
        if any(part in EXCLUDED for part in path.relative_to(root).parts):
            continue
        if path.is_symlink():
            raise RuntimeError('source symlink outside this private clone contract')
        if path.is_file():
            rows.append(dict(path=path.relative_to(root).as_posix(), bytes=path.stat().st_size,
                             sha256=hashlib.sha256(path.read_bytes()).hexdigest()))
    return rows

for name in ['d1-actors-crota-candidate142-client', 'd1-actors-crota-candidate142-server']:
    state = json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]['State']
    if state['Running'] or state['Pid']:
        raise RuntimeError('original runtime is not closed')
archive = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/squad-candidate-visible142/closed201/archive201.json')
if json.loads(archive.read_text())['status'] != 'real_NAS_full_member_reread_verified':
    raise RuntimeError('closed originals must already have verified archive')
for identifier in subprocess.check_output(['docker', 'ps', '-q'], text=True).split():
    for mount in json.loads(subprocess.check_output(['docker', 'inspect', identifier]))[0]['Mounts']:
        source = Path(mount['Source'])
        if mount['RW'] and (source == OLD or source in OLD.parents or OLD in source.parents):
            raise RuntimeError('another live writer overlaps the owned donor')
NEW.mkdir(exist_ok=False)
(ROOT / 'evidence').mkdir(parents=True, exist_ok=False)
receipts = {}
for name in ['client', 'cache', 'tools', 'observers', 'native']:
    before = snapshot(OLD / name)
    shutil.copytree(OLD / name, NEW / name, ignore=lambda _path, names: set(names) & EXCLUDED)
    after, copied = snapshot(OLD / name), snapshot(NEW / name)
    if before != after or before != copied:
        raise RuntimeError('source-before/source-after/copy mismatch: ' + name)
    receipts[name] = dict(files=len(before), bytes=sum(row['bytes'] for row in before), records=before)
for name in ['bin', 'observations', 'traces']:
    (NEW / name).mkdir()
receipt = dict(status='private_warm_clone_verified', time=time.time(), original=str(OLD), clone=str(NEW),
               original_archive=str(archive), members=receipts, originals_preserved=True,
               root_free=shutil.disk_usage(ROOT).free, tmpfs_free=shutil.disk_usage(NEW).free)
(ROOT / 'evidence/clone207.private.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps({key: value for key, value in receipt.items() if key != 'members'}))
