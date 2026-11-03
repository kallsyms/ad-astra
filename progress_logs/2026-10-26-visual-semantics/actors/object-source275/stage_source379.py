"""Create Source375 containers only after explicit runtime handback; frozen283/302 inputs."""
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess
import tarfile
import yaml

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/object-source375')
RAM = Path('/dev/shm/d1-object-source375-252')
CLIENT, SERVER = 'd1-object-source375-client', 'd1-object-source375-server'
NETWORK = 'd1-actors-crota-candidate142'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def inspect(identifier):
    return json.loads(subprocess.check_output(['docker', 'inspect', identifier]))[0]


def bind(argv, source, target, writable):
    source = Path(source)
    if not source.exists():
        raise RuntimeError('missing declared dependency: ' + str(source))
    argv += ['--mount', 'type=bind,src=' + str(source) + ',dst=' + target + ('' if writable else ',readonly')]


def main():
    original = json.loads((ROOT / 'evidence/setup/donor353-inspects.private.json').read_text())
    for value in original:
        current = inspect(value['Id'])
        if current['State']['Running'] or current['State']['Pid']:
            raise RuntimeError('released pair is no longer stopped')
    donor, server_donor = original[0], original[1]
    if donor['Image'] != 'sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328':
        raise RuntimeError('actual target image differs')
    if sha(RAM / 'bin/server283') != '5744d5df5a01a7a6d6ad5998cb130b65adab1d9130e38acf87964fa680be73f7':
        raise RuntimeError('frozen283 binary differs')
    if sha(ROOT / 'source-cursor.sqlite') != 'b4dcaa6f43e7d8ac6bc472b40b959150f03153ddc97b065faafcd976fb301ef4':
        raise RuntimeError('original Resume5 fixture differs')
    # All bulk output is RAM. The source DB is1.1MB, both closed donor
    # writable layers were0.24MB each, and per-container Docker logs are
    # bounded to2x2MB. Reserve32MiB for DB/WAL, receipts, layers and logs.
    free = shutil.disk_usage(ROOT).free
    if free - 32 * 1024 * 1024 < 700 * 1024 * 1024:
        raise RuntimeError('bounded32MiB Source DB/rotated-log budget does not fit')
    network = json.loads(subprocess.check_output(['docker', 'network', 'inspect', NETWORK]))[0]
    if network['Containers'] or not any(value.get('Subnet') == '172.30.185.0/24' for value in network['IPAM']['Config']):
        raise RuntimeError('exact owned185 network is not inactive')
    if not (RAM / 'observers/actors/object-source275/call_source288.py').is_file():
        raise RuntimeError('frozen corrected302 observer input missing')
    if sha(RAM / 'native/EBOOT.1.24.ca.elf') != 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8':
        raise RuntimeError('native decoder ELF differs')
    config_changes = []
    profile = RAM / 'client/rpcs3'
    for config in [profile / 'config.yml', profile / 'custom_configs/config_NPUB31202.yml']:
        if not config.exists():
            continue
        before = config.read_bytes()
        document = yaml.safe_load(before)
        if not isinstance(document, dict):
            raise RuntimeError('configuration is not a mapping')
        if 'Net' in document:
            document['Net']['DNS address'] = '172.30.185.10'
            swaps = document['Net'].get('IP swap list', '')
            document['Net']['IP swap list'] = swaps.replace('172.30.186.', '172.30.185.')
        core = document.get('Core', {})
        if core and (core.get('PPU Decoder') != 'Recompiler (LLVM)' or core.get('SPU Decoder') != 'Recompiler (LLVM)'):
            raise RuntimeError('donor LLVM configuration changed')
        video = document.get('Video', {})
        if video and video.get('Renderer') != 'Vulkan':
            raise RuntimeError('donor Vulkan renderer changed')
        (ROOT / 'evidence/setup' / (config.name + '.original375')).write_bytes(before)
        config.write_text(yaml.safe_dump(document, sort_keys=False))
        config_changes.append(dict(path=str(config), before=hashlib.sha256(before).hexdigest(), after=sha(config),
                                   change='own clone Net186→185 only; decoder/renderer/audio values held'))
    (ROOT / 'server').mkdir()
    shutil.copy2(ROOT / 'source-cursor.sqlite', ROOT / 'server/fixture.sqlite')
    label = yaml.safe_load((profile / 'rpcn.yml').read_text())['NPID']
    with sqlite3.connect(ROOT / 'server/fixture.sqlite') as database:
        account = database.execute('SELECT parent_key_hex, selected_character_id FROM accounts WHERE id=?', ('pair-leader',)).fetchone()
        if account != ('400000001abad13f', 'pair-leader:generated-destination:titan-light8'):
            raise RuntimeError('exact source account/selection differs')
        if database.execute('SELECT runtime_key_hex FROM characters WHERE id=?', (account[1],)).fetchone() != ('2000000021f35ec8',):
            raise RuntimeError('exact source character differs')
        database.execute('UPDATE accounts SET display_name=? WHERE id=?', (label, 'pair-leader'))
    (ROOT / 'server/account-bindings.json').write_text(json.dumps({'172.30.185.20': 'pair-leader'}) + '\n')
    (ROOT / 'probe').mkdir()
    (ROOT / 'evidence/client').mkdir()
    client_runtime, server_runtime = RAM / 'client-runtime', RAM / 'server-runtime'
    client_runtime.mkdir(); server_runtime.mkdir()
    shutil.copy2(ROOT / 'evidence/setup/prepare-client184.sh', client_runtime / 'prepare-client375.sh')
    shutil.copy2(ROOT / 'nvidia_icd.json', client_runtime / 'nvidia_icd.json')
    shutil.copy2(ROOT / 'configure_addresses.py', server_runtime / 'configure_addresses.py')
    environment = dict(DISPLAY=':99', XDG_CONFIG_HOME='/run/client', XDG_RUNTIME_DIR='/tmp/runtime-root',
                       QT_QPA_PLATFORM_PLUGIN_PATH='/usr/plugins/platforms', RPCS3_BIN='/run/rpcs3',
                       RPCS3_RUNTIME_LOG='/run/client/rpcs3/RPCS3.log')
    (ROOT / 'runtime-env.json').write_text(json.dumps(environment, indent=2) + '\n')
    start = '''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.185.11 172.30.185.12
exec /run/server283 serve -insecure-local-auth -shared-tower \\
 -db /run/server/fixture.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.185.10:10000 -bap-activity 172.30.185.10:30001 \\
 -stun 172.30.185.11:3478,172.30.185.11:3074 -stun-alternate-ip 172.30.185.12 \\
 -world-udp 172.30.185.10:3074 -content-base-url http://172.30.185.10:8080/retail/v1 \\
 -trace-dir /run/traces -seed none -local-account-bindings /run/server/account-bindings.json \\
 -metrics "" -changelog-git-dir ""
'''
    (server_runtime / 'start-server375.sh').write_text(start)
    argv = ['docker', 'create', '--name', CLIENT, '--network', NETWORK, '--ip', '172.30.185.20',
            '--gpus', 'all', '--runtime', donor['HostConfig']['Runtime'], '--memory', '12g', '--shm-size', '2g',
            '--cap-add', 'SYS_PTRACE', '--log-opt', 'max-size=2m', '--log-opt', 'max-file=2', '--entrypoint', '/bin/bash']
    for key, value in {**environment, 'NVIDIA_DRIVER_CAPABILITIES': 'all'}.items():
        argv += ['-e', key + '=' + value]
    for value in donor['HostConfig'].get('SecurityOpt') or []:
        argv += ['--security-opt', value]
    for device in donor['HostConfig']['Devices']:
        argv += ['--device', ':'.join([device['PathOnHost'], device['PathInContainer'], device['CgroupPermissions']])]
    for source, destination, writable in [(client_runtime, '/run', True), (RAM / 'client', '/run/client', True),
        (profile / 'cache', '/run/client/rpcs3/cache', True), (profile / 'dev_hdd1', '/run/client/rpcs3/dev_hdd1', True),
        (RAM / 'cache/xdg', '/root/.cache/rpcs3', True), (RAM / 'cache/nvidia', '/root/.cache/nvidia', True),
        (RAM / 'observations', '/run/evidence', True), (RAM / 'observations', '/run/observations', True),
        (RAM / 'observers', '/run/observers', False), (RAM / 'tools', '/run/tools', False)]:
        bind(argv, source, destination, writable)
    for destination in ['/run/rpcs3', '/run/client/rpcs3/dev_flash', '/run/client/rpcs3/dev_hdd0/game/NPUB31202',
                        '/run/client/rpcs3/dev_hdd0/home/00000001/exdata']:
        mount, = [value for value in donor['Mounts'] if value['Destination'] == destination]
        if mount['RW']:
            raise RuntimeError('immutable asset unexpectedly writable')
        bind(argv, mount['Source'], destination, False)
    argv += [donor['Image'], '/run/prepare-client375.sh']
    client = subprocess.check_output(argv, text=True).strip()
    argv = ['docker', 'create', '--name', SERVER, '--network', NETWORK, '--ip', '172.30.185.10',
            '--cap-add', 'NET_ADMIN', '--log-opt', 'max-size=2m', '--log-opt', 'max-file=2', '--entrypoint', '/bin/bash']
    certificates, = [value for value in server_donor['Mounts'] if value['Destination'] == '/run/certs']
    for source, destination, writable in [(server_runtime, '/run', True), (RAM / 'bin/server283', '/run/server283', False),
        (ROOT / 'server', '/run/server', True), (ROOT / 'probe', '/run/probe', True), (RAM / 'traces', '/run/traces', True),
        (certificates['Source'], '/run/certs', False)]:
        bind(argv, source, destination, writable)
    argv += [server_donor['Image'], '/run/start-server375.sh']
    server = subprocess.check_output(argv, text=True).strip()
    created = inspect(client)
    if created['HostConfig']['DeviceRequests'] != donor['HostConfig']['DeviceRequests']:
        raise RuntimeError('actual DeviceRequests differ')
    receipt = dict(status='staged_not_started', root=str(ROOT), ram=str(RAM),
        client=client, server=server, network=NETWORK, subnet='172.30.185.0/24', row=1,
        client_ip='172.30.185.20', server_ip='172.30.185.10', local_budget=32 * 1024 * 1024,
        root_free_before=free, root_free_after=shutil.disk_usage(ROOT).free, config_changes=config_changes,
        binary_sha256=sha(RAM / 'bin/server283'), native_elf_sha256=sha(RAM / 'native/EBOOT.1.24.ca.elf'),
        audio='cloned value unchanged; no audio claim', native_started=False)
    (ROOT / 'evidence/setup/staged375.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps({key: value for key, value in receipt.items() if key != 'config_changes'}))


if __name__ == '__main__':
    main()
