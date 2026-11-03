"""Stage one isolated Boolean leg from the qualified stopped026 recipe."""
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess
import sys

assert sys.argv[1:] in (['A'], ['B'])
leg = sys.argv[1]
case = 'SensorParameter-Boolean-Crota-conditional-body-recreation'
trial = 'Boolean' + leg + '027'
base = Path('/home/nickgregory/d1-visual-semantics-20261026/environment')
old = base / 'spawn-fallback018'
root = base / 'phase-index021'
run = root / ('runtime-' + trial)
nas = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment')
out = nas / 'phase-index021' / ('runtime-' + trial) / 'evidence'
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
subprocess.run(['docker', 'run', '--rm', '--network', 'none', '-v', str(root / 'runtime-B026')+':/old:ro',
                '-v', str(run)+':/new', image, 'python3', '-c', copy_script], check=True)
profile = run / 'client/client/rpcs3'
config = profile / 'config.yml'
original = config.read_text()
assert original.count('PPU Decoder: Recompiler (LLVM)') == 1
assert 'SPU Decoder: Recompiler (LLVM)' in original
# No decoder override: read-only baseline uses ordinary LLVM for both processors.
for p in (profile / 'custom_configs').glob('*.yml'):
    text = p.read_text()
    if 'PPU Decoder:' in text:
        raise RuntimeError('unexpected per-title decoder override')
(run / 'client/observer').mkdir()
for name in ('read_crota_binding023.py', 'cayde-fallback-reader018.py', 'read_eligibility023.py', 'eligibility-source021.json', 'sample023.py', 'sample027.py'):
    shutil.copy2(root / 'tools' / name, run / 'client/observer' / name)
for name in ('rpcn-public.pem', 'configure_addresses.py'):
    shutil.copy2(old / 'server' / name, run / 'server' / name)
source_db = nas / 'spawn-slice019/runtime-A3/evidence/prepared-loadout-beforelaunch.sqlite'
assert hashlib.sha256(source_db.read_bytes()).hexdigest() == 'f703fa7ea09114eeb694d665133d174ed87ba160a65781d8196cce1eea493375'
shutil.copy2(source_db, run / 'server/working.sqlite')
start = (old / 'server/start-server.sh').read_text()
start = start.replace('/run/working-baseline2.sqlite', '/run/working.sqlite').replace('/run/evidence/server/traces-baseline2', '/run/evidence/server/traces')
(run / 'server/start-server.sh').write_text(start)
names = {}
for kind in ('server', 'client'):
    template = templates[kind]
    h = template['HostConfig']
    name = 'd1-environment-phase-boolean027-' + leg.lower() + '-' + kind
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
    for mount in template['Mounts']:
        source = mount['Source']
        target = mount['Destination']
        if target == '/run': source = str(run / kind)
        if target == '/run/evidence': source = str(out)
        if target == '/root/.cache/rpcs3': source = str(run / 'client/cache')
        if target == '/run/bin/d1-v2-server': source = str(root / 'bin/d1-v2-server-phase-index026')
        argv += ['-v', source+':'+target+('' if mount['RW'] else ':ro')]
    if kind == 'server': argv += ['-v', str(out / 'probe')+':/run/probe026']
    argv += ['--entrypoint', '/bin/bash', image, '/run/'+('start-server.sh' if kind == 'server' else 'prepare-client.sh')]
    cid = subprocess.check_output(argv, text=True).strip()
    names[kind] = {'name': name, 'id': cid}
control = (old / 'control.py').read_text()
control = control.replace(str(old), str(run)).replace(str(nas/'spawn-fallback018/evidence'), str(out)).replace('d1-environment-spawn-fallback018-client', names['client']['name'])
(run / 'control.py').write_text(control)
receipt = {'case': case, 'trial': trial, 'runtime': str(run), 'evidence': str(out), 'containers': names,
           'baseline_source_sha256': hashlib.sha256(source_db.read_bytes()).hexdigest(),
           'prepared_loadout': 'existing owned Gjallarhorn through typed APIMutate; exact A3/B source DB; ordinary fresh Crota admission, no019 fixture enabled', 'decoder': 'Recompiler (LLVM), both PPU/SPU',
           'synthetic_initial_group': None, 'teleport': False}
(out / 'staging.json').write_text(json.dumps(receipt, indent=2)+'\n')
assert not (out / 'probe/request.json').exists()
receipt['private_field_request'] = False
receipt['boolean_leg'] = leg
receipt['expected_boolean'] = leg == 'B'
receipt['source_binary_sha256'] = hashlib.sha256((root / 'bin/d1-v2-server-phase-index026').read_bytes()).hexdigest()
assert receipt['source_binary_sha256'] == 'aeef9ea8c48413211eedf3ad7538b2dbdbae3d2d5cc5ab97a495acffbd815ca3'
(out / 'staging.json').write_text(json.dumps(receipt, indent=2)+'\n')
print(json.dumps(receipt))
