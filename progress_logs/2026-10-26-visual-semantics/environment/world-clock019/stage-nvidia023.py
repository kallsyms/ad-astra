#!/usr/bin/env python3
"""Create only the new owned ENV234 pair from the explicitly released recipe."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import stat
import subprocess
import time
import yaml

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment-interval023')
EVIDENCE = ROOT / 'world-clock019/evidence/world-clock019'
PRESENTATION = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-f39-gating004')
CLIENT = 'd1-env-interval023-client'
SERVER = 'd1-env-interval023-server'
NETWORK = 'd1-visual-semantics-environment-reset234'


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def inspect(name):
    return json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]


old_client, old_server = [inspect('d1-visual-semantics-f39-gating004-' + role) for role in ('client', 'server')]
assert all(not row['State']['Running'] and row['State']['Pid'] == 0 for row in (old_client, old_server))
network = json.loads(subprocess.check_output(['docker', 'network', 'inspect', NETWORK]))[0]
assert network['Containers'] == {} and network['IPAM']['Config'][0]['Subnet'] == '172.30.234.0/24'
profile = ROOT / 'client/rpcs3'
for name in ('config.yml', 'input_configs/global/Default.yml'):
    shutil.copy2(PRESENTATION / 'client/rpcs3' / name, profile / name)
(profile / 'rpcn.yml').chmod(0o600)
assert digest(profile / 'rpcn.yml') == 'd3e560a28084162c6829aee6c129c1a783ca201dbe5ba3e39dcbcb1d29900f51'
database = ROOT / 'world-clock019/server/world-clock019.sqlite'
assert digest(database) == '0da8f963a9fe91550864d4299ca02343c323946e66ccacaac8ac170e8bdb3c0d'
own_name = yaml.safe_load((profile / 'rpcn.yml').read_text())['NPID']
with sqlite3.connect(database) as connection:
    assert connection.execute('select id,parent_key_hex,selected_character_id from accounts').fetchall() == [
        ('local-account', '4000000007bad13f', 'titan-light8')]
    assert connection.execute('select runtime_key_hex,level,light from characters').fetchall() == [('200000000ef35ec8', 2, 8)]
    connection.execute('update accounts set display_name=? where id=?', (own_name, 'local-account'))
    connection.commit()
    assert not list(connection.execute('pragma foreign_key_check'))
connection.close()
binary = ROOT / 'world-clock019/bin/d1-v2-server-world-clock019'
assert digest(binary) == '940cb1abdd9fcc53840eff8e1c81b58eeb25da9e6c260e2bc14bff0c7f11cb73'
binary.chmod(0o755)
prepare = ROOT / 'prepare-client023.sh'
prepare.write_text('''#!/bin/bash
set -euo pipefail
ulimit -s 65536
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/world-clock019/evidence/world-clock019/setup/xvfb023.log 2>&1 &
for i in {1..30}; do xdpyinfo >/dev/null 2>&1 && break; sleep .2; done
matchbox-window-manager -use_titlebar no >/run/world-clock019/evidence/world-clock019/setup/wm023.log 2>&1 &
python3 -c 'import PIL,yaml'
python3 /run/world-clock019/evidence/world-clock019/bundle/control020.py enable-ipc >/run/world-clock019/evidence/world-clock019/setup/ipc023.json
python3 /run/world-clock019/evidence/world-clock019/bundle/control020.py network --d1-server-ip 172.30.234.10 --d1-stun-ip 172.30.234.11 >/run/world-clock019/evidence/world-clock019/setup/network023.json
exec sleep infinity
''')
prepare.chmod(0o755)
mounts = {mount['Destination']: mount for mount in old_client['Mounts']}
runtime = Path(mounts['/run/bin/rpcn34/rpcs3']['Source'])
assert digest(runtime) == 'fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a'
command = ['docker', 'create', '--name', CLIENT, '--network', NETWORK, '--ip', '172.30.234.20',
           '--gpus', 'all', '--ipc', 'private', '--shm-size', '2g', '--cap-add', 'SYS_PTRACE', '--entrypoint', '/bin/bash']
environment = {'NVIDIA_DRIVER_CAPABILITIES': 'all', 'NVIDIA_VISIBLE_DEVICES': 'all',
               'DISPLAY': ':99', 'XDG_CONFIG_HOME': '/run/client',
               'QT_QPA_PLATFORM_PLUGIN_PATH': '/usr/plugins/platforms',
               'RPCS3_BIN': '/run/bin/rpcn34/rpcs3', 'RPCS3_RUNTIME_LOG': '/run/client/rpcs3/RPCS3.log',
               'PULSE_SERVER': 'unix:/run/world-clock019/pulse020/native'}
for name, value in environment.items():
    command += ['-e', name + '=' + value]
devices = []
for name in ('nvidia0', 'nvidiactl', 'nvidia-modeset', 'nvidia-uvm', 'nvidia-uvm-tools'):
    path = Path('/dev') / name
    info = path.stat()
    assert stat.S_ISCHR(info.st_mode)
    devices.append({'path': str(path), 'major': os.major(info.st_rdev), 'minor': os.minor(info.st_rdev)})
    command += ['--device', str(path) + ':' + str(path) + ':rwm']
command += ['-v', str(ROOT) + ':/run', '-v', str(EVIDENCE / 'bundle/tools') + ':/run/tools:ro']
for destination in ('/run/bin/rpcn34/rpcs3', '/run/game-source', '/run/client/rpcs3/cache',
                    '/run/client/rpcs3/dev_hdd0/game/NPUB31202', '/run/client/rpcs3/dev_flash',
                    '/run/client/rpcs3/dev_hdd0/home/00000001/exdata', '/root/.cache/rpcs3'):
    mount = mounts[destination]
    command += ['-v', mount['Source'] + ':' + destination + (':rw' if mount['RW'] else ':ro')]
command += [old_client['Image'], '/run/prepare-client023.sh']
client_id = subprocess.check_output(command, text=True).strip()
cert = next(m['Source'] for m in old_server['Mounts'] if m['Destination'] == '/run/certs')
server_command = ['docker', 'create', '--name', SERVER, '--network', NETWORK, '--ip', '172.30.234.10',
                  '--cap-add', 'NET_ADMIN', '--memory', '2g', '--cpus', '2', '--entrypoint', '/bin/bash',
                  '-v', str(ROOT) + ':/run', '-v', str(ROOT / 'world-clock019/server') + ':/run/server',
                  '-v', str(ROOT / 'world-clock019/evidence') + ':/run/evidence', '-v', cert + ':/run/certs:ro',
                  old_server['Image'], '/run/world-clock019/start-server019.sh']
server_id = subprocess.check_output(server_command, text=True).strip()
receipt = {'time_unix': time.time(), 'client': CLIENT, 'client_id': client_id, 'server': SERVER, 'server_id': server_id,
           'client_image': old_client['Image'], 'server_image': old_server['Image'], 'created_not_started': True,
           'namespace': 234, 'rpcn_row': 3, 'own_rpcn_hash_held': True, 'row4_credential_files_unchanged': True,
           'database_sha256': digest(database), 'fixture_alignment': 'own name only; level2/light8 and all other state held',
           'runtime_sha256': digest(runtime), 'private_binary_sha256': digest(binary), 'devices': devices,
           'warm_same_host_caches_exclusively_reused': True, 'source_guards_changed': False,
           'client_command': command, 'server_command': server_command}
(EVIDENCE / 'setup/nvidia-stage023.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps({key: value for key, value in receipt.items() if key not in ('client_command', 'server_command')}))
