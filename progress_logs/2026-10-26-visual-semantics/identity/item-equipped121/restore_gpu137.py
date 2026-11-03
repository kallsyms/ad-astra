#!/usr/bin/env python3
"""Preserve the failed owned client and restore the source GPU request exactly."""
import copy
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/identity/item-equipped121')
ACTOR_CLIENT = '9e84ab36b95e275cf10b47e872f06bbb96f034c680ca04e1726b0c42b4fda16c'


def inspect(cid):
    return json.loads(subprocess.check_output(['docker', 'inspect', cid]))[0]


def main():
    output = ROOT / 'runtime-package137.json'
    if output.exists():
        raise FileExistsError(output)
    status = json.loads(json.loads((ROOT / 'evidence/setup001/native-status136.command.json').read_text())['stdout'])
    assert status['processes'] == [] and status['tracked_pid'] is None
    package = json.loads((ROOT / 'runtime-staged122.json').read_text())
    row = next(row for row in package['containers'] if row['name'].endswith('client'))
    old = inspect(row['id'])
    assert old['Config']['Labels']['d1.visual.owner'] == 'identity-item-equipped121'
    source = inspect(ACTOR_CLIENT)
    expected_request = [{'Driver': '', 'Count': -1, 'DeviceIDs': None,
                         'Capabilities': [['gpu']], 'Options': {}}]
    assert source['HostConfig']['DeviceRequests'] == expected_request
    assert not old['HostConfig']['DeviceRequests']
    saved = ROOT / 'evidence/failed-native130'
    saved.mkdir()
    for relative in ['.d1/rpcs3.log', 'client/rpcs3/RPCS3.log',
                     'client/rpcs3/config.yml']:
        shutil.copyfile(ROOT / relative, saved / relative.replace('/', '_'))
    subprocess.run(['docker', 'stop', '--time', '10', old['Id']], check=True,
                   capture_output=True, text=True, timeout=25)
    closed = inspect(old['Id'])
    assert not closed['State']['Running'] and closed['State']['Pid'] == 0
    subprocess.run(['docker', 'rename', old['Id'], row['name'] + '-no-gpu137'], check=True)

    h = old['HostConfig']
    argv = ['docker', 'create', '--name', row['name'], '--network', h['NetworkMode'],
            '--ip', '172.30.233.20', '--gpus', 'all', '--memory', str(h['Memory']),
            '--shm-size', str(h['ShmSize']), '--label', 'd1.visual.owner=identity-item-equipped121',
            '--label', 'd1.visual.root=' + str(ROOT)]
    for capability in h.get('CapAdd') or []:
        argv += ['--cap-add', capability]
    for option in h.get('SecurityOpt') or []:
        argv += ['--security-opt', option]
    for value in old['Config'].get('Env') or []:
        argv += ['--env', value]
    for mount in old['Mounts']:
        argv += ['--mount', 'type=bind,src=' + mount['Source'] + ',dst=' + mount['Destination']
                 + (',readonly' if not mount['RW'] else '')]
    for device in h['Devices']:
        argv += ['--device', device['PathOnHost'] + ':' + device['PathInContainer']
                 + ':' + device['CgroupPermissions']]
    argv += [old['Image'], '/run/prepare-client121.sh']
    cid = subprocess.check_output(argv, text=True).strip()
    new = inspect(cid)
    assert new['State']['Pid'] == 0 and not new['State']['Running']
    assert new['HostConfig']['DeviceRequests'] == expected_request
    for key in ['Devices', 'Runtime', 'Memory', 'ShmSize', 'CapAdd', 'SecurityOpt', 'NetworkMode']:
        assert new['HostConfig'][key] == h[key], key
    assert sorted(new['Mounts'], key=lambda row: row['Destination']) == sorted(
        old['Mounts'], key=lambda row: row['Destination'])
    assert dict(value.split('=', 1) for value in new['Config']['Env']) == dict(
        value.split('=', 1) for value in old['Config']['Env'])
    successor = copy.deepcopy(package)
    next(row for row in successor['containers'] if row['name'].endswith('client'))['id'] = cid
    successor['predecessor_package_sha256'] = hashlib.sha256((ROOT / 'runtime-staged122.json').read_bytes()).hexdigest()
    successor['gpu_correction'] = dict(old_client_id=old['Id'], old_client_state=closed['State'],
                                       restored_exact_DeviceRequests=expected_request,
                                       held='image, env, all mounts, explicit devices and other guarded host settings; DB/profile/config inputs unchanged')
    successor['state'] = 'new corrected client created/PID0; same own server remains running; no game action'
    output.write_text(json.dumps(successor, indent=2) + '\n')
    close = (ROOT / 'close_runtime123.py').read_text().replace(
        'runtime-staged122.json', 'runtime-package137.json').replace(
        'closure123.json', 'closure138.json').replace('native-stop123', 'native-stop138').replace(
        'native-closed-status123', 'native-closed-status138')
    (ROOT / 'close_runtime138.py').write_text(close)
    print(json.dumps(dict(package=str(output), client_id=cid,
                          sha256=hashlib.sha256(output.read_bytes()).hexdigest())))


if __name__ == '__main__':
    main()
