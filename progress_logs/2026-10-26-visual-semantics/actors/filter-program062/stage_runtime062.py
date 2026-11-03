#!/usr/bin/env python3
"""Prepare stopped233 containers from the cleared donor and held RAM clone."""
import hashlib
import json
from pathlib import Path
import re
import shutil
import sqlite3
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/filter-program062')
RAM = Path('/run/user/1000/d1-filter-program062-233')
OUT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/filter-program062/evidence')
DONOR = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/crota-cursor001')
CLIENT = 'd1-actors-filter062-client'
SERVER = 'd1-actors-filter062-server'
BINARY = 'efbac5a1428d9d9ed9a55774ebb66d8e95ae9642d2863ed99d8daeda9887f889'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def bind(argv, source, target, readonly=False):
    assert Path(source).exists(), str(source)
    argv += ['--mount', 'type=bind,src=' + str(source) + ',dst=' + target + (',readonly' if readonly else '')]


def main():
    assert sha(RAM / 'bin/d1-v2-server062') == BINARY
    mount = json.loads(subprocess.check_output(['findmnt', '--json', '-o', 'TARGET,SOURCE,FSTYPE',
                                               '--target', '/mnt/nas/srv']))['filesystems'][0]
    assert (mount['target'], mount['source'], mount['fstype']) == (
        '/mnt/nas/srv', '//nas.nyc.home.as65535.net/srv', 'cifs')
    donor = json.loads(subprocess.check_output(['docker', 'inspect',
        'be1879e02c7e7c6541742c33db6c63ab9da3546bd081bb84558521c806adaeec',
        '95aa271cdf74626ce3c4205bad6f62d1d40e053971060b4738d57d6e1c7baa15']))
    client, server = donor
    assert all(not item['State']['Running'] and item['State']['Pid'] == 0 for item in donor)
    network = client['HostConfig']['NetworkMode']
    assert not subprocess.check_output(['docker', 'ps', '-q', '--filter', 'network=' + network]).strip()
    OUT.mkdir(parents=True, exist_ok=False)
    for name in ('client', 'server/traces062', 'probe062', 'recordings'):
        (OUT / name).mkdir(parents=True)
    for name in ('server', 'pulse'):
        (ROOT / name).mkdir(exist_ok=False)
    (RAM / 'tmp').mkdir()
    for name in ('nvidia_icd.json', 'configure_addresses.py', 'runtime-environment001.json'):
        shutil.copy2(DONOR / name, ROOT / name)
    shutil.copy2(DONOR / 'prepare-client005.sh', ROOT / 'prepare-client062.sh')
    shutil.copytree(DONOR / 'local-tools', ROOT / 'local-tools')
    prepared = ROOT / 'fixture062/actor-volume-inside001.sqlite'
    assert sha(prepared) == 'f9c9a5e4847cce10b30fbebdae3feab767157996abeadf072acb0a148249d1ed'
    working = ROOT / 'server/working062.sqlite'
    shutil.copy2(prepared, working)
    bindings = json.loads((DONOR / 'server/bindings.json').read_text())
    assert set(bindings) == {'172.30.233.20'}
    old_db = sqlite3.connect('file:' + str(DONOR / 'server/server001.sqlite') + '?mode=ro&immutable=1', uri=True)
    display_name, = old_db.execute('SELECT display_name FROM accounts WHERE id=?', (bindings['172.30.233.20'],)).fetchone()
    old_db.close()
    with sqlite3.connect(working) as connection:
        account, selected = connection.execute('SELECT id,selected_character_id FROM accounts').fetchone()
        assert account == 'local-account' and selected == 'titan-light8'
        before = {row[0]: row for row in connection.execute('SELECT * FROM accounts')}
        connection.execute('UPDATE accounts SET display_name=? WHERE id=?', (display_name, account))
        after = {row[0]: row for row in connection.execute('SELECT * FROM accounts')}
        columns = [row[1] for row in connection.execute('PRAGMA table_info(accounts)')]
        changed = [name for name, a, b in zip(columns, before[account], after[account]) if a != b]
        assert set(changed) <= {'display_name'}
        character, = connection.execute('SELECT runtime_key_hex FROM characters WHERE id=?', (selected,)).fetchone()
        assert character == '200000000ef35ec8'
        assert connection.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
    connection.close()
    working.chmod(0o600)
    binding_path = ROOT / 'server/bindings.json'
    binding_path.write_text(json.dumps({'172.30.233.20': account}) + '\n')
    binding_path.chmod(0o600)
    text = (DONOR / 'start-server001.sh').read_text()
    for pattern, replacement in [(r'/run/bin/[^\s\\]+', '/run/bin/d1-v2-server062'),
                                 (r'(?<=-db )[^\s\\]+', '/run/server/working062.sqlite'),
                                 (r'(?<=-trace-dir )[^\s\\]+', '/run/evidence/server/traces062')]:
        text, count = re.subn(pattern, replacement, text)
        assert count == 1
    assert str(DONOR) not in text
    (ROOT / 'start-server062.sh').write_text(text)
    names = {}
    for kind, template, name, address in (
        ('client', client, CLIENT, '172.30.233.20'),
        ('server', server, SERVER, '172.30.233.50'),
    ):
        host = template['HostConfig']
        argv = ['docker', 'create', '--name', name, '--network', network, '--ip', address,
                '--memory', str(host['Memory']), '--shm-size', str(host['ShmSize']), '--entrypoint', '/bin/bash']
        for capability in host['CapAdd'] or []:
            argv += ['--cap-add', capability]
        for option in host['SecurityOpt'] or []:
            argv += ['--security-opt', option]
        environment = dict(item.split('=', 1) for item in template['Config']['Env'])
        environment['PYTHONPATH'] = '/run/tools:/run/observer:/run/local-tools'
        for key, value in environment.items():
            argv += ['-e', key + '=' + value]
        bind(argv, ROOT, '/run')
        bind(argv, OUT, '/run/evidence')
        if kind == 'client':
            argv += ['--gpus', 'all']
            for device in host['Devices'] or []:
                argv += ['--device', device['PathOnHost'] + ':' + device['PathInContainer'] + ':' + device['CgroupPermissions']]
            bind(argv, RAM / 'client', '/run/client')
            bind(argv, RAM / 'cache', '/root/.cache/rpcs3')
            bind(argv, RAM / 'tools', '/run/tools', True)
            bind(argv, ROOT / 'observer', '/run/observer', True)
            bind(argv, RAM / 'tmp', '/tmp')
            replaced = {'/run', '/root/.cache/rpcs3', '/run/tools'}
        else:
            bind(argv, RAM / 'bin/d1-v2-server062', '/run/bin/d1-v2-server062', True)
            bind(argv, OUT / 'probe062', '/run/probe062')
            replaced = {'/run'}
        for mount in template['Mounts']:
            if mount['Destination'] in replaced:
                continue
            assert not mount['RW'], 'unexpected writable donor mount'
            bind(argv, mount['Source'], mount['Destination'], True)
        argv += [template['Image'], '/run/' + ('prepare-client062.sh' if kind == 'client' else 'start-server062.sh')]
        cid = subprocess.check_output(argv, text=True).strip()
        names[kind] = dict(name=name, id=cid)
    assert not (OUT / 'probe062/request.json').exists()
    receipt = dict(status='stopped staging only; no container/native started', root=str(ROOT), ram=str(RAM),
                   evidence=str(OUT), namespace=233, network=network, containers=names,
                   profile='healthy native67 clone; LLVM/LLVM', binary_sha256=BINARY,
                   fixture_before_identity_sha256=sha(prepared), working_DB_sha256=sha(working),
                   identity_only_account_columns=changed, local_binding='owned233 client→existing local account',
                   character=character, persistent_free=shutil.disk_usage(ROOT).free,
                   no_field_request=True, donor_preserved=True)
    (ROOT / 'evidence/staging062.json').write_text(json.dumps(receipt, indent=2) + '\n')
    (OUT / 'staging062.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt, indent=2))


if __name__ == '__main__':
    main()
