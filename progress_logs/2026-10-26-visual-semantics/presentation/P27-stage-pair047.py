"""Stage the isolated Name160 pair; no native/server start and no secrets exported."""
import copy
import hashlib
import http.client
import json
import os
from pathlib import Path
import shutil
import socket
import sqlite3
import subprocess
import time
import urllib.parse
import yaml

BASE = Path('/home/nickgregory/d1-visual-semantics-20261026')
ROOT = BASE / 'presentation/name160-resource6-047'
NETWORK = 'd1-presentation-name160-047'
SEED_DB = BASE / 'equipment/publicslots001/server/closed-publicslots003.sqlite'
DB_SHA = 'ea0e94acfa261157218cda2e1d5565cf727906ac64ff2fd3e31c5060b3671839'
SEEDS = {'subject': ('d1-identity-clan047-client001', BASE / 'identity-clan-tag047', 'local-account'),
         'observer': ('d1-equipment-publicslots004-observer', BASE / 'equipment/publicslots001/observer', 'presentation-shared')}
RUNTIME_ENV = {'XDG_CONFIG_HOME': '/run/client', 'DISPLAY': ':99', 'RPCS3_BIN': '/run/rpcs3',
               'RPCS3_RUNTIME_LOG': '/run/client/rpcs3/RPCS3.log', 'NVIDIA_DRIVER_CAPABILITIES': 'all'}

class DockerConnection(http.client.HTTPConnection):
    def connect(self):
        self.sock = socket.socket(socket.AF_UNIX, socket.SOCK_STREAM)
        self.sock.connect('/var/run/docker.sock')

def api(method, path, body):
    connection = DockerConnection('localhost')
    connection.request(method, path, json.dumps(body), {'Content-Type': 'application/json'})
    response = connection.getresponse()
    payload = json.loads(response.read())
    assert response.status < 300, (response.status, payload)
    connection.close()
    return payload

def inspect(name):
    return json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]

