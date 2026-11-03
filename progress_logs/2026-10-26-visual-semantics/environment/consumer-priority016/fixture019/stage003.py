"""Stage one isolated019 lifetime from the stopped018 recipe."""
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess
import sys

case = sys.argv[1]
assert case in ('A', 'B')
trial = sys.argv[2]
assert trial in ('A3', 'B')
assert (case, trial) in (('A', 'A3'), ('B', 'B'))
base = Path('/home/nickgregory/d1-visual-semantics-20261026/environment')
old = base / 'spawn-fallback018'
root = base / 'spawn-slice019'
run = root / ('runtime-' + trial)
nas = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment')
out = nas / 'spawn-slice019' / ('runtime-' + trial) / 'evidence'
image = 'e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'
network = 'd1-equipment-rahool-context001'
assert not run.exists()
assert not json.loads(subprocess.check_output(['docker', 'network', 'inspect', network]))[0]['Containers']
templates = {}
for kind in ('client', 'server'):
    templates[kind] = json.loads(subprocess.check_output([
        'docker', 'inspect', 'd1-environment-spawn-fallback018-' + kind]))[0]
    assert templates[kind]['State']['Pid'] == 0
    (run / kind).mkdir(parents=True)
    (out / kind).mkdir(parents=True)
(out / 'probe').mkdir()
for p in (out / 'client', out / 'server', out / 'probe'):
    p.chmod(0o777)

copy_script = '''from pathlib import Path
import shutil,os
src=Path('/old/client'); dst=Path('/new/client')
def ignore(path,names):
    ignored={n for n in names if n.endswith(('.log','.log.gz','.buf'))}
    if Path(path).name=='dev_hdd0': ignored.add('game')
    if Path(path).name=='rpcs3': ignored.update(('captures','savestates','shaderlog','ppu_progs','spu_progs'))
    return ignored
shutil.copytree(src/'client/rpcs3',dst/'client/rpcs3',symlinks=True,ignore=ignore)
shutil.copytree(src/'cache',dst/'cache',symlinks=True)
for name in ('prepare-client.sh','runtime-env.json','nvidia_icd.json'):
    shutil.copy2(src/name,dst/name)
for directory,dirs,files in os.walk('/new'):
    os.chown(directory,1000,1000)
    for name in files:
        if not Path(directory,name).is_symlink(): os.chown(Path(directory,name),1000,1000)
'''
subprocess.run(['docker', 'run', '--rm', '--network', 'none', '-v', str(old)+':/old:ro',
                '-v', str(run)+':/new', image, 'python3', '-c', copy_script], check=True)
profile = run / 'client/client/rpcs3'
config = profile / 'config.yml'
original = config.read_text()
assert original.count('PPU Decoder: Recompiler (LLVM)') == 1
config.write_text(original.replace('PPU Decoder: Recompiler (LLVM)', 'PPU Decoder: Interpreter (static)'))
for p in (profile / 'custom_configs').glob('*.yml'):
    text = p.read_text()
    if 'PPU Decoder:' in text:
        raise RuntimeError('unexpected per-title decoder override')
(run / 'client/observer').mkdir()
for p in (root / 'tools').iterdir():
    if p.is_file() and p.suffix == '.py': shutil.copy2(p, run / 'client/observer' / p.name)
for name in ('rpcn-public.pem', 'configure_addresses.py'):
    shutil.copy2(old / 'server' / name, run / 'server' / name)
source_db = nas / 'spawn-fallback018/transfer/earned-source.sqlite'
assert hashlib.sha256(source_db.read_bytes()).hexdigest() == 'efd9969eedafbbb9728697accb38a6f496ab1a8aa0a9ef91b6e4859da332cdf9'
shutil.copy2(source_db, run / 'server/working.sqlite')
dest = sqlite3.connect(run / 'server/working.sqlite')
prior = sqlite3.connect(old / 'server/working-baseline2.sqlite')
dest.execute('update accounts set display_name=? where id=?', prior.execute("select display_name,id from accounts where id='generated-destination'").fetchone())
columns = [r[1] for r in prior.execute('pragma table_info(rpcn_identities)')]
rows = prior.execute('select * from rpcn_identities').fetchall()
dest.execute('delete from rpcn_identities')
dest.executemany('insert into rpcn_identities ('+','.join(columns)+') values ('+','.join('?' for _ in columns)+')', rows)
dest.commit()
original_db = sqlite3.connect(source_db)
tables = [r[0] for r in original_db.execute("select name from sqlite_master where type='table'")]
for table in tables:
    if table not in ('accounts', 'rpcn_identities'):
        assert original_db.execute('select * from "'+table+'"').fetchall() == dest.execute('select * from "'+table+'"').fetchall(), table
dest.close(); prior.close(); original_db.close()
start = (old / 'server/start-server.sh').read_text()
start = start.replace('/run/working-baseline2.sqlite', '/run/working.sqlite').replace('/run/evidence/server/traces-baseline2', '/run/evidence/server/traces')
(run / 'server/start-server.sh').write_text(start)
names = {}
for kind in ('server', 'client'):
    template = templates[kind]
    h = template['HostConfig']
    name = 'd1-environment-spawn-slice019-' + trial + '-' + kind
    argv = ['docker', 'create', '--name', name, '--network', network,
            '--ip', '172.30.252.' + ('10' if kind == 'server' else '20')]
    for cap in h['CapAdd'] or []: argv += ['--cap-add', cap]
    if h['Memory']: argv += ['--memory', str(h['Memory'])]
    argv += ['--shm-size', str(h['ShmSize'])]
    if kind == 'client': argv += ['--gpus', 'all']
    for device in h['Devices'] or []:
        argv += ['--device', device['PathOnHost']+':'+device['PathInContainer']+':'+device['CgroupPermissions']]
    for value in template['Config']['Env']:
        argv += ['-e', value]
    if kind == 'server': argv += ['-e', 'D1_SPAWN_SLICE019=1']
    for mount in template['Mounts']:
        source = mount['Source']
        target = mount['Destination']
        if target == '/run': source = str(run / kind)
        if target == '/run/evidence': source = str(out)
        if target == '/root/.cache/rpcs3': source = str(run / 'client/cache')
        if target == '/run/bin/d1-v2-server': source = str(root / 'bin/d1-v2-server-spawn-slice019-003')
        argv += ['-v', source+':'+target+('' if mount['RW'] else ':ro')]
    if kind == 'server': argv += ['-v', str(out / 'probe')+':/run/probe019']
    argv += ['--entrypoint', '/bin/bash', image, '/run/'+('start-server.sh' if kind == 'server' else 'prepare-client.sh')]
    cid = subprocess.check_output(argv, text=True).strip()
    names[kind] = {'name': name, 'id': cid}
control = (old / 'control.py').read_text()
control = control.replace(str(old), str(run)).replace(str(nas/'spawn-fallback018/evidence'), str(out)).replace('d1-environment-spawn-fallback018-client', names['client']['name'])
(run / 'control.py').write_text(control)
receipt = {'case': case, 'trial': trial, 'runtime': str(run), 'evidence': str(out), 'containers': names,
           'baseline_source_sha256': hashlib.sha256(source_db.read_bytes()).hexdigest(),
           'non_auth_tables_equal': len(tables)-2, 'decoder': 'Interpreter (static)',
           'synthetic_initial_group': 'e65d6fee', 'teleport': False}
(out / 'staging.json').write_text(json.dumps(receipt, indent=2)+'\n')
print(json.dumps(receipt))
