#!/usr/bin/env python3
"""Clone the released Dye015 recipe for Team010; create containers but never boot."""

import copy
import hashlib
import http.client
import json
import os
from pathlib import Path
import shutil
import socket
import sqlite3
import stat
import subprocess
import time

import yaml


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/player-team-local-hud010')
OLD = ROOT.parent / 'equipment/dye-channel015'
NETWORK = 'd1-visual-semantics-environment-reset234'
SOURCE = 'ee1e155f86a0f1f88174814e16acc925e617add55884704f09080c3399d9633a'
BINARY = '84b75bea1dc83c4b5202b7507ed2d06c3d619d665879942630d9e624ed8ed1a0'
ELF = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/count-offline-scope001/elf/EBOOT.1.24.ca.elf')
ELF_SHA = 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
OLD_IDS = ['399a5d765817ac02cbaab6aff80d6e964b8171ab19d0f99d78147c06a1856336',
           '21f929aec94b0c16b76c7fd96960b0bdcd63d3d29531e141227559962fcf6e7f']


def inspect(*args):
    return json.loads(subprocess.check_output(['docker', 'inspect', *args]))


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


class Connection(http.client.HTTPConnection):
    def __init__(self):
        super().__init__('localhost')

    def connect(self):
        self.sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        self.sock.connect('/var/run/docker.sock')


def create(name, config):
    connection = Connection()
    connection.request('POST', '/v1.45/containers/create?name=' + name,
                       json.dumps(config), {'Content-Type': 'application/json'})
    response = connection.getresponse()
    payload = response.read().decode()
    if response.status != 201:
        raise RuntimeError('owned create refused: ' + str(response.status) + ' ' + payload)
    return json.loads(payload)['Id']


