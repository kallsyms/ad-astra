#!/usr/bin/env python3
"""Stage a new stopped server/client for the bounded pre-Results model barrier."""
import hashlib
import importlib.util
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess

RAM = Path('/dev/shm/d1-crota-scoreboard1783-234')
ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/crota-model1824')
OLD = ROOT.parent/'crota-model1798'
CLIENT = '08674613eefe76821684f5c380905eb309059508978f39d85ff7006b525432e7'
SERVER = '5ead2f03837a74b49adf2c9dfce2ca9b01e67d376c6f1330c55c9b6d36e5fda2'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    spec = importlib.util.spec_from_file_location('stage1635', RAM/'stage_base1635.py')
    stage = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(stage)
    client, server = stage.inspect(CLIENT), stage.inspect(SERVER)
    assert all(not row['State']['Running'] and row['State']['Pid'] == 0 for row in (client, server))
    network = json.loads(subprocess.check_output(['docker', 'network', 'inspect', stage.NETWORK]))[0]
    assert not network['Containers']
    assert shutil.disk_usage('/').free > 150*1024**2
    assert sha(RAM/'bin/server1796') == 'e31e4462ae813f4f8d8fec5b1a4ee972df03d5595b0b137e48c8da38fc755b3d'
    (RAM/'bin/server1796').chmod(0o755)
    ROOT.mkdir(exist_ok=False)
    for folder in ('server', 'probe', 'evidence/server/traces'):
        (ROOT/folder).mkdir(parents=True)
    for folder in ('evidence1824/client001', 'tmp1824', 'server-tmp1824', 'evidence/closed1819-profile'):
        (RAM/folder).mkdir(parents=True)
    # Reuse only our own stopped warm profile/cache. Preserve the old native
    # log and small identity/config inputs before this next native lifetime.
    preserved = {}
    for name in ('RPCS3.log', 'config.yml', 'rpcn.yml', 'uuid', 'persistent_settings.dat'):
        path = RAM/'client/rpcs3'/name
        if path.is_file():
            destination = RAM/'evidence/closed1819-profile'/name
            shutil.copy2(path, destination)
            assert sha(destination) == sha(path)
            preserved[name] = sha(destination)
    database = ROOT/'server/working.sqlite'
    with sqlite3.connect('file:'+str(OLD/'server/closed1821.sqlite')+'?mode=ro', uri=True) as source:
        with sqlite3.connect(database) as destination:
            source.backup(destination)
    with sqlite3.connect(database) as connection:
        row, = connection.execute('select parent_key_hex,selected_character_id from accounts where id=?', ('pair-leader',)).fetchall()
        assert row[0] == '400000001abad13f'
        character, = connection.execute('select runtime_key_hex,level,light from characters where id=?', (row[1],)).fetchall()
        assert character == ('2000000021f35ec8', 40, 300)
    shutil.copy2(OLD/'server/bindings.json', ROOT/'server/bindings.json')
    (RAM/'start-server1824.sh').write_text((RAM/'start-server1798.sh').read_text().replace('server1782', 'server1796'))
    overrides = {'/run/evidence': RAM/'evidence1824', '/run/evidence/client001': RAM/'evidence1824/client001',
                 '/tmp': RAM/'tmp1824', '/run/private': RAM/'private1824', '/run/probe': ROOT/'probe',
                 '/run/server': ROOT/'server', '/run/server-evidence': ROOT/'evidence/server'}
    mounts = [(overrides.get(row['Destination'], Path(row['Source'])), row['Destination'], row['RW'])
              for row in client['Mounts']]
    created_client = stage.create('d1-crota-model1824-client', client, mounts, '172.30.234.20', '/run/prepare1635.sh', True)
    overrides['/tmp'] = RAM/'server-tmp1824'
    mounts = [(overrides.get(row['Destination'], Path(row['Source'])), row['Destination'], row['RW'])
              for row in server['Mounts']]
    created_server = stage.create('d1-crota-model1824-server', server, mounts, '172.30.234.10', '/run/start-server1824.sh')
    receipt = dict(id='P05-crota-stage1824', client=created_client, server=created_server,
        prior_closure=str(OLD/'evidence/closure1821.private.json'), own_stopped_profile_reused=True,
        preserved_prior_profile=preserved, initial_DB_sha256=sha(database), binary_sha256=sha(RAM/'bin/server1796'),
        no_earned_statistics_or_rewards_claim=True, root_free=shutil.disk_usage('/').free)
    (ROOT/'staged1824.private.json').write_text(json.dumps(receipt, indent=2)+'\n')
    print(json.dumps(dict(status='stopped-created', client=created_client['cid'], server=created_server['cid'], root_free=receipt['root_free'])))


if __name__ == '__main__':
    main()
