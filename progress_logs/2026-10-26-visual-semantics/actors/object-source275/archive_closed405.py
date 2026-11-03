"""Preserve the three exact closed owned wind-down namespaces on real NAS."""
import hashlib
import json
from pathlib import Path
import subprocess
import tarfile


BASE = Path('/home/nickgregory/d1-visual-semantics-20261026/actors')
DESTINATION = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/closed-trial-callers405')
RUNS = {
    'candidate318': ('squad-candidate318', '/dev/shm/d1-candidate318-252', 'd1-candidate318'),
    'candidate353': ('squad-candidate353', '/dev/shm/d1-candidate353-252', 'd1-candidate353'),
    'source375': ('object-source375', '/dev/shm/d1-object-source375-252', 'd1-object-source375'),
}


def sha256(path):
    result = hashlib.sha256()
    with path.open('rb') as stream:
        for chunk in iter(lambda: stream.read(1024 * 1024), b''):
            result.update(chunk)
    return result.hexdigest()


def main():
    mount = subprocess.check_output(['findmnt', '-T', str(DESTINATION.parent), '-n', '-o', 'FSTYPE,SOURCE,TARGET'], text=True).strip()
    if not mount.startswith(('cifs ', 'nfs ', 'nfs4 ')):
        raise RuntimeError('actual NAS mount required')
    containers = []
    for _, _, name in RUNS.values():
        for suffix in ('client', 'server'):
            row = json.loads(subprocess.check_output(['docker', 'inspect', name + '-' + suffix]))[0]
            if row['State']['Running'] or row['State']['Pid'] or row['State']['OOMKilled']:
                raise RuntimeError('exact owned container not closed: ' + name)
            containers.append(dict(id=row['Id'], state=row['State']))
    DESTINATION.mkdir(exist_ok=False)
    entries, omitted, restore = {}, [], {}
    for label, (directory, ram, _) in RUNS.items():
        for role, source in (('persistent', BASE / directory), ('ram', Path(ram))):
            prefix = label + '/' + role
            restore[prefix + '/'] = str(source) + '/'
            for path in [source, *sorted(source.rglob('*'))]:
                member = prefix if path == source else prefix + '/' + path.relative_to(source).as_posix()
                if path.is_symlink():
                    entry = dict(kind='symlink', target=str(path.readlink()))
                elif path.is_file():
                    try:
                        entry = dict(kind='file', bytes=path.stat().st_size, sha256=sha256(path))
                    except PermissionError:
                        if path.name != 'pulse.log':
                            raise
                        omitted.append(dict(path=str(path), reason='closed unreadable Pulse diagnostic log; original retained'))
                        continue
                elif path.is_dir():
                    entry = dict(kind='directory')
                else:
                    omitted.append(dict(path=str(path), reason='runtime socket or special file; no restorable regular contents'))
                    continue
                entries[member] = dict(source=str(path), **entry)
    manifest = DESTINATION / 'source405.private.json'
    manifest.write_text(json.dumps(dict(entries=entries, omitted=omitted, restore_map=restore), indent=2) + '\n')
    archive_path = DESTINATION / 'runtime405.tar.gz'
    with tarfile.open(archive_path, 'w:gz', compresslevel=1) as archive:
        for member, entry in entries.items():
            archive.inodes.clear()  # Store every regular member; never follow links.
            archive.add(entry['source'], arcname=member, recursive=False)
        archive.add(manifest, arcname='source405.private.json', recursive=False)
    expected = dict(entries)
    expected['source405.private.json'] = dict(kind='file', bytes=manifest.stat().st_size, sha256=sha256(manifest))
    seen, regular, links = set(), 0, 0
    with tarfile.open(archive_path, 'r|gz') as archive:
        for member in archive:
            if member.name not in expected or member.name in seen:
                raise RuntimeError('unexpected or duplicate NAS member')
            seen.add(member.name)
            entry = expected[member.name]
            if member.issym():
                assert entry['kind'] == 'symlink' and member.linkname == entry['target']
                links += 1
            elif member.isdir():
                assert entry['kind'] == 'directory'
            else:
                assert member.isfile() and entry['kind'] == 'file'
                stream, size, digest = archive.extractfile(member), 0, hashlib.sha256()
                for chunk in iter(lambda: stream.read(1024 * 1024), b''):
                    size += len(chunk)
                    digest.update(chunk)
                assert size == entry['bytes'] and digest.hexdigest() == entry['sha256'], member.name
                regular += 1
    assert seen == set(expected)
    receipt = dict(status='closed_owned_namespaces_real_NAS_all_members_reread', archive=str(archive_path),
        archive_sha256=sha256(archive_path), bytes=archive_path.stat().st_size, members=len(seen),
        regular_files=regular, symlinks=links, mount=mount, containers=containers,
        source_manifest=str(manifest), source_manifest_sha256=sha256(manifest),
        restore_map=restore, omitted=omitted, originals_deleted=False)
    output = DESTINATION / 'archive405.json'
    output.write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(dict(receipt=str(output), sha256=sha256(output), bytes=receipt['bytes'], members=len(seen))))


if __name__ == '__main__':
    main()
