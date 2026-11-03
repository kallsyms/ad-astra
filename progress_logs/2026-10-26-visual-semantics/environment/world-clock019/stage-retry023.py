#!/usr/bin/env python3
"""Prepare one fresh output/DB lifetime while all owned234 containers are stopped."""
import hashlib
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess
import tempfile
import time
import yaml

BASE = Path('/home/nickgregory/d1-visual-semantics-20261026/environment')
OWN = BASE / 'world-clock019'
ROOT = OWN / 'evidence/world-clock019'
CLOSED = OWN / 'evidence/world-clock019-closed022'
ARCHIVE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/world-clock019')
CLIENT = 'd1-env-world-clock019-fresh-client'
SERVER = 'd1-env-world-clock019-server'


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


for name in (CLIENT, SERVER):
    record = json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]
    assert not record['State']['Running'] and record['State']['Pid'] == 0
assert not CLOSED.exists()
shutil.copytree(ROOT, ARCHIVE, dirs_exist_ok=True)
ROOT.rename(CLOSED)
ROOT.mkdir()
for name in ('setup', 'server', 'native019', 'requests', 'originals', 'movie'):
    (ROOT / name).mkdir()
shutil.copytree(CLOSED / 'bundle', ROOT / 'bundle', ignore=shutil.ignore_patterns('.d1', '__pycache__'))
old_server = OWN / 'server'
old_server.rename(OWN / 'server-closed022')
old_server.mkdir()
source = BASE / 'server/p08-sequence-001.closed.sqlite'
assert digest(source) == '0da8f963a9fe91550864d4299ca02343c323946e66ccacaac8ac170e8bdb3c0d'
database = old_server / 'world-clock019.sqlite'
shutil.copy2(source, database)
with tempfile.TemporaryDirectory(prefix='env-own-name023-') as temporary:
    profile = Path(temporary) / 'rpcn.yml'
    subprocess.run(['docker', 'cp', CLIENT + ':/run/client/rpcs3/rpcn.yml', str(profile)], check=True, capture_output=True)
    own_name = yaml.safe_load(profile.read_text())['NPID']
    with sqlite3.connect(database) as connection:
        rows = connection.execute('select id,parent_key_hex,selected_character_id from accounts').fetchall()
        assert rows == [('local-account', '4000000007bad13f', 'titan-light8')]
        assert connection.execute('select runtime_key_hex,level,light from characters').fetchall() == [('200000000ef35ec8', 2, 8)]
        connection.execute('update accounts set display_name=? where id=?', (own_name, 'local-account'))
        connection.commit()
        assert not list(connection.execute('pragma foreign_key_check'))
pulse = OWN / 'pulse020'
if pulse.exists():
    pulse.rename(OWN / 'pulse020-closed022')
receipt = {'prepared_unix': time.time(), 'old_local_evidence': str(CLOSED), 'old_archive': str(ARCHIVE),
           'new_local_evidence': str(ROOT), 'database': str(database), 'database_sha256': digest(database),
           'source_database_held': digest(source), 'name_only_fixture_alignment': True,
           'names_or_credentials_exported': False, 'warm_profile_and_cache_reused': True,
           'native_or_server_started': False, 'binary_sha256': digest(OWN / 'bin/d1-v2-server-world-clock019'),
           'same_container_specs_and_internal_paths': True}
(ROOT / 'setup/stage-retry023.json').write_text(json.dumps(receipt, indent=2) + '\n')
(CLOSED / 'relocated-after-closure023.json').write_text(json.dumps(receipt, indent=2) + '\n')
(ARCHIVE / 'relocated-after-closure023.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(receipt))
