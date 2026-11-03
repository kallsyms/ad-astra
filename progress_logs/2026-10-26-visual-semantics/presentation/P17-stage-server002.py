#!/usr/bin/env python3
"""Replace only the owned server after a semantically cleared Entry trial."""

import copy
import hashlib
import http.client
import json
import os
from pathlib import Path
import socket
import sqlite3
import subprocess
import time

import yaml


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/entry-team001')
EVIDENCE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/entry-team001/runtime001')
CHILD = EVIDENCE / 'attempt002'
NETWORK = 'd1-presentation-results-team001'
BINARY_SHA = 'b44cb25e2117b59629787c5f0102fbad53b32dc23a150cf5b5d3a78fb4683b5a'


def inspect(name):
    return json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]


class Connection(http.client.HTTPConnection):
    def __init__(self):
        super().__init__('localhost')

    def connect(self):
        self.sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        self.sock.connect('/var/run/docker.sock')


def main():
    assert not CHILD.exists(), 'Keep prior attempt evidence immutable'
    old = inspect('d1-presentation-entry001-server')
    client = inspect('d1-presentation-entry001-client')
    assert old['Id'] == 'a337f194a3b50e2f11c125feeed3b0b98a50861858faa7b98ea74f344065e6f3'
    assert client['Id'] == 'ded9e63fa6e2aff5189dfb9c25f426ddaf2061a92834d0b247ef9c0e6309841b'
    assert client['State']['Running']
    binary = ROOT / 'server/d1-v2-server-entry002'
    assert hashlib.sha256(binary.read_bytes()).hexdigest() == BINARY_SHA
    cleanup = json.loads((EVIDENCE / 'native/cleanup-explicit-clear001-01.json').read_text())
    assert cleanup['entries'] == [] and cleanup['hud_bonus_rows'] == []
    for relative in ('client', 'server', 'probe/requests', 'native', 'control', 'preflight'):
        (CHILD / relative).mkdir(parents=True, exist_ok=True)
    for relative in ('client', 'server', 'probe', 'probe/requests', 'native', 'control', 'preflight'):
        canary = CHILD / relative / '.writer-canary'
        with canary.open('x') as stream:
            stream.write('create\n')
        with canary.open('a') as stream:
            stream.write('append\n')
            stream.flush()
            os.fsync(stream.fileno())
        canary.unlink()
    starter = (ROOT / 'start-server001.sh').read_text()
    starter = starter.replace('/run/evidence/server/trace001', '/run/evidence/attempt002/server/trace002')
    starter = starter.replace('entry001', 'entry002')
    (ROOT / 'start-server002.sh').write_text(starter)
    (ROOT / 'start-server002.sh').chmod(0o755)
    subprocess.run(['docker', 'stop', '--time', '10', old['Id']], check=True, stdout=subprocess.DEVNULL)
    stopped = inspect(old['Id'])
    assert not stopped['State']['Running'] and stopped['State']['Pid'] == 0
    destination = ROOT / 'server/server-entry002.sqlite'
    assert not destination.exists()
    with sqlite3.connect(ROOT / 'server/server-entry001.sqlite') as before, sqlite3.connect(destination) as after:
        before.backup(after)
    own = yaml.safe_load((ROOT / 'client-root/client/rpcs3/rpcn.yml').read_text())['NPID']
    with sqlite3.connect(destination) as database:
        assert database.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
        assert database.execute("SELECT display_name FROM accounts WHERE id='pair-leader'").fetchone()[0] == own
    if NETWORK in stopped['NetworkSettings']['Networks']:
        subprocess.run(['docker', 'network', 'disconnect', NETWORK, old['Id']], check=True)
    config, host = copy.deepcopy(old['Config']), copy.deepcopy(old['HostConfig'])
    name = 'd1-presentation-entry002-server'
    config.update(Hostname=name, Image=old['Image'], Cmd=['/run/start-server002.sh'],
                  Labels={'d1.visual.owner': 'presentation-entry002'})
    host.update(NetworkMode=NETWORK, Binds=None, RestartPolicy={'Name': 'no', 'MaximumRetryCount': 0})
    config.update(HostConfig=host, NetworkingConfig={'EndpointsConfig': {
        NETWORK: {'IPAMConfig': {'IPv4Address': '172.30.253.10'}}}})
    connection = Connection()
    connection.request('POST', '/v1.45/containers/create?name=' + name, json.dumps(config),
                       {'Content-Type': 'application/json'})
    response = connection.getresponse()
    payload = response.read().decode()
    assert response.status == 201, (response.status, payload)
    identifier = json.loads(payload)['Id']
    subprocess.run(['docker', 'start', identifier], check=True, stdout=subprocess.DEVNULL)
    actual = inspect(identifier)
    assert actual['State']['Running']
    receipt = {'id': 'P17-server-replacement002', 'time_unix': time.time(),
               'old_server': old['Id'], 'old_stopped_pid': stopped['State']['Pid'],
               'server': identifier, 'client_unchanged': client['Id'], 'binary_sha256': BINARY_SHA,
               'DB_sha256': hashlib.sha256(destination.read_bytes()).hexdigest(),
               'DB_from_cleaned_trial001': True, 'private_own_name_matches': True,
               'all_writer_canaries_passed': True, 'native_restart_requested': False,
               'namespace': 253, 'RPCN_row': 5}
    (CHILD / 'preflight/server-replacement002.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt))


if __name__ == '__main__':
    main()
