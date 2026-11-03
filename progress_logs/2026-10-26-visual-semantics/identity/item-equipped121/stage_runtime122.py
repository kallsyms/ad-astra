#!/usr/bin/env python3
"""Clone the explicitly released actor recipe for the one-action Equip trial."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import sqlite3
import stat
import subprocess


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/identity/item-equipped121')
ACTOR = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/malok-phase002')
CLIENT = 'd1-identity-item-equipped121-client'
SERVER = 'd1-identity-item-equipped121-server'
SOURCE_IDS = (
    '9e84ab36b95e275cf10b47e872f06bbb96f034c680ca04e1726b0c42b4fda16c',
    'f13c594e3a87c5884a5ef6186ac1f1555eafec95f89a495f6d63bf81fb8fb0d3',
)
DB_SHA = '4ff599cc89ec02bce2368c830305fd29a8c39a8c4b7fd87e19f62a549dfd467a'
SERVER_SHA = 'a2368af0c9b5839ccb623a119e41ce1b21f0bec82b938036497f4a67d92e2130'


def sha(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def inspect(container):
    return json.loads(subprocess.check_output(['docker', 'inspect', container]))[0]


def main():
    receipt = ROOT / 'runtime-staged122.json'
    if receipt.exists():
        raise FileExistsError(receipt)
    source = [inspect(cid) for cid in SOURCE_IDS]
    assert all(not row['State']['Running'] and row['State']['Pid'] == 0 for row in source)
    assert all(row['HostConfig']['NetworkMode'] == 'd1-visual-semantics-saber-phase005' for row in source)
    network = json.loads(subprocess.check_output([
        'docker', 'network', 'inspect', 'd1-visual-semantics-saber-phase005']))[0]
    assert not network.get('Containers'), 'released namespace has a live endpoint'
    assert sha(ROOT / 'private/earned235-final.sqlite') == DB_SHA
    assert sha(ROOT / 'bin/server121') == SERVER_SHA
    assert shutil.disk_usage(ROOT).free > 2_000_000_000

    for directory in ['client', 'server', 'cache', 'tools', 'local-tools',
                      'evidence/client001', 'evidence/server001/traces', 'evidence/setup001']:
        (ROOT / directory).mkdir(parents=True, exist_ok=True)
    shutil.copytree(ACTOR / 'client/rpcs3', ROOT / 'client/rpcs3', symlinks=True)
    shutil.copytree(ACTOR / 'cache', ROOT / 'cache', dirs_exist_ok=True, symlinks=True)
    shutil.copytree(ACTOR / 'tools', ROOT / 'tools', dirs_exist_ok=True, symlinks=True)
    for name in ['nvidia_icd.json', 'configure_addresses.py', 'runtime-environment001.json']:
        shutil.copyfile(ACTOR / name, ROOT / name)
    wrapper = (ACTOR / 'local-tools/guest_command001.py').read_text()
    wrapper = wrapper.replace(str(ACTOR), str(ROOT)).replace(
        'd1-visual-semantics-malok-phase002-client', CLIENT)
    (ROOT / 'local-tools/guest_command122.py').write_text(wrapper)
    prepare = (ACTOR / 'prepare-client005.sh').read_text()
    (ROOT / 'prepare-client121.sh').write_text(prepare)

    # The earned receipt and keys remain intact; only the disposable account's
    # display name is aligned to the explicitly released healthy RPCN profile.
    bindings = json.loads((ACTOR / 'server/bindings.json').read_text())
    actor_db = sqlite3.connect('file:' + str(ACTOR / 'server/server001.sqlite') + '?mode=ro', uri=True)
    actor_name = actor_db.execute('SELECT display_name FROM accounts WHERE id=?',
                                 (bindings['172.30.233.20'],)).fetchone()[0]
    actor_db.close()
    original = sqlite3.connect('file:' + str(ROOT / 'private/earned235-final.sqlite') + '?mode=ro&immutable=1', uri=True)
    working = sqlite3.connect(ROOT / 'server/server121.sqlite')
    original.backup(working)
    old_name = working.execute('SELECT display_name FROM accounts WHERE id=?', ('local-account',)).fetchone()[0]
    working.execute('UPDATE accounts SET display_name=? WHERE id=?', (actor_name, 'local-account'))
    working.commit()
    assert working.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
    assert not working.execute('PRAGMA foreign_key_check').fetchall()
    for table, in original.execute("SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'"):
        columns = [row[1] for row in original.execute('PRAGMA table_info("' + table + '")')]
        selected = [column for column in columns if table != 'accounts' or column != 'display_name']
        sql = 'SELECT ' + ','.join('"' + column + '"' for column in selected) + ' FROM "' + table + '"'
        assert sorted(original.execute(sql).fetchall(), key=repr) == sorted(working.execute(sql).fetchall(), key=repr), table
    original.close()
    working.close()
    os.chmod(ROOT / 'server/server121.sqlite', 0o600)
    (ROOT / 'server/bindings.json').write_text(json.dumps({'172.30.233.20': 'local-account'}) + '\n')
    os.chmod(ROOT / 'server/bindings.json', 0o600)

    serve = '''#!/bin/bash
set -euo pipefail
python3 /run/configure_addresses.py 172.30.233.51 172.30.233.52
exec /run/bin/server121 serve -insecure-local-auth -seed none -db /run/server/server121.sqlite -local-account-bindings /run/server/bindings.json -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key -bap-main 172.30.233.50:10000 -bap-activity 172.30.233.50:30001 -stun 172.30.233.51:3478,172.30.233.51:3074 -stun-alternate-ip 172.30.233.52 -world-udp 172.30.233.50:3074 -content-base-url http://172.30.233.50:8080/retail/v1 -trace-dir /run/evidence/server001/traces -metrics "" -changelog-git-dir ""
'''
    (ROOT / 'start-server121.sh').write_text(serve)
    for name in ['prepare-client121.sh', 'start-server121.sh', 'configure_addresses.py']:
        os.chmod(ROOT / name, 0o755)

    created = []
    for old, name, ip, command in zip(source, [CLIENT, SERVER],
                                      ['172.30.233.20', '172.30.233.50'],
                                      ['/run/prepare-client121.sh', '/run/start-server121.sh']):
        h = old['HostConfig']
        argv = ['docker', 'create', '--name', name, '--network', h['NetworkMode'],
                '--ip', ip, '--memory', str(h['Memory']), '--shm-size', str(h['ShmSize']),
                '--label', 'd1.visual.owner=identity-item-equipped121',
                '--label', 'd1.visual.root=' + str(ROOT)]
        for capability in h.get('CapAdd') or []:
            argv += ['--cap-add', capability]
        for option in h.get('SecurityOpt') or []:
            argv += ['--security-opt', option]
        for value in old['Config'].get('Env') or []:
            argv += ['--env', value]
        for mount in old['Mounts']:
            source_path = mount['Source']
            if source_path == str(ACTOR) or source_path.startswith(str(ACTOR) + '/'):
                source_path = str(ROOT) + source_path[len(str(ACTOR)):]
            argv += ['--mount', 'type=bind,src=' + source_path + ',dst=' + mount['Destination']
                     + (',readonly' if not mount['RW'] else '')]
        for device in h.get('Devices') or []:
            info = os.stat(device['PathOnHost'])
            assert stat.S_ISCHR(info.st_mode)
            argv += ['--device', device['PathOnHost'] + ':' + device['PathInContainer']
                     + ':' + device['CgroupPermissions']]
        argv += [old['Image'], command]
        cid = subprocess.check_output(argv, text=True).strip()
        new = inspect(cid)
        assert not new['State']['Running'] and new['State']['Pid'] == 0
        created.append({'name': name, 'id': cid, 'image': new['Image'], 'ip': ip})

    files = ['prepare-client121.sh', 'start-server121.sh', 'configure_addresses.py',
             'nvidia_icd.json', 'runtime-environment001.json', 'local-tools/guest_command122.py']
    result = {'root': str(ROOT), 'containers': created, 'source_containers': list(SOURCE_IDS),
              'donor_sha256': DB_SHA, 'server_sha256': SERVER_SHA,
              'working_DB_sha256': sha(ROOT / 'server/server121.sqlite'),
              'display_alignment': {'old_sha256': hashlib.sha256(old_name.encode()).hexdigest(),
                                    'new_sha256': hashlib.sha256(actor_name.encode()).hexdigest(),
                                    'other_DB_cells_held': True},
              'files': [{'path': name, 'sha256': sha(ROOT / name)} for name in files],
              'state': 'both created/PID0; no native boot or game action'}
    receipt.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({'receipt': str(receipt), 'sha256': sha(receipt), 'state': result['state']}))


if __name__ == '__main__':
    main()
