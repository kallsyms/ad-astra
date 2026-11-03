"""Prepare only an approved fresh B7/A2 life after the prior life stopped."""
import hashlib,json,shutil,sqlite3,subprocess,sys,time
from pathlib import Path
leg=sys.argv[1];expected={'B7':7,'A2':3}[leg]
base=Path('/home/nickgregory/d1-visual-semantics-20261026/environment/nvidia-cold013')
parent=Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/trial-001')
root=parent/('personal-respawn-cold013-'+leg)
assert not root.exists()
client='d1-visual-semantics-environment-cold013-client';server='d1-visual-semantics-environment-cold013-server'
status=json.loads(subprocess.check_output(['docker','exec','-e','XDG_CONFIG_HOME=/run/client',client,'python3','/run/tools/rpcs3ctl.py','status'],text=True));assert not status['processes'] and status['tracked_pid'] is None
state=json.loads(subprocess.check_output(['docker','inspect',server,'--format','{{json .State}}'],text=True));assert not state['Running']
assert not (base/'server/environment-personal-respawn-initial.json').exists()
def sha(path):return hashlib.sha256(path.read_bytes()).hexdigest()
assert sha(base/'server/source-master.sqlite')=='0da8f963a9fe91550864d4299ca02343c323946e66ccacaac8ac170e8bdb3c0d'
assert sha(base/'bin/d1-v2-server-environment-personal-respawn012')=='93799776e8460d8c1be3e3ff466139fa17a44004557c1fcfe60088314bb3a310'
assert sha(base/'client/rpcs3/config.yml')==json.loads((base/'setup/hardware-adapter-only.json').read_text())['after_sha256']
assert sha(base/'client/rpcs3/rpcn.yml')=='d3e560a28084162c6829aee6c129c1a783ca201dbe5ba3e39dcbcb1d29900f51'
for p in [root,root/'setup',root/'client',root/'native',root/'server']:
 p.mkdir();p.chmod(0o777)
payload=json.loads((base/'setup/payload.json').read_text())
for name,item in payload.items():
 assert hashlib.sha256(item['text'].encode()).hexdigest()==item['sha256']
 (root/'setup'/name).write_text(item['text'].replace('personal-respawn-cold012-LEG','personal-respawn-cold013-'+leg))
shutil.copyfile(parent/'personal-respawn-cold013-A1/setup/original-contract.json',root/'setup/original-contract.json')
observe=(parent/'personal-respawn-cold013-A1/setup/observe.py').read_text().replace('personal-respawn-cold013-A1','personal-respawn-cold013-'+leg)
observe=observe.replace("==3\n","=={}\n".format(expected)).replace("'--expected','3'","'--expected','{}'".format(expected))
(root/'setup/observe.py').write_text(observe)
db=base/('server/cold013-'+leg+'.sqlite');assert not db.exists();shutil.copyfile(base/'server/source-master.sqlite',db);db.chmod(0o666)
assert sha(db)==sha(base/'server/source-master.sqlite')
c=sqlite3.connect(f'file:{db}?mode=ro&immutable=1',uri=True);assert c.execute('pragma integrity_check').fetchone()[0]=='ok';assert not c.execute('pragma foreign_key_check').fetchall();c.close()
for name in ['start-game.sh','start-server.sh']:
 # Only these case-owned stdout/trace/DB path labels change.
 text=(base/name).read_text()
 for old in ['personal-respawn-cold013-A1','personal-respawn-cold013-B7','personal-respawn-cold013-A2']:
  text=text.replace(old,'personal-respawn-cold013-'+leg)
 for old in ['cold013-A1.sqlite','cold013-B7.sqlite','cold013-A2.sqlite']:
  text=text.replace(old,'cold013-'+leg+'.sqlite')
 (base/name).write_text(text);subprocess.run(['bash','-n',str(base/name)],check=True);shutil.copyfile(base/name,root/'setup'/name)
now=int(time.time());control={'case_id':'ENV-NORMAL-RESPAWN-COLD012-'+leg,'seconds':expected,'min_original_time':now-30,'max_original_time':now+1170}
with (base/'server/environment-personal-respawn-initial.json').open('x') as out:json.dump(control,out,indent=2);out.write('\n')
shutil.copyfile(base/'server/environment-personal-respawn-initial.json',root/'setup/initial-control.json')
receipt={'status':'fresh stopped clone prepared; no launch','leg':leg,'expected':expected,'time':time.time(),'DB_sha256':sha(db),'source_master_sha256':sha(base/'server/source-master.sqlite'),'server_binary_sha256':sha(base/'bin/d1-v2-server-environment-personal-respawn012'),'control':control,'held_NVIDIA_config_sha256':sha(base/'client/rpcs3/config.yml'),'RPCN_sha256':sha(base/'client/rpcs3/rpcn.yml')}
(root/'setup/preparation.json').write_text(json.dumps(receipt,indent=2)+'\n')
print(json.dumps(receipt))
