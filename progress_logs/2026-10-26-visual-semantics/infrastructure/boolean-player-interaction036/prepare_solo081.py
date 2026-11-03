"""Clone the closed079 observer for a bounded solo map48 diagnostic; no boot."""
import copy
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess

import yaml

BASE = Path('/home/nickgregory/d1-visual-semantics-20261026')
DONOR = BASE / 'infrastructure/boolean-interaction079'
ROOT = BASE / 'infrastructure/solo233-stall081'
NETWORK = 'd1-infrastructure-solo081'
IMAGE = 'sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def inspect(cid):
    return json.loads(subprocess.check_output(['docker', 'inspect', cid]))[0]


def ignore_profile(path, names):
    excluded = {name for name in names if name.endswith(('.log', '.log.gz', '.buf'))}
    if Path(path).name == 'dev_hdd0':
        excluded.add('game')
    if Path(path).name == 'rpcs3':
        excluded.update(('captures', 'savestates', 'shaderlog', 'dev_flash'))
    return excluded


def create(role, template, mounts, address, script):
    host = template['HostConfig']
    argv = ['docker', 'create', '--name', 'd1-infrastructure-solo081-'+role,
            '--network', NETWORK, '--ip', address, '--shm-size', str(host['ShmSize']),
            '--label', 'd1.owner=visual_gpu_runtime', '--label', 'd1.trial=boolean081',
            '--label', 'd1.role='+role]
    if host['Memory']:
        argv += ['--memory', str(host['Memory'])]
    for cap in host.get('CapAdd') or []:
        argv += ['--cap-add', cap]
    for option in host.get('SecurityOpt') or []:
        argv += ['--security-opt', option]
    if role == 'observer':
        assert host['DeviceRequests'][0]['Count'] == -1
        argv += ['--gpus', 'all']
    for device in host.get('Devices') or []:
        argv += ['--device', ':'.join(device[key] for key in
                                    ('PathOnHost', 'PathInContainer', 'CgroupPermissions'))]
    for value in template['Config']['Env']:
        argv += ['--env', value]
    for source, target, writable in mounts:
        argv += ['--mount', f'type=bind,src={source},dst={target}'
                 + ('' if writable else ',readonly')]
    argv += ['--entrypoint', '/bin/bash', IMAGE, script]
    cid = subprocess.check_output(argv, text=True).strip()
    actual = inspect(cid)
    assert actual['State']['Pid'] == 0 and actual['State']['Status'] == 'created'
    if role == 'observer':
        assert actual['HostConfig']['DeviceRequests'] == host['DeviceRequests']
    return dict(id=cid, created=actual['Created'], image=actual['Image'])


