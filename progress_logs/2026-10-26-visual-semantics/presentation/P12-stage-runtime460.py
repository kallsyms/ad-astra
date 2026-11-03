"""Stage one isolated shield-max trial from closed owned profiles and a pinned boss fixture."""
from pathlib import Path
import hashlib
import json
import os
import shutil
import sqlite3
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/p12-shield459')
DONOR = ROOT.parent / 'sequence-arguments224-363'
CLIENT = 'd1-p12shield459-client'
SERVER = 'd1-p12shield459-server'
NETWORK = 'd1-visual-semantics-environment-reset234'

def command(argv):
    return subprocess.check_output(argv, text=True).strip()

def pin(path):
    data = path.read_bytes()
    return dict(path=str(path), bytes=len(data), sha256=hashlib.sha256(data).hexdigest())

with (ROOT/'stage460.lock').open('x'):
    pass
old_client = json.loads(command(['docker','inspect','d1-presentation-f5args363-client']))[0]
old_server = json.loads(command(['docker','inspect','d1-presentation-f5args363-server']))[0]
assert not old_client['State']['Running'] and not old_server['State']['Running']
assert not json.loads(command(['docker','network','inspect',NETWORK]))[0]['Containers']
assert shutil.disk_usage(ROOT).free > 2_000_000_000
assert pin(ROOT/'bin/server091')['sha256'] == '8bd2c693d26e5fefc3a7062ea7160e877206e31739bb5b8cdfd76c845f444a59'
assert pin(ROOT/'server/donor-closed007.sqlite')['sha256'] == '9bd7bfad678615831325d16267722e36d5c5e3d20c3325e4e890f9abe37d67b3'
os.chmod(ROOT/'bin/server091',0o755)
for part in ['evidence/setup','evidence/client','evidence/server','audio']:
    (ROOT/part).mkdir(parents=True,exist_ok=True)
os.chmod(ROOT/'audio',0o700)
shutil.copytree(DONOR/'client/rpcs3',ROOT/'client/rpcs3',symlinks=True,
                ignore=shutil.ignore_patterns('cache','dev_flash','game','exdata','RPCS3.log*','screenshots'))
shutil.copyfile(ROOT/'server/donor-closed007.sqlite',ROOT/'server/server.sqlite')
# Only the local fixture's account label is rebound to this owner's actual row3 profile.
# Neither the donor DB nor any profile name/credential is emitted in the receipt.
prior=sqlite3.connect('file:'+str(DONOR/'server/server.sqlite')+'?mode=ro',uri=True)
source=sqlite3.connect(ROOT/'server/server.sqlite')
old=prior.execute('SELECT id,display_name FROM accounts WHERE parent_key_hex=?',('400000001abad13f',)).fetchone()
new=source.execute('SELECT id FROM accounts WHERE parent_key_hex=?',('400000001abad13f',)).fetchone()
assert old and new
source.execute('UPDATE accounts SET display_name=? WHERE id=?',(old[1],new[0]));source.commit();source.close();prior.close()
(ROOT/'server/bindings.json').write_text(json.dumps({'172.30.234.20':new[0]})+'\n')
shutil.copyfile(DONOR/'configure_addresses.py',ROOT/'configure_addresses.py')
server_script='''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.234.11 172.30.234.12
exec /run/bin/server091 serve -insecure-local-auth -seed none -db /run/server/server.sqlite \\
 -local-account-bindings /run/server/bindings.json -changelog-git-dir '' \\
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \\
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \\
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -metrics '' >/run/evidence/server/stdout460.log 2>&1
'''
prepare_script='''#!/bin/bash
set -euo pipefail
ulimit -s 65536
mkdir -p /tmp/runtime-root
chmod 700 /tmp/runtime-root
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/setup/xvfb460.log 2>&1 &
for i in {1..30}; do xdpyinfo >/dev/null 2>&1 && break; sleep .2; done
matchbox-window-manager -use_titlebar no >/run/evidence/setup/wm460.log 2>&1 &
pulseaudio -n --daemonize=yes --exit-idle-time=-1 --log-target=file:/run/evidence/setup/pulse460.log --load="module-native-protocol-unix socket=/run/audio/native auth-anonymous=1" --load="module-null-sink sink_name=d1_p12"
python3 /run/tools/rpcs3ctl.py enable-ipc >/run/evidence/setup/ipc460.json
python3 /run/tools/rpcs3ctl.py network --d1-server-ip 172.30.234.10 --d1-stun-ip 172.30.234.11 >/run/evidence/setup/network460.json
exec sleep infinity
'''
launch_script='''#!/bin/bash
set -euo pipefail
ulimit -s 65536
exec python3 /run/tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 \\
 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf \\
 --extra-arg=--config --extra-arg=/run/client/rpcs3/config.yml \\
 --wait-pine 30 --log /run/evidence/client/stdout460.log
'''
for name,content in [('start-server460.sh',server_script),('prepare-client460.sh',prepare_script),('start-client460.sh',launch_script)]:
    (ROOT/name).write_text(content);os.chmod(ROOT/name,0o755)
