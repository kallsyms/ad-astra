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

ROOT = Path('/opt/ad-astra')
os.chdir(ROOT)
lock = (ROOT / '.deploy.lock').open('w')
fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
request = json.loads(sys.stdin.buffer.readline(32768))
commit = request['commit']
if not isinstance(commit, str) or not re.fullmatch(r'[0-9a-f]{40}', commit):
    raise SystemExit('invalid commit')
username, token = request['username'], request['token']
if not isinstance(username, str) or not re.fullmatch(r'[A-Za-z0-9-]{1,100}', username):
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
new = ROOT / 'images.env.new'
new.write_text(f'IMAGE_TAG=sha-{commit}\n')
new.replace(envfile)
try:
    subprocess.run(compose + ['up', '-d', '--wait', '--wait-timeout', '120'], check=True)
    subprocess.run([str(ROOT / 'bin/check')], check=True)
except subprocess.CalledProcessError:
    if previous is not None:
        envfile.write_bytes(previous)
        subprocess.run(compose + ['up', '-d'], check=False)
    raise SystemExit('deployment failed; previous image selection restored where available')
print(f'Deployed {commit}; registry credential removed')
