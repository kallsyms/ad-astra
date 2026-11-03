"""CPU-only exact media through the frozen Pulse/X11 recorder; no native game."""
import argparse
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import signal
import subprocess
import time

OUT = Path('/out')
PREFIX = Path('/audio-tools')
report = {'id': 'P39-exact-media-positive1132', 'started_unix': time.time(),
          'RPCS3_GPU_profile_server_request': False}
children = []
logs = []
block = None
try:
    path = Path('/run/private/P39-source-block800.py')
    report['recorder_source_sha256'] = hashlib.sha256(path.read_bytes()).hexdigest()
    spec = importlib.util.spec_from_file_location('block800_positive', path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    block = module.Block(argparse.Namespace(label='positive1132', mode='CPU_only',
                                           pid=0, start_ticks=0, guardian=0))
    runtime, config = OUT / 'runtime', OUT / 'config'
    runtime.mkdir(mode=0o700)
    config.mkdir(mode=0o700)
    modules = PREFIX / 'usr/lib/pulse-15.99.1+dfsg1/modules'
    env = dict(os.environ, XDG_RUNTIME_DIR=str(runtime), XDG_CONFIG_HOME=str(config),
               LD_LIBRARY_PATH=':'.join(map(str, [PREFIX / 'usr/lib/x86_64-linux-gnu',
                   PREFIX / 'usr/lib/x86_64-linux-gnu/pulseaudio', modules])))
    os.environ.update(DISPLAY=':99', PULSE_SERVER='unix:' + str(runtime / 'native'),
                      PULSE_SINK='d1_source')
    env.update(PULSE_SERVER=os.environ['PULSE_SERVER'])
    argv = [['Xvfb', ':99', '-screen', '0', '1280x720x24', '-nolisten', 'tcp'],
            [str(PREFIX / 'usr/bin/pulseaudio'), '-n', '--daemonize=no',
             '--exit-idle-time=-1', '--dl-search-path=' + str(modules),
             '--load=module-native-protocol-unix socket=' + str(runtime / 'native') + ' auth-anonymous=1',
             '--load=module-null-sink sink_name=d1_source rate=48000 channels=2']]
    for index, args in enumerate(argv):
        log = (OUT / f'child-{index}.log').open('x')
        logs.append(log)
        children.append(subprocess.Popen(args, env=env, stdout=log, stderr=log))
    for _ in range(40):
        assert all(child.poll() is None for child in children)
        if (runtime / 'native').exists() and Path('/tmp/.X11-unix/X99').exists():
            break
        time.sleep(.05)
    reference = Path('/reference/877433003.wav')
    assert hashlib.sha256(reference.read_bytes()).hexdigest() == '4cd15567f6a920980c1ea1872700c1e7b84c3bbbc62a7bc5835e7f218da378a7'
    block.record('exact-media')
    subprocess.run([str(PREFIX / 'usr/bin/paplay'), '--device=d1_source', str(reference)],
                   env=env, check=True, timeout=20)
    time.sleep(2.5)
    block.stop_recording()
    video = block.out / 'exact-media.mkv'
    wav = block.out / 'positive1132.wav'
    subprocess.run(['ffmpeg', '-hide_banner', '-loglevel', 'error', '-i', str(video),
                    '-map', '0:a:0', '-c:a', 'pcm_s16le', str(wav)], check=True, timeout=15)
    report.update(status='recorded_requires_matcher_control', wav=str(wav),
                  wav_sha256=hashlib.sha256(wav.read_bytes()).hexdigest(),
                  reference_sha256=hashlib.sha256(reference.read_bytes()).hexdigest())
except Exception as error:
    report.update(status='refused_or_failed', error=f'{type(error).__name__}: {error}')
finally:
    if block is not None:
        block.stop_recording()
    for child in reversed(children):
        if child.poll() is None:
            child.terminate()
            child.wait(timeout=5)
    for log in logs:
        log.close()
    report['finished_unix'] = time.time()
    (OUT / 'record1132.json').write_text(json.dumps(report, indent=2) + '\n')
print(json.dumps(report))
raise SystemExit(0 if report['status'].startswith('recorded') else 2)
