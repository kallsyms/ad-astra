"""One-controller standard rpcs3ctl surface for each cold083 leg."""
import argparse
import fcntl
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time

sys.path.insert(0, str(Path(__file__).resolve().parent / 'input'))
from identity_guard057 import verify

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/infrastructure/cold-s01-boolean083')
IMAGE = 'sha256:e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'


def metadata(phase, role):
    run = ROOT / ('runtime-' + phase)
    sealed = json.loads((run / 'staged083.json').read_text())['containers'][role]
    actual = json.loads(subprocess.check_output(['docker', 'inspect', sealed['id']]))[0]
    assert actual['Id'] == sealed['id'] and actual['Created'] == sealed['created']
    assert actual['Image'] == sealed['image'] == IMAGE
    labels = actual['Config']['Labels']
    assert all(labels['d1.' + key] == value for key, value in
               [('owner', 'visual_gpu_runtime'), ('trial', 'cold083'), ('phase', phase), ('role', role)])
    assert next(m for m in actual['Mounts'] if m['Destination'] == '/run')['Source'] == str(run / role)
    return actual


def identity(phase):
    run = ROOT / ('runtime-' + phase)
    lease = json.loads((run / 'lease083.json').read_text())
    return verify(run / 'server/working.sqlite', run / 'client/client/rpcs3/rpcn.yml', lease)


def execute(phase, command, role='client', timeout=90):
    actual = metadata(phase, role)
    assert actual['State']['Running'] and actual['State']['Pid'] > 0
    completed = subprocess.run(['docker', 'exec', actual['Id'], 'env',
        'XDG_RUNTIME_DIR=/tmp/runtime-root', *command], capture_output=True, text=True, timeout=timeout)
    event = dict(time=time.time(), role=role, command=command, exit=completed.returncode,
                 stdout=completed.stdout, stderr=completed.stderr)
    with (ROOT / ('runtime-' + phase) / 'controller083.jsonl').open('a') as output:
        output.write(json.dumps(event) + '\n')
    completed.check_returncode()
    return completed.stdout


def ctl(phase, *arguments):
    assert arguments and arguments[0] != 'start', 'use guarded start-game'
    if arguments[0] in ('flow', 'cursor', 'screenshot'):
        assert '--full-screen' in arguments
    return execute(phase, ['python3', '/run/tools/rpcs3ctl.py', *arguments])


def ready(phase):
    code = """import json,socket
for port in (8080,8443,10000,30001):
 s=socket.create_connection(('172.31.163.10',port),2);s.close()
print(json.dumps({'owned_server_listeners_ready':True}))
"""
    return execute(phase, ['python3', '-c', code], role='server')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('phase', choices=('A', 'B', 'A2'))
    parser.add_argument('action', choices=('guard', 'start-display', 'start-server', 'ready', 'start-game', 'ctl'))
    parser.add_argument('arguments', nargs=argparse.REMAINDER)
    args = parser.parse_args()
    with (ROOT / 'controller083.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        if args.action == 'guard':
            print(json.dumps(identity(args.phase)))
        elif args.action in ('start-display', 'start-server'):
            identity(args.phase)
            role = 'client' if args.action == 'start-display' else 'server'
            actual = metadata(args.phase, role)
            assert actual['State']['Pid'] == 0 and not actual['State']['Running']
            subprocess.run(['docker', 'start', actual['Id']], check=True)
        elif args.action == 'ready':
            print(ready(args.phase))
        elif args.action == 'start-game':
            identity(args.phase)
            ready(args.phase)
            before = json.loads(ctl(args.phase, 'status'))
            assert not before.get('processes') and before.get('tracked_pid') is None
            print(execute(args.phase, ['/bin/bash', '/run/start083.sh']))
        else:
            print(ctl(args.phase, *args.arguments))


if __name__ == '__main__':
    main()
