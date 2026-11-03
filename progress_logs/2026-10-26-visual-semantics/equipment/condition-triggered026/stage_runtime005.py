"""Create an isolated normal-server menu trial from the explicitly released row3."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/condition-triggered026')
LIVE = Path('/run/user/1000/d1-condition-triggered026-234')
OLD = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/squad-objective-assignment002')
NETWORK = 'd1-visual-semantics-environment-reset234'
CLIENT = 'd1-equipment-condition-triggered026-client'
SERVER = 'd1-equipment-condition-triggered026-server'
SERVER_SHA = '148fecb3dd56e0682a411a68a1053f2df002c434453d7d19a1adced9e214859d'
DB_SHA = 'ae5b16fa908caea57695c530b60f6818629dc4e146c5684a98c547cc0e8a454a'


def run(argv):
    return subprocess.check_output(argv, text=True)


def sha(path):
    with Path(path).open('rb') as stream:
        return hashlib.file_digest(stream, 'sha256').hexdigest()


def main():
    assert not (ROOT / 'staging005.json').exists()
    assert not (LIVE / 'client').exists()
    assert shutil.disk_usage(ROOT).free >= 1610612736
    assert sha(LIVE / 'bin/server026') == SERVER_SHA
    assert sha(ROOT / 'input/prepared.sqlite') == DB_SHA
    rows = json.loads(run(['docker', 'inspect', 'd1-actor-squad-assignment007-client',
                           'd1-actor-squad-assignment006-server']))
    assert all(not row['State']['Running'] and row['State']['Pid'] == 0 for row in rows)
    assert not json.loads(run(['docker', 'network', 'inspect', NETWORK]))[0]['Containers']
    for directory in ['server', 'evidence/setup', 'evidence/client', 'evidence/server/traces']:
        (ROOT / directory).mkdir(parents=True, exist_ok=True)
    profile = LIVE / 'client/rpcs3'
    shutil.copytree(OLD / 'client/rpcs3', profile, symlinks=True,
                    ignore=shutil.ignore_patterns('cache', 'dev_flash', 'dev_hdd0', 'dev_hdd1',
                                                 'RPCS3.log*', 'RPCS3.buf', 'TTY.log*'))
    for name in ['rpcn.yml', 'config.yml', 'uuid']:
        assert sha(profile / name) == sha(OLD / 'client/rpcs3' / name)
    for name in ['nvidia_icd.json', 'configure_addresses.py', 'runtime-environment006.json']:
        shutil.copyfile(OLD / name, LIVE / name)
    # Normal local binding is account-by-client-IP, exactly as earned235/121.
    donor = sqlite3.connect((OLD / 'server/server029.sqlite').as_uri() + '?mode=ro', uri=True)
    binding = json.loads((OLD / 'server/bindings.json').read_text())
    online_name = donor.execute('SELECT display_name FROM accounts WHERE id=?',
                                (binding['172.30.234.20'],)).fetchone()[0]
    donor.close()
    original = sqlite3.connect((ROOT / 'input/prepared.sqlite').as_uri() + '?mode=ro', uri=True)
    working = sqlite3.connect(ROOT / 'server/fixture.sqlite')
    try:
        original.backup(working)
        assert working.execute('SELECT level,light FROM characters WHERE id=?',
                               ('titan-light8',)).fetchone() == (20, 1)
        working.execute('UPDATE accounts SET display_name=? WHERE id=?', (online_name, 'local-account'))
        working.commit()
        assert working.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
        assert not working.execute('PRAGMA foreign_key_check').fetchall()
        tables = original.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'")
        for table, in tables:
            columns = [row[1] for row in original.execute('PRAGMA table_info("' + table + '")')]
            columns = [column for column in columns if table != 'accounts' or column != 'display_name']
            sql = 'SELECT ' + ','.join('"' + col + '"' for col in columns) + ' FROM "' + table + '"'
            assert sorted(original.execute(sql).fetchall(), key=repr) == sorted(working.execute(sql).fetchall(), key=repr), table
    finally:
        working.close()
        original.close()
    (ROOT / 'server/bindings.json').write_text(json.dumps({'172.30.234.20': 'local-account'}) + '\n')
    os.chmod(ROOT / 'server/bindings.json', 0o600)
    prepare = (OLD / 'prepare-client006.sh').read_text().replace('006', '026')
    (LIVE / 'prepare-client026.sh').write_text(prepare)
    start = (OLD / 'start-client006.sh').read_text().replace('stdout006.log', 'stdout026.log')
    (LIVE / 'start-client026.sh').write_text(start)
    serve = '''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.234.11 172.30.234.12
exec /run/bin/server026 serve -insecure-local-auth -seed none -db /run/server/fixture.sqlite \\
 -local-account-bindings /run/server/bindings.json -changelog-git-dir '' \\
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \\
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \\
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -metrics '' >/run/evidence/server/stdout026.log 2>&1
'''
    (LIVE / 'start-server026.sh').write_text(serve)
    cache = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/f4-immediate001/client/rpcs3/dev_hdd1')
    cache_manifest = [{'path': str(path.relative_to(cache)), 'bytes': path.stat().st_size,
                       'sha256': sha(path)} for path in sorted(cache.rglob('*')) if path.is_file()]
    (ROOT / 'cache-before005.json').write_text(json.dumps(cache_manifest, indent=2) + '\n')
    created = []
    for old, name, ip, command in zip(rows, [CLIENT, SERVER],
                                      ['172.30.234.20', '172.30.234.10'],
                                      ['/run/prepare-client026.sh', '/run/start-server026.sh']):
        h = old['HostConfig']
        args = ['docker', 'create', '--name', name, '--network', NETWORK, '--ip', ip,
                '--label', 'd1.visual.owner=equipment-condition-triggered026',
                '--label', 'd1.visual.root=' + str(ROOT), '--shm-size', str(h['ShmSize'])]
        for cap in h.get('CapAdd') or []:
            args += ['--cap-add', cap]
        for option in h.get('SecurityOpt') or []:
            args += ['--security-opt', option]
        for env in old['Config']['Env']:
            args += ['--env', env]
        if name == CLIENT:
            assert h['DeviceRequests']
            args += ['--gpus', 'all', '--cpus', '8']
            for device in h.get('Devices') or []:
                args += ['--device', device['PathOnHost'] + ':' + device['PathInContainer'] + ':' + device['CgroupPermissions']]
        destinations = set()
        for mount in old['Mounts']:
            source = mount['Source']
            if source == str(OLD):
                source = str(LIVE)
            elif source == str(OLD / 'evidence'):
                source = str(ROOT / 'evidence')
            elif source == str(OLD / 'server'):
                source = str(ROOT / 'server')
            elif source.startswith(str(OLD) + '/'):
                assert source == str(OLD / 'tools'), source
            spec = 'type=bind,src=' + source + ',dst=' + mount['Destination']
            if not mount['RW']:
                spec += ',readonly'
            args += ['--mount', spec]
            destinations.add(mount['Destination'])
        assert '/run/evidence' in destinations
        if name == SERVER:
            assert '/run/server' in destinations
        args += ['--entrypoint', '/bin/bash', old['Image'], command]
        cid = run(args).strip()
        new = json.loads(run(['docker', 'inspect', cid]))[0]
        assert not new['State']['Running'] and new['State']['Pid'] == 0
        if name == CLIENT:
            assert new['HostConfig']['DeviceRequests'] == h['DeviceRequests']
        created.append({'name': name, 'id': cid, 'image': new['Image'], 'ip': ip})
    wrapper = (OLD / 'guest006.py').read_text().replace(str(OLD), str(ROOT)).replace(
        'd1-actor-squad-assignment007-client', CLIENT).replace(
        "ROOT / \"runtime-environment006.json\"", "Path(" + repr(str(LIVE / 'runtime-environment006.json')) + ")")
    (ROOT / 'guest026.py').write_text(wrapper)
    result = {'id': 'condition-triggered026-staged005', 'containers': created,
              'persistent_ROOT': str(ROOT), 'tmpfs_disposable': str(LIVE),
              'server_sha256': sha(LIVE / 'bin/server026'),
              'input_DB_sha256': sha(ROOT / 'input/prepared.sqlite'),
              'working_DB_sha256': sha(ROOT / 'server/fixture.sqlite'),
              'only_auth_display_alignment_other_DB_cells_held': True,
              'bootstrap_cache_files': len(cache_manifest),
              'bootstrap_cache_bytes': sum(row['bytes'] for row in cache_manifest),
              'cache_before_sha256': sha(ROOT / 'cache-before005.json'),
              'profile_bytes': sum(p.stat().st_size for p in profile.rglob('*') if p.is_file() and not p.is_symlink()),
              'disk_free_after': shutil.disk_usage(ROOT).free,
              'state': 'created_PID0_no_native_started'}
    assert result['disk_free_after'] >= 1610612736
    (ROOT / 'staging005.json').write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(result))


if __name__ == '__main__':
    main()
