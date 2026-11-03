"""Clone the closed row1 runtime and accepted Council fixture; do not boot."""
import copy
import hashlib
import http.client
import json
from pathlib import Path
import shutil
import socket
import sqlite3
import subprocess
import time
import yaml

BASE = Path('/home/nickgregory/d1-visual-semantics-20261026')
ROOT = BASE / 'environment/spawn-selection017'
NAS = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/spawn-selection017')
SEED = BASE / 'presentation/name160-resource6-047'
CLIENT = 'd1-environment-spawn-selection017-client'
SERVER = 'd1-environment-spawn-selection017-server'
NETWORK = 'd1-equipment-rahool-context001'
ENV = {'XDG_CONFIG_HOME': '/run/client', 'DISPLAY': ':99',
       'RPCS3_BIN': '/run/rpcs3', 'RPCS3_RUNTIME_LOG': '/run/client/rpcs3/RPCS3.log',
       'QT_QPA_PLATFORM_PLUGIN_PATH': '/usr/plugins/platforms',
       'PYTHONPATH': '/run/tools:/run/observer', 'NVIDIA_DRIVER_CAPABILITIES': 'all'}


def inspect(name):
    return json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]


class DockerConnection(http.client.HTTPConnection):
    def connect(self):
        self.sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        self.sock.connect('/var/run/docker.sock')


def create(name, body):
    conn = DockerConnection('localhost')
    conn.request('POST', '/v1.47/containers/create?name=' + name, json.dumps(body),
                 {'Content-Type': 'application/json'})
    response = conn.getresponse()
    result = json.loads(response.read())
    assert response.status < 300, (response.status, result)
    conn.close()
    return result['Id']


