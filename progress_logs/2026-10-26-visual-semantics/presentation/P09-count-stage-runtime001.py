#!/usr/bin/env python3
"""Own7950 thin Count namespace; no native boot or inputs in this preparation."""
from pathlib import Path
import hashlib
import json
import os
import shutil
import subprocess

BASE=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation')
DONOR=BASE/'nvidia-lastarray002'
ROOT=BASE/'nvidia-objective-count001'
NAS=Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/P09-count-runtime001')
BINARY=Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/P09-count-preparation001/d1-v2-server-count001')
CLIENT='d1-visual-semantics-objective-count001-client'
SERVER='d1-visual-semantics-objective-count001-server'
OLD='d1-visual-semantics-presentation-20261026-client'
NETWORK='d1-visual-semantics-presentation-20261026'
IMAGE='sha256:31551adaf068c1fc45797ad85a9f79e3343d13aea7401546c7d5458ba7008be7'
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
def run(args,**kwargs):return subprocess.check_output(args,text=True,**kwargs)
assert not ROOT.exists() and not NAS.exists()
assert sha(BINARY)=='458fe2cce85a6ef58a59525dbec39bf8dff0684d5cdc0c15365815554e750d57'
for name in ['d1-visual-semantics-lastarray002-client','d1-visual-semantics-lastarray002-server']:
 state=json.loads(run(['docker','inspect',name]))[0]['State']
 assert state['Pid']==0 and state['Status']=='exited'
status=json.loads(run(['docker','exec','-e','DISPLAY=:99','-e','XDG_CONFIG_HOME=/run/client',OLD,
 'python3','/run/tools/rpcs3ctl.py','status']))
assert status['processes']==[] and status['tracked_pid'] is None
ROOT.mkdir(mode=0o700)
NAS.mkdir(parents=True)
for name in ['client','server','preflight','source']:(NAS/name).mkdir()
for name in ['client/rpcs3','server/visual-probe-objective-count','bin','shots','tmp','tools']:(ROOT/name).mkdir(parents=True,exist_ok=True)
(ROOT/'evidence').symlink_to(NAS,target_is_directory=True)
# Only thin profile/config/input/UI state. Reuse game/flash/exdata and caches by
# the established independent bind mounts; never copy cache or game contents.
profile=[]
skip={'cache','dev_hdd0','dev_hdd1','dev_flash','dev_flash2','dev_flash3','RPCS3.log','RPCS3.log.gz','RPCS3.buf','TTY.log','shaderlog','captures','savestates','spu_progs','ppu_progs'}
for source in (DONOR/'client/rpcs3').iterdir():
 if source.name in skip:continue
 dest=ROOT/'client/rpcs3'/source.name
 if source.is_dir():shutil.copytree(source,dest,symlinks=False)
 elif source.is_file():shutil.copy2(source,dest)
for path in sorted((ROOT/'client/rpcs3').rglob('*')):
 if path.is_file():profile.append(dict(path=str(path.relative_to(ROOT)),bytes=path.stat().st_size,sha256=sha(path)))
for name in ['configure_addresses.py','nvidia_icd.json','start-game.sh','start-server.sh']:
 shutil.copyfile(DONOR/name,ROOT/name)
