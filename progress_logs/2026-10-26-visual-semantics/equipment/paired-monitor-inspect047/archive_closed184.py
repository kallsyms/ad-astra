"""Archive only this closed184 trial to the already verified real EPYC NFS."""
import hashlib
import io
import json
from pathlib import Path
import shlex
import stat
import subprocess
import sys
import tarfile
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/paired-monitor-inspect047')
RAM = Path('/run/user/1000/d1-monitor-inspect047-pair')
NAS = '/mnt/srv/tmp/d1-visual-semantics-20261026/equipment/paired-monitor-inspect047/closed184'


def sha(path):
    digest = hashlib.sha256()
    with path.open('rb') as stream:
        for block in iter(lambda: stream.read(1024*1024), b''):
            digest.update(block)
    return digest.hexdigest()


def main():
    cids = json.loads((ROOT/'setup/closed-cids184.json').read_text())
    actual = json.loads(subprocess.check_output(['docker','inspect',*[x['cid'] for x in cids]],text=True))
    assert all(not x['State']['Running'] and x['State']['Pid']==0 for x in actual)
    # The local orchestrator verifies the destination on its existing EPYC SSH
    # connection, then pipes this stream into that connection. No credentials
    # or SSH-agent forwarding are added to3950.
    assert sys.argv[1:]==['--stream-to-verified-nfs']
    mount=['/mnt/srv','192.168.1.8:/mnt/Tank/srv','nfs']
    members = []
    # Pure566/127 binaries already have separately reread immutable NAS originals.
    # All owned profile/bootstrap/compiled caches, evidence and raw traces remain
    # selected here; symlinks are archived as links, never traversed.
    for label, root in (('ram',RAM),('persistent',ROOT)):
        for path in sorted(root.rglob('*')):
            if label=='ram' and path.is_relative_to(RAM/'bin'):
                continue
            info = path.lstat()
            if not (stat.S_ISREG(info.st_mode) or stat.S_ISLNK(info.st_mode)):
                continue
            row = dict(name=label+'/'+str(path.relative_to(root)), source=str(path),
                       mode=info.st_mode, mtime_ns=info.st_mtime_ns)
            if path.is_symlink():
                row.update(kind='symlink',target=str(path.readlink()))
            else:
                row.update(kind='file',bytes=info.st_size,sha256=sha(path))
            members.append(row)
    manifest = dict(time=time.time(),status='source_manifest_before_stream',members=members,
        omitted_binary_originals=['identity/public-profile-icons566/server566',
            'equipment/cooperative-patrol126/bin/server127'],source_mount=mount)
    encoded = (json.dumps(manifest,indent=2)+'\n').encode()
    (ROOT/'setup/archive-manifest184.private.json').write_bytes(encoded)
    with tarfile.open(fileobj=sys.stdout.buffer,mode='w|gz',compresslevel=1) as archive:
            entry = tarfile.TarInfo('manifest184.private.json')
            entry.size=len(encoded);entry.mode=0o600
            archive.addfile(entry,io.BytesIO(encoded))
            for row in members:
                path = Path(row['source'])
                info = path.lstat()
                assert info.st_mode==row['mode'] and info.st_mtime_ns==row['mtime_ns']
                if row['kind']=='file':
                    assert info.st_size==row['bytes']
                else:
                    assert str(path.readlink())==row['target']
                archive.add(path,arcname=row['name'],recursive=False)
    sys.stdout.buffer.flush()
    for row in members:
        path=Path(row['source'])
        if row['kind']=='file':
            assert sha(path)==row['sha256']
        else:
            assert str(path.readlink())==row['target']
    result=dict(status='streamed_and_source_reread',archive=NAS+'/runtime184b.tar.gz',
                files=sum(x['kind']=='file' for x in members),
                bytes=sum(x.get('bytes',0) for x in members),
                manifest_sha256=hashlib.sha256(encoded).hexdigest(),
                remaining='Independent NAS archive/member reread; no source deletion authorized by this script.')
    (ROOT/'setup/archive-stream184.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(result),file=sys.stderr)


if __name__=='__main__':
    main()
