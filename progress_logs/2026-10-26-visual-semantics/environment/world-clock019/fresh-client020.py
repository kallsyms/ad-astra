#!/usr/bin/env python3
"""One owned fresh-profile diagnostic; preserve the stopped original client."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import time

BASE = Path('/home/nickgregory/d1-visual-semantics-20261026/environment')
OWN = BASE / 'world-clock019'
ROOT = OWN / 'evidence/world-clock019'
OLD = 'd1-visual-semantics-environment-20261026-client'
NEW = 'd1-env-world-clock019-fresh-client'
CONTROL = '/run/world-clock019/evidence/world-clock019/bundle/control019.py'


def run(command, timeout=30):
    return subprocess.run(command, check=True, capture_output=True, text=True, timeout=timeout).stdout


def old_control(arguments):
    return run(['docker', 'exec', OLD, 'python3', CONTROL] + arguments)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


old = json.loads(run(['docker', 'inspect', OLD]))[0]
closure_path = ROOT / 'setup/bootstrap-closure019.json'
if not closure_path.exists():
    before = json.loads(old_control(['status']))
    assert before['tracked_pid'] == 253478 and before['processes'] == [{'command': 'rpcs3', 'pid': 253478}]
    old_control(['pad', 'clear', '--all'])
    old_control(['stop'])
    after = json.loads(old_control(['status']))
    assert after['processes'] == [] and after['tracked_pid'] is None
    run(['docker', 'stop', '--time', '10', OLD])
else:
    recorded = json.loads(closure_path.read_text())
    assert recorded['field_actions'] == 0 and recorded['container_pid_after'] == 0
    before, after = recorded['before'], recorded['after']
closed = json.loads(run(['docker', 'inspect', OLD]))[0]
assert closed['State']['Pid'] == 0 and not closed['State']['Running']
closure = {'time': time.time(), 'original_container': OLD, 'before': before, 'after': after,
           'container_pid_after': 0, 'field_actions': 0, 'reason': 'black bootstrap after C15/S16, no C17',
           'original_profile_preserved': str(BASE / 'client/rpcs3'),
           'full_trace_preserved': str(ROOT / 'server/traces-run-001'),
           'original_config_sha256_after': digest(BASE / 'client/rpcs3/config.yml'),
           'original_rpcn_sha256_after': digest(BASE / 'client/rpcs3/rpcn.yml')}
if not closure_path.exists():
    closure_path.write_text(json.dumps(closure, indent=2) + '\n')
profile = OWN / 'fresh-client020/rpcs3'
if profile.exists():
    assert not list(profile.iterdir()), 'only an empty setup-refusal directory may resume'
else:
    profile.mkdir(parents=True)
for name, expected in (('config.yml', 'a2619d4a7d1ef095c972aed2da553934beb7e3c4aa962a13d90b790f52325dcc'),
                       ('rpcn.yml', 'd3e560a28084162c6829aee6c129c1a783ca201dbe5ba3e39dcbcb1d29900f51')):
    # Docker reads the private root-owned backup in the stopped owned client;
    # default docker-cp ownership is the invoking host user, with no bytes logged.
    run(['docker', 'cp', OLD + ':/run/world-clock019/profile-backup019/' + name, str(profile / name)])
    assert digest(profile / name) == expected
    (profile / name).chmod(0o600)
input_source = BASE / 'client/rpcs3/input_configs/global/Default.yml'
assert input_source.is_file()
input_destination = profile / 'input_configs/global/Default.yml'
input_destination.parent.mkdir(parents=True)
shutil.copy2(input_source, input_destination)
cache = OWN / 'fresh-client020/cache'
cache.mkdir(parents=True)
prepare = OWN / 'prepare-client020.sh'
prepare.write_text('''#!/bin/bash
set -euo pipefail
ulimit -s 65536
export XDG_CONFIG_HOME=/run/client DISPLAY=:99
export RPCS3_BIN=/run/bin/rpcn34/rpcs3
export RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log
export QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms
Xvfb :99 -screen 0 1280x720x24 -nolisten tcp >/run/world-clock019/evidence/world-clock019/setup/xvfb020.log 2>&1 &
for i in {1..30}; do xdpyinfo >/dev/null 2>&1 && break; sleep .2; done
matchbox-window-manager -use_titlebar no >/run/world-clock019/evidence/world-clock019/setup/wm020.log 2>&1 &
exec sleep infinity
''')
prepare.chmod(0o755)
command = ['docker', 'create', '--name', NEW, '--network', 'd1-visual-semantics-environment-20261026',
           '--ip', '172.30.234.20', '--ipc', 'private', '--shm-size', '2g', '--cap-add', 'SYS_PTRACE',
           '--device', '/dev/dri:/dev/dri:rwm', '--entrypoint', '/bin/bash',
           '-e', 'XDG_CONFIG_HOME=/run/client', '-e', 'DISPLAY=:99',
           '-e', 'RPCS3_BIN=/run/bin/rpcn34/rpcs3', '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log',
           '-e', 'QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms',
           '-v', str(BASE) + ':/run', '-v', str(profile) + ':/run/client/rpcs3',
           '-v', str(cache) + ':/root/.cache/rpcs3',
           '-v', str(BASE / 'bin/rpcn34/rpcs3') + ':/run/bin/rpcn34/rpcs3:ro']
game_destinations = ('/run/client/rpcs3/dev_hdd0/game/NPUB31202',
                     '/run/client/rpcs3/dev_hdd0/home/00000001/exdata', '/run/client/rpcs3/dev_flash')
for destination in game_destinations:
    mounts = [mount for mount in old['Mounts'] if mount['Destination'] == destination]
    assert len(mounts) == 1 and mounts[0]['Type'] == 'bind' and not mounts[0]['RW']
    command += ['-v', mounts[0]['Source'] + ':' + destination + ':ro']
command += [old['Image'], '/run/world-clock019/prepare-client020.sh']
container_id = run(command).strip()
run(['docker', 'start', NEW])
receipt = {'time': time.time(), 'container': NEW, 'container_id': container_id, 'image': old['Image'],
           'network': '172.30.234.20', 'profile': str(profile), 'original_held_stopped': OLD,
           'copied_only_config_rpcn_default_input': True, 'cache_empty_at_create': True,
           'config_sha256': digest(profile / 'config.yml'), 'rpcn_sha256': digest(profile / 'rpcn.yml'),
           'input_sha256': digest(input_destination), 'server_unchanged': 'd1-env-world-clock019-server',
           'no_field_actions': True, 'fresh_attempt_limit': 1}
(ROOT / 'setup/fresh-client020.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(receipt))
