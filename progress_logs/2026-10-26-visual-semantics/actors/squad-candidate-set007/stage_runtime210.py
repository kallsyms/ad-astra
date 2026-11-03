"""Create only the released3950 row1 Candidate142 namespace, without booting."""

import hashlib
import ipaddress
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess
import yaml


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/squad-candidate-visible203')
RAM = Path('/run/user/1000/d1-crota-candidate203-252')
DONOR = Path('/home/nickgregory/d1-visual-semantics-20261026/identity/paired-public-inspect436c')
CLIENT = 'd1-actors-crota-candidate203-client'
SERVER = 'd1-actors-crota-candidate203-server'
NETWORK = 'd1-actors-crota-candidate142'
SUBNET = '172.30.185.0/24'
CLIENT_IP, SERVER_IP = '172.30.185.20', '172.30.185.10'


def inspect(identifier):
    return json.loads(subprocess.check_output(['docker', 'inspect', identifier]))[0]


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def bind(argv, source, destination, writable=True):
    if not source.exists():
        raise RuntimeError('missing exact owned dependency: ' + str(source))
    argv += ['--mount', 'type=bind,src=' + str(source) + ',dst=' + destination
             + ('' if writable else ',readonly')]


def main():
    donor = json.loads((ROOT / 'evidence/donor-inspect151.private.json').read_text())
    actual = inspect(donor['Id'])
    if actual['State']['Running'] or actual['State']['Pid']:
        raise RuntimeError('released subject is not stopped')
    closure = json.loads((DONOR / 'server/closure490.json').read_text())
    if not closure['all_closed']:
        raise RuntimeError('original pair closure required')
    old_server = inspect(closure['containers']['server']['id'])
    if old_server['State']['Running'] or old_server['State']['Pid']:
        raise RuntimeError('original pair server still running')
    if digest(RAM / 'bin/server205') != 'b2666a58aba489080cd28321fe42783fba0706d9d2b006bd63c75703bec64ee5':
        raise RuntimeError('immutable private binary differs')
    if digest(ROOT / 'server/source-cursor.sqlite') != 'b4dcaa6f43e7d8ac6bc472b40b959150f03153ddc97b065faafcd976fb301ef4':
        raise RuntimeError('immutable ordinary Resume5 source differs')
    # Root authorized a bounded local budget on this host. Heavy files have
    # already been copied into owned RAM, not the filesystem below this budget.
    free_before = shutil.disk_usage(ROOT).free
    local_budget = 100 * 1024 * 1024
    if free_before - local_budget < 700 * 1024 * 1024:
        raise RuntimeError('bounded local DB/journal budget does not fit')
    network = json.loads(subprocess.check_output(['docker', 'network', 'inspect', NETWORK]))[0]
    if network['Name'] != NETWORK or not any(row.get('Subnet') == SUBNET for row in network['IPAM']['Config']):
        raise RuntimeError('exact owned stopped185 network required')
    if subprocess.check_output(['docker', 'ps', '-q', '--filter', 'network=' + NETWORK]).strip():
        raise RuntimeError('owned network still has an active runtime')
    contract = json.loads((ROOT / 'deployment199.json').read_text())
    if contract['client_ip'] != CLIENT_IP or contract['subnet'] != SUBNET or contract['bindings'] != {CLIENT_IP: 'pair-leader'}:
        raise RuntimeError('actual-source deployment contract differs')
    scope = (ROOT / 'source-scope205.go.txt').read_text()
    if scope.count('172.30.185.20') != 2 or '172.30.254.20' in scope:
        raise RuntimeError('source publisher exact IP predicate differs')
    if (ROOT / 'server/fixture.sqlite').exists():
        raise RuntimeError('never overwrite an existing working DB')
    for name in ['evidence/client', 'evidence/server/traces', 'evidence/probe']:
        (ROOT / name).mkdir(parents=True, exist_ok=True)
    probe = ROOT / 'probe'
    if probe.is_symlink():
        if str(probe.readlink()) != 'evidence/probe':
            raise RuntimeError('unexpected existing probe link')
    else:
        probe.symlink_to('evidence/probe', target_is_directory=True)
    shutil.copy2(Path('/home/nickgregory/d1-visual-semantics-20261026/actors/squad-candidate-visible142/nvidia_icd.json'), ROOT / 'nvidia_icd.json')
    shutil.copy2(Path('/home/nickgregory/d1-visual-semantics-20261026/actors/squad-candidate-visible142/prepare-client154.sh'), ROOT / 'prepare-client210.sh')
    config = RAM / 'client/rpcs3/config.yml'
    shutil.copy2(config, ROOT / 'evidence/config-original210.yml')
    document = yaml.safe_load(config.read_text())
    if document['Net']['DNS address'] != SERVER_IP or not (document['Core']['PPU Decoder'] == document['Core']['SPU Decoder'] == 'Recompiler (LLVM)'):
        raise RuntimeError('warm clone network/LLVM configuration differs')
    shutil.copy2(ROOT / 'server/source-cursor.sqlite', ROOT / 'server/fixture.sqlite')
    label = yaml.safe_load((RAM / 'client/rpcs3/rpcn.yml').read_text())['NPID']
    with sqlite3.connect(ROOT / 'server/fixture.sqlite') as database:
        account = database.execute('SELECT parent_key_hex,selected_character_id FROM accounts WHERE id=?',
                                   ('pair-leader',)).fetchone()
        if account != ('400000001abad13f', 'pair-leader:generated-destination:titan-light8'):
            raise RuntimeError('source account/character differs')
        character = database.execute('SELECT runtime_key_hex FROM characters WHERE id=?', (account[1],)).fetchone()
        if character != ('2000000021f35ec8',):
            raise RuntimeError('source character key differs')
        database.execute('UPDATE accounts SET display_name=? WHERE id=?', (label, 'pair-leader'))
    (ROOT / 'server/account-bindings.json').write_text(json.dumps({CLIENT_IP: 'pair-leader'}) + '\n')
    environment = dict(DISPLAY=':99', XDG_CONFIG_HOME='/run/client', XDG_RUNTIME_DIR='/tmp/runtime-root',
                       QT_QPA_PLATFORM_PLUGIN_PATH='/usr/plugins/platforms', RPCS3_BIN='/run/rpcs3',
                       RPCS3_RUNTIME_LOG='/run/client/rpcs3/RPCS3.log')
    (ROOT / 'runtime-env.json').write_text(json.dumps(environment, indent=2) + '\n')
    start = '''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.185.11 172.30.185.12
exec /run/bin/server205 serve -insecure-local-auth -shared-tower \\
 -db /run/server/fixture.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.185.10:10000 -bap-activity 172.30.185.10:30001 \\
 -stun 172.30.185.11:3478,172.30.185.11:3074 -stun-alternate-ip 172.30.185.12 \\
 -world-udp 172.30.185.10:3074 -content-base-url http://172.30.185.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -seed none \\
 -local-account-bindings /run/server/account-bindings.json -metrics "" -changelog-git-dir ""
'''
    (ROOT / 'start-server210.sh').write_text(start)
    argv = ['docker', 'create', '--name', CLIENT, '--network', NETWORK, '--ip', CLIENT_IP,
            '--gpus', 'all', '--runtime', donor['HostConfig']['Runtime'], '--memory', '12g',
            '--shm-size', '2g', '--cap-add', 'SYS_PTRACE', '--log-opt', 'max-size=8m',
            '--log-opt', 'max-file=2', '--entrypoint', '/bin/bash']
    for key, value in {**environment, 'NVIDIA_DRIVER_CAPABILITIES': 'all'}.items():
        argv += ['-e', key + '=' + value]
    for value in donor['HostConfig'].get('SecurityOpt') or []:
        argv += ['--security-opt', value]
    for device in donor['HostConfig']['Devices']:
        argv += ['--device', ':'.join([device['PathOnHost'], device['PathInContainer'], device['CgroupPermissions']])]
    bind(argv, ROOT, '/run')
    bind(argv, RAM / 'client', '/run/client')
    bind(argv, RAM / 'client/rpcs3/cache', '/run/client/rpcs3/cache')
    bind(argv, RAM / 'client/rpcs3/dev_hdd1', '/run/client/rpcs3/dev_hdd1')
    bind(argv, RAM / 'cache/xdg', '/root/.cache/rpcs3')
    bind(argv, RAM / 'cache/nvidia', '/root/.cache/nvidia')
    bind(argv, RAM / 'observations', '/run/observations')
    bind(argv, RAM / 'observers', '/run/observers', False)
    bind(argv, RAM / 'tools', '/run/tools', False)
    for destination in ['/run/rpcs3', '/run/client/rpcs3/dev_flash',
                        '/run/client/rpcs3/dev_hdd0/game/NPUB31202',
                        '/run/client/rpcs3/dev_hdd0/home/00000001/exdata']:
        dependency = next(m for m in donor['Mounts'] if m['Destination'] == destination)
        if dependency['RW']:
            raise RuntimeError('expected immutable donor asset is writable')
        bind(argv, Path(dependency['Source']), destination, False)
    bind(argv, ROOT / 'frozen-tools/rpcs3_memory.py', '/run/tools/rpcs3_memory.py', False)
    argv += [donor['Image'], '/run/prepare-client210.sh']
    client_id = subprocess.check_output(argv, text=True).strip()
    argv = ['docker', 'create', '--name', SERVER, '--network', NETWORK, '--ip', SERVER_IP,
            '--cap-add', 'NET_ADMIN', '--log-opt', 'max-size=8m', '--log-opt', 'max-file=2',
            '--entrypoint', '/bin/bash']
    bind(argv, ROOT, '/run')
    bind(argv, RAM / 'bin/server205', '/run/bin/server205', False)
    bind(argv, RAM / 'traces', '/run/evidence/server/traces')
    bind(argv, ROOT / 'evidence/probe', '/run/probe')
    certificates = next(m['Source'] for m in old_server['Mounts'] if m['Destination'] == '/run/certs')
    bind(argv, Path(certificates), '/run/certs', False)
    argv += [old_server['Image'], '/run/start-server210.sh']
    server_id = subprocess.check_output(argv, text=True).strip()
    created = inspect(client_id)
    if created['HostConfig']['DeviceRequests'] != donor['HostConfig']['DeviceRequests']:
        raise RuntimeError('actual GPU DeviceRequests differ')
    receipt = dict(status='staged_no_native', root=str(ROOT), ram=str(RAM), RPCN_row=1,
                   containers=dict(client=client_id, server=server_id), image=donor['Image'],
                   network=NETWORK, subnet=SUBNET, client_ip=CLIENT_IP, server_ip=SERVER_IP,
                   local_budget_bytes=local_budget, free_before=free_before,
                   free_after=shutil.disk_usage(ROOT).free, tmpfs_free=shutil.disk_usage(RAM).free,
                   source_profile_preserved=True, audio='unchanged cloned Null; video only',
                   signed_ELF_guest='/run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf')
    (ROOT / 'staged210.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt, indent=2))


if __name__ == '__main__':
    main()
