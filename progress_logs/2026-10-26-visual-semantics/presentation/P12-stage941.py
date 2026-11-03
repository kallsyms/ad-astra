"""Stage health471 on explicitly released234 from the closed601 fixture."""
from pathlib import Path
import hashlib
import json
import os
import shutil
import sqlite3
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/health-max939')
LIVE = Path('/run/user/1000/d1-health471-939-234')
DONOR = ROOT.parent / 'p12-shield459'
NETWORK = 'd1-visual-semantics-environment-reset234'
CLIENT = 'd1-health471-939-client'
SERVER = 'd1-health471-939-server'
IMAGE = 'sha256:95d8b5fcc04a0d74f57ef2c4487a76ac3f14bf2de4e91720e7c9107e4c83f19a'


def run(argv):
    return subprocess.check_output(argv, text=True).strip()


def pin(path):
    with path.open('rb') as stream:
        sha = hashlib.file_digest(stream, 'sha256').hexdigest()
    return {'path': str(path), 'bytes': path.stat().st_size, 'sha256': sha}


assert not (ROOT / 'staged941.json').exists()
assert shutil.disk_usage(ROOT).free >= 1500_000_000
assert pin(LIVE/'bin/server091')['sha256'] == '8bd2c693d26e5fefc3a7062ea7160e877206e31739bb5b8cdfd76c845f444a59'
assert pin(DONOR/'server/donor-closed007.sqlite')['sha256'] == '9bd7bfad678615831325d16267722e36d5c5e3d20c3325e4e890f9abe37d67b3'
old_client = json.loads(run(['docker','inspect','d1-p12shield459-client']))[0]
old_server = json.loads(run(['docker','inspect','d1-p12shield459-server']))[0]
recent = json.loads(run(['docker','inspect','a88c70079eed0557a4a1b645d3620fc6d547dd31fd8365d51cac7130efaca565']))[0]
assert not any(d['State']['Running'] or d['State']['Pid'] for d in [old_client,old_server,recent])
assert not json.loads(run(['docker','network','inspect',NETWORK]))[0]['Containers']
for directory in ['server','evidence/setup','evidence/client','evidence/server/traces']:
    (ROOT/directory).mkdir(parents=True,exist_ok=True)
shutil.copytree(DONOR/'client/rpcs3',LIVE/'client/rpcs3',symlinks=True,
                ignore=shutil.ignore_patterns('cache','dev_flash','dev_hdd0','dev_hdd1',
                                             'RPCS3.log*','TTY.log*','RPCS3.buf','screenshots'))
for name in ['rpcn.yml','config.yml','uuid']:
    assert pin(LIVE/'client/rpcs3'/name)['sha256'] == pin(DONOR/'client/rpcs3'/name)['sha256']
shutil.copyfile(DONOR/'configure_addresses.py',LIVE/'configure_addresses.py')
# Keep exactly the same closed601 fixture and row3 profile-to-account alignment.
source = sqlite3.connect((DONOR/'server/donor-closed007.sqlite').as_uri()+'?mode=ro',uri=True)
db = sqlite3.connect(ROOT/'server/server.sqlite')
prior = sqlite3.connect((DONOR/'server/server.sqlite').as_uri()+'?mode=ro',uri=True)
try:
    source.backup(db)
    account,name = prior.execute('SELECT id,display_name FROM accounts WHERE parent_key_hex=?',('400000001abad13f',)).fetchone()
    assert db.execute('SELECT id FROM accounts WHERE parent_key_hex=?',('400000001abad13f',)).fetchone()[0] == account
    db.execute('UPDATE accounts SET display_name=? WHERE id=?',(name,account))
    db.commit()
    assert db.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
    assert not db.execute('PRAGMA foreign_key_check').fetchall()
finally:
    source.close();db.close();prior.close()
(ROOT/'server/bindings.json').write_text(json.dumps({'172.30.234.20':account})+'\n')
os.chmod(ROOT/'server/bindings.json',0o600)
for name in ['P12-direct-wrapper-read192.py','rpcs3_mission_target.py','engage590.yml']:
    shutil.copyfile(DONOR/'private'/name,LIVE/'private'/name)