def main():
    assert not (ROOT/'staged081.json').exists()
    assert shutil.disk_usage(ROOT).free > 2_000_000_000
    closed = json.loads((DONOR/'staged079.json').read_text())
    templates = {role: inspect(closed['containers'][role]['id'])
                 for role in ('observer', 'server')}
    for template in templates.values():
        assert not template['State']['Running'] and template['State']['Pid'] == 0
    for cid in subprocess.check_output(['docker', 'ps', '-q'], text=True).split():
        for mount in inspect(cid)['Mounts']:
            source = Path(mount['Source'])
            protected = DONOR/'observer'
            assert not (source == protected or source in protected.parents
                        or protected in source.parents), 'donor has a live mount'
    assert subprocess.run(['docker', 'network', 'inspect', NETWORK],
                          capture_output=True).returncode == 1
    subprocess.run(['docker', 'network', 'create', '--subnet', '172.31.181.0/24', NETWORK],
                   check=True, stdout=subprocess.DEVNULL)
    for name in ('server', 'observer/shots', 'evidence/observer', 'evidence/server'):
        (ROOT/name).mkdir(parents=True, exist_ok=True)
    source = DONOR/'observer'
    destination = ROOT/'observer'
    shutil.copytree(source/'client/rpcs3', destination/'client/rpcs3',
                    symlinks=True, ignore=ignore_profile)
    shutil.copytree(source/'cache', destination/'cache', symlinks=True)
    shutil.copy2(source/'nvidia_icd.json', destination/'nvidia_icd.json')
    config_path = destination/'client/rpcs3/config.yml'
    config = yaml.safe_load(config_path.read_text())
    before = copy.deepcopy(config)
    config['Net']['DNS address'] = '172.31.181.10'
    config['Net']['IP swap list'] = config['Net']['IP swap list'].replace('172.31.179.', '172.31.181.')
    held = copy.deepcopy(config)
    held['Net'] = before['Net']
    assert held == before
    assert config['Core']['PPU Decoder'] == config['Core']['SPU Decoder'] == 'Recompiler (LLVM)'
    assert config['Video']['Renderer'] == 'Vulkan'
    config_path.write_text(yaml.safe_dump(config, sort_keys=False))
    assert sha(source/'client/rpcs3/rpcn.yml') == sha(destination/'client/rpcs3/rpcn.yml')
    for old, new in [('prepare079.sh', 'prepare081.sh'), ('start079.sh', 'start081.sh'),
                     ('ctl_runtime079.py', 'ctl_runtime081.py')]:
        (destination/new).write_text((source/old).read_text().replace('079', '081'))
    for old, new in [('configure_addresses.py', 'configure_addresses.py'),
                     ('start-server079.sh', 'start-server081.sh')]:
        text = (DONOR/'server'/old).read_text().replace('172.31.179.', '172.31.181.').replace('079', '081')
        (ROOT/'server'/new).write_text(text)
    original = DONOR/'input/pair-source.sqlite'
    assert sha(original) == '3bf2fa74300ccc242443a50f1f7ea9d0cfd90999240346af8cbbc4014448475a'
    shutil.copy2(original, ROOT/'server/working.sqlite')
    with sqlite3.connect('file:'+str(DONOR/'server/working.sqlite')+'?mode=ro', uri=True) as db:
        name = db.execute('SELECT display_name FROM accounts WHERE id=?', ('pair-follower',)).fetchone()[0]
    with sqlite3.connect(ROOT/'server/working.sqlite') as db:
        db.execute('UPDATE accounts SET display_name=? WHERE id=?', (name, 'pair-follower'))
        assert db.total_changes == 1
    (ROOT/'server/bindings.json').write_text(json.dumps({'172.31.181.21': 'pair-follower'})+'\n')
    lease = json.loads((DONOR/'leases079.json').read_text())['observer']
    lease['client_ip'] = '172.31.181.21'
    lease['source_config_sha256'] = sha(source/'client/rpcs3/config.yml')
    lease['config_sha256'] = sha(config_path)
    (ROOT/'leases081.json').write_text(json.dumps({'observer': lease}, indent=2)+'\n')
    control = (DONOR/'control_pair079.py').read_text().replace('079', '081').replace('172.31.179.', '172.31.181.')
    old_guard = 'assert len(bindings) == 2 and len(set(bindings.values())) == 2'
    assert control.count(old_guard) == 1
    control = control.replace(old_guard, 'assert len(bindings) == 1 and len(set(bindings.values())) == 1')
    control = control.replace('/infrastructure/boolean-interaction081', '/infrastructure/solo233-stall081')
    # The diagnostic has a dedicated single-client network, not a second pair.
    control = control.replace('d1-infrastructure-boolean081', NETWORK)
    (ROOT/'control_solo081.py').write_text(control)
    mounts = []
    for mount in templates['observer']['Mounts']:
        target, source_path = mount['Destination'], mount['Source']
        if target == '/run':
            source_path = destination
        elif target == '/run/evidence':
            source_path = ROOT/'evidence/observer'
        elif target == '/root/.cache/rpcs3':
            source_path = destination/'cache'
        mounts.append((source_path, target, mount['RW']))
    mounts.append((ROOT/'input/rpcs3_memory080.py', '/run/tools/rpcs3_memory.py', False))
    created = {'observer': create('observer', templates['observer'], mounts,
                                  '172.31.181.21', '/run/prepare081.sh')}
    binary = BASE/'infrastructure/boolean-interaction063/server/server071'
    assert sha(binary) == '4c09090584a74b260681bb5fb4d972dadce58c6ded498850674af34753e5cae0'
    mounts = [(ROOT/'server', '/run', True), (ROOT/'evidence', '/run/evidence', True),
              (binary, '/run/server071', False)]
    mounts += [(m['Source'], m['Destination'], m['RW']) for m in templates['server']['Mounts']
               if m['Destination'] == '/run/certs']
    created['server'] = create('server', templates['server'], mounts,
                                '172.31.181.10', '/run/start-server081.sh')
    receipt = dict(root=str(ROOT), containers=created, leases={'observer': lease},
                   original_database_sha256=sha(original), database_sha256=sha(ROOT/'server/working.sqlite'),
                   normal_server_sha256=sha(binary), memory_helper_sha256=sha(ROOT/'input/rpcs3_memory080.py'),
                   state='created/PID0 only; no emulator boot',
                   scope='Solo observer same-map48 diagnostic; no subject, party, death, Boolean or field claim',
                   free_bytes=shutil.disk_usage(ROOT).free)
    assert receipt['free_bytes'] > 1.5*1024**3
    (ROOT/'staged081.json').write_text(json.dumps(receipt, indent=2)+'\n')
    print(json.dumps(receipt))


if __name__ == '__main__':
    main()
