"""Stage only the released254 recipe, independent clone and preserved own DB."""
import hashlib
import json
from pathlib import Path
import re
import shutil
import sqlite3
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/route-parameter066')
RAM = Path('/run/user/1000/d1-route-parameter066-254')
DONOR = ROOT.parent / 'squad-placement-view006'
CLIENT = 'd1-route066-client'
SERVER = 'd1-route066-server'
BINARY = '806aa0ff8991805d45672120a31db1530be2ab9dcd1cea61580d4127e1420f4e'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def bind(argv, source, target, readonly=False):
    assert Path(source).exists(), str(source)
    argv += ['--mount', 'type=bind,src=' + str(source) + ',dst=' + target + (',readonly' if readonly else '')]


def main():
    assert sha(RAM / 'bin/server066') == BINARY
    assert shutil.disk_usage(ROOT).free >= 1536 * 1024 ** 2
    client, server = json.loads(subprocess.check_output(['docker', 'inspect',
        '7a9d47d42f687974ab2d35806472cb4ac5d8571878b36c60643f48f1b96f8eae',
        '7b4c6efb71afa28e9ff04fd395ce4a835df0187fe601b8c55cd8abbb8dfadade']))
    assert all(not x['State']['Running'] and x['State']['Pid'] == 0 for x in (client, server))
    network = client['HostConfig']['NetworkMode']
    assert not subprocess.check_output(['docker', 'ps', '-q', '--filter', 'network=' + network]).strip()
    for name in ('evidence/client', 'evidence/probe066', 'pulse', 'shots'):
        (ROOT / name).mkdir(parents=True, exist_ok=True)
    for name in ('observations', 'traces', 'observers', 'tmp'):
        (RAM / name).mkdir(exist_ok=True)
    for name in ('nvidia_icd.json', 'configure_addresses.py', 'runtime-env.json'):
        shutil.copy2(DONOR / name, ROOT / name)
    source = ROOT / 'server/source-closed062.sqlite'
    working = ROOT / 'server/working066.sqlite'
    assert not working.exists()
    shutil.copy2(source, working)
    # The existing row4 account-name binding is the sole identity alignment.
    binding = json.loads((DONOR / 'server/account-bindings.json').read_text())
    old = sqlite3.connect('file:' + str(DONOR / 'server/fixture.sqlite') + '?mode=ro&immutable=1', uri=True)
    display, = old.execute('SELECT display_name FROM accounts WHERE id=?', (binding['172.30.254.20'],)).fetchone()
    old.close()
    with sqlite3.connect(working) as connection:
        account, selected = connection.execute('SELECT id,selected_character_id FROM accounts').fetchone()
        tables = [r[0] for r in connection.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%' ORDER BY name")]
        before = {t: connection.execute('SELECT * FROM "' + t + '"').fetchall() for t in tables}
        columns = [r[1] for r in connection.execute('PRAGMA table_info(accounts)')]
        connection.execute('UPDATE accounts SET display_name=? WHERE id=?', (display, account))
        after = {t: connection.execute('SELECT * FROM "' + t + '"').fetchall() for t in tables}
        assert all(before[t] == after[t] for t in tables if t != 'accounts')
        changed = [k for k, a, b in zip(columns, before['accounts'][0], after['accounts'][0]) if a != b]
        assert set(changed) <= {'display_name'}
        character, = connection.execute('SELECT runtime_key_hex FROM characters WHERE id=?', (selected,)).fetchone()
        assert character == '200000000ef35ec8'
        assert connection.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
    connection.close()
    working.chmod(0o600)
    p = ROOT / 'server/account-bindings.json'
    p.write_text(json.dumps({'172.30.254.20': account}) + '\n')
    p.chmod(0o600)
    start = (DONOR / 'start-server107.sh').read_text()
    start = start.replace('/run/bin/server075', '/run/bin/server066').replace('/run/server/fixture.sqlite', '/run/server/working066.sqlite')
    (ROOT / 'start-server066.sh').write_text(start)
    prepare = (DONOR / 'prepare-client.sh').read_text().replace('030', '066')
    (ROOT / 'prepare-client066.sh').write_text(prepare)
    containers = {}
    for kind, donor, name, address in [('client', client, CLIENT, '172.30.254.20'),
                                       ('server', server, SERVER, '172.30.254.10')]:
        host = donor['HostConfig']
        argv = ['docker', 'create', '--name', name, '--network', network, '--ip', address, '--entrypoint', '/bin/bash']
        if kind == 'client':
            argv += ['--gpus', 'all', '--runtime', host['Runtime'], '--memory', '12g', '--shm-size', '2g', '--cap-add', 'SYS_PTRACE']
            for value in host.get('SecurityOpt') or []:
                argv += ['--security-opt', value]
            for device in host.get('Devices') or []:
                argv += ['--device', device['PathOnHost'] + ':' + device['PathInContainer'] + ':' + device['CgroupPermissions']]
            for value in donor['Config']['Env']:
                argv += ['-e', value]
            bind(argv, RAM / 'client', '/run/client')
            bind(argv, RAM / 'cache/client', '/run/client/rpcs3/cache')
            bind(argv, RAM / 'cache/xdg', '/root/.cache/rpcs3')
            bind(argv, RAM / 'cache/nvidia', '/root/.cache/nvidia')
            bind(argv, RAM / 'observations', '/run/observations')
            bind(argv, RAM / 'tools', '/run/tools', True)
            bind(argv, ROOT / 'observer', '/run/observers', True)
            replaced = {'/run', '/run/client', '/run/client/rpcs3/cache', '/root/.cache/rpcs3',
                        '/root/.cache/nvidia', '/run/observations', '/run/evidence/server/traces',
                        '/run/tools', '/run/tools/rpcs3_memory.py', '/run/observers'}
            for mount in donor['Mounts']:
                if mount['Destination'] in replaced:
                    continue
                assert not mount['RW'], mount['Destination']
                bind(argv, mount['Source'], mount['Destination'], True)
        else:
            argv += ['--cap-add', 'NET_ADMIN']
            certificates = next(m['Source'] for m in donor['Mounts'] if m['Destination'] == '/run/certs')
            bind(argv, certificates, '/run/certs', True)
            bind(argv, RAM / 'bin/server066', '/run/bin/server066', True)
            bind(argv, ROOT / 'evidence/probe066', '/run/probe066')
        bind(argv, ROOT, '/run')
        bind(argv, RAM / 'traces', '/run/evidence/server/traces')
        bind(argv, RAM / 'tmp', '/tmp')
        argv += [donor['Image'], '/run/' + ('prepare-client066.sh' if kind == 'client' else 'start-server066.sh')]
        containers[kind] = subprocess.check_output(argv, text=True).strip()
    actual = json.loads(subprocess.check_output(['docker', 'inspect', containers['client']]))[0]
    assert actual['HostConfig']['DeviceRequests'] == client['HostConfig']['DeviceRequests']
    assert not (ROOT / 'evidence/probe066/request.json').exists()
    receipt = dict(status='stopped staging only', containers=containers, root=str(ROOT), ram=str(RAM),
                   network=network, namespace=254, RPCN_row=4, character=character,
                   source_DB_sha256=sha(source), working_DB_sha256=sha(working),
                   changed_DB_columns=changed, all_other_DB_tables_held=True, binary_sha256=BINARY,
                   image=actual['Image'], persistent_free=shutil.disk_usage(ROOT).free,
                   private_fixture='command-free existing pilot/parent; quiet normal vent/control; no earned progress claim',
                   no_native_started=True, no_request=True)
    (ROOT / 'evidence/staging066.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt, indent=2))


if __name__ == '__main__':
    main()
