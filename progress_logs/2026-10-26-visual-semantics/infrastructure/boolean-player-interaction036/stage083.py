"""Stage one cold leg using the explicitly released041 bootstrap/cache, no boot."""
import argparse
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess

BASE = Path('/home/nickgregory/d1-visual-semantics-20261026')
ROOT = BASE / 'infrastructure/cold-s01-boolean083'
DONOR = BASE / 'equipment/combat-acquisition031'
NAS = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026')
IMAGE = 'sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'
NETWORK = 'd1-infrastructure-boolean063'
BINARY = 'b47923c4193c4609bf7b50b012f3712abaf08b8491b8ef243b0f832e60b40ed3'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def inspect(cid):
    return json.loads(subprocess.check_output(['docker', 'inspect', cid]))[0]


def table_hashes(database):
    result = {}
    for (name,) in database.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"):
        quoted = '"' + name.replace('"', '""') + '"'
        rows = database.execute('SELECT * FROM ' + quoted).fetchall()
        encoded = sorted(repr(row) for row in rows)
        result[name] = hashlib.sha256('\n'.join(encoded).encode()).hexdigest()
    return result


def main(phase):
    run = ROOT / ('runtime-' + phase)
    out = NAS / 'infrastructure/cold-s01-boolean083' / ('runtime-' + phase) / 'evidence'
    assert not run.exists() and not out.exists()
    template = inspect('d1-equipment-patrol041-client')
    assert template['Image'] == IMAGE and template['State']['Pid'] == 0
    assert not json.loads(subprocess.check_output(['docker', 'network', 'inspect', NETWORK]))[0]['Containers']
    cache_paths = [DONOR / 'client/cache', DONOR / 'client/client/rpcs3/cache',
                   DONOR / 'client/client/rpcs3/dev_hdd1']
    for cid in subprocess.check_output(['docker', 'ps', '-q'], text=True).split():
        for mount in inspect(cid)['Mounts']:
            path = Path(mount['Source'])
            assert not any(path == p or path in p.parents or p in path.parents for p in cache_paths), \
                'released cache has an active mount'
    binary = NAS / 'infrastructure/cold-s01-boolean083/bin/server083a'
    assert sha(binary) == BINARY
    assert shutil.disk_usage(ROOT.parent).free > 1.5 * 1024**3 + 8_000_000
    for p in (run / 'client', run / 'server', out / 'client', out / 'server', out / 'probe'):
        p.mkdir(parents=True)
    source_profile = DONOR / 'client/client/rpcs3'
    profile = run / 'client/client/rpcs3'

    def ignore(path, names):
        omitted = {name for name in names if name.endswith(('.log', '.log.gz', '.buf'))}
        if Path(path) == source_profile:
            omitted.update(('cache', 'dev_hdd1', 'captures', 'savestates', 'shaderlog',
                            'dev_flash', 'ppu_progs', 'spu_progs'))
        if Path(path).name == 'dev_hdd0':
            omitted.add('game')
        return omitted

    shutil.copytree(source_profile, profile, symlinks=True, ignore=ignore)
    assert sha(profile / 'rpcn.yml') == sha(source_profile / 'rpcn.yml')
    assert sha(profile / 'config.yml') == sha(source_profile / 'config.yml')
    for name in ('RPCS3.log', 'RPCS3.log.gz', 'TTY.log'):
        path = profile / name
        if path.exists():
            path.unlink()
        path.symlink_to('/run/evidence/' + name)
    for name in ('nvidia_icd.json', 'vulkan_probe011.py'):
        shutil.copy2(DONOR / 'client' / name, run / 'client' / name)
    for name in ('prepare041.sh', 'start041.sh'):
        (run / 'client' / name.replace('041', '083')).write_text(
            (DONOR / 'client' / name).read_text().replace('041', '083'))
    original = NAS / 'environment/spawn-slice019/runtime-A3/evidence/prepared-loadout-beforelaunch.sqlite'
    assert sha(original) == 'f703fa7ea09114eeb694d665133d174ed87ba160a65781d8196cce1eea493375'
    source = sqlite3.connect(original.resolve().as_uri() + '?mode=ro', uri=True)
    target = run / 'server/working.sqlite'
    # Vacuum changes storage only: compare every table, including historical
    # events and provider records, before accepting the compact disposable copy.
    source.execute('VACUUM INTO ?', (str(target),))
    copied = sqlite3.connect(target)
    before = table_hashes(source)
    assert table_hashes(copied) == before
    assert copied.execute('pragma integrity_check').fetchone() == ('ok',)
    source.close()
    donor = sqlite3.connect((DONOR / 'server/working.sqlite').resolve().as_uri() + '?mode=ro', uri=True)
    identity = donor.execute('SELECT issuer,user_id FROM rpcn_identities').fetchall()
    assert len(identity) == 1
    issuer, user = identity[0]
    match = copied.execute('''SELECT a.parent_key_hex,c.runtime_key_hex FROM rpcn_identities i
        JOIN accounts a ON a.id=i.account_id JOIN characters c ON c.id=a.selected_character_id
        WHERE i.issuer=? AND i.user_id=? AND c.account_id=a.id''', (issuer, user)).fetchall()
    assert match == [('400000000abad13f', '2000000011f35ec8')]
    lease = dict(rpcn_profile_sha256=sha(profile / 'rpcn.yml'),
                 provider_tuple_sha256=hashlib.sha256(json.dumps([[issuer, user]]).encode()).hexdigest(),
                 account_parent_key=match[0][0], character_runtime_key=match[0][1])
    copied.close()
    donor.close()
    (run / 'lease083.json').write_text(json.dumps(lease, indent=2) + '\n')
    for name in ('rpcn-public.pem', 'configure_addresses.py'):
        shutil.copy2(DONOR / 'server' / name, run / 'server' / name)
    script = (DONOR / 'server/start010.sh').read_text()
    script = script.replace('/run/bin/server031', '/run/bin/server083a').replace('010', '083')
    script = script.replace('exec /run/bin/server083a',
                            'export D1_COLD_S01_BOOLEAN083_PHASE=' + phase + '\nexec /run/bin/server083a')
    (run / 'server/start083.sh').write_text(script)
    containers = {}
    for role in ('client', 'server'):
        argv = ['docker', 'create', '--name', 'd1-infrastructure-cold083-' + phase.lower() + '-' + role,
                '--network', NETWORK, '--ip', '172.31.163.' + ('20' if role == 'client' else '10'),
                '--label', 'd1.owner=visual_gpu_runtime', '--label', 'd1.trial=cold083',
                '--label', 'd1.role=' + role, '--label', 'd1.phase=' + phase]
        if role == 'client':
            host = template['HostConfig']
            argv += ['--gpus', 'all', '--memory', str(host['Memory']), '--shm-size', str(host['ShmSize'])]
            argv += ['--tmpfs', '/root/.cache/nvidia:size=134217728,mode=0700']
            for cap in host.get('CapAdd') or []:
                argv += ['--cap-add', cap]
            for option in host.get('SecurityOpt') or []:
                argv += ['--security-opt', option]
            for device in host['Devices']:
                argv += ['--device', ':'.join(device[k] for k in
                                             ('PathOnHost', 'PathInContainer', 'CgroupPermissions'))]
            for value in template['Config']['Env']:
                argv += ['--env', value]
            mounts = [(m['Source'], m['Destination'], m['RW']) for m in template['Mounts']
                      if m['Destination'] not in ('/run', '/root/.cache/rpcs3')]
            mounts += [(run / 'client', '/run', True), (out / 'client', '/run/evidence', True),
                       (cache_paths[0], '/root/.cache/rpcs3', True),
                       (cache_paths[1], '/run/client/rpcs3/cache', True),
                       (cache_paths[2], '/run/client/rpcs3/dev_hdd1', True),
                       (DONOR / 'client/tools', '/run/tools', False),
                       (ROOT / 'input/rpcs3_memory080.py', '/run/tools/rpcs3_memory.py', False),
                       (ROOT / 'input/observer', '/run/observer', False)]
            command = '/run/prepare083.sh'
        else:
            argv += ['--memory', '2147483648', '--shm-size', '67108864', '--cap-add', 'NET_ADMIN']
            mounts = [(run / 'server', '/run', True), (out, '/run/evidence', True),
                      (out / 'probe', '/run/probe083', True), (binary, '/run/bin/server083a', False),
                      (next(m['Source'] for m in inspect('788c8a31')['Mounts'] if m['Destination'] == '/run/certs'), '/run/certs', False)]
            command = '/run/start083.sh'
        for source_path, destination, writable in mounts:
            assert Path(source_path).exists()
            argv += ['--mount', f'type=bind,src={source_path},dst={destination}' +
                     ('' if writable else ',readonly')]
        argv += ['--entrypoint', '/bin/bash', IMAGE, command]
        cid = subprocess.check_output(argv, text=True).strip()
        actual = inspect(cid)
        assert actual['State']['Pid'] == 0 and actual['Image'] == IMAGE
        if role == 'client':
            assert actual['HostConfig']['DeviceRequests'] == template['HostConfig']['DeviceRequests']
        containers[role] = dict(id=cid, created=actual['Created'], image=actual['Image'])
    receipt = dict(phase=phase, root=str(run), evidence=str(out), containers=containers,
                   original_fixture_sha256=sha(original), compact_db_sha256=sha(target),
                   compact_table_hashes=before, compact_bytes=target.stat().st_size,
                   auth_change=None, identity=lease, binary_sha256=BINARY,
                   serial_cache_paths=[str(p) for p in cache_paths],
                   free_bytes=shutil.disk_usage(run).free, native_started=False)
    assert receipt['free_bytes'] > 1.5 * 1024**3
    (run / 'staged083.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps({k: v for k, v in receipt.items() if k != 'compact_table_hashes'}))


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('phase', choices=('A', 'B', 'A2'))
    main(parser.parse_args().phase)
