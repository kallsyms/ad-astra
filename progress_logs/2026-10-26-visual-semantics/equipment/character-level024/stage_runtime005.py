"""Private clone of the explicitly released configured053 row1 recipe."""
import hashlib
import importlib.util
import json
from pathlib import Path
import re
import shutil
import sqlite3
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/character-level024')
OLD = Path('/home/nickgregory/d1-visual-semantics-20261026/infrastructure/waypoint-kind053')
NETWORK = 'd1-equipment-rahool-context001'
CLIENT = 'd1-equipment-character-level024-client'
SERVER = 'd1-equipment-character-level024-server'
DONOR_IDS = ['de86437b0059d1102c9c2fd1260c26dc1a6f338c8c8f30d0bb49be278f847b0e',
             '5869b381f1f836427ef723d70097e3aede8779b085fb29aeb3e9f1b1fd44fcde']


def run(args):
    return subprocess.run(args, check=True, text=True, capture_output=True).stdout


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    assert not (ROOT / 'client').exists() and not (ROOT / 'server').exists()
    assert sha(ROOT / 'bin/server024') == '148fecb3dd56e0682a411a68a1053f2df002c434453d7d19a1adced9e214859d'
    assert sha(ROOT / 'input/prepared39.sqlite') == '03bf5d043f567e2a2b0a685a6a4ad86f89787ca4df8f14893faa364688b10e55'
    templates = json.loads(run(['docker', 'inspect', *DONOR_IDS]))
    assert all(c['State']['Pid'] == 0 and not c['State']['Running'] for c in templates)
    assert not json.loads(run(['docker', 'network', 'inspect', NETWORK]))[0]['Containers']
    assert templates[0]['HostConfig']['DeviceRequests']
    for name in ('client', 'server', 'evidence/client', 'evidence/server', 'shots'):
        (ROOT / name).mkdir(parents=True)
    (ROOT / 'evidence').chmod(0o777)
    for name in ('client', 'server'):
        (ROOT / 'evidence' / name).chmod(0o777)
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
for directory,dirs,files in os.walk('/new/client'):
    os.chown(directory,1000,1000)
    for name in files:
        if not Path(directory,name).is_symlink(): os.chown(Path(directory,name),1000,1000)