for name,old in [('prepare-client941.sh','prepare-client460.sh'),('start-client941.sh','start-client460.sh'),('start-server941.sh','start-server460.sh')]:
    text=(DONOR/old).read_text().replace('460','941')
    (LIVE/name).write_text(text)
# Image95d8 includes the known graphics/UI tools. Health pixels need no Pulse.
env={k:v for k,v in (x.split('=',1) for x in recent['Config']['Env'])
     if k in ['QT_QPA_PLATFORM_PLUGIN_PATH','XDG_CONFIG_HOME','DISPLAY','RPCS3_BIN',
              'RPCS3_RUNTIME_LOG','PYTHONPATH','XDG_RUNTIME_DIR','NVIDIA_DRIVER_CAPABILITIES','PATH']}
env['PYTHONPATH']='/run/private:/run/tools'
(LIVE/'runtime-environment941.json').write_text(json.dumps(env,indent=2)+'\n')
created=[]
for old,name,ip,command in [(old_client,CLIENT,'172.30.234.20','/run/prepare-client941.sh'),
                            (old_server,SERVER,'172.30.234.10','/run/start-server941.sh')]:
    h=old['HostConfig']
    argv=['docker','create','--name',name,'--network',NETWORK,'--ip',ip,
          '--label','d1.visual.owner=presentation-health471-939','--label','d1.visual.root='+str(ROOT),
          '--shm-size',str(h['ShmSize'])]
    for cap in h.get('CapAdd') or []:argv+=['--cap-add',cap]
    for opt in h.get('SecurityOpt') or []:argv+=['--security-opt',opt]
    if name == CLIENT:
        assert recent['HostConfig']['DeviceRequests']
        argv+=['--gpus','all','--cpus','8']
        for d in recent['HostConfig']['Devices']:
            argv+=['--device',d['PathOnHost']+':'+d['PathInContainer']+':'+d['CgroupPermissions']]
        for k,v in env.items():argv+=['-e',k+'='+v]
    for m in old['Mounts']:
        src=m['Source']
        if src == str(DONOR):src=str(LIVE)
        elif src == str(DONOR/'evidence'):src=str(ROOT/'evidence')
        elif src == str(DONOR/'server'):src=str(ROOT/'server')
        spec='type=bind,src='+src+',dst='+m['Destination']
        if not m['RW']:spec+=',readonly'
        argv+=['--mount',spec]
    if name == CLIENT:
        argv+=['--mount','type=bind,src=/home/nickgregory/d1-visual-semantics-20261026/actors/f4-immediate001/client/rpcs3/dev_hdd1,dst=/run/client/rpcs3/dev_hdd1']
    argv+=['--entrypoint','/bin/bash',IMAGE,command]
    cid=run(argv)
    state=json.loads(run(['docker','inspect',cid]))[0]
    assert not state['State']['Running'] and state['State']['Pid']==0
    if name == CLIENT:assert state['HostConfig']['DeviceRequests']==recent['HostConfig']['DeviceRequests']
    created.append({'name':name,'id':cid,'image':state['Image'],'ip':ip})
result={'id':'P12-health-staged941','created_unix':time.time(),'root':str(ROOT),'live':str(LIVE),
        'containers':created,'client_env':env,'state':'created_stopped_no_native',
        'inputs':[pin(LIVE/'bin/server091'),pin(DONOR/'server/donor-closed007.sqlite'),
                  pin(ROOT/'server/server.sqlite')]+[pin(p) for p in sorted((LIVE/'private').iterdir())],
        'fixture':'Closed007 private091 SABER ready-boss; row3 profile/label alignment copied from successful601 only; no old assist or request copied.',
        'disk_free':shutil.disk_usage(ROOT).free,'bulk_profile_binary':'Owned RAM root retained until verified closure archive.'}
(ROOT/'staged941.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps({'containers':created,'disk_free':result['disk_free'],'state':result['state']}))
