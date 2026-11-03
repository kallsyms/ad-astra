#!/usr/bin/env python3
"""Stage the finite one-kill trial from stopped row1 donors and pure071."""
from contextlib import closing
import hashlib
import json
from pathlib import Path
import re
import shutil
import sqlite3
import subprocess


BASE = Path('/home/nickgregory/d1-visual-semantics-20261026')
ROOT = BASE / 'equipment/combat-acquisition031'
DONOR = BASE / 'equipment/activity-completed028'
WARM = BASE / 'infrastructure/boolean-interaction076/subject'
NETWORK = 'd1-infrastructure-boolean063'
IMAGE = 'sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run(*args):
    return subprocess.check_output(args, text=True).strip()


def write_script(path, body):
    path.write_text(body)
    path.chmod(0o700)


def table_digests(db):
    db.row_factory = sqlite3.Row
    result = {}
    for name, in db.execute("SELECT name FROM sqlite_master WHERE type='table' ORDER BY name"):
        rows = [dict(row) for row in db.execute('SELECT * FROM "' + name + '"')]
        rows.sort(key=lambda row: json.dumps(row, sort_keys=True))
        result[name] = hashlib.sha256(json.dumps(rows, sort_keys=True, separators=(',', ':')).encode()).hexdigest()
    return result


