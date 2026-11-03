import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess
import time

base = Path('/home/nickgregory/d1-visual-semantics-20261026/environment')
root = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/personal-respawn-cold012-A1')
client = 'd1-visual-semantics-environment-20261026-client'
server = 'd1-visual-semantics-environment-20261026-server'
cli = ['docker','exec','-e','DISPLAY=:99','-e','XDG_CONFIG_HOME=/run/client','-e','RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log',client,'python3','/run/tools/rpcs3ctl.py']
def sha(path): return hashlib.sha256(path.read_bytes()).hexdigest()
prep = json.loads((root/'setup/preparation.json').read_text())
assert sha(base/'start-server.sh') == prep['selected_server_sha256']
state = json.loads(subprocess.check_output(['docker','inspect',server,'--format','{{json .State}}'],text=True))
assert state['Running']
assert subprocess.check_output(['docker','exec',server,'sha256sum','/proc/7/exe'],text=True).split()[0] == prep['binary_sha256']
status = json.loads(subprocess.check_output(cli+['status'],text=True))
assert status['tracked_pid'] == 249179
before = time.time()
stop = subprocess.run(cli+['stop'],capture_output=True,text=True,check=True)
closed = json.loads(subprocess.check_output(cli+['status'],text=True))
assert not closed['processes'] and closed['tracked_pid'] is None
subprocess.run(['docker','stop',server],capture_output=True,text=True,check=True)
final_state = json.loads(subprocess.check_output(['docker','inspect',server,'--format','{{json .State}}'],text=True))
assert not final_state['Running']
original = (root/'setup/start-server.sh.original').read_bytes()
assert hashlib.sha256(original).hexdigest() == prep['preserved_original_hashes']['start-server.sh']
(base/'start-server.sh').write_bytes(original)
control = base/'server/environment-personal-respawn-initial.json'
assert sha(control) == prep['initial_control_sha256']
assert control.read_bytes() == (root/'setup/initial-control.json').read_bytes()
control.unlink()
private = base/'start-game-personal-respawn-cold012-A1.sh'
assert sha(private) == prep['private_game_sha256']
private.rename(private.with_suffix('.sh.disabled-closed'))
for relative,digest in prep['preserved_original_hashes'].items():
    assert sha(base/relative) == digest
source = Path(prep['source'])
assert sha(source) == prep['source_sha256']
log = root/'server/docker-current-start.log'
with log.open('xb') as output:
    subprocess.run(['docker','logs','--since',state['StartedAt'],server],stdout=output,stderr=subprocess.STDOUT,check=True)
native_log = base/'client/rpcs3/RPCS3.log'
if native_log.exists(): shutil.copyfile(native_log,root/'client/RPCS3.closed.log')
source_db=sqlite3.connect(prep['db'])
backup_path=root/'server/closed.sqlite'
backup=sqlite3.connect(backup_path)
source_db.backup(backup)
assert backup.execute('pragma integrity_check').fetchone()[0]=='ok'
assert not backup.execute('pragma foreign_key_check').fetchall()
backup.close();source_db.close()
result={'status':'stopped/restored; pre-admission liveness failure, zero experimental field writes',
        'start_unix':before,'end_unix':time.time(),'native_status':closed,'server_state':final_state,
        'original_launcher_config_rpcn_hashes':prep['preserved_original_hashes'],
        'source_master_sha256':sha(source),'initial_control_removed':True,'private_launcher_disabled':True,
        'stop_stdout':stop.stdout,'closed_db_sha256':sha(backup_path),'integrity':'ok','foreign_keys':[],
        'fields_published':0,'activity_admissions':0,'deaths':0,'memory_writes':0,'another_boot':False}
with (root/'setup/closure.json').open('x') as output: json.dump(result,output,indent=2);output.write('\n')
print(json.dumps({'status':result['status'],'closure':str(root/'setup/closure.json'),'sha256':sha(root/'setup/closure.json')}))
