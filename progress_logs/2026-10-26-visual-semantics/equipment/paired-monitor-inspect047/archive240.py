"""Archive only owned closed190 data; pure127 binary is retained on NAS."""
import gzip
import hashlib
import io
import json
from pathlib import Path
import stat
import subprocess
import sys
import tarfile

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/paired-monitor-restart190')
RAM = Path('/dev/shm/d1-monitor-restart190-pair')


def digest(path):
    result = hashlib.sha256()
    with path.open('rb') as stream:
        for chunk in iter(lambda:stream.read(1024*1024),b''):
            result.update(chunk)
    return result.hexdigest()


def main():
    stage = json.loads((ROOT/'setup/staged190.json').read_text())
    actual = json.loads(subprocess.check_output(['docker','inspect',*stage['containers'].values()]))
    assert all(not r['State']['Running'] and r['State']['Pid']==0 for r in actual)
    members = []
    for prefix,base in [('ram',RAM),('persistent',ROOT)]:
        for path in sorted(base.rglob('*')):
            relative = path.relative_to(base).as_posix()
            if (prefix=='ram' and relative=='bin/server127') or (
                prefix=='persistent' and relative in ('server/working.sqlite','server/working.sqlite-wal','server/working.sqlite-shm')):
                continue
            info = path.lstat()
            if stat.S_ISREG(info.st_mode):
                members.append(dict(name=prefix+'/'+relative,source=str(path),kind='file',
                    bytes=info.st_size,sha256=digest(path)))
            elif stat.S_ISLNK(info.st_mode):
                members.append(dict(name=prefix+'/'+relative,source=str(path),kind='symlink',
                    target=str(path.readlink())))
    manifest = dict(id='closed-Monitor190-archive240',members=members,
        pure127=dict(path='/mnt/srv/tmp/d1-visual-semantics-20261026/equipment/cooperative-patrol126/bin/server127',
            sha256='5eb4ac8f80b82e279d2d2a187e3dda209e0864a7ca88f1bbbfbbc78be4689ca0'),
        database='persistent/server/final240.sqlite',
        limit='Private archive. No game/custom binary, shared asset, or live foreign namespace copied.')
    data=(json.dumps(manifest,indent=2)+'\n').encode()
    with gzip.GzipFile(fileobj=sys.stdout.buffer,mode='wb',compresslevel=1) as compressed:
        with tarfile.open(fileobj=compressed,mode='w|') as archive:
            item=tarfile.TarInfo('manifest240.private.json');item.size=len(data);item.mode=0o600
            archive.addfile(item,io.BytesIO(data))
            for row in members:
                archive.add(row['source'],arcname=row['name'],recursive=False)
    for row in members:
        if row['kind']=='file':
            assert digest(Path(row['source']))==row['sha256'],'closed source changed during archive'


if __name__=='__main__':
    main()
