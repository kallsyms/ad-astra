"""Close one owned cold013 life before any offline hashing/next preparation."""
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess
import sys
import time

leg=sys.argv[1]
assert leg in ('A1','B7','A2')
base=Path('/home/nickgregory/d1-visual-semantics-20261026/environment/nvidia-cold013')
root=Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/trial-001')/('personal-respawn-cold013-'+leg)
client='d1-visual-semantics-environment-cold013-client'
server='d1-visual-semantics-environment-cold013-server'
cli=['docker','exec','-e','DISPLAY=:99','-e','XDG_CONFIG_HOME=/run/client','-e','RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log',client,'python3','/run/tools/rpcs3ctl.py']
def sha(path): return hashlib.sha256(path.read_bytes()).hexdigest()
expected=json.loads((root/'setup/expected-process.json').read_text())
status=json.loads(subprocess.check_output(cli+['status'],text=True));assert status['tracked_pid']==expected['pid']
state=json.loads(subprocess.check_output(['docker','inspect',server,'--format','{{json .State}}'],text=True));assert state['Running']
assert subprocess.check_output(['docker','exec',server,'sha256sum','/proc/7/exe'],text=True).split()[0]=='93799776e8460d8c1be3e3ff466139fa17a44004557c1fcfe60088314bb3a310'
start=time.time()
subprocess.run(cli+['stop'],capture_output=True,text=True,check=True)
closed=json.loads(subprocess.check_output(cli+['status'],text=True));assert not closed['processes'] and closed['tracked_pid'] is None
subprocess.run(['docker','stop',server],capture_output=True,text=True,check=True)
server_closed=json.loads(subprocess.check_output(['docker','inspect',server,'--format','{{json .State}}'],text=True));assert not server_closed['Running']
control=base/'server/environment-personal-respawn-initial.json'
value=json.loads(control.read_text());assert value['case_id']=='ENV-NORMAL-RESPAWN-COLD012-'+leg
shutil.copyfile(control,root/'setup/initial-control-at-close.json');control.unlink()
assert sha(base/'server/source-master.sqlite')=='0da8f963a9fe91550864d4299ca02343c323946e66ccacaac8ac170e8bdb3c0d'
assert sha(base/'client/rpcs3/rpcn.yml')=='d3e560a28084162c6829aee6c129c1a783ca201dbe5ba3e39dcbcb1d29900f51'
assert sha(base/'client/rpcs3/config.yml')==json.loads((base/'setup/hardware-adapter-only.json').read_text())['after_sha256']
with (root/'server/docker-current-start.log').open('xb') as output:
    subprocess.run(['docker','logs','--since',state['StartedAt'],server],stdout=output,stderr=subprocess.STDOUT,check=True)
shutil.copyfile(base/'client/rpcs3/RPCS3.log',root/'client/RPCS3.closed.log')
source_path=base/('server/cold013-'+leg+'.sqlite')
wal_path=Path(str(source_path)+'-wal')
assert not wal_path.exists() or wal_path.stat().st_size==0
source_sha=sha(source_path)
closed_path=base/('server/cold013-'+leg+'.closed.sqlite')
assert not closed_path.exists()
shutil.copyfile(source_path,closed_path)
checked=sqlite3.connect(f'file:{closed_path}?mode=ro&immutable=1',uri=True)
assert checked.execute('pragma integrity_check').fetchone()[0]=='ok'
assert not checked.execute('pragma foreign_key_check').fetchall()
checked.close()
assert sha(source_path)==sha(closed_path)==source_sha
shutil.copyfile(closed_path,root/'server/closed.sqlite')
record={'status':'owned life stopped; temporary initial core/client state dropped, no hot-delete/default5 restoration claim','start_unix':start,'end_unix':time.time(),'native_status':closed,'server_state':server_closed,'control_removed':True,'source_master_unchanged':True,'RPCN_unchanged':True,'NVIDIA_case_config_held':True,'display_container':'kept for later approved fresh lives; original evidence logs separate from case','other_profiles_touched':False,'integrity':'ok','foreign_keys':[]}
with (root/'setup/closure.json').open('x') as output: json.dump(record,output,indent=2);output.write('\n')
print(json.dumps({'closed':leg,'closure_sha256':sha(root/'setup/closure.json'),'native_stopped':True,'server_stopped':True}))
