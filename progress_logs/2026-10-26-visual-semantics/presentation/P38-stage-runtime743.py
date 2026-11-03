"""Create stopped, isolated Marker255 containers from the closed owned row3 donor."""

from pathlib import Path
import hashlib
import json
import os
import shutil
import sqlite3
import subprocess
import time


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/marker255-caption742')
DONOR = ROOT.parent / 'p12-shield459'
CLIENT = 'd1-presentation-caption742-client'
SERVER = 'd1-presentation-caption742-server'
NETWORK = 'd1-visual-semantics-environment-reset234'
BINARY_SHA = '79ca76a41a997116b90ff7e430ee68dc88f07190fa81f6fbf26a8838624a689c'


def command(argv):
    return subprocess.check_output(argv, text=True).strip()


def pin(path):
    data = path.read_bytes()
    return dict(path=str(path), bytes=len(data), sha256=hashlib.sha256(data).hexdigest())


with (ROOT / 'stage743.lock').open('x'):
    pass
old_client = json.loads(command(['docker', 'inspect', 'd1-p12shield459-client']))[0]
old_server = json.loads(command(['docker', 'inspect', 'd1-p12shield459-server']))[0]
assert not old_client['State']['Running'] and old_client['State']['Pid'] == 0
assert not old_server['State']['Running'] and old_server['State']['Pid'] == 0
assert not json.loads(command(['docker', 'network', 'inspect', NETWORK]))[0]['Containers']
assert shutil.disk_usage(ROOT).free > 1_500_000_000  # Bounded profile/DB/media; frozen binary is hardlinked.
assert pin(ROOT / 'bin/server627')['sha256'] == BINARY_SHA
assert (ROOT / 'bin/server627').stat().st_mode & 0o111  # Never alter the frozen donor inode.
for part in ['evidence/setup', 'evidence/client', 'evidence/server', 'client/rpcs3', 'server', '.d1/screenshots']:
    (ROOT / part).mkdir(parents=True, exist_ok=True)
shutil.copytree(DONOR / 'client/rpcs3', ROOT / 'client/rpcs3', symlinks=True, dirs_exist_ok=True,
                ignore=shutil.ignore_patterns('cache', 'dev_flash', 'game', 'exdata', 'RPCS3.log*', 'screenshots'))
assert not (ROOT / 'server/server.sqlite').exists()
shutil.copyfile(DONOR / 'server/server.sqlite', ROOT / 'server/server.sqlite')
assert pin(DONOR / 'server/server.sqlite')['sha256'] == pin(ROOT / 'server/server.sqlite')['sha256']
db = sqlite3.connect('file:' + str(ROOT / 'server/server.sqlite') + '?mode=ro', uri=True)
assert db.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
assert db.execute('SELECT count(*) FROM characters WHERE runtime_key_hex=?', ('2000000021f35ec8',)).fetchone()[0] == 1
db.close()
shutil.copyfile(DONOR / 'server/bindings.json', ROOT / 'server/bindings.json')
assert set(json.loads((ROOT / 'server/bindings.json').read_text())) == {'172.30.234.20'}
shutil.copyfile(DONOR / 'configure_addresses.py', ROOT / 'configure_addresses.py')