def main():
    assert not ROOT.exists()
    specs = {role: inspect(values[0]) for role, values in SEEDS.items()}
    server = inspect('d1-equipment-publicslots004-server')
    assert all(not item['State']['Running'] and item['State']['Pid'] == 0 for item in [*specs.values(), server])
    networks = json.loads(subprocess.check_output(['docker', 'network', 'ls', '--format', '{{json .}}'], text=True).replace('}\n{', '},{').join(['[', ']']))
    for item in networks:
        net = json.loads(subprocess.check_output(['docker', 'network', 'inspect', item['ID']]))[0]
        if any(row.get('Subnet') in ('172.30.251.0/24', '172.30.252.0/24') for row in (net['IPAM']['Config'] or [])):
            assert not net['Containers'], 'seed or new subnet still has active ownership'
            assert all(row.get('Subnet') != '172.30.251.0/24' for row in (net['IPAM']['Config'] or [])), 'new subnet already allocated'
    assert hashlib.sha256(SEED_DB.read_bytes()).hexdigest() == DB_SHA
    ROOT.mkdir(parents=True)
    (ROOT / 'server/bin').mkdir(parents=True)
    (ROOT / 'evidence/server').mkdir(parents=True)
    with sqlite3.connect('file:' + str(SEED_DB) + '?mode=ro', uri=True) as original:
        with sqlite3.connect(ROOT / 'server/working.sqlite') as output:
            original.backup(output)
        for role, (_, source, account) in SEEDS.items():
            npid = yaml.safe_load((source / 'client/rpcs3/rpcn.yml').read_text())['NPID']
            assert original.execute('SELECT display_name FROM accounts WHERE id=?', (account,)).fetchone()[0] == npid
    records = []
    active = [inspect(name) for name in subprocess.check_output(['docker', 'ps', '-q'], text=True).split()]
    for role, (_, source, _) in SEEDS.items():
        profile = ROOT / role / 'client/rpcs3'
        profile.mkdir(parents=True)
        for filename in ('config.yml', 'ipc.yml', 'rpcn.yml', 'games.yml'):
            shutil.copyfile(source / 'client/rpcs3' / filename, profile / filename)
        shutil.copytree(source / 'client/rpcs3/input_configs', profile / 'input_configs')
        for target, destination in [('nvidia_icd.json', ROOT / role / 'nvidia_icd.json'), ('prepare-client.sh', ROOT / role / 'prepare-client.sh')]:
            shutil.copyfile(source / target, destination)
        mounts = {row['Destination']: row for row in specs[role]['Mounts']}
        for destination, suffix in [('/root/.cache/rpcs3', 'cache'), ('/run/client/rpcs3/cache', 'client/rpcs3/cache'), ('/run/client/rpcs3/dev_hdd1', 'client/rpcs3/dev_hdd1')]:
            origin = Path(mounts[destination]['Source']) if destination in mounts else source / suffix
            assert origin.is_dir()
            assert not any(row['RW'] and Path(row['Source']) == origin for item in active for row in item['Mounts'])
            shutil.copytree(origin, ROOT / role / suffix)
        (ROOT / 'evidence' / role).mkdir()
        c = yaml.safe_load((profile / 'config.yml').read_text())
        assert c['Core']['PPU Decoder'] == c['Core']['SPU Decoder'] == 'Recompiler (LLVM)'
        assert c['Video']['Renderer'] == 'Vulkan'
        assert c['Net']['DNS address'] == '172.30.252.10'
        for key, value in c['Net'].items():
            if isinstance(value, str): c['Net'][key] = value.replace('172.30.252.', '172.30.251.')
        (profile / 'config.yml').write_text(yaml.safe_dump(c, sort_keys=False))
        records.append({'role': role, 'profile_SHA256': hashlib.sha256((profile / 'config.yml').read_bytes()).hexdigest(), 'RPCN_DB_name_match': True})
    subprocess.run(['docker', 'network', 'create', '--subnet', '172.30.251.0/24', NETWORK], check=True, stdout=subprocess.DEVNULL)
    shutil.copyfile(BASE / 'equipment/publicslots001/configure_addresses.py', ROOT / 'configure_addresses.py')
    bindings = {'172.30.251.20': 'local-account', '172.30.251.21': 'presentation-shared'}
    (ROOT / 'server/bindings.json').write_text(json.dumps(bindings) + '\n')
    script = (BASE / 'equipment/publicslots001/start-server-session004.sh').read_text().replace('session004.sqlite', 'working.sqlite').replace('d1-v2-server-session004', 'd1-v2-server-name160').replace('trace004', 'trace047').replace('172.30.252.', '172.30.251.')
    (ROOT / 'start-server.sh').write_text(script)
    created = []
    for role, seed in [*specs.items(), ('server', server)]:
        config = copy.deepcopy(seed['Config'])
        for key in ('Hostname', 'Domainname'):
            config[key] = ''
        config['Labels'] = {'d1.owner': 'presentation-name160-047'}
        env = dict(row.split('=', 1) for row in config['Env'])
        if role != 'server': env.update(RUNTIME_ENV)
        config['Env'] = [key + '=' + value for key, value in env.items()]
        host = copy.deepcopy(seed['HostConfig'])
        host['NetworkMode'] = NETWORK
        host['Binds'] = None
        host['Mounts'] = []
        for row in seed['Mounts']:
            src, dst = row['Source'], row['Destination']
            if dst == '/run': src = str(ROOT if role == 'server' else ROOT / role)
            elif dst == '/run/evidence': src = str(ROOT / 'evidence' if role == 'server' else ROOT / 'evidence' / role)
            elif role != 'server' and dst in ('/root/.cache/rpcs3', '/run/client/rpcs3/cache', '/run/client/rpcs3/dev_hdd1'):
                suffix = {'/root/.cache/rpcs3': 'cache', '/run/client/rpcs3/cache': 'client/rpcs3/cache', '/run/client/rpcs3/dev_hdd1': 'client/rpcs3/dev_hdd1'}[dst]
                src = str(ROOT / role / suffix)
            host['Mounts'].append({'Type': 'bind', 'Source': src, 'Target': dst, 'ReadOnly': not row['RW']})
        if role == 'subject' and not any(row['Target'] == '/run/evidence' for row in host['Mounts']):
            host['Mounts'].append({'Type': 'bind', 'Source': str(ROOT / 'evidence/subject'), 'Target': '/run/evidence', 'ReadOnly': False})
        config['HostConfig'] = host
        config['Cmd'] = ['/run/start-server.sh'] if role == 'server' else ['/run/prepare-client.sh']
        ip = {'server': '172.30.251.10', 'subject': '172.30.251.20', 'observer': '172.30.251.21'}[role]
        config['NetworkingConfig'] = {'EndpointsConfig': {NETWORK: {'IPAMConfig': {'IPv4Address': ip}}}}
        name = 'd1-presentation-name160-047-' + role
        result = api('POST', '/v1.47/containers/create?name=' + urllib.parse.quote(name), config)
        actual = inspect(result['Id'])
        assert actual['State']['Pid'] == 0 and actual['State']['Status'] == 'created'
        if role != 'server': assert len(actual['HostConfig']['Devices']) == 5
        created.append({'role': role, 'name': name, 'id': actual['Id'], 'state': 'created/PID0', 'ip': ip})
    receipt = {'id': 'P27-name160-pair-staging047', 'time_unix': time.time(), 'root': str(ROOT), 'seed_db_sha256': DB_SHA, 'profiles': records, 'containers': created,
               'runtime_env': RUNTIME_ENV, 'secrets_exported': False, 'no_runtime_started': True, 'ordinary_page_names_held': True, 'synthetic_projection_pending': 'authorized subject resource6 DisplayName P27 ALPHA only; production guards held'}
    (ROOT / 'evidence/setup047.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps(receipt))

if __name__ == '__main__':
    main()
