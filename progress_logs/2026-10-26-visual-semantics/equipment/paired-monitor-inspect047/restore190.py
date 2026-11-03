"""Stream selected immutable184 runtime files; no host or gameplay mutation."""
import hashlib
import io
import json
from pathlib import Path
import sys
import tarfile

ARCHIVE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/equipment/paired-monitor-inspect047/closed184/runtime184b.tar.gz')
MANIFEST = Path('/dev/shm/d1-equipment-monitor190/manifest184.private.json')


def selected(name):
    if name.startswith('ram/tools/') or name.startswith('ram/bundle/flows495/'):
        return True
    if name in ('persistent/setup/closed-inspect184.private.json',
                'ram/server-runtime127/configure-addresses047.py',
                'ram/server-runtime127/start-server131.sh'):
        return True
    for who in ('leader', 'follower'):
        prefix = 'ram/' + who + '/'
        if not name.startswith(prefix):
            continue
        relative = name.removeprefix(prefix)
        if relative.startswith(('client/', 'cache/')):
            return not Path(relative).name.startswith(('RPCS3.log', 'TTY.log'))
        return relative in ('nvidia_icd.json', 'runtime-env.json', 'prepare-client047.sh') or (
            '/' not in relative and relative.endswith('.yml'))
    return False


def main():
    manifest = json.loads(MANIFEST.read_text())
    wanted = {row['name']: row for row in manifest['members'] if selected(row['name'])}
    receipt = dict(source_archive=str(ARCHIVE),
                   archive_sha256='a8c73347d72d8001ac12399747287b93fa1425077fcdbc6e8cc380df0e499283',
                   files=len(wanted), bytes=sum(row['bytes'] for row in wanted.values()),
                   members=list(wanted.values()))
    if len(sys.argv) == 2 and sys.argv[1] == '--manifest':
        print(json.dumps(receipt, indent=2))
        return
    assert sys.argv[1:] == ['--stream']
    with tarfile.open(ARCHIVE, 'r|gz') as source, tarfile.open(fileobj=sys.stdout.buffer, mode='w|') as output:
        for member in source:
            if member.name not in wanted:
                continue
            row = wanted.pop(member.name)
            assert member.isfile() and member.size == row['bytes']
            data = source.extractfile(member).read()
            assert hashlib.sha256(data).hexdigest() == row['sha256']
            destination = member.name.removeprefix('ram/')
            if member.name.startswith('persistent/'):
                destination = '_source/closed-inspect184.private.json'
            info = tarfile.TarInfo(destination)
            info.size = len(data)
            info.mode = member.mode
            info.mtime = member.mtime
            output.addfile(info, io.BytesIO(data))
        assert not wanted, 'selected immutable runtime member missing'
        data = (json.dumps(receipt, indent=2)+'\n').encode()
        info = tarfile.TarInfo('restore190.private.json')
        info.size, info.mode = len(data), 0o600
        output.addfile(info, io.BytesIO(data))


if __name__ == '__main__':
    main()
