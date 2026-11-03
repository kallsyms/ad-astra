#!/usr/bin/env python3
"""Create only the root-leased PublicSlots containers, without starting them."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import stat
import subprocess
import time


ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001')
OLD = ROOT.parent / 'rahool-context002'
BASE = ROOT.parents[1]
EVIDENCE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/publicslots001/runtime001')
IMAGE = 'sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'
NETWORK = 'd1-equipment-rahool-context001'
DEVICES = ['/dev/nvidia0', '/dev/nvidiactl', '/dev/nvidia-modeset',
           '/dev/nvidia-uvm', '/dev/nvidia-uvm-tools']


def command(*args):
    return subprocess.check_output(args, text=True).strip()


def mount(source, destination, readonly=False):
    source = Path(source)
    if not source.exists():
        raise ValueError(f'missing mount source: {source}')
    return ['--mount', f'type=bind,src={source},dst={destination}' + (',readonly' if readonly else '')]


def main():
    network = json.loads(command('docker', 'network', 'inspect', NETWORK))[0]
    if network['Containers']:
        raise ValueError('leased bridge must be empty before creating the pair')
    for role in ('subject', 'observer', 'server'):
        name = 'd1-equipment-publicslots001-' + role
        if subprocess.run(['docker', 'inspect', name], stdout=subprocess.DEVNULL,
                          stderr=subprocess.DEVNULL).returncode == 0:
            raise ValueError(f'container already exists: {name}')
    devices = []
    for path in DEVICES:
        info = os.stat(path)
        if not stat.S_ISCHR(info.st_mode):
            raise ValueError('NVIDIA path is not a character device')
        devices.append({'path': path, 'major': os.major(info.st_rdev),
                        'minor': os.minor(info.st_rdev)})
    EVIDENCE.mkdir(parents=True, exist_ok=False)
    (EVIDENCE / 'server/publicslots001-control').mkdir(parents=True)
    for name in ('configure_addresses.py', 'nvidia_icd.json'):
        shutil.copy2(OLD / name, ROOT / name)
    server_script = (OLD / 'start-server.sh').read_text()
    server_script = server_script.replace('/run/bin/d1-v2-server', '/run/server/bin/d1-v2-server')
    server_script = server_script.replace('-seed tower-solo-gold',
                                         '-seed none -shared-tower -local-account-bindings /run/server/bindings.json')
    (ROOT / 'start-server.sh').write_text(server_script)
    containers = []
    for index, role in enumerate(('subject', 'observer')):
        owned = ROOT / role
        for name in ('prepare-client.sh', 'start-game.sh', 'nvidia_icd.json'):
            shutil.copy2(OLD / name, owned / name)
        (EVIDENCE / role).mkdir()
        source = BASE / ('identity' if role == 'subject' else 'actors')
        profile_cache = (ROOT.parent / 'rahool-context001/client/rpcs3/cache'
                         if role == 'subject' else source / 'client/rpcs3/cache')
        args = ['docker', 'create', '--name', 'd1-equipment-publicslots001-' + role,
                '--network', NETWORK, '--ip', f'172.30.252.{20 + index}',
                '--mac-address', f'02:42:ac:1e:fc:{20 + index:02x}',
                '--gpus', 'all', '--memory', '10g', '--shm-size', '2g',
                '--cap-add', 'SYS_PTRACE', '--security-opt', 'label=disable',
                '-e', 'NVIDIA_DRIVER_CAPABILITIES=all', '-e', 'XDG_CONFIG_HOME=/run/client',
                '-e', 'DISPLAY=:99', '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log']
        for path in DEVICES:
            args += ['--device', path]
        for source_path, destination, readonly in (
                (owned, '/run', False),
                (EVIDENCE / role, '/run/evidence', False),
                ('/tmp/d1-visual-semantics-20261026/source/tools', '/run/tools', True),
                (source / 'bin/rpcn34/rpcs3', '/run/rpcs3', True),
                (source / 'cache', '/root/.cache/rpcs3', False),
                (source / 'client/rpcs3/dev_hdd1', '/run/client/rpcs3/dev_hdd1', False),
                (profile_cache, '/run/client/rpcs3/cache', False),
                ('/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_hdd0/game/NPUB31202',
                 '/run/client/rpcs3/dev_hdd0/game/NPUB31202', True),
                ('/home/nickgregory/d1-shared-runtime/current-ps3-1.24/config-lower/dev_flash',
                 '/run/client/rpcs3/dev_flash', True),
                ('/home/nickgregory/d1-presentation-pass-20261017/venus-mars-native/client/upper/dev_hdd0/home/00000001/exdata',
                 '/run/client/rpcs3/dev_hdd0/home/00000001/exdata', True)):
            args += mount(source_path, destination, readonly)
        args += ['--entrypoint', '/bin/bash', IMAGE, '/run/prepare-client.sh']
        containers.append({'role': role, 'id': command(*args), 'command': args})
    args = ['docker', 'create', '--name', 'd1-equipment-publicslots001-server',
            '--network', NETWORK, '--ip', '172.30.252.10', '--cap-add', 'NET_ADMIN']
    for source, destination, readonly in (
            (ROOT, '/run', False), (EVIDENCE, '/run/evidence', False),
            ('/home/nickgregory/d1-presentation-pass-20261017/venus-mars-native/certs', '/run/certs', True)):
        args += mount(source, destination, readonly)
    args += ['--entrypoint', '/bin/bash', IMAGE, '/run/start-server.sh']
    containers.append({'role': 'server', 'id': command(*args), 'command': args})
    for item in containers:
        value = json.loads(command('docker', 'inspect', item['id']))[0]
        if value['State']['Status'] != 'created' or value['State']['Pid'] != 0:
            raise ValueError('staging unexpectedly started a container')
        item['state'] = value['State']['Status']
        item['pid'] = value['State']['Pid']
        item['devices'] = value['HostConfig']['Devices']
    record = {'time_unix': time.time(), 'root': str(ROOT), 'evidence': str(EVIDENCE),
              'network': NETWORK, 'image': IMAGE, 'devices': devices,
              'containers': containers, 'no_runtime_started': True,
              'binary_sha256': hashlib.sha256((ROOT / 'server/bin/d1-v2-server').read_bytes()).hexdigest(),
              'memory': [line for line in Path('/proc/meminfo').read_text().splitlines()
                         if line.startswith(('MemTotal:', 'MemAvailable:'))]}
    (ROOT / 'runtime-staging001.json').write_text(json.dumps(record, indent=2) + '\n')
    print(json.dumps({key: record[key] for key in ('evidence', 'devices', 'binary_sha256', 'memory', 'no_runtime_started')}))
    print(json.dumps([{'role': value['role'], 'id': value['id'], 'state': value['state'],
                       'pid': value['pid']} for value in containers]))


if __name__ == '__main__':
    main()
