#!/usr/bin/env python3
"""Stage the ordinary baseline100 Gold1 approach after exact102 native/server closure."""

import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/dread-race-policy083')
RAM = Path('/dev/shm/d1-dread-policy083b-254')
CLIENT = '48824e8b17880dfaddca5a50b6ba3f94130a97fb1ad3878a56070a025e7f382c'
OLD_SERVER = '86cb91315250b9c07cd47302f09da11a88d11ac8f9fb779377621aefc090e351'
NETWORK = 'd1-dread-policy083'


def sha(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def mount(argv, source, destination, readonly=False):
    assert Path(source).exists(), source
    argv += ['--mount', 'type=bind,src=' + str(source) + ',dst=' + destination +
             (',readonly' if readonly else '')]


def main():
    client, old_server = json.loads(subprocess.check_output(['docker', 'inspect', CLIENT, OLD_SERVER]))
    assert client['State']['Running'] and not client['State']['OOMKilled']
    assert not old_server['State']['Running'] and old_server['State']['Pid'] == 0 and not old_server['State']['OOMKilled']
    status = json.loads(subprocess.check_output(['docker', 'exec', CLIENT, 'env', 'XDG_RUNTIME_DIR=/tmp/runtime-root',
                                               'python3', '/run/tools/rpcs3ctl.py', 'status']))
    assert status['tracked_pid'] is None and status['processes'] == []
    assert sha(RAM / 'bin/server090') == '46bc3e3877f92a7ff72dd282c83bc238432ce0aa2e2027042d38e0a534150411'
    source_db = RAM / 'prepared-earned107.sqlite'
    assert sha(source_db) == '90801257ea78817b3802d09f5574e76b770dd9fe311972ae3d9437b52995c1e9'
    assert not Path(str(source_db) + '-wal').exists() or Path(str(source_db) + '-wal').stat().st_size == 0
    database = ROOT / 'server/working-goldApproach107.sqlite'
    assert not database.exists()
    shutil.copyfile(source_db, database)
    assert sha(source_db) == '90801257ea78817b3802d09f5574e76b770dd9fe311972ae3d9437b52995c1e9'
    alias = ROOT / 'gold107'
    assert not alias.exists() and not alias.is_symlink()
    alias.symlink_to('input/gold107')
    assert (alias / 'observe_gold107.py').is_file()
    assert sha(database) == '90801257ea78817b3802d09f5574e76b770dd9fe311972ae3d9437b52995c1e9'
    with sqlite3.connect('file:' + str(database) + '?mode=ro', uri=True) as db:
        assert db.execute('SELECT selected_character_id FROM accounts WHERE id=?',
                          ('generated-destination',)).fetchone() == ('generated-destination:titan-light8',)
        assert db.execute('SELECT runtime_key_hex FROM characters WHERE id=?',
                          ('generated-destination:titan-light8',)).fetchone() == ('2000000011f35ec8',)
    spec = json.loads((ROOT / 'runtime-spec087.json').read_text())
    assert spec['client_ip'] == '172.31.203.20' and spec['server_ip'] == '172.31.203.10'
    assert json.loads((ROOT / 'server/bindings.json').read_text()) == spec['local_account_bindings']
    spec['argv'] = [v.replace('/run/server/working-baseline.sqlite', '/run/server/working-goldApproach107.sqlite')
                    for v in spec['argv']]
    spec['leg'] = 'goldApproach'
    spec['policy_value'] = 'baseline'
    spec['binary_sha256'] = sha(RAM / 'bin/server090')
    spec['source_manifest_sha256'] = sha(ROOT / 'source090.json')
    (ROOT / 'runtime-spec107.json').write_text(json.dumps(spec, indent=2) + '\n')
    start = (ROOT / 'start-server087.sh').read_text()
    start = start.replace('/run/bin/server087', '/run/bin/server090')
    start = start.replace('/run/server/working-baseline.sqlite', '/run/server/working-goldApproach107.sqlite')
    start = start.replace('active-traces087', 'active-traces107').replace('active-stdout087', 'active-stdout107')
    (ROOT / 'start-server107.sh').write_text(start)
    start_client = (ROOT / 'start-client087.sh').read_text().replace('stdout087.log', 'stdout090.log')
    (ROOT / 'start-client107.sh').write_text(start_client.replace('stdout090.log', 'stdout107.log'))
    trace = ROOT / 'active-traces107'
    trace.mkdir()
    # Free only the exact stopped predecessor's endpoint on our private network.
    subprocess.run(['docker', 'network', 'disconnect', NETWORK, OLD_SERVER], check=True,
                   stdout=subprocess.DEVNULL)
    argv = ['docker', 'create', '--name', 'd1-dread-policy107-server', '--network', NETWORK,
            '--ip', '172.31.203.10', '--entrypoint', '/bin/bash', '--cap-add', 'NET_ADMIN',
            '-e', 'D1_DREAD_POLICY086_LEG=baseline']
    cert = next(m for m in old_server['Mounts'] if m['Destination'] == '/run/certs')
    assert not cert['RW']
    mount(argv, cert['Source'], '/run/certs', True)
    mount(argv, RAM / 'bin/server090', '/run/bin/server090', True)
    mount(argv, ROOT, '/run')
    mount(argv, RAM / 'tmp', '/tmp')
    mount(argv, trace, '/run/active-traces107')
    argv += [old_server['Image'], '/run/start-server107.sh']
    server = subprocess.check_output(argv, text=True).strip()
    receipt = {'state': 'stopped-only successor staging', 'client': CLIENT, 'server': server,
               'old_server_stopped_endpoint_disconnected': OLD_SERVER,
               'source_manifest_sha256': spec['source_manifest_sha256'],
               'binary_sha256': spec['binary_sha256'], 'runtime_spec_sha256': sha(ROOT / 'runtime-spec107.json'),
               'database_sha256': sha(database), 'persistent_free': shutil.disk_usage(ROOT).free,
               'profile_and_cache_reused_only_after_clean_owned_closure': True,
               'no_native_started': True}
    (ROOT / 'evidence/staged107.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt, indent=2))


if __name__ == '__main__':
    main()
