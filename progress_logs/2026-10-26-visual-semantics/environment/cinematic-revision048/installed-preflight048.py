"""Prepare the owned client and test its exact entry before any native boot."""
import json
from pathlib import Path
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment-cinematic-revision048')
CLIENT = 'd1-env-revision048-client'
ENV = json.loads((ROOT / 'runtime048.json').read_text())


def execute(arguments, output, timeout):
    command = ['docker', 'exec']
    for key, value in sorted(ENV.items()):
        command += ['-e', f'{key}={value}']
    command += [CLIENT, *arguments]
    with output.open('xb') as stream:
        subprocess.run(command, stdout=stream, stderr=subprocess.STDOUT,
                       timeout=timeout, check=True)


state = json.loads(subprocess.check_output(['docker', 'inspect', CLIENT]))[0]
assert not state['State']['Running'] and state['State']['Pid'] == 0
assert state['HostConfig']['Tmpfs']['/var/lib/apt/lists'] == 'rw,size=512m'
assert state['HostConfig']['Tmpfs']['/var/cache/apt'] == 'rw,size=128m'
subprocess.run(['docker', 'start', CLIENT], check=True, stdout=subprocess.DEVNULL)
time.sleep(1)
setup = ROOT / 'evidence/setup'
execute(['bash', '-lc', 'apt-get update -qq && apt-get install -y --no-install-recommends pulseaudio pulseaudio-utils'],
        setup / 'dependency-install048.log', 180)
execute(['python3', '/run/entry/pulse048.py'], setup / 'pulse-command048.log', 10)
execute(['python3', '/run/entry/cli048_test.py'], setup / 'actual-image-cli048.json', 30)
execute(['python3', '/run/entry/client-preflight048.py'], setup / 'preflight-command048.log', 60)
print(json.dumps({'status': 'pass', 'actual_image_whole_entry': True,
                  'recorder_import_network_reader_checks': True, 'native_started': False}))