script=(ROOT/'start-server.sh').read_text().replace('/run/server/server.sqlite','/run/server/server.sqlite')
(ROOT/'start-server.sh').write_text(script)
# No network/cache/evidence setup by an unqualified generic launcher. Dependencies
# are installed only in this fresh client, with optional Contents indexes off.
(ROOT/'prepare-client.sh').write_text('''#!/bin/bash
set -euo pipefail
ulimit -s 65536
export XDG_CONFIG_HOME=/run/client DISPLAY=:99 QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
mkdir -p /run/evidence/client /run/tmp /run/shots /etc/vulkan/icd.d
cp /run/nvidia_icd.json /etc/vulkan/icd.d/nvidia_icd.json
if ! python3 -c 'import PIL,yaml' || ! command -v matchbox-window-manager >/dev/null; then
 rm -f /etc/apt/apt.conf.d/50apt-file.conf
 apt-get -o Acquire::IndexTargets::deb::Contents-deb::DefaultEnabled=false -o Acquire::IndexTargets::deb::Contents-udeb::DefaultEnabled=false update >/run/evidence/client/dependency-setup.log 2>&1
 DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends python3-pil python3-yaml matchbox-window-manager >>/run/evidence/client/dependency-setup.log 2>&1
 rm -rf /var/lib/apt/lists/*
fi
python3 -c 'import PIL,yaml'
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/evidence/client/xvfb.log 2>&1 &
for i in {1..30}; do xdpyinfo >/dev/null 2>&1 && break; sleep .2; done
matchbox-window-manager -use_titlebar no >/run/evidence/client/wm.log 2>&1 &
python3 /run/tools/rpcs3ctl.py discover >/run/evidence/client/discover.json
python3 /run/tools/rpcs3ctl.py status >/run/evidence/client/preboot-status.json
exec sleep infinity
''')
for name in ['prepare-client.sh','start-game.sh','start-server.sh']:(ROOT/name).chmod(0o755)
# Bound logs live directly on NAS, not the small host root volume.
(ROOT/'client/rpcs3/RPCS3.log').symlink_to('/run/evidence/client/RPCS3.log')
(ROOT/'client/rpcs3/TTY.log').symlink_to('/run/evidence/client/TTY.log')
(ROOT/'server/account-bindings.json').write_text(json.dumps({'172.30.235.20':'pair-leader'})+'\n')
run(['docker','stop',OLD]) # native[] above; this owns only the old display container
common=['--network',NETWORK,'--entrypoint','/bin/bash','--mount',f'type=bind,src={ROOT},dst=/run',
 '--mount',f'type=bind,src={NAS},dst=/run/evidence',
 '--mount','type=bind,src=/home/nickgregory/d1-visual-semantics-20261026/shared/tools,dst=/run/tools,readonly']
server=['docker','create','--name',SERVER,'--ip','172.30.235.10','--cap-add','NET_ADMIN',*common,
 '--mount','type=bind,src=/home/nickgregory/d1-strikes-20261008/certs,dst=/run/certs,readonly',
 '--mount',f'type=bind,src={BINARY},dst=/run/bin/d1-v2-server,readonly',IMAGE,'/run/start-server.sh']
client=['docker','create','--name',CLIENT,'--ip','172.30.235.20','--gpus','all','--ipc','private','--shm-size','2g','--cap-add','SYS_PTRACE',*common]
for src,dst,ro in [
 (BASE/'nvidia-position015/rpcs3','/run/bin/rpcn34/rpcs3',True),
 (BASE/'nvidia-position015/game-view015/NPUB31202','/run/client/rpcs3/dev_hdd0/game/NPUB31202',True),
 (Path('/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202'),'/run/game-source',True),
 (Path('/home/nickgregory/d1c/rpcs3-config/dev_flash'),'/run/client/rpcs3/dev_flash',True),
 (Path('/home/nickgregory/d1c/rpcs3-config/dev_hdd0/home/00000001/exdata'),'/run/client/rpcs3/dev_hdd0/home/00000001/exdata',True),
 (BASE/'nvidia-position015/client/rpcs3/cache','/run/client/rpcs3/cache',False),
 (BASE/'nvidia-position015/cache','/root/.cache/rpcs3',False)]:
 assert src.exists()
 client+=['--mount',f'type=bind,src={src},dst={dst}'+(',readonly' if ro else '')]
client += [IMAGE,'/run/prepare-client.sh']
server_id=run(server).strip();client_id=run(client).strip()
receipt=dict(id='P09-count-thin-stage001',root=str(ROOT),evidence=str(NAS),native_boot=False,
 client=CLIENT,server=SERVER,ids=[client_id,server_id],profile=profile,old_display_stopped_native_absent=True,
 root_free_bytes=shutil.disk_usage(ROOT).free,source_binary_sha256=sha(BINARY),
 reused='Exact old row4 successful LastArray thin profile/fe2/ROgame/flash/exdata and own015 caches under exclusive root-granted lease; original profiles/evidence unchanged.',
 recipe=dict(client=client,server=server))
(NAS/'preflight/create-recipe001.json').write_text(json.dumps(receipt,indent=2)+'\n')
print(json.dumps({k:v for k,v in receipt.items() if k not in ['profile','recipe']}))
