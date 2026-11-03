#!/usr/bin/env python3
"""Read-only readiness of the owned ENV234 container; never starts RPCS3."""
import hashlib
import json
from pathlib import Path
import subprocess
import time

ROOT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/world-clock019')
ROOT.mkdir(parents=True, exist_ok=True)
CONTAINER = 'd1-visual-semantics-environment-20261026-client'
ENVIRONMENT = {
    'XDG_CONFIG_HOME': '/run/client', 'DISPLAY': ':99',
    'RPCS3_RUNTIME_LOG': '/run/client/rpcs3/RPCS3.log',
    'QT_QPA_PLATFORM_PLUGIN_PATH': '/usr/plugins/platforms',
    'RPCS3_BIN': '/run/bin/rpcn34/rpcs3',
}


def run(arguments, timeout=20):
    started = time.time()
    result = subprocess.run(arguments, capture_output=True, text=True, timeout=timeout)
    return {'started': started, 'finished': time.time(), 'returncode': result.returncode,
            'stdout': result.stdout, 'stderr': result.stderr}


def child(arguments, timeout=20):
    command = ['docker', 'exec']
    for name, value in ENVIRONMENT.items():
        command += ['-e', name + '=' + value]
    return run(command + [CONTAINER] + arguments, timeout)


raw = run(['docker', 'inspect', CONTAINER])
if raw['returncode']:
    raise RuntimeError(raw['stderr'])
inspect = json.loads(raw['stdout'])[0]
receipt = {
    'container': CONTAINER, 'image': inspect['Image'],
    'state': {key: inspect['State'][key] for key in ('Status', 'Running', 'Pid')},
    'network': {name: data['IPAddress'] for name, data in inspect['NetworkSettings']['Networks'].items()},
    'devices': inspect['HostConfig']['Devices'], 'shm_size': inspect['HostConfig']['ShmSize'],
    'mounts': [{key: mount[key] for key in ('Type', 'Source', 'Destination', 'RW')} for mount in inspect['Mounts']],
    'shared_runtime_environment': ENVIRONMENT,
    'binary': child(['sha256sum', '/run/bin/rpcn34/rpcs3']),
    'status': child(['python3', '/run/tools/rpcs3ctl.py', 'status']),
    'display': child(['xdpyinfo', '-display', ':99']),
    'vulkan_enumeration': child(['vulkaninfo', '--summary']),
    'profile_hashes': child(['sha256sum', '/run/client/rpcs3/config.yml', '/run/client/rpcs3/rpcn.yml']),
    'scope': 'enumeration/display/config readiness only; actual RPCS3-used renderer and native advancement unqualified',
    'runtime_started': False,
}
receipt['display']['stdout'] = receipt['display']['stdout'][:400]
path = ROOT / 'epyc-readiness019.json'
path.write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps({'path': str(path), 'sha256': hashlib.sha256(path.read_bytes()).hexdigest(),
                  'state': receipt['state'], 'runtime_started': False,
                  'status': receipt['status']['stdout'], 'binary': receipt['binary']['stdout']}))
