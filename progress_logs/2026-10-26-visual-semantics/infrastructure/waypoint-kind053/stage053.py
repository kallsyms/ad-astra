"""Clone only the explicitly released 252/row1 lifetime for Kind053."""
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/infrastructure/waypoint-kind053')
OLD = Path('/home/nickgregory/d1-visual-semantics-20261026/environment/phase-index021/runtime-BooleanB027')
OUT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/waypoint-kind053/evidence')
NETWORK = 'd1-equipment-rahool-context001'
IMAGE = 'sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'
IDS = {'client': 'd61a6d579502065d9f1292ef98ed3ca9272f738384174711e8eeca3bcc20a08d',
       'server': '4cf73a473ed3c918589ecd670252e98a447509de812868aac6d0a075213da6ae'}


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    assert (ROOT / 'bin/d1-v2-server-kind053').is_file()
    handoff = OLD.parent / 'handoff252-gpu030.json'
    assert digest(handoff) == 'f252a417481f5e09a3288fd9fc0926fdfa7e7a587d2d6b107032721f5e91ee1d'
    assert not json.loads(subprocess.check_output(['docker', 'network', 'inspect', NETWORK]))[0]['Containers']
    templates = {}
    for kind, cid in IDS.items():
        value = json.loads(subprocess.check_output(['docker', 'inspect', cid]))[0]
        assert value['Id'] == cid and value['Image'] == IMAGE
        assert value['State']['Pid'] == 0 and not value['State']['Running']
        templates[kind] = value
    assert templates['client']['HostConfig']['DeviceRequests']
    assert not (ROOT / 'client').exists() and not OUT.exists()
    for kind in ('client', 'server', 'probe'):
        (OUT / kind).mkdir(parents=True)
        (OUT / kind).chmod(0o777)
    for kind in ('client', 'server'):
        (ROOT / kind).mkdir()
    clone = '''from pathlib import Path
import os,shutil
src=Path('/old/client'); dst=Path('/new/client')
def ignore(path,names):
    omitted={n for n in names if n.endswith(('.log','.log.gz','.buf'))}
    if Path(path).name=='dev_hdd0': omitted.add('game')
    if Path(path).name=='rpcs3': omitted.update(('captures','savestates','shaderlog','ppu_progs','spu_progs'))
    return omitted
shutil.copytree(src/'client/rpcs3',dst/'client/rpcs3',symlinks=True,ignore=ignore)
shutil.copytree(src/'cache',dst/'cache',symlinks=True)
for name in ('prepare-client.sh','runtime-env.json','nvidia_icd.json'):
    shutil.copy2(src/name,dst/name)
for directory,dirs,files in os.walk('/new'):
    os.chown(directory,1000,1000)
    for name in files:
        if not Path(directory,name).is_symlink(): os.chown(Path(directory,name),1000,1000)
'''
    subprocess.run(['docker','run','--rm','--network','none','-v',str(OLD)+':/old:ro',
                    '-v',str(ROOT)+':/new',IMAGE,'python3','-c',clone],check=True)
    config = ROOT / 'client/client/rpcs3/config.yml'
    assert digest(config) == digest(OLD / 'client/client/rpcs3/config.yml')
    text = config.read_text()
    assert 'PPU Decoder: Recompiler (LLVM)' in text and 'SPU Decoder: Recompiler (LLVM)' in text
    assert 'Renderer: Vulkan' in text
    for path in (ROOT / 'client/client/rpcs3/custom_configs').glob('*.yml'):
        assert 'PPU Decoder:' not in path.read_text()
    original = ROOT / 'input/fixture-original053.sqlite'
    assert digest(original) == '5950a336ad0b952764c0c2dce0e19f1954e40a6a865b8b37783fc61be1a4e480'
    source = sqlite3.connect('file:'+str(original)+'?mode=ro',uri=True)
    db = sqlite3.connect(ROOT / 'server/working.sqlite')
    source.backup(db)
    source.close()
    donor = sqlite3.connect('file:'+str(OLD / 'server/working.sqlite')+'?mode=ro',uri=True)
    row1 = donor.execute("select display_name from accounts where parent_key_hex='400000000abad13f'").fetchall()
    donor.close()
    assert len(row1) == 1 and row1[0][0]
    before = db.execute('select id,selected_character_id,parent_key_hex from accounts').fetchall()
    assert len(before) == 1 and before[0][2] == '400000000abad13f'
    assert db.execute('select runtime_key_hex from characters where id=?',(before[0][1],)).fetchone()[0] == '2000000011f35ec8'
    # Only the disposable fixture's normal RPCN display-name binding changes.
    db.execute('update accounts set display_name=? where id=?',(row1[0][0],before[0][0]))
    db.commit()
    assert db.execute('select id,selected_character_id,parent_key_hex from accounts').fetchall() == before
    assert db.execute('pragma integrity_check').fetchone() == ('ok',)
    db.close()
    for name in ('rpcn-public.pem','configure_addresses.py'):
        shutil.copy2(OLD / 'server' / name,ROOT / 'server' / name)
    start = (OLD / 'server/start-server.sh').read_text()
    start = start.replace("-metrics '' -changelog-git-dir ''", "-metrics '' -changelog-git-dir '' > /run/evidence/server/stdout053.log 2>&1")
    (ROOT / 'server/start-server.sh').write_text(start)
    names = {}
    for kind, template in templates.items():
        host = template['HostConfig']
        name = 'd1-infrastructure-waypoint-kind053-'+kind
        argv = ['docker','create','--name',name,'--network',NETWORK,
                '--ip','172.30.252.'+('10' if kind=='server' else '20'),
                '--label','d1.trial=waypoint-kind053','--label','d1.owner=visual_gpu_runtime']
        for cap in host['CapAdd'] or []: argv += ['--cap-add',cap]
        if host['Memory']: argv += ['--memory',str(host['Memory'])]
        argv += ['--shm-size',str(host['ShmSize'])]
        if kind=='client': argv += ['--gpus','all']
        for device in host['Devices'] or []:
            argv += ['--device',device['PathOnHost']+':'+device['PathInContainer']+':'+device['CgroupPermissions']]
        for value in template['Config']['Env']: argv += ['-e',value]
        for mount in template['Mounts']:
            source_path,target = mount['Source'],mount['Destination']
            if target=='/run': source_path=str(ROOT/kind)
            if target=='/run/evidence': source_path=str(OUT)
            if target=='/root/.cache/rpcs3': source_path=str(ROOT/'client/cache')
            if target=='/run/bin/d1-v2-server': source_path=str(ROOT/'bin/d1-v2-server-kind053')
            if target=='/run/probe026': continue
            argv += ['-v',source_path+':'+target+('' if mount['RW'] else ':ro')]
        if kind=='server': argv += ['-v',str(OUT/'probe')+':/run/probe053']
        argv += ['--entrypoint','/bin/bash',IMAGE,'/run/'+('start-server.sh' if kind=='server' else 'prepare-client.sh')]
        cid=subprocess.check_output(argv,text=True).strip()
        inspect=json.loads(subprocess.check_output(['docker','inspect',cid]))[0]
        assert inspect['State']['Pid']==0 and inspect['State']['Status']=='created'
        if kind=='client': assert inspect['HostConfig']['DeviceRequests']==templates['client']['HostConfig']['DeviceRequests']
        names[kind]={'id':cid,'name':name,'created':inspect['Created'],'image':inspect['Image']}
    control=(OLD/'control.py').read_text().replace(str(OLD),str(ROOT)).replace(str(OLD).replace('/home/nickgregory','/mnt/nas/srv/tmp')+'/evidence',str(OUT))
    # OUT is independently replaced because the donor uses the NAS alias.
    control=control.replace('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/phase-index021/runtime-BooleanB027/evidence',str(OUT))
    control=control.replace('d1-environment-phase-boolean027-b-client',names['client']['name'])
    control=control.replace('ulimit -s 65536; exec','ulimit -s 65536 || exit; exec')
    (ROOT/'control.py').write_text(control)
    receipt={'trial':'waypoint-kind053','root':str(ROOT),'evidence':str(OUT),'containers':names,
             'handoff_sha256':digest(handoff),'profile_config_sha256':digest(config),
             'fixture_original_sha256':digest(original),'prepared_db_sha256':digest(ROOT/'server/working.sqlite'),
             'auth_change':'Only account DisplayName aligned to released row1; all runtime keys and selected character held.',
             'decoder':'LLVM/LLVM','renderer':'Vulkan','private_request_present':(OUT/'probe/request.json').exists(),
             'limits':'Created/PID0 only. Actual-image and actual Used configuration must qualify before gameplay inputs.'}
    (OUT/'stage053.json').write_text(json.dumps(receipt,indent=2)+'\n')
    print(json.dumps(receipt))


if __name__=='__main__':
    main()