'''
    run(['docker', 'run', '--rm', '--network', 'none', '-v', str(OLD)+':/old:ro',
         '-v', str(ROOT)+':/new', templates[0]['Image'], 'python3', '-c', clone])
    profile = ROOT / 'client/client/rpcs3/rpcn.yml'
    original_lease = json.loads((OLD / 'input/identity-lease057.json').read_text())
    spec = importlib.util.spec_from_file_location('qualified_guard', OLD / 'input/identity_guard057.py')
    guard = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(guard)
    guard.verify(OLD / 'server/working.sqlite', OLD / 'client/client/rpcs3/rpcn.yml', original_lease)
    assert sha(profile) == original_lease['rpcn_profile_sha256']
    config = ROOT / 'client/client/rpcs3/config.yml'
    assert sha(config) == sha(OLD / 'client/client/rpcs3/config.yml')
    config_text = config.read_text()
    assert 'Renderer: Vulkan' in config_text
    assert 'PPU Decoder: Recompiler (LLVM)' in config_text and 'SPU Decoder: Recompiler (LLVM)' in config_text
    source = sqlite3.connect((ROOT / 'input/prepared39.sqlite').as_uri()+'?mode=ro', uri=True)
    target = sqlite3.connect(ROOT / 'server/working.sqlite')
    donor = sqlite3.connect((OLD / 'server/working.sqlite').as_uri()+'?mode=ro', uri=True)
    try:
        source.backup(target)
        columns = [row[1] for row in donor.execute('PRAGMA table_info(rpcn_identities)')]
        assert columns == [row[1] for row in target.execute('PRAGMA table_info(rpcn_identities)')]
        candidates = donor.execute('SELECT * FROM rpcn_identities').fetchall()
        issuer_index, user_index, account_index = [columns.index(k) for k in ('issuer', 'user_id', 'account_id')]
        matching = [row for row in candidates if guard.provider_fingerprint(row[issuer_index], row[user_index]) == original_lease['provider_tuple_sha256']]
        assert len(matching) == 1
        row = list(matching[0])
        account_id = 'pair-leader'
        cid = 'pair-leader:generated-destination:titan-light8'
        assert target.execute('SELECT parent_key_hex,selected_character_id FROM accounts WHERE id=?', (account_id,)).fetchone() == ('400000001abad13f', cid)
        assert target.execute('SELECT runtime_key_hex,level,light FROM characters WHERE id=?', (cid,)).fetchone() == ('2000000021f35ec8', 39, 269)
        table_names = [r[0] for r in target.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'")]
        held = {name: target.execute(f'SELECT * FROM "{name}"').fetchall() for name in table_names if name not in ('accounts','rpcn_identities')}
        online_name = re.search(r'^\s*NPID:\s*(.*?)\s*$', profile.read_text(), re.M).group(1).strip("\"'")
        target.execute('UPDATE accounts SET display_name=? WHERE id=?', (online_name, account_id))
        target.execute('DELETE FROM rpcn_identities WHERE issuer=? AND user_id=?', (row[issuer_index], row[user_index]))
        row[account_index] = account_id
        names = ','.join('"'+name+'"' for name in columns)
        target.execute(f'INSERT INTO rpcn_identities({names}) VALUES('+','.join('?' for _ in row)+')', row)
        target.commit()
        assert target.execute('PRAGMA integrity_check').fetchone() == ('ok',)
        assert not target.execute('PRAGMA foreign_key_check').fetchall()
        assert all(target.execute(f'SELECT * FROM "{name}"').fetchall() == rows for name, rows in held.items())
    finally:
        donor.close()
        target.close()
        source.close()
    lease = {**original_lease, 'account_parent_key': '400000001abad13f', 'character_runtime_key': '2000000021f35ec8'}
    verified = guard.verify(ROOT / 'server/working.sqlite', profile, lease)
    (ROOT / 'input/identity-lease005.json').write_text(json.dumps(lease, indent=2)+'\n')
    for name in ('rpcn-public.pem', 'configure_addresses.py'):
        shutil.copy2(OLD / 'server' / name, ROOT / 'server' / name)
    start = (OLD / 'server/start-server.sh').read_text().replace('stdout053.log', 'stdout024.log')
    start = start.replace('serve -rpcn-public-key', 'serve -shared-tower -rpcn-public-key')
    (ROOT / 'server/start-server.sh').write_text(start)
    created = {}
    for kind, template, name in [('client', templates[0], CLIENT), ('server', templates[1], SERVER)]:
        host = template['HostConfig']
        args = ['docker', 'create', '--name', name, '--network', NETWORK,
                '--ip', '172.30.252.'+('20' if kind == 'client' else '10'),
                '--label', 'd1.trial=equipment-character-level024', '--label', 'd1.owner=visual_equipment_resume',
                '--shm-size', str(host['ShmSize'])]
        for cap in host['CapAdd'] or []:
            args += ['--cap-add', cap]
        for option in host['SecurityOpt'] or []:
            args += ['--security-opt', option]
        if kind == 'client':
            args += ['--gpus', 'all', '--cpus', '8']
        for device in host['Devices'] or []:
            args += ['--device', device['PathOnHost']+':'+device['PathInContainer']+':'+device['CgroupPermissions']]
        for value in template['Config']['Env']:
            if kind == 'server' and value.split('=', 1)[0].startswith('D1_'):
                continue
            args += ['-e', value]
        for mount in template['Mounts']:
            origin, destination = mount['Source'], mount['Destination']
            if destination == '/run':
                origin = str(ROOT / kind)
            elif destination == '/run/evidence':
                origin = str(ROOT / 'evidence')
            elif destination == '/root/.cache/rpcs3':
                origin = str(ROOT / 'client/cache')
            elif destination == '/run/bin/d1-v2-server':
                origin = str(ROOT / 'bin/server024')
            elif destination == '/run/probe053':
                continue
            args += ['-v', origin+':'+destination+('' if mount['RW'] else ':ro')]
        args += ['--entrypoint', '/bin/bash', template['Image'], '/run/'+('prepare-client.sh' if kind == 'client' else 'start-server.sh')]
        container_id = run(args).strip()
        actual = json.loads(run(['docker', 'inspect', container_id]))[0]
        assert actual['State']['Pid'] == 0 and actual['State']['Status'] == 'created'
        if kind == 'client':
            assert actual['HostConfig']['DeviceRequests'] == host['DeviceRequests']
        created[kind] = {'name': name, 'id': container_id, 'image': actual['Image']}
    old_output = '/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/waypoint-kind053/evidence'
    control = (OLD / 'control.py').read_text().replace(str(OLD), str(ROOT)).replace(old_output, str(ROOT / 'evidence'))
    control = control.replace('d1-infrastructure-waypoint-kind053-client', CLIENT)
    (ROOT / 'control.py').write_text(control)
    receipt = {'status': 'private_clones_created_PID0_not_booted', 'containers': created,
               'originals_preserved': str(OLD), 'normal_binary_sha256': sha(ROOT / 'bin/server024'),
               'prepared39_original_sha256': sha(ROOT / 'input/prepared39.sqlite'),
               'bound_working_DB_sha256': sha(ROOT / 'server/working.sqlite'),
               'auth_alignment': 'Existing verified issuer/user tuple leased from closed053 mapped to intended existing pair-leader; own DisplayName privately aligned. All other tables exact.',
               'private_binding_guard': verified, 'rpcn_profile_hash_held': True,
               'config_hash_held': sha(config), 'decoder': 'LLVM/LLVM', 'renderer': 'Vulkan',
               'private_profile_and_caches': True, 'native_started': False}
    (ROOT / 'staging005.json').write_text(json.dumps(receipt, indent=2)+'\n')
    print(json.dumps(receipt))


if __name__ == '__main__':
    main()