server_script = '''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.234.11 172.30.234.12
exec /run/bin/server627 serve -insecure-local-auth -seed none -db /run/server/server.sqlite \\
 -local-account-bindings /run/server/bindings.json -changelog-git-dir '' \\
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \\
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \\
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -metrics '' >/run/evidence/server/stdout743.log 2>&1
'''
prepare_script = '''#!/bin/bash
set -euo pipefail
ulimit -s 65536
mkdir -p /tmp/runtime-root
chmod 700 /tmp/runtime-root
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/setup/xvfb743.log 2>&1 &
ready=false
for i in {1..30}; do if xdpyinfo >/dev/null 2>&1; then ready=true; break; fi; sleep .2; done
$ready
matchbox-window-manager -use_titlebar no >/run/evidence/setup/wm743.log 2>&1 &
python3 /run/tools/rpcs3ctl.py enable-ipc >/run/evidence/setup/ipc743.json
python3 /run/tools/rpcs3ctl.py network --d1-server-ip 172.30.234.10 --d1-stun-ip 172.30.234.11 >/run/evidence/setup/network743.json
exec sleep infinity
'''
launch_script = '''#!/bin/bash
set -euo pipefail
ulimit -s 65536
exec python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 \\
 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \\
 --extra-arg=--config --extra-arg=/run/client/rpcs3/config.yml \\
 --wait-pine 30 --log /run/evidence/client/stdout743.log
'''
for name, content in [('start-server743.sh', server_script), ('prepare-client743.sh', prepare_script), ('start-client743.sh', launch_script)]:
    (ROOT / name).write_text(content)
    os.chmod(ROOT / name, 0o755)
env = {key: value for key, value in (entry.split('=', 1) for entry in old_client['Config']['Env'])
       if key in ['QT_QPA_PLATFORM_PLUGIN_PATH', 'XDG_CONFIG_HOME', 'DISPLAY', 'RPCS3_BIN', 'RPCS3_RUNTIME_LOG',
                  'PYTHONPATH', 'XDG_RUNTIME_DIR', 'NVIDIA_DRIVER_CAPABILITIES', 'PATH']}
env['PYTHONPATH'] = '/run/private:/run/tools'
(ROOT / 'runtime-environment743.json').write_text(json.dumps(env, indent=2) + '\n')
client = ['docker', 'create', '--name', CLIENT, '--network', NETWORK, '--ip', '172.30.234.20', '--gpus', 'all',
          '--memory', '10g', '--shm-size', '2g', '--cap-add', 'SYS_PTRACE', '--security-opt', 'label=disable']
for device in old_client['HostConfig']['Devices']:
    client += ['--device', device['PathOnHost'] + ':' + device['PathInContainer']]
for mount in old_client['Mounts']:
    src = mount['Source']
    if src == str(DONOR) or src == str(DONOR / 'evidence'):
        src = str(ROOT) + src[len(str(DONOR)):]
    arg = 'type=bind,src=' + src + ',dst=' + mount['Destination']
    if not mount['RW']:
        arg += ',readonly'
    client += ['--mount', arg]
for key, value in env.items():
    client += ['-e', key + '=' + value]
client += [old_client['Image'], '/run/prepare-client743.sh']
server = ['docker', 'create', '--name', SERVER, '--network', NETWORK, '--ip', '172.30.234.10',
          '--memory', '3g', '--cap-add', 'NET_ADMIN']
for mount in old_server['Mounts']:
    src = mount['Source']
    if src == str(DONOR) or src.startswith(str(DONOR) + '/'):
        src = str(ROOT) + src[len(str(DONOR)):]
    arg = 'type=bind,src=' + src + ',dst=' + mount['Destination']
    if not mount['RW']:
        arg += ',readonly'
    server += ['--mount', arg]
server += [old_client['Image'], '/run/start-server743.sh']
client_id, server_id = command(client), command(server)
receipt = dict(id='P38-stage-runtime743', created_unix=time.time(), root=str(ROOT), client_id=client_id,
               server_id=server_id, client_argv=client, server_argv=server,
               inputs=[pin(ROOT / 'bin/server627'), pin(DONOR / 'server/server.sqlite'), pin(ROOT / 'server/server.sqlite')],
               status='created stopped; no native or field action',
               fixture='Exact closed own row3 P12 profile/DB copy; no DB/account/progression change. Pure024 production plus isolated three-controller typed publisher; no SABER private hook.',
               assists='none', originals_preserved=True)
(ROOT / 'evidence/setup/staged743.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps({key: receipt[key] for key in ['id', 'client_id', 'server_id', 'status']}))
