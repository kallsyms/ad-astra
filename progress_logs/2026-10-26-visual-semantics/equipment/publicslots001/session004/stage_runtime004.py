#!/usr/bin/env python3
"""Stage the owned PublicSlots departure contrast; do not boot clients."""
import hashlib
import json
import os
from pathlib import Path
import sqlite3
import subprocess
import time
import yaml

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001')
EVIDENCE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/publicslots001/runtime004')
OLD_EVIDENCE = str(EVIDENCE).replace('runtime004', 'runtime001')


def inspect(name):
    return json.loads(subprocess.check_output(['docker', 'inspect', name], text=True))[0]


def main():
    build = json.loads((ROOT / 'private/session004/build004.json').read_text())
    assert len(build['checks']) == 3 and all(row['returncode'] == 0 for row in build['checks'])
    binary = ROOT / 'server/bin/d1-v2-server-session004'
    assert hashlib.sha256(binary.read_bytes()).hexdigest() == build['binary_sha256']
    prior = json.loads((ROOT / 'runtime-staging001.json').read_text())
    for prefix in ('publicslots001', 'publicfields002', 'publicslots003'):
        for role in ('subject', 'observer', 'server'):
            state = inspect('d1-equipment-' + prefix + '-' + role)['State']
            assert state['Pid'] == 0 and not state['Running']
    bridge = json.loads(subprocess.check_output(['docker', 'network', 'inspect', prior['network']], text=True))[0]
    assert not bridge['Containers']
    EVIDENCE.mkdir(parents=True, exist_ok=False)
    for directory in ('subject', 'observer', 'server/publicslots004-control'):
        (EVIDENCE / directory).mkdir(parents=True)
    closed = ROOT / 'server/closed-publicslots003.sqlite'
    working = ROOT / 'server/session004.sqlite'
    assert not closed.exists() and not working.exists()
    with sqlite3.connect('file:' + str(ROOT / 'server/session003.sqlite') + '?mode=ro', uri=True) as source:
        with sqlite3.connect(closed) as output:
            source.backup(output)
        with sqlite3.connect(working) as output:
            source.backup(output)
        for role, account in [('subject', 'local-account'), ('observer', 'presentation-shared')]:
            name = yaml.safe_load((ROOT / role / 'client/rpcs3/rpcn.yml').read_text())['NPID']
            assert source.execute('SELECT display_name FROM accounts WHERE id=?', (account,)).fetchone()[0] == name
    closed.chmod(0o444)
    working.chmod(0o600)
    assert hashlib.sha256(closed.read_bytes()).digest() == hashlib.sha256(working.read_bytes()).digest()
    script = (ROOT / 'start-server.sh').read_text()
    script = script.replace('/run/server/bin/d1-v2-server ', '/run/server/bin/d1-v2-server-session004 ')
    script = script.replace('/run/server/server.sqlite', '/run/server/session004.sqlite')
    script = script.replace('/run/evidence/server/trace001', '/run/evidence/server/trace004')
    (ROOT / 'start-server-session004.sh').write_text(script)
    containers = []
    for item in prior['containers']:
        args = list(item['command'])
        role = item['role']
        name = 'd1-equipment-publicslots004-' + role
        args[args.index('--name') + 1] = name
        for index, value in enumerate(args):
            if value.startswith('type=bind,src=' + OLD_EVIDENCE):
                args[index] = value.replace(OLD_EVIDENCE, str(EVIDENCE), 1)
        if role == 'server':
            assert args[-1] == '/run/start-server.sh'
            args[-1] = '/run/start-server-session004.sh'
        identifier = subprocess.check_output(args, text=True).strip()
        actual = inspect(identifier)
        assert actual['State']['Status'] == 'created' and actual['State']['Pid'] == 0
        if role != 'server':
            assert {row['PathOnHost'] for row in actual['HostConfig']['Devices']} == {
                '/dev/nvidia0', '/dev/nvidiactl', '/dev/nvidia-modeset',
                '/dev/nvidia-uvm', '/dev/nvidia-uvm-tools'}
        containers.append({'role': role, 'name': name, 'id': identifier, 'state': 'created',
                           'pid': 0, 'command': args, 'devices': actual['HostConfig']['Devices']})
    record = {'time_unix': time.time(), 'evidence': str(EVIDENCE), 'source': str(ROOT / 'source-session004'),
              'binary_sha256': build['binary_sha256'], 'closed_source_sha256': hashlib.sha256(closed.read_bytes()).hexdigest(),
              'same_preserved_profiles_accounts_and_gameplay': True,
              'disposable_DB_display_names_aligned_privately': True,
              'containers': containers, 'no_runtime_started': True,
              'memory': [line for line in Path('/proc/meminfo').read_text().splitlines()
                         if line.startswith(('MemTotal:', 'MemAvailable:'))],
              'host_nvidia_devices': [{'path': row['path'], 'major': os.major(os.stat(row['path']).st_rdev),
                                       'minor': os.minor(os.stat(row['path']).st_rdev)} for row in prior['devices']]}
    (ROOT / 'private/session004/runtime-staging004.json').write_text(json.dumps(record, indent=2) + '\n')
    print(json.dumps({key: record[key] for key in ('binary_sha256', 'closed_source_sha256', 'no_runtime_started', 'host_nvidia_devices', 'memory')}))
    print(json.dumps([{'role': item['role'], 'id': item['id'], 'state': item['state']} for item in containers]))


if __name__ == '__main__':
    main()
