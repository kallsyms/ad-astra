#!/usr/bin/env python3
"""Forced SSH command: pull this repository's images, then restart its services.
Install root-owned at /opt/ad-astra/bin/deploy-from-ci. The SSH key must use
restrict,command="/opt/ad-astra/bin/deploy-from-ci" in authorized_keys.
"""
import fcntl
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tempfile
import time

ROOT = Path('/opt/ad-astra')


def acquire_lock(path: Path, timeout_seconds: float = 60.0):
    lock = path.open('a')
    deadline = time.monotonic() + timeout_seconds
    while True:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
            return lock
        except BlockingIOError:
            if time.monotonic() >= deadline:
                lock.close()
                raise SystemExit(f'timed out waiting for deploy lock {path}')
            time.sleep(1.0)


def write_atomic(path: Path, data: bytes) -> None:
    tmp = path.with_name(f'{path.name}.new')
    tmp.write_bytes(data)
    tmp.replace(path)


os.chdir(ROOT)
lock = acquire_lock(ROOT / '.deploy.lock')
request = json.loads(sys.stdin.buffer.readline(32768))
commit = request['commit']
if not isinstance(commit, str) or not re.fullmatch(r'[0-9a-f]{40}', commit):
    raise SystemExit('invalid commit')
username, token = request['username'], request['token']
if not isinstance(username, str) or not re.fullmatch(r'[A-Za-z0-9_.\[\]-]{1,100}', username):
    raise SystemExit('invalid registry username')
if not isinstance(token, str) or not 10 <= len(token) <= 16000 or '\n' in token:
    raise SystemExit('invalid registry credential')
envfile = ROOT / 'images.env'
previous = envfile.read_bytes() if envfile.exists() else None
compose = ['docker', 'compose', '--env-file', 'config/deployment.env', '--env-file', 'images.env']
with tempfile.TemporaryDirectory(prefix='ad-astra-registry-', dir='/run') as config:
    env = dict(os.environ, DOCKER_CONFIG=config)
    subprocess.run(['docker', 'login', 'ghcr.io', '-u', username, '--password-stdin'],
                   input=token.encode(), env=env, check=True, stdout=subprocess.DEVNULL)
    # Pull both images before touching the running deployment.
    for name in ('d1-server', 'auth'):
        subprocess.run(['docker', 'pull', f'ghcr.io/kallsyms/ad-astra/{name}:sha-{commit}'], env=env, check=True)
# Temporary Docker config, including the token, has now been removed.
if previous is not None:
    subprocess.run([str(ROOT / 'bin/backup')], check=True)
write_atomic(envfile, f'IMAGE_TAG=sha-{commit}\n'.encode())
try:
    subprocess.run(compose + ['up', '-d', '--wait', '--wait-timeout', '120'], check=True)
    subprocess.run([str(ROOT / 'bin/check')], check=True)
except subprocess.CalledProcessError as err:
    if previous is None:
        raise SystemExit(f'deployment failed ({err}); no previous image selection to restore')
    print(f'Deployment failed ({err}); rolling back to previous image selection...', file=sys.stderr, flush=True)
    write_atomic(envfile, previous)
    rollback_up = subprocess.run(compose + ['up', '-d', '--wait', '--wait-timeout', '120'], check=False)
    rollback_check = None
    if rollback_up.returncode == 0:
        rollback_check = subprocess.run([str(ROOT / 'bin/check')], check=False)
    if rollback_up.returncode == 0 and rollback_check is not None and rollback_check.returncode == 0:
        raise SystemExit('deployment failed; rollback to previous image selection succeeded and passed health checks')
    check_rc = rollback_check.returncode if rollback_check is not None else 'skipped'
    raise SystemExit(
        f'deployment failed; rollback to previous image selection FAILED '
        f'(compose rc={rollback_up.returncode}, check rc={check_rc})'
    )
print(f'Deployed {commit}; registry credential removed')
