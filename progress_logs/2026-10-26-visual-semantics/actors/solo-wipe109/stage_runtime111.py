"""Stage owned109 on released254 from our stopped Gold107 donor; no boot."""
import hashlib
import ipaddress
import json
from pathlib import Path
import shutil
import subprocess

DONOR = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/dread-race-policy083')
OLD_RAM = Path('/dev/shm/d1-dread-policy083b-254')
ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/solo-wipe109')
RAM = Path('/dev/shm/d1-solo-wipe109-254')
NETWORK = 'd1-solo-wipe109'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def inspect(cid):
    return json.loads(subprocess.check_output(['docker', 'inspect', cid]))[0]


def entries(root):
    result = {}
    for path in sorted(root.rglob('*')):
        if path.is_symlink():
            result[str(path.relative_to(root))] = {'link': str(path.readlink())}
        elif path.is_file():
            result[str(path.relative_to(root))] = {'bytes': path.stat().st_size, 'sha256': sha(path)}
    return result


def main():
    assert sha(RAM / 'bin/server109c') == '0b097677cd3fc37b07e7c1dd1e97cc01a26a8c9a8a4aed26e13fc4a1f800cffc'
    assert sha(ROOT / 'server/working.sqlite') == 'f539ab477a42078086c24fbafb91a358a4d8f1c7c8d6880f73fb123f052f893d'
    assert sha(RAM / 'schema.elf') == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    client = inspect('48824e8b17880dfaddca5a50b6ba3f94130a97fb1ad3878a56070a025e7f382c')
    server = inspect('b0fb7ae4601285f3294e42c59958dff69074b9b65d700b56fba4b1a6fcc59080')
    for row in (client, server):
        assert not row['State']['Running'] and row['State']['Pid'] == 0 and not row['State']['OOMKilled']
    for cid in subprocess.check_output(['docker', 'ps', '-q'], text=True).split():
        active = inspect(cid)
        for mount in active['Mounts']:
            if mount['RW']:
                path = Path(mount['Source'])
                assert not path.is_relative_to(OLD_RAM) and not OLD_RAM.is_relative_to(path), (cid, path)
    clone = {}
    for name in ('client', 'cache', 'tools'):
        original, target = OLD_RAM / name, RAM / name
        before = entries(original)
        if not target.exists():
            shutil.copytree(original, target, symlinks=True)
            assert before == entries(original) == entries(target), name
        else:
            # Resume only our exact unbooted copy after the retained IPAM
            # metadata-shape refusal. Normalize the two intended rebasings.
            expected = json.loads(json.dumps(before))
            for row in expected.values():
                if 'link' in row and row['link'].startswith(str(OLD_RAM) + '/'):
                    row['link'] = row['link'].replace(str(OLD_RAM), str(RAM), 1)
            if name == 'client':
                source_config = original / 'rpcs3/config.yml'
                data = source_config.read_text().replace('172.31.203.', '172.31.209.').encode()
                expected['rpcs3/config.yml'] = {'bytes': len(data), 'sha256': hashlib.sha256(data).hexdigest()}
            assert before == entries(original) and expected == entries(target), name
        clone[name] = {'entries': len(before), 'map_sha256': hashlib.sha256(json.dumps(before, sort_keys=True).encode()).hexdigest()}
    # Rebase internal donor aliases only; external game/dev_flash/exdata stay RO.
    for path in RAM.rglob('*'):
        if path.is_symlink() and str(path.readlink()).startswith(str(OLD_RAM) + '/'):
            value = str(path.readlink()).replace(str(OLD_RAM), str(RAM), 1)
            path.unlink()
            path.symlink_to(value)
    for name in ('tmp', 'state', 'observations', 'evidence/client'):
        (RAM / name).mkdir(parents=True, exist_ok=True)
    # The tools' /run root is the bound ROOT. Keep its tiny PID state here;
    # an absolute host-RAM symlink would be broken inside the container.
    (ROOT / '.d1').mkdir(exist_ok=True)
    for name in ('prepare-client087.sh', 'nvidia_icd.json'):
        shutil.copyfile(DONOR / name, ROOT / name)
    addresses = (DONOR / 'configure-addresses087.py').read_text().replace('172.31.203.', '172.31.209.')
    (ROOT / 'configure-addresses111.py').write_text(addresses)
    config = RAM / 'client/rpcs3/config.yml'
    config.write_text(config.read_text().replace('172.31.203.', '172.31.209.'))
    (ROOT / 'server/bindings.json').write_text(json.dumps({'172.31.209.20': 'local-account'}) + '\n')
    start = (DONOR / 'start-server107.sh').read_text()
    start = start.replace('configure-addresses087.py', 'configure-addresses111.py').replace('server090', 'server109c')
    start = start.replace('working-goldApproach107.sqlite', 'working.sqlite').replace('172.31.203.', '172.31.209.')
    start = start.replace('active-traces107', 'active-traces111').replace('active-stdout107', 'active-stdout111')
    (ROOT / 'start-server111.sh').write_text(start)
    (ROOT / 'start-client111.sh').write_text((DONOR / 'start-client107.sh').read_text().replace('stdout107', 'stdout111'))
    (ROOT / 'active-traces111').mkdir(exist_ok=True)
    assert not any((ROOT / 'active-traces111').iterdir())
    ids = subprocess.check_output(['docker', 'network', 'ls', '-q'], text=True).split()
    if ids:
        for network in json.loads(subprocess.check_output(['docker', 'network', 'inspect', *ids])):
            for item in network['IPAM']['Config'] or []:
                subnet = item.get('Subnet')
                assert not subnet or not ipaddress.ip_network(subnet).overlaps(ipaddress.ip_network('172.31.209.0/24')), network['Name']
    subprocess.run(['docker', 'network', 'create', '--subnet', '172.31.209.0/24', NETWORK], check=True, stdout=subprocess.DEVNULL)
    argv = ['docker', 'create', '--name', 'd1-solo-wipe109-client', '--network', NETWORK,
            '--ip', '172.31.209.20', '--entrypoint', '/bin/bash', '--gpus', 'all', '--shm-size', str(client['HostConfig']['ShmSize'])]
    for capability in client['HostConfig']['CapAdd'] or []:
        argv += ['--cap-add', capability]
    for option in client['HostConfig']['SecurityOpt'] or []:
        argv += ['--security-opt', option]
    for device in client['HostConfig']['Devices']:
        argv += ['--device', device['PathOnHost'] + ':' + device['PathInContainer'] + ':' + device['CgroupPermissions']]
    for env in client['Config']['Env']:
        argv += ['-e', env]
    mounts = []
    for mount in client['Mounts']:
        destination = mount['Destination']
        if destination == '/run/active-traces087':
            source = ROOT / 'active-traces111'
            destination = '/run/active-traces111'
        elif destination == '/run/evidence':
            source = RAM / 'evidence/client'
        else:
            value = mount['Source']
            value = value.replace(str(OLD_RAM), str(RAM), 1) if value.startswith(str(OLD_RAM)) else value
            value = value.replace(str(DONOR), str(ROOT), 1) if value.startswith(str(DONOR)) else value
            # Reuse only our exact immutable custom binary, as a read-only mount.
            if mount['Destination'] == '/run/rpcs3':
                value = str(OLD_RAM / 'rpcs3')
            source = Path(value)
        assert source.exists(), source
        mounts.append({'source': str(source), 'destination': destination, 'readonly': not mount['RW']})
        argv += ['--mount', f'type=bind,src={source},dst={destination}' + (',readonly' if not mount['RW'] else '')]
    argv += [client['Image'], '/run/prepare-client087.sh']
    new_client = subprocess.check_output(argv, text=True).strip()
    cert = next(m for m in server['Mounts'] if m['Destination'] == '/run/certs')
    assert not cert['RW']
    argv = ['docker', 'create', '--name', 'd1-solo-wipe109-server', '--network', NETWORK,
            '--ip', '172.31.209.10', '--entrypoint', '/bin/bash', '--cap-add', 'NET_ADMIN',
            '-e', 'D1_F37_WALKER_FIXTURE=earned-AC-111', '-e', 'D1_SOLO_WIPE109=actual178']
    for source, destination, readonly in ((cert['Source'], '/run/certs', True),
            (str(RAM / 'bin/server109c'), '/run/bin/server109c', True), (str(ROOT), '/run', False),
            (str(RAM / 'tmp'), '/tmp', False)):
        argv += ['--mount', f'type=bind,src={source},dst={destination}' + (',readonly' if readonly else '')]
    argv += [server['Image'], '/run/start-server111.sh']
    new_server = subprocess.check_output(argv, text=True).strip()
    receipt = {'scope': 'Stopped staging only; independent private profile/cache; no donor DB/request inherited.',
               'client': new_client, 'server': new_server, 'clone': clone, 'mounts': mounts,
               'network': NETWORK, 'client_IP': '172.31.209.20', 'server_IP': '172.31.209.10',
               'source_manifest_sha256': '70ebf07775c12177cde909610c651f7dd2a512d4ca3f60d5b57c1ddbfb159fd8',
               'binary_sha256': sha(RAM / 'bin/server109c'), 'database_sha256': sha(ROOT / 'server/working.sqlite'),
               'persistent_free': shutil.disk_usage(ROOT).free, 'no_native_started': True}
    (ROOT / 'evidence/staged111.json').write_text(json.dumps(receipt, indent=2) + '\n')
    for role, cid in [('client', new_client), ('server', new_server)]:
        data = inspect(cid)
        assert data['State']['Pid'] == 0
        (ROOT / f'evidence/inspect-staged111-{role}.private.json').write_text(json.dumps(data, indent=2) + '\n')
    print(json.dumps({k: v for k, v in receipt.items() if k != 'mounts'}))


if __name__ == '__main__':
    main()
