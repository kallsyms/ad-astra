"""Stage one isolated Nvidia A baseline, reusing the frozen012 server/helper."""
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess
import time

ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/environment/nvidia-cold013')
EVIDENCE=Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/trial-001')
HOST=EVIDENCE/'personal-respawn-cold013-host'
CASE=EVIDENCE/'personal-respawn-cold013-A1'
CLIENT='d1-visual-semantics-environment-cold013-client'
SERVER='d1-visual-semantics-environment-cold013-server'
NETWORK='d1-visual-semantics-environment-cold013'
IMAGE='d1-tower-runtime:20260913'
def sha(path): return hashlib.sha256(path.read_bytes()).hexdigest()
def checked(argv):
    result=subprocess.run(argv,capture_output=True,text=True,check=True)
    return result.stdout
recipe=json.loads((ROOT/'setup/host-handoff.json').read_text())
assert not HOST.exists() and not CASE.exists()
image=json.loads(checked(['docker','image','inspect',IMAGE]))[0]
assert image['Id']==recipe['environment']['cached_image_id'] and image['Architecture']=='amd64'
for name in [CLIENT,SERVER]:
    assert subprocess.run(['docker','inspect',name],stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL).returncode!=0
for name in ['d1-visual-semantics-actors-20261026-client','d1-visual-semantics-actors-20261026-server']:
    assert not json.loads(checked(['docker','inspect',name]))[0]['State']['Running']
expected={
 'bin/rpcn34/rpcs3':recipe['shared']['fe2_sha256'],
 'bin/d1-v2-server-environment-personal-respawn012':recipe['environment']['server_binary_sha256'],
 'server/source-master.sqlite':'0da8f963a9fe91550864d4299ca02343c323946e66ccacaac8ac170e8bdb3c0d',
 'client/rpcs3/config.yml':'a2619d4a7d1ef095c972aed2da553934beb7e3c4aa962a13d90b790f52325dcc',
 'client/rpcs3/rpcn.yml':'d3e560a28084162c6829aee6c129c1a783ca201dbe5ba3e39dcbcb1d29900f51',
}
for name,digest in expected.items(): assert sha(ROOT/name)==digest,name
boot=Path(recipe['environment']['ro_game'])/'USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf'
assert sha(boot)=='81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c'
assert sha(Path(recipe['environment']['tools_source'])/'rpcs3ctl.py')==recipe['shared']['standard_rpcs3ctl_sha256']
assert not list((ROOT/'cache').iterdir())
for path in [HOST,HOST/'setup',HOST/'display',CASE,CASE/'setup',CASE/'client',CASE/'native',CASE/'server']:
    path.mkdir(parents=True)
    path.chmod(0o777)
payload=json.loads((ROOT/'setup/payload.json').read_text())
for name,item in payload.items():
    assert hashlib.sha256(item['text'].encode()).hexdigest()==item['sha256']
    text=item['text'].replace('personal-respawn-cold012-LEG','personal-respawn-cold013-A1')
    (CASE/'setup'/name).write_text(text)
source=ROOT/'server/source-master.sqlite'
db=ROOT/'server/cold013-A1.sqlite'
assert not db.exists()
shutil.copyfile(source,db);db.chmod(0o666)
assert sha(db)==expected['server/source-master.sqlite']
connection=sqlite3.connect(f'file:{db}?mode=ro&immutable=1',uri=True)
assert connection.execute('pragma integrity_check').fetchone()[0]=='ok'
assert not connection.execute('pragma foreign_key_check').fetchall()
assert connection.execute('select id,account_id,runtime_key_hex,level from characters').fetchall()==[('titan-light8','local-account','200000000ef35ec8',2)]
connection.close()
prepare=Path('/home/nickgregory/d1-visual-semantics-20261026/actors/prepare-client.sh').read_text()
prepare=prepare.replace('/run/evidence/client','/run/evidence/personal-respawn-cold013-host/display')
(ROOT/'prepare-client.sh').write_text(prepare)
# Existing baseline listener/alias setup, exact frozen binary; no new serving flags.
server='''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
readonly TRACE_DIR=/run/evidence/personal-respawn-cold013-A1/server/traces-run-001
test ! -e /run/server/environment-probe-request.json
test ! -e /run/server/environment-world-time.json
test -f /run/server/cold013-A1.sqlite
test ! -L /run/server/cold013-A1.sqlite
mkdir -- "$TRACE_DIR"
python3 /run/configure_addresses.py 172.30.234.11 172.30.234.12
exec /run/bin/d1-v2-server-environment-personal-respawn012 serve -insecure-local-auth \\
 -db /run/server/cold013-A1.sqlite -seed none \\
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \\
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \\
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \\
 -trace-dir "$TRACE_DIR" -metrics "" -changelog-git-dir ""
'''
(ROOT/'start-server.sh').write_text(server)
game='''#!/bin/bash
set -euo pipefail
export XDG_CONFIG_HOME=/run/client DISPLAY=:99 RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
cd /run
python3 tools/rpcs3ctl.py status
python3 tools/rpcs3ctl.py start --rpcs3 /run/bin/rpcn34/rpcs3 --boot-path /run/client/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf --wait-pine 30 --log /run/evidence/personal-respawn-cold013-A1/client/client-stdout.log
'''
(ROOT/'start-game.sh').write_text(game)
for name in ['prepare-client.sh','start-server.sh','start-game.sh']:
    checked(['bash','-n',str(ROOT/name)])
    shutil.copyfile(ROOT/name,CASE/'setup'/name)