def main():
    assert not (ROOT / 'runtime-package010.json').exists()
    assert not (ROOT / 'client').exists() and not (ROOT / 'server/server.sqlite').exists()
    old = inspect(*OLD_IDS)
    assert all(not row['State']['Running'] and row['State']['Pid'] == 0 for row in old)
    assert [row['Id'] for row in old] == OLD_IDS
    actual_devices = []
    for device in old[0]['HostConfig']['Devices']:
        observed = os.stat(device['PathOnHost'])
        assert stat.S_ISCHR(observed.st_mode)
        actual_devices.append({'path': device['PathOnHost'],
                               'major': os.major(observed.st_rdev), 'minor': os.minor(observed.st_rdev)})
    assert len(actual_devices) == 5
    assert digest(ROOT / 'bin/server009') == BINARY
    assert digest(ELF) == ELF_SHA
    # A hard link supplies the host decoder without duplicating the ELF bytes;
    # the client also mounts the original explicitly read-only below.
    os.link(ELF, ROOT / 'source/EBOOT.1.24.ca.elf')
    network = json.loads(subprocess.check_output(['docker', 'network', 'inspect', NETWORK]))[0]
    assert network['Containers'] == {}
    warm = {m['Source'] for m in old[0]['Mounts']
            if m['Destination'] in ('/root/.cache/rpcs3', '/run/client/rpcs3/cache')}
    active = subprocess.check_output(['docker', 'ps', '-q'], text=True).split()
    for identifier in active:
        assert not any(m['RW'] and m['Source'] in warm for m in inspect(identifier)[0]['Mounts'])
    assert shutil.disk_usage(ROOT).free > 700 * 1024 * 1024
    profile = ROOT / 'client/rpcs3'
    profile.mkdir(parents=True)
    for name in ('config.yml', 'ipc.yml', 'rpcn.yml', 'games.yml'):
        shutil.copyfile(OLD / 'client/rpcs3' / name, profile / name)
    for name in ('input_configs', 'GuiConfigs', 'patches'):
        source = OLD / 'client/rpcs3' / name
        if source.exists():
            shutil.copytree(source, profile / name)
    config = yaml.safe_load((profile / 'config.yml').read_text())
    assert config['Core']['PPU Decoder'] == 'Recompiler (LLVM)'
    assert config['Core']['SPU Decoder'] == 'Recompiler (LLVM)'
    assert config['Video']['Renderer'] == 'Vulkan'
    # Only the disposable DB display name may be aligned; never print the value.
    online_name = yaml.safe_load((profile / 'rpcn.yml').read_text())['NPID']
    source_db = OLD / 'server/server.sqlite'
    database = ROOT / 'server/server.sqlite'
    database.parent.mkdir(exist_ok=True)
    with sqlite3.connect('file:' + str(source_db) + '?mode=ro', uri=True) as before:
        with sqlite3.connect(database) as after:
            before.backup(after)
    with sqlite3.connect(database) as db:
        account = db.execute('SELECT id,parent_key_hex,selected_character_id FROM accounts').fetchall()
        assert len(account) == 1 and account[0][1] == '400000001abad13f'
        assert db.execute('SELECT runtime_key_hex FROM characters WHERE id=?',
                          (account[0][2],)).fetchone()[0] == '2000000021f35ec8'
        db.execute('UPDATE accounts SET display_name=? WHERE id=?', (online_name, account[0][0]))
        db.commit()
        assert db.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
    for name in ('configure_addresses.py',):
        shutil.copyfile(OLD / name, ROOT / name)
    tool_source = next(m['Source'] for m in old[0]['Mounts'] if m['Destination'] == '/run/tools')
    for source in Path(tool_source).rglob('*'):
        if source.is_file() and source.suffix in ('.py', '.json', '.yaml', '.yml', '.d1script'):
            target = ROOT / 'tools' / source.relative_to(tool_source)
            target.parent.mkdir(parents=True, exist_ok=True)
            shutil.copyfile(source, target)
    for name in ('probe/requests', 'evidence/client', 'evidence/native', 'evidence/probe',
                 'evidence/server', 'evidence/setup', 'evidence/preflight'):
        (ROOT / name).mkdir(parents=True, exist_ok=True)
    scripts = {
        'prepare-client010.sh': (OLD / 'prepare-client015.sh').read_text().replace('015.log', '010.log'),
        'start-client010.sh': (OLD / 'start-client015.sh').read_text().replace(
            '/run/bin/rpcn34/rpcs3', '/run/rpcs3').replace('stdout015.log', 'stdout010.log'),
        'start-server010.sh': (OLD / 'start-server015.sh').read_text().replace(
            '/run/bin/server015', '/run/bin/server009').replace('stdout015.log', 'stdout010.log'),
    }
    for name, text in scripts.items():
        (ROOT / name).write_text(text)
        (ROOT / name).chmod(0o755)
    environment = {'DISPLAY': ':99', 'XDG_CONFIG_HOME': '/run/client',
                   'XDG_RUNTIME_DIR': '/tmp/runtime-root',
                   'RPCS3_RUNTIME_LOG': '/run/client/rpcs3/RPCS3.log',
                   'RPCS3_BIN': '/run/rpcs3',
                   'QT_QPA_PLATFORM_PLUGIN_PATH': '/usr/plugins/platforms',
                   'PYTHONPATH': '/run/tools:/run/local-tools'}
    (ROOT / 'runtime-env010.json').write_text(json.dumps(environment, indent=2) + '\n')
    containers = {}
    for role, row in zip(('client', 'server'), old):
        if NETWORK in row['NetworkSettings']['Networks']:
            subprocess.run(['docker', 'network', 'disconnect', NETWORK, row['Id']], check=True)
        name = 'd1-player-team010-' + role
        config, host = copy.deepcopy(row['Config']), copy.deepcopy(row['HostConfig'])
        config.update(Hostname=name, Image=row['Image'], Labels={'d1.trial': 'player-team-local-hud010'})
        config['Cmd'] = ['/run/prepare-client010.sh' if role == 'client' else '/run/start-server010.sh']
        mounts = []
        for observed in row['Mounts']:
            assert observed['Type'] == 'bind'
            mount = {'Type': 'bind', 'Source': observed['Source'],
                     'Target': observed['Destination'], 'ReadOnly': not observed['RW']}
            target = mount['Target']
            if target == '/run/reader':
                continue
            if target == '/run':
                mount['Source'] = str(ROOT)
            elif target == '/run/server':
                mount['Source'] = str(ROOT / 'server')
            elif target == '/run/evidence':
                mount['Source'] = str(ROOT / 'evidence')
            elif target == '/run/bin/server015':
                mount['Source'], mount['Target'] = str(ROOT / 'bin/server009'), '/run/bin/server009'
            elif target == '/run/tools':
                mount['Source'] = str(ROOT / 'tools')
            mounts.append(mount)
        if role == 'client':
            binary = next(m['Source'] for m in mounts if m['Target'] == '/run/bin/rpcn34/rpcs3')
            for source, target in [(binary, '/run/rpcs3'), (str(ROOT / 'source'), '/run/source'),
                                   (str(ROOT / 'local-tools'), '/run/local-tools'),
                                   (str(ELF), '/run/source/EBOOT.1.24.ca.elf')]:
                mounts.append({'Type': 'bind', 'Source': source, 'Target': target, 'ReadOnly': True})
        for mount in mounts:
            if mount['Target'].startswith('/run/'):
                target = ROOT / mount['Target'][len('/run/'):]
                if Path(mount['Source']).is_dir():
                    target.mkdir(parents=True, exist_ok=True)
                elif not target.exists():
                    target.parent.mkdir(parents=True, exist_ok=True)
                    target.touch()
        host.update(Mounts=mounts, Binds=None, NetworkMode=NETWORK,
                    RestartPolicy={'Name': 'no', 'MaximumRetryCount': 0})
        address = '172.30.234.20' if role == 'client' else '172.30.234.10'
        config.update(HostConfig=host, NetworkingConfig={'EndpointsConfig': {
            NETWORK: {'IPAMConfig': {'IPv4Address': address}}}})
        identifier = create(name, config)
        actual = inspect(identifier)[0]
        assert actual['State']['Pid'] == 0 and actual['State']['Status'] == 'created'
        containers[role] = {'name': name, 'id': identifier, 'image': actual['Image']}
    files = []
    for subdirectory in ('source', 'local-tools', 'tools'):
        for path in sorted((ROOT / subdirectory).rglob('*')):
            if path.is_file() and path.suffix in ('.json', '.py', '.yaml', '.yml', '.d1script'):
                files.append({'path': str(path.relative_to(ROOT)), 'sha256': digest(path)})
    for name in ('run_local_team010.py', 'stage_runtime010.py', 'helper-derivation010.json',
                 'identity_preflight010.py', 'read_admission010.py',
                 'runtime-env010.json', 'start-client010.sh', 'start-server010.sh',
                 'prepare-client010.sh', 'configure_addresses.py'):
        files.append({'path': name, 'sha256': digest(ROOT / name)})
    package = {'id': 'player-team-local-hud-runtime-package010', 'time_unix': time.time(),
               'source_digest': SOURCE, 'binary_sha256': BINARY, 'containers': containers,
               'files': files, 'namespace': 234, 'RPCN_row': 3,
               'source_client': OLD_IDS[0], 'source_server': OLD_IDS[1],
               'source_DB_sha256': digest(source_db), 'DB_sha256': digest(database),
               'profile_graphics_sha256': digest(profile / 'config.yml'),
               'display_name_privately_aligned': True, 'credentials_exported': False,
               'warm_cache_no_writer': True, 'runtime_started': False,
               'tool_source': tool_source, 'explicit_current_devices': actual_devices,
               'canonical_ELF': {'source': str(ELF), 'sha256': ELF_SHA, 'client_mount': 'read-only'},
               'fixture': 'Ordinary post-Offers Scoutmail DB; private P17 cold-entry constructor; no earned PvP/bonus claim'}
    (ROOT / 'runtime-package010.json').write_text(json.dumps(package, indent=2) + '\n')
    print(json.dumps({'status': 'created/PID0; no boot', 'containers': containers,
                      'package_sha256': digest(ROOT / 'runtime-package010.json')}))


if __name__ == '__main__':
    main()