env={key:value for key,value in (x.split('=',1) for x in old_client['Config']['Env']) if key in ['QT_QPA_PLATFORM_PLUGIN_PATH','XDG_CONFIG_HOME','DISPLAY','RPCS3_BIN','RPCS3_RUNTIME_LOG','PYTHONPATH','XDG_RUNTIME_DIR','NVIDIA_DRIVER_CAPABILITIES','PATH']}
env.update(PULSE_SERVER='unix:/run/audio/native',PULSE_SINK='d1_p12')
(ROOT/'runtime-environment460.json').write_text(json.dumps(env,indent=2)+'\n')
client=['docker','create','--name',CLIENT,'--network',NETWORK,'--ip','172.30.234.20','--gpus','all','--memory','10g','--shm-size','2g','--cap-add','SYS_PTRACE','--security-opt','label=disable']
for device in old_client['HostConfig']['Devices']:
    client+=['--device',device['PathOnHost']+':'+device['PathInContainer']]
for mount in old_client['Mounts']:
    src=mount['Source'];dst=mount['Destination']
    if src==str(DONOR) or src==str(DONOR/'evidence'):
        src=str(ROOT)+src[len(str(DONOR)):]
    arg='type=bind,src='+src+',dst='+dst
    if not mount['RW']:arg+=',readonly'
    client+=['--mount',arg]
for key,value in env.items():client+=['-e',key+'='+value]
client += [old_client['Image'],'/run/prepare-client460.sh']
server=['docker','create','--name',SERVER,'--network',NETWORK,'--ip','172.30.234.10','--memory','3g','--cap-add','NET_ADMIN']
for mount in old_server['Mounts']:
    src=mount['Source'];dst=mount['Destination']
    if src==str(DONOR) or src.startswith(str(DONOR)+'/'):
        src=str(ROOT)+src[len(str(DONOR)):]
    arg='type=bind,src='+src+',dst='+dst
    if not mount['RW']:arg+=',readonly'
    server+=['--mount',arg]
server += [old_client['Image'],'/run/start-server460.sh']
client_id=command(client);server_id=command(server)
receipt=dict(id='P12-stage-runtime460',time_unix=time.time(),root=str(ROOT),client_id=client_id,server_id=server_id,client_argv=client,server_argv=server,inputs=[pin(ROOT/'bin/server091'),pin(ROOT/'server/donor-closed007.sqlite'),pin(ROOT/'server/server.sqlite')],profile='fresh clone of closed owned row3 F5 profile; account display label privately aligned in copied DB only',fixture='closed actor007 level40/power300 cold Fallen SABER private091 fixture; no primary scalar request/control file or100x/refresher copied',status='containers created stopped; no native or P12 field write',originals_preserved=True)
(ROOT/'evidence/setup/staged460.json').write_text(json.dumps(receipt,indent=2)+'\n')
print(json.dumps({key:receipt[key] for key in ['id','client_id','server_id','status']}))
