#!/usr/bin/env python3
"""Stage only the released row4 namespace with the exact tested local binding."""

import hashlib
import ipaddress
import json
import shutil
import sqlite3
import subprocess
from pathlib import Path


BASE = Path('/home/nickgregory/d1-visual-semantics-20261026')
ROOT = BASE / 'actors/dread-race-policy083'
RAM = Path('/dev/shm/d1-dread-policy083b-254')
DONOR_ROOT = BASE / 'identity/paired-public-inspect495'
CLIENT = '3554a1053080d62779c38c59aa220956cf09ef82f2a2babcfb565a65dfbce460'
SERVER = 'e077d5add8903ed99eb51530fff776f746e01e01d441fa88d6b43488fcd40d1f'
NETWORK = 'd1-dread-policy083'
SUBNET = '172.31.203.0/24'


def sha(path):
    result = hashlib.sha256()
    with Path(path).open('rb') as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b''):
            result.update(block)
    return result.hexdigest()


def mount(args, source, target, readonly=False):
    source = Path(source)
    assert source.exists(), source
    args += ['--mount', 'type=bind,src=' + str(source) + ',dst=' + target + (',readonly' if readonly else '')]


def main():
    spec = json.loads((ROOT / 'runtime-spec087.json').read_text())
    validation = json.loads((ROOT / 'validation087.json').read_text())
    assert validation['all_passed'] and spec['client_ip'] == '172.31.203.20'
    assert spec['insecure_local_auth'] and spec['local_account_bindings'] == {'172.31.203.20': 'generated-destination'}
    assert sha(RAM / 'bin/server087') == validation['binary']['sha256']
    donor_client, donor_server = json.loads(subprocess.check_output(['docker', 'inspect', CLIENT, SERVER]))
    assert all(not row['State']['Running'] and row['State']['Pid'] == 0 and not row['State']['OOMKilled'] for row in (donor_client, donor_server))
    ids = subprocess.check_output(['docker', 'network', 'ls', '-q'], text=True).split()
    wanted = ipaddress.ip_network(SUBNET)
    for network in json.loads(subprocess.check_output(['docker', 'network', 'inspect', *ids])):
        assert network['Name'] != NETWORK
        for config in network['IPAM']['Config'] or []:
            if config.get('Subnet') and ':' not in config['Subnet']:
                assert not wanted.overlaps(ipaddress.ip_network(config['Subnet'])), network['Name']
    working = ROOT / 'server/working-baseline.sqlite'
    assert sha(working) == '90801257ea78817b3802d09f5574e76b770dd9fe311972ae3d9437b52995c1e9'
    # Reuse the actual current row4 provider label from the stopped normal495 DB.
    bindings = json.loads((DONOR_ROOT / 'server/bindings.json').read_text())
    donor_account = bindings['172.31.195.21']
    with sqlite3.connect('file:' + str(DONOR_ROOT / 'server/working.sqlite') + '?mode=ro', uri=True) as source:
        label, = source.execute('SELECT display_name FROM accounts WHERE id=?', (donor_account,)).fetchone()
    with sqlite3.connect(working) as database:
        account, selected = database.execute('SELECT id,selected_character_id FROM accounts WHERE id=?', (spec['account'],)).fetchone()
        assert selected == spec['character']
        assert database.execute('SELECT runtime_key_hex FROM characters WHERE id=?', (selected,)).fetchone() == (spec['runtime_character_key'],)
        before = database.execute('SELECT * FROM accounts WHERE id=?', (account,)).fetchone()
        columns = [row[1] for row in database.execute('PRAGMA table_info(accounts)')]
        database.execute('UPDATE accounts SET display_name=? WHERE id=?', (label, account))
        assert database.total_changes == 1
        after = database.execute('SELECT * FROM accounts WHERE id=?', (account,)).fetchone()
        changed = [column for column, old, new in zip(columns, before, after) if old != new]
        assert set(changed) <= {'display_name'}
        # Both normal HTTP SignOn and BAP use the explicit sole IP/account map.
        # Historical accounts' duplicate labels do not select this solo owner.
        matching_labels = database.execute('SELECT count(*) FROM accounts WHERE lower(display_name)=lower(?)', (label,)).fetchone()[0]
        assert database.execute('PRAGMA integrity_check').fetchone() == ('ok',)
    (ROOT / 'server/bindings.json').write_text(json.dumps(spec['local_account_bindings']) + '\n')
    (ROOT / 'server/bindings.json').chmod(0o600)
    donor_mounts = {row['Destination']: row for row in donor_client['Mounts']}
    for name in ['tools', 'observations', 'tmp', 'state']:
        path = RAM / name
        assert not path.exists()
        path.mkdir()
    shutil.copytree(donor_mounts['/run/tools']['Source'], RAM / 'tools', dirs_exist_ok=True)
    shutil.copyfile(donor_mounts['/run/rpcs3']['Source'], RAM / 'rpcs3')
    (RAM / 'rpcs3').chmod(0o755)
    shutil.copyfile('/dev/shm/d1-public-inspect495/observer/nvidia_icd.json', ROOT / 'nvidia_icd.json')
    config = RAM / 'client/rpcs3/config.yml'
    original_config = config.read_text()
    assert '172.31.195.' in original_config
    config.write_text(original_config.replace('172.31.195.', '172.31.203.'))
    for name in ['evidence/client', 'active-traces087']:
        (ROOT / name).mkdir(parents=True, exist_ok=True)
    prepare = Path('/dev/shm/d1-public-inspect495/observer/prepare495.sh').read_text()
    (ROOT / 'prepare-client087.sh').write_text(prepare)
    start = Path('/dev/shm/d1-public-inspect495/observer/start495.sh').read_text().replace('stdout495.log', 'stdout087.log')
    (ROOT / 'start-client087.sh').write_text(start)
    configure = (DONOR_ROOT / 'server/configure-addresses495.py').read_text().replace('172.31.195.', '172.31.203.')
    (ROOT / 'configure-addresses087.py').write_text(configure)
    server_start = (DONOR_ROOT / 'server/start-server495.sh').read_text()
    server_start = server_start.replace('configure-addresses495.py', 'configure-addresses087.py')
    server_start = server_start.replace('/run/server492', '/run/bin/server087').replace(' -shared-tower', '')
    server_start = server_start.replace('/run/working.sqlite', '/run/server/working-baseline.sqlite')
    server_start = server_start.replace('/run/bindings.json', '/run/server/bindings.json')
    server_start = server_start.replace('172.31.195.', '172.31.203.')
    server_start = server_start.replace('active-traces495', 'active-traces087').replace('active-stdout495.log', 'active-stdout087.log')
    (ROOT / 'start-server087.sh').write_text(server_start)
    subprocess.run(['docker', 'network', 'create', '--subnet', SUBNET, NETWORK], check=True, stdout=subprocess.DEVNULL)
    created = {}
    for role, donor, address in [('client', donor_client, spec['client_ip']), ('server', donor_server, spec['server_ip'])]:
        args = ['docker', 'create', '--name', 'd1-dread-policy087-' + role, '--network', NETWORK, '--ip', address, '--entrypoint', '/bin/bash']
        if role == 'client':
            host = donor['HostConfig']
            args += ['--gpus', 'all', '--runtime', host['Runtime'], '--memory', '12g', '--shm-size', '2g', '--cap-add', 'SYS_PTRACE']
            for option in host.get('SecurityOpt') or []:
                args += ['--security-opt', option]
            for device in host.get('Devices') or []:
                args += ['--device', device['PathOnHost'] + ':' + device['PathInContainer'] + ':' + device['CgroupPermissions']]
            for entry in donor['Config']['Env']:
                args += ['-e', entry]
            mount(args, RAM / 'client', '/run/client')
            mount(args, RAM / 'client/rpcs3/cache', '/run/client/rpcs3/cache')
            mount(args, RAM / 'client/rpcs3/dev_hdd1', '/run/client/rpcs3/dev_hdd1')
            mount(args, RAM / 'cache/client', '/root/.cache/rpcs3')
            mount(args, RAM / 'cache/nvidia', '/root/.cache/nvidia')
            mount(args, RAM / 'tools', '/run/tools', True)
            mount(args, RAM / 'rpcs3', '/run/rpcs3', True)
            mount(args, ROOT / 'evidence/client', '/run/evidence')
            mount(args, RAM / 'observations', '/run/observations')
            for target in ['/run/client/rpcs3/dev_flash', '/run/game-source', '/run/client/rpcs3/dev_hdd0/game/NPUB31202', '/run/client/rpcs3/dev_hdd0/home/00000001/exdata']:
                source = donor_mounts[target]
                assert not source['RW']
                mount(args, source['Source'], target, True)
        else:
            args += ['--cap-add', 'NET_ADMIN', '-e', 'D1_DREAD_POLICY086_LEG=baseline']
            cert = next(row for row in donor['Mounts'] if row['Destination'] == '/run/certs')
            assert not cert['RW']
            mount(args, cert['Source'], '/run/certs', True)
            mount(args, RAM / 'bin/server087', '/run/bin/server087', True)
        mount(args, ROOT, '/run')
        mount(args, RAM / 'tmp', '/tmp')
        mount(args, ROOT / 'active-traces087', '/run/active-traces087')
        args += [donor['Image'], '/run/' + ('prepare-client087.sh' if role == 'client' else 'start-server087.sh')]
        created[role] = subprocess.check_output(args, text=True).strip()
    actual = json.loads(subprocess.check_output(['docker', 'inspect', created['client']]))[0]
    assert actual['HostConfig']['DeviceRequests'] == donor_client['HostConfig']['DeviceRequests']
    receipt = {'state': 'stopped staging only', 'containers': created, 'root': str(ROOT), 'ram': str(RAM),
               'network': NETWORK, 'subnet': SUBNET, 'rpcn_row': 4, 'provider_display_columns_changed': changed,
               'provider_label_sha256': hashlib.sha256(label.encode()).hexdigest(),
               'provider_label_matching_historical_account_rows': matching_labels,
               'binary_sha256': validation['binary']['sha256'], 'runtime_spec_sha256': sha(ROOT / 'runtime-spec087.json'),
               'custom_rpcs3_sha256': sha(RAM / 'rpcs3'), 'working_database_sha256': sha(working),
               'persistent_free': shutil.disk_usage(ROOT).free, 'no_native_started': True,
               'authentication_mode': 'Explicit reviewed local IP/account binding; not signed authentication.'}
    (ROOT / 'evidence/staged087.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt))


if __name__ == '__main__':
    main()
