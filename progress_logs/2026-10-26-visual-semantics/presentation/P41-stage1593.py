#!/usr/bin/env python3
"""Clone the released234 recipe into the owned Warsat successor; no boot."""
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/warsat-success1587')
RAM = Path('/run/user/1000/d1-warsat-success1587-234')
OLD = '/run/user/1000/d1-f37-walker111-234'
OLD_ROOT = '/home/nickgregory/d1-visual-semantics-20261026/equipment/lair-passenger111'
CLIENT = 'd1-warsat-success1587-client'
SERVER = 'd1-warsat-success1587-server'


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    assert shutil.disk_usage('/').free >= 1536 * 1024**2
    assert digest(RAM / 'bin/server1591') == '7c3178f7f6e8247df8ea6929b5a20c110ac6d2c2892b709eef7f3fb3965e3898'
    assert digest(ROOT / 'server/fixture1592.sqlite') == 'c23165299e26d4e44a4effc608164f068a9bd3e431f4bdf18411226bbe77eca6'
    for name in ['evidence-client001', 'nvidia-glcache', 'tmp', 'state']:
        (RAM / name).mkdir(exist_ok=False)
    for name in ['setup', 'server1593']:
        (ROOT / 'evidence' / name).mkdir(exist_ok=False)
    shutil.copy2(Path(OLD) / 'configure_addresses.py', RAM / 'configure_addresses.py')
    working = ROOT / 'server/working1593.sqlite'
    with sqlite3.connect('file:' + str(ROOT / 'server/fixture1592.sqlite') + '?mode=ro', uri=True) as source:
        with sqlite3.connect(working) as target:
            source.backup(target)
    # Align only the disposable account's display metadata to this released
    # profile. Authentication is the explicit IP/account binding below.
    import yaml
    name = yaml.safe_load((RAM / 'client/rpcs3/rpcn.yml').read_text())['NPID']
    assert isinstance(name, str) and name
    with sqlite3.connect(working) as database:
        assert database.execute('select id,parent_key_hex,selected_character_id from accounts').fetchall() == [('local-account', '4000000007bad13f', 'titan-light8')]
        database.execute('update accounts set display_name=? where id=?', (name, 'local-account'))
        assert database.execute('select display_name from accounts where id=?', ('local-account',)).fetchone()[0] == name
    (ROOT / 'server/bindings.json').write_text(json.dumps({'172.30.234.20': 'local-account'}, indent=2) + '\n')
    server_script = '''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
python3 /run/configure_addresses.py 172.30.234.11 172.30.234.12
exec /run/bin/server1591 serve -insecure-local-auth -seed none -db /run/server/working1593.sqlite \\
 -local-account-bindings /run/server/bindings.json -changelog-git-dir '' \\
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \\
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \\
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server1593/traces -metrics '' >/run/evidence/server1593/stdout1593.log 2>&1
'''
    (RAM / 'start-server1593.sh').write_text(server_script)
    receipts = {}
    for kind, cid, address in [('server', SERVER, '172.30.234.10'), ('client', CLIENT, '172.30.234.20')]:
        donor = json.loads((ROOT / ('donor-' + kind + '1591.private.json')).read_text())
        assert not donor['State']['Running'] and donor['State']['Pid'] == 0
        argv = ['docker', 'create', '--name', cid, '--hostname', cid, '--network', 'd1-visual-semantics-environment-reset234', '--ip', address,
                '--cpus', str(donor['HostConfig']['NanoCpus'] / 1e9), '--shm-size', str(donor['HostConfig']['ShmSize'])]
        for capability in donor['HostConfig']['CapAdd'] or []:
            argv += ['--cap-add', capability]
        for setting in donor['HostConfig']['SecurityOpt'] or []:
            argv += ['--security-opt', setting]
        for environment in donor['Config']['Env']:
            argv += ['-e', environment]
        if kind == 'client':
            assert donor['HostConfig']['DeviceRequests'][0]['Count'] == -1
            argv += ['--gpus', 'all']
            for device in donor['HostConfig']['Devices']:
                argv += ['--device', device['PathOnHost'] + ':' + device['PathInContainer'] + ':' + device['CgroupPermissions']]
        for mount in donor['Mounts']:
            source = mount['Source']
            if source == OLD or source.startswith(OLD + '/'):
                source = str(RAM) + source[len(OLD):]
            if source == OLD_ROOT or source.startswith(OLD_ROOT + '/'):
                source = str(ROOT) + source[len(OLD_ROOT):]
            assert not source.startswith(OLD) and not source.startswith(OLD_ROOT)
            argv += ['--mount', 'type=bind,src=' + source + ',dst=' + mount['Destination'] + ('' if mount['RW'] else ',readonly')]
        argv += ['--mount', 'type=bind,src=' + str(RAM / 'tmp') + ',dst=/tmp']
        argv += ['--entrypoint', 'bash', donor['Config']['Image'], '/run/' + ('prepare-client1590.sh' if kind == 'client' else 'start-server1593.sh')]
        result = subprocess.run(argv, check=True, capture_output=True, text=True)
        actual = json.loads(subprocess.check_output(['docker', 'inspect', result.stdout.strip()]))[0]
        assert actual['State']['Pid'] == 0
        (ROOT / ('inspect-' + kind + '1593.private.json')).write_text(json.dumps(actual, indent=2))
        receipts[kind] = {'cid': result.stdout.strip(), 'state': actual['State'], 'image': actual['Image'], 'argv': argv}
    (ROOT / 'staged1593.private.json').write_text(json.dumps(receipts, indent=2))
    print(json.dumps({'status': 'stopped-containers-created', 'cids': {k: v['cid'] for k, v in receipts.items()},
                      'working_db_sha256': digest(working), 'private_name_alignment': True,
                      'root_free': shutil.disk_usage('/').free, 'ram_free': shutil.disk_usage(RAM).free}))


if __name__ == '__main__':
    main()
