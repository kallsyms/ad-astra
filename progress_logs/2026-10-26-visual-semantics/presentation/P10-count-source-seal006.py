#!/usr/bin/env python3
"""Seal only the bounded, previously collected Count native/authored evidence."""
from pathlib import Path
import hashlib
import json
import shutil
import stat

BASE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation')
DEST = BASE / 'P10-objective-count-source006-sealed'
assert not DEST.exists()
DEST.mkdir()
for name in ['P10-objective-count005', 'P10-objective-count006']:
    source = BASE / name
    target = DEST / name
    for path in sorted(source.rglob('*')):
        if path.is_dir():
            continue
        assert stat.S_ISREG(path.lstat().st_mode) and not path.is_symlink(), path
        dest = target / path.relative_to(source)
        dest.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(path, dest)
        assert hashlib.sha256(path.read_bytes()).digest() == hashlib.sha256(dest.read_bytes()).digest()
files = []
for path in sorted(DEST.rglob('*')):
    if path.is_file():
        data = path.read_bytes()
        files.append({'path': str(path.relative_to(DEST)), 'bytes': len(data), 'sha256': hashlib.sha256(data).hexdigest()})
manifest = DEST / 'manifest006.json'
manifest.write_text(json.dumps({'id': 'P10-count-source006', 'files': files,
  'scope': 'Bounded pristine source windows and manifest-qualified typed rooted child traversal. No runtime or semantics acceptance.'}, indent=2) + '\n')
print(json.dumps({'root': str(DEST), 'files': len(files), 'bytes': sum(f['bytes'] for f in files),
                  'manifest_sha256': hashlib.sha256(manifest.read_bytes()).hexdigest()}))
for path in DEST.rglob('*'):
    if path.is_file(): path.chmod(0o444)
for path in sorted((p for p in DEST.rglob('*') if p.is_dir()), reverse=True): path.chmod(0o555)
DEST.chmod(0o555)
