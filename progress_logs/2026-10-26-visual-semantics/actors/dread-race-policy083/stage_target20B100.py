#!/usr/bin/env python3
"""Stage the coherent cold target20 leg after exact096 native/server closure."""

import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/dread-race-policy083')
RAM = Path('/dev/shm/d1-dread-policy083b-254')
CLIENT = '48824e8b17880dfaddca5a50b6ba3f94130a97fb1ad3878a56070a025e7f382c'
OLD_SERVER = 'be5f791737bb73b7c8e2b2659b293a60cbba52e0abbcdbde2a1310345a77e0cd'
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
    assert sha(RAM / 'bin/server098b') == '5d18de1e418f12ad45718ecf885780d501f1c20f5d3bb90fea652b5fad49d242'
    database = ROOT / 'server/working-target20B100.sqlite'
    assert sha(database) == '90801257ea78817b3802d09f5574e76b770dd9fe311972ae3d9437b52995c1e9'
    with sqlite3.connect('file:' + str(database) + '?mode=ro', uri=True) as db:
        assert db.execute('SELECT selected_character_id FROM accounts WHERE id=?',
                          ('generated-destination',)).fetchone() == ('generated-destination:titan-light8',)
        assert db.execute('SELECT runtime_key_hex FROM characters WHERE id=?',
                          ('generated-destination:titan-light8',)).fetchone() == ('2000000011f35ec8',)
    spec = json.loads((ROOT / 'runtime-spec087.json').read_text())
    assert spec['client_ip'] == '172.31.203.20' and spec['server_ip'] == '172.31.203.10'
    assert json.loads((ROOT / 'server/bindings.json').read_text()) == spec['local_account_bindings']
    spec['argv'] = [v.replace('/run/server/working-baseline.sqlite', '/run/server/working-target20B100.sqlite')
                    for v in spec['argv']]
    spec['leg'] = 'target20B'
    spec['policy_value'] = 'target20'
    spec['binary_sha256'] = sha(RAM / 'bin/server098b')
    spec['source_manifest_sha256'] = sha(ROOT / 'source098b.json')
    (ROOT / 'runtime-spec100.json').write_text(json.dumps(spec, indent=2) + '\n')
    start = (ROOT / 'start-server087.sh').read_text()
    start = start.replace('/run/bin/server087', '/run/bin/server098b')
    start = start.replace('/run/server/working-baseline.sqlite', '/run/server/working-target20B100.sqlite')
    start = start.replace('active-traces087', 'active-traces100').replace('active-stdout087', 'active-stdout100')
    (ROOT / 'start-server100.sh').write_text(start)
    start_client = (ROOT / 'start-client087.sh').read_text().replace('stdout087.log', 'stdout090.log')
    (ROOT / 'start-client100.sh').write_text(start_client.replace('stdout090.log', 'stdout100.log'))
    trace = ROOT / 'active-traces100'
    trace.mkdir()
    # Free only the exact stopped predecessor's endpoint on our private network.
    subprocess.run(['docker', 'network', 'disconnect', NETWORK, OLD_SERVER], check=True,
                   stdout=subprocess.DEVNULL)
    argv = ['docker', 'create', '--name', 'd1-dread-policy100-server', '--network', NETWORK,
            '--ip', '172.31.203.10', '--entrypoint', '/bin/bash', '--cap-add', 'NET_ADMIN',
            '-e', 'D1_DREAD_POLICY086_LEG=target20']
    cert = next(m for m in old_server['Mounts'] if m['Destination'] == '/run/certs')
    assert not cert['RW']
    mount(argv, cert['Source'], '/run/certs', True)
    mount(argv, RAM / 'bin/server098b', '/run/bin/server098b', True)
    mount(argv, ROOT, '/run')
    mount(argv, RAM / 'tmp', '/tmp')
    mount(argv, trace, '/run/active-traces100')
    argv += [old_server['Image'], '/run/start-server100.sh']
    server = subprocess.check_output(argv, text=True).strip()
    receipt = {'state': 'stopped-only successor staging', 'client': CLIENT, 'server': server,
               'old_server_stopped_endpoint_disconnected': OLD_SERVER,
               'source_manifest_sha256': spec['source_manifest_sha256'],
               'binary_sha256': spec['binary_sha256'], 'runtime_spec_sha256': sha(ROOT / 'runtime-spec100.json'),
               'database_sha256': sha(database), 'persistent_free': shutil.disk_usage(ROOT).free,
               'profile_and_cache_reused_only_after_clean_owned_closure': True,
               'no_native_started': True}
    (ROOT / 'evidence/staged100.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt, indent=2))


if __name__ == '__main__':
    main()
