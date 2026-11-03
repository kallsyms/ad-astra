"""Clone the stopped qualified row4 recipe; create containers without booting."""
import hashlib
import json
from pathlib import Path
import re
import shutil
import sqlite3
import subprocess


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/vendor-visit025')
OLD = ROOT.parent / 'class-tooltip015'
NETWORK = 'd1-identity-contact030-254'
CLIENT = 'd1-equipment-vendor-visit025-client'
SERVER = 'd1-equipment-vendor-visit025-server'
DONORS = ['d1-equipment-class-tooltip015-server', 'd1-equipment-class-tooltip015-client']


def run(argv):
    return subprocess.run(argv, check=True, text=True, capture_output=True).stdout


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    assert shutil.disk_usage(ROOT.parent).free >= 1610612736, 'post-input-copy headroom must remain >=1.5GiB'
    assert not (ROOT / 'staging006.json').exists()
    assert not (ROOT / 'client').exists()
    assert sha(ROOT / 'bin/server025') == '148fecb3dd56e0682a411a68a1053f2df002c434453d7d19a1adced9e214859d'
    source = ROOT / 'input/prepared-access.sqlite'
    assert sha(source) == '1db43211f879bf45eae22847dd84949d5c8830110182947c29d738bb7bd521ee'
    templates = json.loads(run(['docker', 'inspect', *DONORS]))
    assert all(not row['State']['Running'] and row['State']['Pid'] == 0 for row in templates)
    assert not json.loads(run(['docker', 'network', 'inspect', NETWORK]))[0]['Containers']
    (ROOT / 'server').mkdir()
    (ROOT / 'evidence/client').mkdir(parents=True)
    (ROOT / 'evidence/server').mkdir(parents=True)
    profile = ROOT / 'client/rpcs3'
    shutil.copytree(OLD / 'client/rpcs3', profile, symlinks=True,
                    ignore=shutil.ignore_patterns('cache', 'dev_flash', 'dev_hdd0', 'RPCS3.log*', 'TTY.log*'))
    for name in ('configure_addresses.py', 'nvidia_icd.json', 'prepare-client.sh'):
        (ROOT / name).write_bytes((OLD / name).read_bytes())
    for name in ('rpcn.yml', 'config.yml'):
        assert sha(profile / name) == sha(OLD / 'client/rpcs3' / name)
    shutil.copyfile(OLD / 'server/account-bindings.json', ROOT / 'server/account-bindings.json')
    account_name = re.search(r'^\s*NPID:\s*(.*?)\s*$', (profile / 'rpcn.yml').read_text(), re.M).group(1).strip("\"'")
    original = sqlite3.connect(source.resolve().as_uri() + '?mode=ro', uri=True)
    destination = sqlite3.connect(ROOT / 'server/fixture.sqlite')
    try:
        original.backup(destination)
        character = destination.execute('select level,light from characters where id=?',
                                        ('pair-leader:generated-destination:titan-light8',)).fetchone()
        assert character == (40, 269)
        destination.execute('update accounts set display_name=? where id=?', (account_name, 'pair-leader'))
        destination.commit()
        assert destination.execute('pragma integrity_check').fetchone()[0] == 'ok'
        assert not destination.execute('pragma foreign_key_check').fetchall()
    finally:
        destination.close()
        original.close()
    start = (OLD / 'start-server.sh').read_text().replace('/run/bin/server015', '/run/bin/server025')
    assert '-insecure-local-auth' in start and '-local-account-bindings /run/server/account-bindings.json' in start
    (ROOT / 'start-server.sh').write_text(start)
    created = {}
    for template, name, address in zip(templates, (SERVER, CLIENT), ('172.30.254.10', '172.30.254.21')):
        host = template['HostConfig']
        args = ['docker', 'create', '--name', name, '--network', NETWORK, '--ip', address]
        args += ['--label', 'org.d1.trial=equipment-vendor-visit025']
        for cap in host.get('CapAdd') or []:
            args += ['--cap-add', cap]
        for option in host.get('SecurityOpt') or []:
            args += ['--security-opt', option]
        if name == CLIENT:
            assert host.get('DeviceRequests'), 'qualified source must have actual GPU requests'
            args += ['--gpus', 'all', '--shm-size', str(host['ShmSize']), '--cpus', '8']
            for device in host.get('Devices') or []:
                args += ['--device', device['PathOnHost'] + ':' + device['PathInContainer'] + ':' + device['CgroupPermissions']]
        for entry in template['Config'].get('Env') or []:
            args += ['--env', entry]
        for mount in template['Mounts']:
            assert mount['Type'] == 'bind'
            old_source = mount['Source']
            new_source = old_source.replace(str(OLD), str(ROOT), 1) if old_source.startswith(str(OLD)) else old_source
            new_source = new_source.replace(str(ROOT / 'bin/server015'), str(ROOT / 'bin/server025'))
            if new_source == old_source:
                assert 'cache' not in new_source or 'account-history-amanda012/compiled-cache' in new_source
            spec = 'type=bind,source=' + new_source + ',target=' + mount['Destination']
            if not mount['RW']:
                spec += ',readonly'
            args += ['--mount', spec]
        entrypoint = template['Config']['Entrypoint']
        assert entrypoint == ['/bin/bash']
        args += ['--entrypoint', '/bin/bash', template['Image'], *template['Config']['Cmd']]
        container_id = run(args).strip()
        actual = json.loads(run(['docker', 'inspect', container_id]))[0]
        assert not actual['State']['Running'] and actual['State']['Pid'] == 0
        if name == CLIENT:
            assert actual['HostConfig']['DeviceRequests'] == host['DeviceRequests']
            whitelist = ('XDG_CONFIG_HOME', 'DISPLAY', 'RPCS3_BIN', 'RPCS3_RUNTIME_LOG',
                         'QT_QPA_PLATFORM_PLUGIN_PATH', 'PULSE_SERVER')
            env = dict(entry.split('=', 1) for entry in actual['Config']['Env'] if '=' in entry)
            (ROOT / 'runtime-env.json').write_text(json.dumps({key: env[key] for key in whitelist}, indent=2) + '\n')
        created[name] = {'id': container_id, 'image': actual['Image'], 'PID': 0}
    control = (ROOT / 'input/control-template.py').read_text()
    control = control.replace('/home/nickgregory/d1-visual-semantics-20261026/equipment/character-level024', str(ROOT))
    control = control.replace("ROOT / 'client/runtime-env.json'", "ROOT / 'runtime-env.json'")
    control = control.replace('d1-equipment-character-level024-client', CLIENT)
    (ROOT / 'control.py').write_text(control)
    preflight = (OLD / 'identity_preflight003.py').read_text().replace(str(OLD), str(ROOT))
    (ROOT / 'identity_preflight006.py').write_text(preflight)
    result = {'id': 'vendor-visit025-staging006', 'status': 'isolated_containers_created_PID0_not_started',
              'containers': created, 'normal_server_sha256': sha(ROOT / 'bin/server025'),
              'input_DB_sha256': sha(source), 'bound_working_DB_sha256': sha(ROOT / 'server/fixture.sqlite'),
              'normal_existing_auth_recipe': 'Unchanged class015 insecure-local-auth/local-account-bindings; own DisplayName aligned privately. Actual C17/self-page guard still required.',
              'profile_rpcn_config_hashes_held': True,
              'compiled_cache': 'Serial reuse of own stopped Amanda012 compiled-cache pair; no foreign active cache.',
              'source_profiles_DB_evidence_held': True, 'native_started': False,
              'free_bytes_after_staging': shutil.disk_usage(ROOT).free}
    (ROOT / 'staging006.json').write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(result))


if __name__ == '__main__':
    main()
