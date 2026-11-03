#!/usr/bin/env python3
"""Prepare the owned disposable ENV234 server; creation does not start it."""
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess
import yaml

BASE = Path('/home/nickgregory/d1-visual-semantics-20261026/environment')
ROOT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/world-clock019')
STAGE = Path('/tmp/d1-visual-semantics-20261026/world-clock019')
OWN = BASE / 'world-clock019'
NAME = 'd1-env-world-clock019-server'
IMAGE = 'sha256:e76f5145d564bf98f599bbb351bb09315889dac5fd1d013864b6967c7f0485be'


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def run(command):
    return subprocess.run(command, check=True, capture_output=True, text=True).stdout


for relative in ('server', 'bin'):
    (OWN / relative).mkdir(parents=True, exist_ok=True)
for relative in ('server', 'bundle', 'native019', 'setup', 'requests', 'originals', 'movie'):
    (ROOT / relative).mkdir(parents=True, exist_ok=True)
original = json.loads(run(['docker', 'inspect', 'd1-visual-semantics-environment-20261026-server']))[0]
assert not original['State']['Running'] and original['State']['Pid'] == 0
assert digest(BASE / 'client/rpcs3/config.yml') == 'a2619d4a7d1ef095c972aed2da553934beb7e3c4aa962a13d90b790f52325dcc'
assert digest(BASE / 'client/rpcs3/rpcn.yml') == 'd3e560a28084162c6829aee6c129c1a783ca201dbe5ba3e39dcbcb1d29900f51'
source = BASE / 'server/p08-sequence-001.closed.sqlite'
assert digest(source) == '0da8f963a9fe91550864d4299ca02343c323946e66ccacaac8ac170e8bdb3c0d'
database = OWN / 'server/world-clock019.sqlite'
assert not database.exists(), 'preserve any prior disposable DB; no overwrite'
shutil.copy2(source, database)
profile = yaml.safe_load((BASE / 'client/rpcs3/rpcn.yml').read_text())
name = profile['NPID']
assert isinstance(name, str) and name
connection = sqlite3.connect(database)
accounts = connection.execute('select id,display_name,parent_key_hex,selected_character_id from accounts').fetchall()
assert len(accounts) == 1
account, old_name, parent, character = accounts[0]
assert (account, parent, character) == ('local-account', '4000000007bad13f', 'titan-light8')
rows = connection.execute('select id,runtime_key_hex,level,light from characters').fetchall()
assert rows == [('titan-light8', '200000000ef35ec8', 2, 8)]
name_matched = old_name == name
if not name_matched:
    cursor = connection.execute('update accounts set display_name=? where id=? and display_name=?', (name, account, old_name))
    assert cursor.rowcount == 1
    connection.commit()
assert connection.execute('select display_name from accounts where id=?', (account,)).fetchone()[0] == name
assert not list(connection.execute('pragma foreign_key_check'))
connection.close()
binary = OWN / 'bin/d1-v2-server-world-clock019'
assert not binary.exists()
shutil.copy2(STAGE / binary.name, binary)
binary.chmod(0o755)
launcher = OWN / 'start-server019.sh'
launcher.write_text('''#!/bin/bash
set -euo pipefail
export TMPDIR=/tmp SQLITE_TMPDIR=/tmp
test ! -e /run/server/world-clock019-request.json
test ! -e /run/server/environment-world-time.json
test ! -e /run/evidence/world-clock019/server/traces-run-001
mkdir /run/evidence/world-clock019/server/traces-run-001
python3 /run/configure_addresses.py 172.30.234.11 172.30.234.12
exec /run/world-clock019/bin/d1-v2-server-world-clock019 serve -insecure-local-auth \\
 -db /run/server/world-clock019.sqlite -seed none \\
 -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.234.10:10000 -bap-activity 172.30.234.10:30001 \\
 -stun 172.30.234.11:3478,172.30.234.11:3074 -stun-alternate-ip 172.30.234.12 \\
 -world-udp 172.30.234.10:3074 -content-base-url http://172.30.234.10:8080/retail/v1 \\
 -trace-dir /run/evidence/world-clock019/server/traces-run-001 -metrics "" -changelog-git-dir ""
''')
launcher.chmod(0o755)
command = ['docker', 'create', '--name', NAME, '--network', 'd1-visual-semantics-environment-20261026',
           '--ip', '172.30.234.10', '--cap-add', 'NET_ADMIN', '--memory', '2g', '--cpus', '2',
           '--entrypoint', '/bin/bash', '-v', str(BASE) + ':/run',
           '-v', str(OWN / 'server') + ':/run/server',
           '-v', str(ROOT.parent) + ':/run/evidence',
           '-v', '/home/nickgregory/d1-presentation-pass-20261017/strikes/native-nexus/certs:/run/certs:ro',
           IMAGE, '/run/world-clock019/start-server019.sh']
container_id = run(command).strip()
receipt = {'container': NAME, 'container_id': container_id, 'image': IMAGE, 'created_not_started': True,
           'source_database': str(source), 'source_database_sha256': digest(source),
           'database': str(database), 'database_sha256': digest(database),
           'owned_rpcn_name_matched_original': name_matched, 'name_only_fixture_correction': not name_matched,
           'name_values_exported': False, 'fixture_character_level': 2, 'fixture_character_light': 8,
           'fixture_not_earned_progress': True, 'binary': str(binary), 'binary_sha256': digest(binary),
           'launcher': str(launcher), 'launcher_sha256': digest(launcher),
           'original_server_preserved_stopped': True, 'client_started': False}
(ROOT / 'setup/server-preparation019.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(receipt))