def main():
    seeds = {'client': inspect('d1-presentation-name160-047-subject'),
             'server': inspect('d1-presentation-name160-047-server')}
    assert all(x['State']['Pid'] == 0 and not x['State']['Running'] for x in seeds.values())
    net = json.loads(subprocess.check_output(['docker', 'network', 'inspect', NETWORK]))[0]
    assert not net['Containers']
    assert any(x.get('Subnet') == '172.30.252.0/24' for x in net['IPAM']['Config'])
    assert not (ROOT / 'server/working.sqlite').exists()
    assert NAS.is_dir() and subprocess.check_output(['findmnt', '-n', '-o', 'FSTYPE', '-T', str(NAS)], text=True).strip() == 'cifs'
    ROOT.mkdir(parents=True, exist_ok=True)
    for d in ['server/bin', 'client/observer']:
        (ROOT / d).mkdir(parents=True, exist_ok=True)
    (NAS / 'evidence/server').mkdir(parents=True, exist_ok=True)
    (NAS / 'evidence/client').mkdir(parents=True, exist_ok=True)
    for name in ('client', 'server'):
        canary = NAS / 'evidence' / name / 'host-write-canary'
        canary.write_text('selection017\n')
    profile = ROOT / 'client/client/rpcs3'
    profile.mkdir(parents=True, exist_ok=True)
    source_profile = SEED / 'subject/client/rpcs3'
    for filename in ('config.yml', 'ipc.yml', 'rpcn.yml', 'games.yml'):
        shutil.copyfile(source_profile / filename, profile / filename)
    for dirname in ('input_configs', 'cache', 'dev_hdd1'):
        if not (profile / dirname).exists():
            shutil.copytree(source_profile / dirname, profile / dirname)
    if not (ROOT / 'client/cache').exists():
        shutil.copytree(SEED / 'subject/cache', ROOT / 'client/cache')
    for filename in ('prepare-client.sh', 'nvidia_icd.json'):
        shutil.copyfile(SEED / 'subject' / filename, ROOT / 'client' / filename)
    config = yaml.safe_load((profile / 'config.yml').read_text())
    assert config['Core']['PPU Decoder'] == config['Core']['SPU Decoder'] == 'Recompiler (LLVM)'
    for key, value in config['Net'].items():
        if isinstance(value, str):
            config['Net'][key] = value.replace('172.30.251.', '172.30.252.')
    assert config['Net']['DNS address'] == '172.30.252.10'
    gdb = []
    for section, values in config.items():
        if not isinstance(values, dict):
            continue
        for key in values:
            if key == 'GDB Server':
                values[key] = '127.0.0.1:2345'
                gdb.append(section + '/' + key)
    assert gdb, 'qualified GDB setting missing'
    (profile / 'config.yml').write_text(yaml.safe_dump(config, sort_keys=False))
    binary = NAS / 'transfer/d1-v2-server'
    assert hashlib.sha256(binary.read_bytes()).hexdigest() == 'dcf251a1c3f6d25590f24f067c2ebceafafebe9df61ae89effa3145f9393489f'
    shutil.copy2(binary, ROOT / 'server/bin/d1-v2-server')
    with sqlite3.connect('file:' + str(NAS / 'transfer/fixture.sqlite') + '?mode=ro', uri=True) as original:
        with sqlite3.connect(ROOT / 'server/working.sqlite') as target:
            original.backup(target)
            assert target.execute('SELECT level,light,runtime_key_hex FROM characters').fetchall() == [(40, 8, '200000000ef35ec8')]
            assert target.execute('SELECT ordinal,period_start FROM activity_checkpoints').fetchall() == [(4, 1793091600)]
            npid = yaml.safe_load((profile / 'rpcn.yml').read_text())['NPID']
            assert target.execute('UPDATE accounts SET display_name=? WHERE id=?', (npid, 'local-account')).rowcount == 1
            target.commit()
            assert target.execute('PRAGMA integrity_check').fetchone()[0] == 'ok'
            assert not target.execute('PRAGMA foreign_key_check').fetchall()
    (ROOT / 'client/runtime-env.json').write_text(json.dumps(ENV, indent=2) + '\n')
    shutil.copyfile(BASE / 'equipment/publicslots001/configure_addresses.py', ROOT / 'server/configure_addresses.py')
    (ROOT / 'server/start-server.sh').write_text('''#!/bin/bash
set -euo pipefail
python3 /run/configure_addresses.py 172.30.252.11 172.30.252.12
exec /run/bin/d1-v2-server serve -insecure-local-auth -seed none \\
 -db /run/working.sqlite -http 0.0.0.0:8080 -https 0.0.0.0:8443 \\
 -cert /run/certs/signon-wildcard.crt -key /run/certs/signon-wildcard.key \\
 -bap-main 172.30.252.10:10000 -bap-activity 172.30.252.10:30001 \\
 -stun 172.30.252.11:3478,172.30.252.11:3074 -stun-alternate-ip 172.30.252.12 \\
 -world-udp 172.30.252.10:3074 -content-base-url http://172.30.252.10:8080/retail/v1 \\
 -trace-dir /run/evidence/server/traces -metrics '' -changelog-git-dir ''
''')
    created = []
    for role, seed in seeds.items():
        config = copy.deepcopy(seed['Config'])
        config['Hostname'] = config['Domainname'] = ''
        config['Labels'] = {'d1.owner': 'environment-spawn-selection017'}
        env = dict(x.split('=', 1) for x in config['Env'])
        if role == 'client':
            env.update(ENV)
        config['Env'] = [k + '=' + v for k, v in env.items()]
        host = copy.deepcopy(seed['HostConfig'])
        host['NetworkMode'] = NETWORK
        host['Binds'] = None
        host['Mounts'] = []
        for m in seed['Mounts']:
            source, destination = m['Source'], m['Destination']
            if destination == '/run':
                source = str(ROOT / role)
            elif destination == '/run/evidence':
                source = str(NAS / 'evidence')
            elif role == 'client' and destination == '/root/.cache/rpcs3':
                source = str(ROOT / 'client/cache')
            host['Mounts'].append({'Type': 'bind', 'Source': source, 'Target': destination,
                                   'ReadOnly': not m['RW']})
        config['HostConfig'] = host
        config['Cmd'] = ['/run/prepare-client.sh'] if role == 'client' else ['/run/start-server.sh']
        ip = '172.30.252.20' if role == 'client' else '172.30.252.10'
        config['NetworkingConfig'] = {'EndpointsConfig': {NETWORK: {'IPAMConfig': {'IPv4Address': ip}}}}
        name = CLIENT if role == 'client' else SERVER
        cid = create(name, config)
        assert inspect(cid)['State']['Pid'] == 0
        created.append(dict(role=role, name=name, id=cid, ip=ip))
    receipt = dict(time_unix=time.time(), root=str(ROOT), evidence=str(NAS / 'evidence'),
                   containers=created, gdb_enabled=gdb, runtime_env=ENV,
                   fixture='accepted Council40/Light8 current-week clone; only private row1 account display-name alignment',
                   started=False, secrets_exported=False)
    (NAS / 'evidence/staging017.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt))


if __name__ == '__main__':
    main()