def main():
    client, server = json.loads(run('docker', 'inspect', 'd1-equipment-activity028-client', 'd1-equipment-activity028-server'))
    warm = json.loads(run('docker', 'inspect', 'cb8aa38dc47a0722973def18b01f0134529d9d2e8f36680d46b522f3b05a257c'))[0]
    assert all(not row['State']['Running'] and row['State']['Pid'] == 0 for row in (client, server, warm))
    assert client['Image'] == warm['Image'] == IMAGE
    assert json.loads(run('docker', 'network', 'inspect', NETWORK))[0]['Containers'] == {}
    assert not (ROOT / 'staging010.json').exists()
    profile = ROOT / 'client/client/rpcs3'
    copied = 0
    for source in (DONOR / 'client/client/rpcs3').rglob('*'):
        relative = source.relative_to(DONOR / 'client/client/rpcs3')
        if source.is_symlink() or not source.is_file() or source.name.startswith('RPCS3.log') or source.suffix == '.log':
            continue
        if relative.parts[0] in {'cache', 'dev_flash'} or relative.parts[:2] == ('dev_hdd0', 'game'):
            continue
        target = profile / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source, target)
        copied += target.stat().st_size
    for source, target in [(WARM / 'client/rpcs3/cache', profile / 'cache'), (WARM / 'cache', ROOT / 'client/cache')]:
        shutil.copytree(source, target)
    shutil.copytree(DONOR / 'client/tools', ROOT / 'client/tools', ignore=shutil.ignore_patterns('__pycache__', '*.pyc'))
    shutil.copy2(DONOR / 'client/nvidia_icd.json', ROOT / 'client/nvidia_icd.json')
    shutil.copy2(DONOR / 'server/configure_addresses.py', ROOT / 'server/configure_addresses.py')
    shutil.copy2(DONOR / 'server/rpcn-public.pem', ROOT / 'server/rpcn-public.pem')
    assert sha(ROOT / 'server/rpcn-public.pem') == '8074f65193b49264dbb19bfa910468ccbc821a7480a13449d447ce57e1705cf5'
    binary = BASE / 'infrastructure/boolean-interaction063/server/server071'
    assert sha(binary) == '4c09090584a74b260681bb5fb4d972dadce58c6ded498850674af34753e5cae0'
    shutil.copy2(binary, ROOT / 'bin/server031')
    (ROOT / 'bin/server031').chmod(0o700)
    assert sha(ROOT / 'bin/server031') == sha(binary)
    original = ROOT / 'server/runtime-ready008.sqlite'
    assert sha(original) == '4aebefd730dc68fd115ccbb31944eb38ad5013232ede258f2f98d601dd62cdf7'
    working = ROOT / 'server/working.sqlite'
    assert not working.exists()
    with closing(sqlite3.connect(original.as_uri() + '?mode=ro', uri=True)) as src:
        with closing(sqlite3.connect(str(working))) as dest:
            src.backup(dest)
    with closing(sqlite3.connect((DONOR / 'server/final-closed073.sqlite').as_uri() + '?mode=ro', uri=True)) as source:
        identity = source.execute('SELECT issuer,user_id FROM rpcn_identities WHERE account_id=?', ('generated-destination',)).fetchall()
    assert len(identity) == 1
    fingerprint = hashlib.sha256(json.dumps(identity[0]).encode()).hexdigest()
    assert fingerprint == 'd2820a0b3d4ce3386d8503762c2bbf4d479f387a5f41b5bd21eb246c1b01983b'
    name = re.search(r'^\s*NPID:\s*(.*?)\s*$', (profile / 'rpcn.yml').read_text(), re.M).group(1).strip("\"'")
    with closing(sqlite3.connect(str(working))) as db:
        before = table_digests(db)
        assert not db.execute('SELECT * FROM rpcn_identities WHERE issuer=? AND (account_id=? OR user_id=?)',
                              (identity[0][0], 'local-account', identity[0][1])).fetchall()
        db.execute('INSERT INTO rpcn_identities(issuer,user_id,account_id) VALUES(?,?,?)', (*identity[0], 'local-account'))
        db.execute('UPDATE accounts SET display_name=? WHERE id=?', (name, 'local-account'))
        db.commit()
        after = table_digests(db)
        assert [key for key in before if before[key] != after[key]] == ['accounts', 'rpcn_identities']
        c = db.execute('SELECT runtime_key_hex,level,light,progression_json FROM characters WHERE id=? AND account_id=?',
                       ('titan-light8', 'local-account')).fetchone()
        assert tuple(c[:3]) == ('200000000ef35ec8', 20, 1) and json.loads(c[3])['native_values'][84] == 0
        assert not db.execute('SELECT * FROM items WHERE character_id=? AND raw_bap_kind BETWEEN 39104 AND 39108', ('titan-light8',)).fetchall()
        assert not db.execute('SELECT * FROM quest_acquisitions WHERE character_id=? AND quest_hash=?', ('titan-light8', 2045461165)).fetchall()
        assert db.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
        assert db.execute('PRAGMA foreign_key_check').fetchall() == []
    working.chmod(0o600)
    write_script(ROOT / 'client/prepare010.sh', (DONOR / 'client/prepare009.sh').read_text())
    write_script(ROOT / 'client/start010.sh', (DONOR / 'client/start052.sh').read_text().replace('stdout052.log', 'stdout010.log'))
    body = (DONOR / 'server/start038.sh').read_text()
    body = '\n'.join(line for line in body.splitlines() if not line.startswith('export D1_EARNED_GATE_LORD_EXIT=')) + '\n'
    body = body.replace('/run/bin/server028', '/run/bin/server031').replace('traces038', 'traces010').replace('stdout038', 'stdout010')
    assert '-insecure-local-auth' not in body and '-local-account-bindings' not in body and 'D1_EARNED_GATE_LORD_EXIT' not in body
    assert '-rpcn-public-key /run/rpcn-public.pem' in body
    write_script(ROOT / 'server/start010.sh', body)
    server_args = ['docker', 'create', '--name', 'd1-equipment-combat031-server', '--network', NETWORK,
                   '--ip', '172.31.163.10', '--cap-add', 'NET_ADMIN', '--entrypoint', '/bin/bash',
                   '-v', f'{ROOT / "server"}:/run', '-v', f'{ROOT / "bin"}:/run/bin:ro', '-v', f'{ROOT / "evidence"}:/run/evidence']
    for mount in server['Mounts']:
        if mount['Destination'] == '/run/certs':
            server_args += ['-v', f'{mount["Source"]}:/run/certs:ro']
    server_args += [IMAGE, '/run/start010.sh']
    client_args = ['docker', 'create', '--name', 'd1-equipment-combat031-client', '--network', NETWORK,
                   '--ip', '172.31.163.20', '--gpus', 'all', '--memory', '10g', '--shm-size', '2g',
                   '--cap-add', 'SYS_PTRACE', '--security-opt', 'seccomp=unconfined', '--entrypoint', '/bin/bash']
    for device in client['HostConfig']['Devices']:
        client_args += ['--device', device['PathOnHost']]
    for value in client['Config']['Env']:
        if not value.startswith('XDG_RUNTIME_DIR='):
            client_args += ['-e', value]
    client_args += ['-e', 'XDG_RUNTIME_DIR=/tmp/runtime-root', '-v', f'{ROOT / "client"}:/run',
                    '-v', f'{ROOT / "client/cache"}:/root/.cache/rpcs3']
    for mount in client['Mounts']:
        if mount['Destination'] in {'/run/rpcs3', '/run/client/rpcs3/dev_flash', '/run/client/rpcs3/dev_hdd0/game/NPUB31202',
                                    '/run/client/rpcs3/dev_hdd0/home/00000001/exdata'}:
            client_args += ['-v', f'{mount["Source"]}:{mount["Destination"]}:ro']
    client_args += [IMAGE, '/run/prepare010.sh']
    server_id, client_id = run(*server_args), run(*client_args)
    result = {'id': 'combat-acquisition031-staging010', 'status': 'created_PID0_no_native', 'root': str(ROOT),
              'server_id': server_id, 'client_id': client_id, 'image': IMAGE, 'network': NETWORK,
              'profile_source': str(DONOR / 'client/client/rpcs3'), 'compiled_cache_source': str(WARM),
              'profile_metadata_and_package_bytes_copied': copied, 'all_donor_originals_preserved': True,
              'binary_sha256': sha(ROOT / 'bin/server031'), 'runtime_DB_sha256': sha(working),
              'strict_verified_provider_tuple_sha256': fingerprint, 'identity_changed_tables': ['accounts', 'rpcn_identities'],
              'identity_table_digests_before': before, 'identity_table_digests_after': after,
              'against_hive_clean_before_real_kill': True, 'level_Light': [20, 1], 'source84': 0,
              'original_runtime_keys': ['4000000007bad13f', '200000000ef35ec8'],
              'private_serving_flags_or_hooks': False}
    path = ROOT / 'staging010.json'
    path.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({key: result[key] for key in ('root', 'client_id', 'server_id', 'runtime_DB_sha256', 'binary_sha256')}))


if __name__ == '__main__':
    main()
