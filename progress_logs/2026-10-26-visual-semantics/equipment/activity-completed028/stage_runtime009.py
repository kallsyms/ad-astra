"""Stage the approved single-client 028 fixture from the released row1 recipe."""

from pathlib import Path
import hashlib
import json
import shutil
import sqlite3
import subprocess


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/activity-completed028')
DONOR = Path('/home/nickgregory/d1-visual-semantics-20261026/infrastructure/boolean-interaction063')
SUBJECT = '5f149156d37eed13b586d0533a8638383c330629db3c4d17f387c73bb2cc685a'
SERVER = 'b0960357fa68f20192aa8bcf22eda8bcbef3a17e4a0f627100e6f39ef5b16dfa'
ACCOUNT = 'generated-destination'
CID = 'generated-destination:titan-light8'
NETWORK = 'd1-infrastructure-boolean063'
IMAGE = 'sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run(*args):
    return subprocess.check_output(args, text=True).strip()


def write_script(path, text):
    path.write_text(text)
    path.chmod(0o700)


def main():
    inspected = json.loads(run('docker', 'inspect', SUBJECT, SERVER))
    assert all(not row['State']['Running'] and row['State']['Pid'] == 0 for row in inspected)
    assert inspected[0]['Image'] == IMAGE
    assert json.loads(run('docker', 'network', 'inspect', NETWORK))[0]['Containers'] == {}
    assert not (ROOT / 'staging009.json').exists()

    profile = ROOT / 'client/client/rpcs3'
    copied = 0
    skipped_links = []
    for source in (DONOR / 'subject/client/rpcs3').rglob('*'):
        relative = source.relative_to(DONOR / 'subject/client/rpcs3')
        if source.is_symlink():
            skipped_links.append(str(relative))
            continue
        if not source.is_file() or source.name.startswith('RPCS3.log') or source.suffix == '.log':
            continue
        if relative.parts[0] == 'dev_flash' or relative.parts[:2] == ('dev_hdd0', 'game'):
            continue
        destination = profile / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source, destination)
        copied += destination.stat().st_size
    (ROOT / 'client/cache').mkdir(exist_ok=True)
    shutil.copytree('/tmp/d1-visual-semantics-20261026/source/tools', ROOT / 'client/tools',
                    ignore=shutil.ignore_patterns('__pycache__', '*.pyc'))
    shutil.copy2(DONOR / 'subject/nvidia_icd.json', ROOT / 'client/nvidia_icd.json')
    shutil.copy2(DONOR / 'server/configure_addresses.py', ROOT / 'server/configure_addresses.py')

    original = ROOT / 'server/prepared190-current004.sqlite'
    assert digest(original) == '5b86ea715712fbae2ae19024a79d5bc75763e34c599b73e3b962eff295c56a12'
    working = ROOT / 'server/working.sqlite'
    source = sqlite3.connect(original.as_uri() + '?mode=ro&immutable=1', uri=True)
    target = sqlite3.connect(working)
    source.backup(target)
    source.close()
    donor = sqlite3.connect((DONOR / 'server/working.sqlite').as_uri() + '?mode=ro', uri=True)
    identity = donor.execute('select issuer,user_id from rpcn_identities where account_id=?',
                             ('pair-leader',)).fetchall()
    assert len(identity) == 1
    display = donor.execute('select display_name from accounts where id=?', ('pair-leader',)).fetchone()[0]
    donor.close()
    target.execute('delete from rpcn_identities where account_id=?', (ACCOUNT,))
    target.execute('insert into rpcn_identities(issuer,user_id,account_id) values(?,?,?)',
                   (*identity[0], ACCOUNT))
    target.execute('update accounts set display_name=? where id=?', (display, ACCOUNT))
    target.commit()
    character = target.execute('select runtime_key_hex,level,light,progression_json from characters where id=? and account_id=?',
                               (CID, ACCOUNT)).fetchone()
    assert character[:3] == ('2000000011f35ec8', 40, 300)
    values = json.loads(character[3])['native_values']
    assert len(values) == 1024 and values[86] == 600
    assert target.execute('select raw_bap_kind from items where runtime_key_hex=?',
                          ('60000019d757b340',)).fetchone()[0] == 39137
    state = target.execute('select revision,state_json from game_instances where id=?',
                           ('eye-of-a-gate-lord-028ecf862e30f91ada3cde08978ce14b',)).fetchone()
    assert state[0] == 7124 and hashlib.sha256(state[1].encode()).hexdigest() == 'ffdf7777fcfc0649c91e2e65d6b5894fd8094e983f0e7d608e82e254e9b84c4c'
    assert target.execute('pragma integrity_check').fetchone()[0] == 'ok'
    assert not target.execute('pragma foreign_key_check').fetchall()
    target.close()
    working.chmod(0o600)
    (ROOT / 'server/bindings.json').write_text(json.dumps({'172.31.163.20': ACCOUNT}) + '\n')
    (ROOT / 'server/bindings.json').chmod(0o600)
    identity_fingerprint = hashlib.sha256(json.dumps(identity[0]).encode()).hexdigest()

    write_script(ROOT / 'client/prepare009.sh', (DONOR / 'subject/prepare063.sh').read_text())
    write_script(ROOT / 'client/start009.sh', (DONOR / 'subject/start063.sh').read_text().replace('stdout063.log', 'stdout009.log'))
    write_script(ROOT / 'server/start009.sh', '''#!/bin/bash
set -euo pipefail
python3 /run/configure_addresses.py 172.31.163.11 172.31.163.12
export D1_EARNED_GATE_LORD_EXIT=eye-of-a-gate-lord-028ecf862e30f91ada3cde08978ce14b
exec /run/bin/server028 serve -insecure-local-auth -local-account-bindings /run/bindings.json \\
 -seed none -db /run/working.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.31.163.10:10000 -bap-activity 172.31.163.10:30001 \\
 -stun 172.31.163.11:3478,172.31.163.11:3074 -stun-alternate-ip 172.31.163.12 \\
 -world-udp 172.31.163.10:3074 -content-base-url http://172.31.163.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -metrics '' -changelog-git-dir '' \\
 > /run/evidence/server/stdout009.log 2>&1
''')
    (ROOT / 'evidence/server').mkdir(exist_ok=True)
    server_args = ['docker', 'create', '--name', 'd1-equipment-activity028-server', '--network', NETWORK,
                   '--ip', '172.31.163.10', '--cap-add', 'NET_ADMIN', '--entrypoint', '/bin/bash',
                   '-v', f'{ROOT / "server"}:/run', '-v', f'{ROOT / "bin"}:/run/bin:ro',
                   '-v', f'{ROOT / "evidence"}:/run/evidence',
                   '-v', '/home/nickgregory/d1-presentation-pass-20261017/venus-mars-native/certs:/run/certs:ro',
                   IMAGE, '/run/start009.sh']
    client_args = ['docker', 'create', '--name', 'd1-equipment-activity028-client', '--network', NETWORK,
                   '--ip', '172.31.163.20', '--gpus', 'all', '--memory', '10g', '--shm-size', '2g',
                   '--cap-add', 'SYS_PTRACE', '--security-opt', 'seccomp=unconfined', '--entrypoint', '/bin/bash']
    for device in inspected[0]['HostConfig']['Devices']:
        client_args += ['--device', device['PathOnHost']]
    for value in inspected[0]['Config']['Env']:
        if value.partition('=')[0] in {'XDG_CONFIG_HOME', 'DISPLAY', 'QT_QPA_PLATFORM_PLUGIN_PATH',
                                       'RPCS3_BIN', 'RPCS3_RUNTIME_LOG'}:
            client_args += ['-e', value]
    client_args += ['-v', f'{ROOT / "client"}:/run', '-v', f'{ROOT / "client/cache"}:/root/.cache/rpcs3']
    for mount in inspected[0]['Mounts']:
        if mount['Destination'] in {'/run/rpcs3', '/run/client/rpcs3/dev_flash',
                                    '/run/client/rpcs3/dev_hdd0/game/NPUB31202',
                                    '/run/client/rpcs3/dev_hdd0/home/00000001/exdata'}:
            client_args += ['-v', f'{mount["Source"]}:{mount["Destination"]}:ro']
    client_args += [IMAGE, '/run/prepare009.sh']
    server_id = run(*server_args)
    client_id = run(*client_args)
    receipt = {'status': 'own containers created, no native start', 'root': str(ROOT),
               'client_id': client_id, 'server_id': server_id, 'profile_bytes_copied': copied,
               'profile_skipped_links': skipped_links, 'donor_profile_preserved': True,
               'private_identity_mapping_fingerprint': identity_fingerprint,
               'identity_changes_only': ['accounts.display_name', 'rpcn_identities for target account'],
               'working_DB_sha256': digest(working), 'binary_sha256': digest(ROOT / 'bin/server028'),
               'source_scope': 'reviewed008: completed190-only earned presentation; normal192/result unchanged',
               'network': NETWORK, 'image': IMAGE}
    (ROOT / 'staging009.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt))


if __name__ == '__main__':
    main()
