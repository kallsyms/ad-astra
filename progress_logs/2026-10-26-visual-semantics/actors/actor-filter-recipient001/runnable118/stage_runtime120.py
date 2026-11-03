#!/usr/bin/env python3
"""7950-only stopped Actor118 containers; no server or native startup."""
import hashlib
import ipaddress
import json
import os
from pathlib import Path
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/actor-filter118')
RAM = Path('/dev/shm/d1-actor-reference118-254')
NETWORK = 'd1-actor-reference118'
SUBNET = '172.31.118.0/24'
SERVER, CLIENT, STUN, ALTERNATE = ('172.31.118.' + suffix for suffix in ('10', '20', '11', '12'))


def run(argv):
    result = subprocess.run(argv, capture_output=True, text=True)
    if result.returncode:
        # No credential-bearing environment values occur in argv; env files
        # and complete inspect records remain under the private owned root.
        raise RuntimeError(result.stderr.strip() or 'owned deployment command failed')
    return result.stdout.strip()


def write(name, text, mode=0o600):
    path = ROOT / name
    with path.open('x') as stream:
        stream.write(text)
    path.chmod(mode)


def main():
    assert os.geteuid() == 0, 'run the owned stopped-container staging script with sudo'
    assert int(Path('/proc/1565154/stat').read_text().split()[21]) == 184791809
    assert hashlib.sha256((RAM / 'bin/server118').read_bytes()).hexdigest() == 'c8df64133158aad85ad599bbccb2a17d3d3af211c4610042d66b2951083e3893'
    assert hashlib.sha256((RAM / 'server/prepared120.sqlite').read_bytes()).hexdigest() == '4af4b7130f5184ac5a463bd5e9266a8a4479753c06026291092eae0db025b537'
    assert not (ROOT / 'staged120.private.json').exists()
    donor = {label: json.loads((ROOT / ('donor-' + label + '118.private.json')).read_text())[0]
             for label in ('client', 'server')}
    for row in donor.values():
        current = json.loads(run(['docker', 'inspect', row['Id']]))[0]
        assert current['State']['Pid'] == 0 and not current['State']['OOMKilled']
    ids = run(['docker', 'network', 'ls', '-q']).split()
    existing = None
    for row in json.loads(run(['docker', 'network', 'inspect', *ids])):
        if row['Name'] == NETWORK:
            assert not row['Containers'] and row['IPAM']['Config'][0]['Subnet'] == SUBNET
            existing = row['Id']
            continue
        for config in row['IPAM']['Config'] or []:
            assert not ipaddress.ip_network(SUBNET).overlaps(ipaddress.ip_network(config['Subnet']))
    network_id = existing or run(['docker', 'network', 'create', '--subnet', SUBNET,
                                 '--aux-address', 'stun=' + STUN, '--aux-address', 'stun-alternate=' + ALTERNATE, NETWORK])
    (RAM / 'evidence/server/traces').mkdir()
    (RAM / 'evidence/client/actor118-block').mkdir()
    bindings = RAM / 'server/bindings.json'
    with bindings.open('x') as stream:
        json.dump({CLIENT: 'generated-destination'}, stream)
        stream.write('\n')
    # Reuse the actual image-qualified ioctl helper; this image has no ip CLI.
    addresses = (ROOT / 'configure-addresses087.py').read_text()
    assert addresses.count('172.31.203.') == 4
    addresses = addresses.replace('172.31.203.', '172.31.118.').replace('new495', 'Actor118')
    write('configure-addresses120.py', addresses)
    write('prepare-client120.sh', (ROOT / 'prepare-client087.sh').read_text(), 0o700)
    write('start-client120.sh', (ROOT / 'start-client107.sh').read_text().replace('stdout107.log', 'stdout120.log'), 0o700)
    write('start-server120.sh', f'''#!/bin/bash
set -euo pipefail
python3 /run/configure-addresses120.py
test -x /run/bin/server118
test -f /run/server/working120.sqlite
exec /run/bin/server118 serve -insecure-local-auth \\
 -local-account-bindings /run/server/bindings.json -seed none -db /run/server/working120.sqlite \\
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main {SERVER}:10000 -bap-activity {SERVER}:30001 \\
 -stun {STUN}:3478,{STUN}:3074 -stun-alternate-ip {ALTERNATE} \\
 -world-udp {SERVER}:3074 -content-base-url http://{SERVER}:8080/retail/v1 \\
 -trace-dir /run/active-traces118 -metrics '' -changelog-git-dir '' -log-level debug \\
 > /run/evidence/server/stdout120.log 2>&1
''', 0o700)
    shared = {m['Destination']: m['Source'] for m in donor['client']['Mounts'] if not m['RW']}
    client_mounts = {
        '/run': (ROOT, True), '/run/rpcs3': (RAM / 'rpcs3', False),
        '/run/tools': (RAM / 'tools', False), '/run/client': (RAM / 'client', True),
        '/run/client/rpcs3/cache': (RAM / 'client/rpcs3/cache', True),
        '/run/client/rpcs3/dev_hdd1': (RAM / 'client/rpcs3/dev_hdd1', True),
        '/root/.cache/nvidia': (RAM / 'cache/nvidia', True),
        '/root/.cache/rpcs3': (RAM / 'cache/client', True), '/tmp': (RAM / 'tmp', True),
        '/run/observations': (RAM / 'observations', True),
        '/run/observer': (RAM / 'observer', False), '/run/probe118': (RAM / 'probe', True),
        '/run/evidence': (RAM / 'evidence/client', True),
        '/run/active-traces118': (RAM / 'evidence/server/traces', False),
    }
    for destination in ('/run/game-source', '/run/client/rpcs3/dev_flash',
                        '/run/client/rpcs3/dev_hdd0/game/NPUB31202',
                        '/run/client/rpcs3/dev_hdd0/home/00000001/exdata'):
        client_mounts[destination] = (Path(shared[destination]), False)
    cert, = [m['Source'] for m in donor['server']['Mounts'] if m['Destination'] == '/run/certs' and not m['RW']]
    server_mounts = {'/run': (ROOT, True), '/tmp': (RAM / 'tmp', True),
                     '/run/bin': (RAM / 'bin', False), '/run/server': (RAM / 'server', True),
                     '/run/certs': (Path(cert), False), '/run/probe118': (RAM / 'probe', True),
                     '/run/evidence': (RAM / 'evidence', True),
                     '/run/active-traces118': (RAM / 'evidence/server/traces', True)}
    containers = {}
    for label, mounts, address, script in (
        ('server', server_mounts, SERVER, '/run/start-server120.sh'),
        ('client', client_mounts, CLIENT, '/run/prepare-client120.sh')):
        prior = donor[label]
        environment = [value for value in prior['Config']['Env'] if not value.startswith('D1_DREAD_')]
        assert all('\n' not in value for value in environment)
        envfile = label + '-env120.private'
        write(envfile, '\n'.join(environment) + '\n')
        host = prior['HostConfig']
        argv = ['docker', 'create', '--name', 'd1-actor-reference118-' + label,
                '--network', NETWORK, '--ip', address, '--env-file', str(ROOT / envfile),
                '--memory', str(host['Memory']), '--shm-size', str(host['ShmSize']), '--entrypoint', '/bin/bash']
        for capability in host['CapAdd'] or []:
            argv.extend(['--cap-add', capability])
        for security in host['SecurityOpt'] or []:
            argv.extend(['--security-opt', security])
        if label == 'client':
            argv.extend(['--gpus', 'all'])
            for device in host['Devices']:
                argv.extend(['--device', device['PathOnHost'] + ':' + device['PathInContainer'] + ':' + device['CgroupPermissions']])
        else:
            assert 'CAP_NET_ADMIN' in host['CapAdd']
        for destination, (source, writable) in mounts.items():
            assert source.exists(), str(source)
            argv.extend(['--mount', 'type=bind,src=' + str(source) + ',dst=' + destination + ('' if writable else ',readonly')])
        argv.extend([prior['Image'], script])
        cid = run(argv)
        current = json.loads(run(['docker', 'inspect', cid]))[0]
        assert current['State']['Pid'] == 0
        if label == 'client':
            assert current['HostConfig']['DeviceRequests'] == prior['HostConfig']['DeviceRequests']
            assert current['HostConfig']['Devices'] == prior['HostConfig']['Devices']
        containers[label] = dict(cid=cid, inspect=current, argv=argv,
                                  environment_sha256=hashlib.sha256((ROOT / envfile).read_bytes()).hexdigest())
    private = dict(root=str(ROOT), ram=str(RAM), network=NETWORK, network_id=network_id,
                   client_ip=CLIENT, server_ip=SERVER, stun_ip=STUN, alternate_ip=ALTERNATE,
                   containers=containers, native_started=False, server_started=False)
    write('staged120.private.json', json.dumps(private, indent=2) + '\n')
    print(json.dumps(dict(root=str(ROOT), ram=str(RAM), network=NETWORK,
                         client=containers['client']['cid'], server=containers['server']['cid'],
                         both_stopped=True, no_donor_private_publisher_environment=True)))


if __name__ == '__main__':
    main()
