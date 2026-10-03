"""Run on a3950x for the already prepared, dedicated acceptance containers.

--inspect verifies an existing run without repairing or starting anything.
Default verifies stopped emulator ownership, repairs only stale display state,
checks trial aliases/configuration, then starts the custom emulator once.
Container start and trial DB/binary preparation remain separate explicit steps.
"""
import argparse
import json
import subprocess
import time

CLIENT = 'd1-generated-client2-20260926'
SERVER = 'd1-generated-server-20260926'
ELF = '/config-lower/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf'
parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--inspect', action='store_true')
parser.add_argument('--client', type=int, choices=[1,2], required=True)
args = parser.parse_args()
CLIENT = f"d1-generated-client{args.client}-20260926"

def run(argv, **kwargs):
    return subprocess.run(argv, check=True, text=True, capture_output=True, **kwargs).stdout

def client(*argv):
    return run(['docker', 'exec', '-e', 'DISPLAY=:99', '-e',
                'QT_QPA_PLATFORM_PLUGIN_PATH=/usr/plugins/platforms', CLIENT, *argv])

for container in (CLIENT, SERVER):
    assert run(['docker', 'inspect', container, '--format', '{{.State.Running}}']).strip() == 'true'
status = json.loads(client('python3', '/run/tools/rpcs3ctl.py', 'status'))
if not args.inspect and status['processes']:
    raise RuntimeError('Owned emulator already exists; resume it rather than launch again')

pid = run(['docker', 'inspect', SERVER, '--format', '{{.State.Pid}}']).strip()
addresses = json.loads(run(['sudo', '-n', 'nsenter', '-t', pid, '-n', 'ip', '-j', 'addr', 'show', 'eth0']))
local = {item['local'] for device in addresses for item in device['addr_info']}
for address in ('172.29.26.10', '172.29.26.11', '172.29.26.12'):
    if address not in local:
        raise RuntimeError('Trial alias missing before emulator launch: ' + address)
network = client('python3', '/run/tools/rpcs3ctl.py', 'network')
if '172.29.26.10' not in network or '172.29.26.11' not in network:
    raise RuntimeError('Client redirection does not match this owned server/STUN')
config = client('cat', '/root/.config/rpcs3/config.yml')
for expected in ('PPU Decoder: Recompiler (LLVM)', 'SPU Decoder: Recompiler (LLVM)'):
    if expected not in config:
        raise RuntimeError('Missing normal gameplay configuration: ' + expected)

if args.inspect:
    client('xdpyinfo')
else:
    repair = r'''
from pathlib import Path
import subprocess, os, time
running = subprocess.run(['pgrep', '-x', 'Xvfb'], capture_output=True).returncode == 0
if not running:
    for path in ('/tmp/.X99-lock', '/tmp/.X11-unix/X99'):
        Path(path).unlink(missing_ok=True)
    with open('/run/shots/xvfb.log', 'ab') as log:
        subprocess.Popen(['Xvfb', ':99', '-screen', '0', '1280x720x24'], stdout=log, stderr=log, start_new_session=True)
for _ in range(20):
    if subprocess.run(['xdpyinfo'], capture_output=True).returncode == 0:
        break
    time.sleep(.5)
else:
    raise RuntimeError('Owned display is unhealthy; do not start RPCS3')
if subprocess.run(['pgrep', '-x', 'matchbox-window'], capture_output=True).returncode != 0:
    with open('/run/shots/wm.log', 'ab') as log:
        subprocess.Popen(['matchbox-window-manager'], stdout=log, stderr=log, start_new_session=True)
'''
    client('python3', '-c', repair)
    print(client('python3', '/run/tools/rpcs3ctl.py', 'start', '--rpcs3', '/run/rpcs3',
                 '--boot-path', ELF, '--wait-pine', '20'))
    status = json.loads(client('python3', '/run/tools/rpcs3ctl.py', 'status'))
print(json.dumps({'time': time.time(), 'inspect_only': args.inspect,
                  'display': 'verified xdpyinfo', 'network_aliases': sorted(local),
                  'decoders': 'PPU LLVM / SPU LLVM', 'status': status}, indent=2))
