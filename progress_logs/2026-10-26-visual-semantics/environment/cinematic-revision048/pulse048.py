#!/usr/bin/env python3
"""Start one private null sink inside the owned client container only."""
import json
import os
from pathlib import Path
import subprocess
import time
ROOT = Path("/run/evidence")

def environment():
    return dict(os.environ, **json.loads(Path("/run/runtime048.json").read_text()))

directory = Path('/run/world-clock019/pulse020')
directory.mkdir(parents=True, exist_ok=True)
assert not (directory / 'native').exists() and not (directory / 'pid.json').exists()
command = ['pulseaudio', '-n', '--daemonize=no', '--exit-idle-time=-1', '--disallow-exit',
           '--disable-shm', '--log-target=file:' + str(directory / 'pulse.log'),
           '-L', 'module-native-protocol-unix socket=' + str(directory / 'native') + ' auth-anonymous=1',
           '-L', 'module-null-sink sink_name=envclock019 rate=48000']
process = subprocess.Popen(command, env=environment(), stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
deadline = time.monotonic() + 5
while not (directory / 'native').exists():
    assert process.poll() is None
    if time.monotonic() >= deadline:
        raise RuntimeError('owned Pulse socket readiness timeout')
    time.sleep(0.1)
info = subprocess.run(['pactl', '-s', environment()['PULSE_SERVER'], 'info'],
                      env=environment(), capture_output=True, text=True, timeout=3, check=True).stdout
assert 'Default Sink: envclock019' in info
start = Path(f'/proc/{process.pid}/stat').read_text().rsplit(')', 1)[1].split()[19]
receipt = {'pid': process.pid, 'starttime': int(start), 'socket': str(directory / 'native'),
           'command': command, 'default_sink': 'envclock019', 'private_null_sink_ready': True,
           'host_audio_changed': False, 'started_unix': time.time()}
(directory / 'pid.json').write_text(json.dumps(receipt, indent=2) + '\n')
(ROOT / 'setup/pulse048.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(receipt))
