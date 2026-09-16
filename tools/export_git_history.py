#!/usr/bin/env python3
"""Export a bare commit-only Git repository for the server changelog.

Preserves original commit IDs, messages and ancestry, omitting trees/blobs,
remotes, credentials, hooks, reflogs and unrelated refs. No runtime fetches.
Requires a full checkout; refuses shallow history and existing destinations.
"""
import argparse
import hashlib
from pathlib import Path
import subprocess
import zlib


def export(source, destination):
    def git(*args):
        return subprocess.check_output(['git', '-C', str(source), *args])
    if git('rev-parse', '--is-shallow-repository').strip() != b'false':
        raise ValueError('full history required: fetch with depth 0 or --unshallow')
    head = git('rev-parse', 'HEAD').strip().decode('ascii')
    if len(head) != 40:
        raise ValueError('SHA-1 repository required')
    commits = git('rev-list', '--topo-order', head).splitlines()
    destination.mkdir(parents=True, exist_ok=False)
    (destination / 'objects').mkdir()
    (destination / 'refs').mkdir()
    (destination / 'HEAD').write_text(head+'\n')
    (destination / 'config').write_text('[core]\nrepositoryformatversion = 0\nbare = true\n')
    # Batch both directions with communicate to avoid pipe-buffer deadlocks.
    data = subprocess.run(['git', '-C', str(source), 'cat-file', '--batch'],
                          input=b'\n'.join(commits)+b'\n', capture_output=True, check=True).stdout
    offset = 0
    for expected in commits:
        end = data.index(b'\n', offset)
        oid, kind, size = data[offset:end].split()
        assert oid == expected and kind == b'commit'
        size = int(size)
        body = data[end+1:end+1+size]
        raw = b'commit '+str(size).encode()+b'\0'+body
        assert hashlib.sha1(raw).hexdigest().encode() == oid
        name = oid.decode('ascii')
        target = destination / 'objects' / name[:2] / name[2:]
        target.parent.mkdir(exist_ok=True)
        target.write_bytes(zlib.compress(raw))
        offset = end+size+2
    print(f'Exported {len(commits)} commits at {head} into {destination}')


if __name__ == '__main__':
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('destination', type=Path)
    p.add_argument('--source', type=Path, default=Path('.'))
    a = p.parse_args()
    export(a.source, a.destination)