# Fresh window is written before any process/admission; the hook preserves ordinary time.
now=int(time.time())
control={'case_id':'ENV-NORMAL-RESPAWN-COLD012-A1','seconds':3,'min_original_time':now-30,'max_original_time':now+1170}
with (ROOT/'server/environment-personal-respawn-initial.json').open('x') as output: json.dump(control,output,indent=2);output.write('\n')
shutil.copyfile(ROOT/'server/environment-personal-respawn-initial.json',CASE/'setup/initial-control.json')
checked(['docker','network','create','--driver','bridge','--subnet','172.30.234.0/24','--gateway','172.30.234.1',NETWORK])
common=['--network',NETWORK,'--init','--security-opt','label=disable']
mounts=[(ROOT,'/run',False),(EVIDENCE,'/run/evidence',False),(Path(recipe['environment']['tools_source']),'/run/tools',True)]
def volume_args(rows):
    result=[]
    for source,destination,ro in rows:
        assert source.exists(),str(source)
        result+=['--mount',f'type=bind,src={source},dst={destination}'+(',readonly' if ro else '')]
    return result
client_mounts=mounts+[(ROOT/'client/rpcs3','/run/client/rpcs3',False),(ROOT/'cache','/root/.cache/rpcs3',False),
 (Path(recipe['environment']['ro_game']),'/run/client/rpcs3/dev_hdd0/game/NPUB31202',True),
 (Path(recipe['environment']['ro_dev_flash']),'/run/client/rpcs3/dev_flash',True),
 (Path(recipe['environment']['ro_exdata']),'/run/client/rpcs3/dev_hdd0/home/00000001/exdata',True),
 (Path('/home/nickgregory/d1-shared-runtime/current-ps3-1.24/bin/rpcs3'),'/run/rpcs3',True)]
client_argv=['docker','create','--name',CLIENT]+common+['--ip','172.30.234.20','--gpus','all','--ipc','private','--shm-size','2g',
 '-e','DISPLAY=:99','-e','XDG_CONFIG_HOME=/run/client','-e','QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms','-e','NVIDIA_DRIVER_CAPABILITIES=all']+volume_args(client_mounts)+[IMAGE,'/bin/bash','/run/prepare-client.sh']
server_mounts=mounts+[(Path('/home/nickgregory/d1-presentation-pass-20261017/venus-mars-native/certs'),'/run/certs',True)]
server_argv=['docker','create','--name',SERVER]+common+['--ip','172.30.234.10','--cap-add','NET_ADMIN']+volume_args(server_mounts)+[IMAGE,'/bin/bash','/run/start-server.sh']
for argv in [client_argv,server_argv]: checked(argv)
for name,address in [(CLIENT,'172.30.234.20'),(SERVER,'172.30.234.10')]:
    item=json.loads(checked(['docker','inspect',name]))[0]
    assert not item['State']['Running']
    assert item['NetworkSettings']['Networks'][NETWORK]['IPAMConfig']['IPv4Address']==address
receipt={'status':'staged stopped; no game or server process yet','time':time.time(),'root':str(ROOT),'case':str(CASE),'host_setup':str(HOST),'image_id':image['Id'],'binary_profile_master_hashes':expected,'boot_sha256':sha(boot),'client_argv':client_argv,'server_argv':server_argv,'control':control,'initial_control_sha256':sha(ROOT/'server/environment-personal-respawn-initial.json'),'source_DB_unchanged':sha(source)==expected['server/source-master.sqlite'],'cold_cache_empty':True,'runtime_control_owner':'environment; actor explicit stopped GPU handback; RPCN3 returned','no_game_or_bulk_cache_copy':True,'note':'Same frozen012controls, fresh host/scene lifetimes and NVIDIA hardware disclosed; no held hardware equivalence claim.'}
(ROOT/'setup/stage-receipt.json').write_text(json.dumps(receipt,indent=2)+'\n')
(HOST/'setup/stage-receipt.json').write_text(json.dumps(receipt,indent=2)+'\n')
print(json.dumps({'status':receipt['status'],'receipt':str(HOST/'setup/stage-receipt.json'),'sha256':sha(HOST/'setup/stage-receipt.json')}))
