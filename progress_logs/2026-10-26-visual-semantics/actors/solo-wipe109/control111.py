"""Exact owned111 container control; immutable recipe checked before each call."""
import json
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parent.parent


def metadata(role):
    staged = json.loads((ROOT / 'evidence/staged111.json').read_text())
    expected = json.loads((ROOT / f'evidence/inspect-staged111-{role}.private.json').read_text())
    current = json.loads(subprocess.check_output(['docker', 'inspect', staged[role]]))[0]
    for name in ('Id', 'Created', 'Image'):
        if current[name] != expected[name]:
            raise RuntimeError('owned111 immutable container recipe changed: ' + name)
    if sorted(current['Mounts'], key=lambda item: item['Destination']) != sorted(expected['Mounts'], key=lambda item: item['Destination']):
        raise RuntimeError('owned111 immutable mount recipe changed')
    for name in ('Env', 'Cmd', 'Entrypoint', 'Labels'):
        if current['Config'][name] != expected['Config'][name]:
            raise RuntimeError('owned111 container config changed: ' + name)
    return current


def execute(argv, *, role='client', timeout=30, check=True):
    current = metadata(role)
    if not current['State']['Running'] or current['State']['Pid'] <= 0 or current['State']['OOMKilled']:
        raise RuntimeError('owned111 container is not healthy: ' + role)
    result = subprocess.run(['docker', 'exec', '-e', 'XDG_RUNTIME_DIR=/tmp/runtime-root',
                             '-e', 'PYTHONPATH=/run/tools:/run/input', current['Id'], *map(str, argv)],
                            capture_output=True, text=True, timeout=timeout)
    if check:
        result.check_returncode()
    return result


def ctl(*args, timeout=30, check=True):
    return execute(['python3', '/run/tools/rpcs3ctl.py', *map(str, args)], timeout=timeout, check=check)


def start(role):
    current = metadata(role)
    if current['State']['Pid'] != 0 or current['State']['Running']:
        raise RuntimeError('owned111 start requires stopped exact container')
    subprocess.run(['docker', 'start', current['Id']], check=True, stdout=subprocess.DEVNULL)
    return metadata(role)
