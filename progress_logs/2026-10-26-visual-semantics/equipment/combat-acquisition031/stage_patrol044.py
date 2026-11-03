#!/usr/bin/env python3
"""Resume the owned, stopped031 lineage with the verified43-only Patrol DB."""
from contextlib import closing
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/combat-acquisition031')
NETWORK = 'd1-infrastructure-boolean063'
IMAGE = 'sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'


def run(*args):
    return subprocess.check_output(args, text=True).strip()


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    client, server = json.loads(run('docker', 'inspect', 'd1-equipment-combat031-client', 'd1-equipment-combat031-server'))
    assert all(not row['State']['Running'] and row['State']['Pid'] == 0 for row in (client, server))
    assert client['Image'] == server['Image'] == IMAGE
    assert json.loads(run('docker', 'network', 'inspect', NETWORK))[0]['Containers'] == {}
    assert sha(ROOT / 'bin/server031') == '4c09090584a74b260681bb5fb4d972dadce58c6ded498850674af34753e5cae0'
    target = ROOT / 'server-patrol041'
    source = target / 'input033.sqlite'
    assert sha(source) == '615389a318d3bf657d80e6441a4f9a717d102a50bfbefb46ff3761fd61a4a633'
    assert not (ROOT / 'staging044.json').exists()
    running = run('docker', 'ps', '-q').splitlines()
    for cid in running:
        row = json.loads(run('docker', 'inspect', cid))[0]
        assert not any(m['RW'] and m['Source'].startswith(str(ROOT / 'client')) for m in row['Mounts'])
    preserved = ROOT / 'evidence/pre-patrol041'
    preserved.mkdir(exist_ok=True)
    assert not list(preserved.iterdir())
    log_pins = []
    for path in (ROOT / 'client/client/rpcs3').glob('RPCS3.log*'):
        copy = preserved / path.name
        raw = subprocess.check_output(['sudo', '-n', 'cat', str(path)])
        copy.write_bytes(raw)
        assert sha(copy) == hashlib.sha256(raw).hexdigest()
        log_pins.append({'source': str(path), 'preserved': str(copy), 'bytes': copy.stat().st_size, 'sha256': sha(copy)})
    for name in ('configure_addresses.py', 'rpcn-public.pem'):
        shutil.copy2(ROOT / 'server' / name, target / name)
    working = target / 'working.sqlite'
    assert not working.exists()
    with closing(sqlite3.connect(source.as_uri() + '?mode=ro', uri=True)) as src:
        with closing(sqlite3.connect(str(working))) as dest:
            src.backup(dest)
    with closing(sqlite3.connect(working.as_uri() + '?mode=ro', uri=True)) as db:
        assert db.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
        assert db.execute('PRAGMA foreign_key_check').fetchall() == []
        c = db.execute('SELECT runtime_key_hex,level,light,progression_json FROM characters WHERE id=? AND account_id=?', ('titan-light8', 'local-account')).fetchone()
        assert tuple(c[:3]) == ('200000000ef35ec8', 20, 1)
        progression = json.loads(c[3])
        assert progression['unlock_flags']['43'] == 7 and progression['native_values'][84] == 0
        assert not db.execute('SELECT * FROM items WHERE character_id=? AND raw_bap_kind BETWEEN 39104 AND 39108', ('titan-light8',)).fetchall()
        assert not db.execute('SELECT * FROM quest_acquisitions WHERE character_id=? AND quest_hash=?', ('titan-light8', 2045461165)).fetchall()
    body = (ROOT / 'server/start010.sh').read_text().replace('traces010', 'traces041').replace('stdout010', 'stdout041')
    (target / 'start041.sh').write_text(body)
    (ROOT / 'client/start041.sh').write_text((ROOT / 'client/start010.sh').read_text().replace('stdout010', 'stdout041'))
    (ROOT / 'client/prepare041.sh').write_text((ROOT / 'client/prepare010.sh').read_text().replace('xvfb.log', 'xvfb041.log').replace('wm.log', 'wm041.log'))
    for path in [target / 'start041.sh', ROOT / 'client/start041.sh', ROOT / 'client/prepare041.sh']:
        path.chmod(0o700)
    args = ['docker', 'create', '--name', 'd1-equipment-patrol041-server', '--network', NETWORK, '--ip', '172.31.163.10', '--cap-add', 'NET_ADMIN', '--entrypoint', '/bin/bash']
    for mount in server['Mounts']:
        origin = str(target) if mount['Destination'] == '/run' else mount['Source']
        args += ['-v', f'{origin}:{mount["Destination"]}' + ('' if mount['RW'] else ':ro')]
    server_id = run(*args, IMAGE, '/run/start041.sh')
    args = ['docker', 'create', '--name', 'd1-equipment-patrol041-client', '--network', NETWORK, '--ip', '172.31.163.20', '--gpus', 'all', '--memory', '10g', '--shm-size', '2g', '--cap-add', 'SYS_PTRACE', '--security-opt', 'seccomp=unconfined', '--entrypoint', '/bin/bash']
    for device in client['HostConfig']['Devices']:
        args += ['--device', device['PathOnHost']]
    for value in client['Config']['Env']:
        args += ['-e', value]
    for mount in client['Mounts']:
        args += ['-v', f'{mount["Source"]}:{mount["Destination"]}' + ('' if mount['RW'] else ':ro')]
    client_id = run(*args, IMAGE, '/run/prepare041.sh')
    result = {'id': 'combat031-patrol-staging041', 'client_id': client_id, 'server_id': server_id,
              'created_PID0': True, 'source_DB_sha256': sha(source), 'working_DB_sha256': sha(working),
              'pure071_binary_sha256': sha(ROOT / 'bin/server031'), 'profile_cache_reused_serially': str(ROOT / 'client'),
              'no079_state_or_private_hook': True, 'old031_logs_preserved': log_pins,
              'source84': 0, 'AgainstHive_absent': True, 'synthetic_access': {'source43_raw_API_override': 7, 'projected_native': 3}}
    path = ROOT / 'staging044.json'
    path.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(result))


if __name__ == '__main__':
    main()
