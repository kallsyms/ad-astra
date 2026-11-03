#!/usr/bin/env python3
"""Actual-image preflight under the shared ENV234 runtime environment."""
import hashlib
import importlib
import json
import os
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path('/run/world-clock019/evidence/world-clock019')
BUNDLE = ROOT / 'bundle'
TOOLS = BUNDLE / 'tools'
ENV = dict(os.environ, XDG_CONFIG_HOME='/run/client', DISPLAY=':99',
           RPCS3_RUNTIME_LOG='/run/client/rpcs3/RPCS3.log',
           QT_QPA_PLATFORM_PLUGIN_PATH='/usr/plugins/platforms', RPCS3_BIN='/run/bin/rpcn34/rpcs3')
sys.path.insert(0, str(TOOLS))


def run(arguments, timeout=15):
    result = subprocess.run(arguments, env=ENV, capture_output=True, text=True, timeout=timeout)
    if result.returncode:
        raise RuntimeError(f'preflight command refused: {arguments!r}: {result.stderr[:1000]}')
    return result.stdout


manifest = json.loads((BUNDLE / 'tools-manifest019.json').read_text())
for name, digest in manifest.items():
    path = TOOLS / name
    assert hashlib.sha256(path.read_bytes()).hexdigest() == digest
for name in ('rpcs3ctl', 'rpcs3_memory', 'rpcs3_assist_probe', 'rpcs3_transition_state',
             'rpcs3_sensor_catalog', 'rpcs3_vitals'):
    importlib.import_module(name)
canaries = []
for relative in ('', 'setup', 'requests', 'native019', 'originals', 'movie', 'server'):
    directory = ROOT / relative
    assert directory.is_dir()
    canary = directory / f'.uid-canary019-{os.getpid()}'
    with canary.open('xb') as stream:
        stream.write(b'create\n')
    with canary.open('ab') as stream:
        stream.write(b'append\n')
    assert canary.read_bytes() == b'create\nappend\n'
    canary.unlink()
    canaries.append(str(directory))
binary = Path(ENV['RPCS3_BIN'])
assert hashlib.sha256(binary.read_bytes()).hexdigest() == 'fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a'
status = json.loads(run(['python3', str(TOOLS / 'rpcs3ctl.py'), 'status']))
assert status['processes'] == [] and status['tracked_pid'] is None
tests = run(['python3', str(BUNDLE / 'world-clock-reader019-test.py')])
recording = ROOT / 'movie/preflight019.mkv'
assert not recording.exists()
recorder = ['ffmpeg', '-nostdin', '-hide_banner', '-loglevel', 'error', '-f', 'x11grab',
            '-framerate', '30', '-video_size', '1280x720', '-i', ':99', '-t', '0.3',
            '-c:v', 'libx264', '-threads', '2', '-preset', 'veryfast', '-crf', '18', str(recording)]
run(recorder)
probe = json.loads(run(['ffprobe', '-v', 'error', '-count_frames', '-select_streams', 'v:0',
                       '-show_entries', 'stream=nb_read_frames,width,height', '-of', 'json', str(recording)]))
stream = probe['streams'][0]
assert (stream['width'], stream['height']) == (1280, 720) and int(stream['nb_read_frames']) >= 2
receipt = {'passed': True, 'finished_unix': time.time(), 'uid': os.getuid(), 'canaries': canaries,
           'all_50_tool_hashes_passed': True, 'required_tool_imports_passed': True,
           'reader_discovery_controls_passed': True,
           'status': status, 'shared_runtime_environment': {key: ENV[key] for key in
             ('XDG_CONFIG_HOME', 'DISPLAY', 'RPCS3_RUNTIME_LOG', 'QT_QPA_PLATFORM_PLUGIN_PATH', 'RPCS3_BIN')},
           'recorder_argv': recorder, 'recorder_stream': stream,
           'recording_sha256': hashlib.sha256(recording.read_bytes()).hexdigest(),
           'blank_display_preflight_only': True, 'native_started': False}
(ROOT / 'setup/client-preflight019.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(receipt))
