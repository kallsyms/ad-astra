"""Prearmed recording/native/request sequence; no navigation or automatic stop."""
import argparse
import fcntl
import hashlib
import json
from pathlib import Path
import subprocess
import time
import traceback

import request062
import sequence062

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/filter-program062')
OUT = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/filter-program062/evidence')
CLIENT = 'd1-actors-filter062-client'
BASE = ['docker', 'exec', '-e', 'PYTHONPATH=/run/tools:/run/observer',
        '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log',
        '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client', CLIENT, 'python3']


def start_recording(argv):
    script = '''import json,subprocess,sys
with open('/run/evidence/recordings/ffmpeg062.log','xb') as log:
 p=subprocess.Popen(json.loads(sys.argv[1]),stdin=subprocess.DEVNULL,stdout=log,stderr=subprocess.STDOUT,start_new_session=True)
print(p.pid)
'''
    return int(subprocess.check_output(BASE + ['-c', script, json.dumps(argv)], text=True))


def finish_recording(pid):
    # Same bounded owned-PID/path SIGINT completion used by rpcs3_recording.py.
    script = '''import os,signal,sys,time
from pathlib import Path
p=Path('/proc')/sys.argv[1]
if p.exists() and p.joinpath('stat').read_text().split()[2]!='Z':
 assert b'/run/evidence/recordings/filter062.mkv' in p.joinpath('cmdline').read_bytes()
 os.kill(int(sys.argv[1]),signal.SIGINT)
 for _ in range(100):
  if not p.exists() or p.joinpath('stat').read_text().split()[2]=='Z':break
  time.sleep(.1)
 else:raise RuntimeError('owned recorder did not finish')
'''
    subprocess.run(BASE + ['-c', script, str(pid)], check=True, timeout=15)


def pose(value):
    return {name: value[name] for name in ('address', 'position', 'angles', 'quaternion')}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binding', type=Path, required=True)
    parser.add_argument('--initial', type=Path, required=True)
    parser.add_argument('--original-image', type=Path, required=True)
    args = parser.parse_args()
    binding = json.loads(args.binding.read_text())
    initial = json.loads(args.initial.read_text())
    if not initial['qualified'] or not initial['ready'] or initial['expected_filter_state'] != 'original':
        raise RuntimeError('full original source/member qualification required')
    # The supervisor has already viewed this genuine image; no OCR/admission
    # detector is inserted here. This records the exact prearmed recipient view.
    original_hash = hashlib.sha256(args.original_image.read_bytes()).hexdigest()
    measured_pose = pose(initial['after']['player'])
    native = {name: binding[name] for name in ('pid', 'start_ticks', 'guardian', 'character')}
    config = dict(trial_id='FILTER062', probe_dir=str(OUT / 'probe062'),
                  native_dir=str(OUT / 'client'), native=native)
    result = dict(status='running', started_unix=time.time(), initial=str(args.initial),
                  original_image=str(args.original_image), original_image_sha256=original_hash,
                  measured_pose=measured_pose, native=native, samples=[], frames=[], requests=[])

    def save():
        (OUT / 'window062.json').write_text(json.dumps(result, indent=2) + '\n')

    def sample(label, expected):
        deadline = time.monotonic() + 5
        attempt = 0
        while True:
            filename = label + '.attempt' + str(attempt) + '.json'
            path = OUT / 'client' / filename
            argv = BASE + ['/run/observer/read_filter062.py', '--pid', str(native['pid']),
                '--start-ticks', str(native['start_ticks']), '--guardian', str(native['guardian']),
                '--character', '0x' + native['character'], '--state', expected,
                '--output', '/run/evidence/client/' + filename]
            process = subprocess.run(argv, capture_output=True, text=True, timeout=20)
            result['samples'].append(dict(label=label, attempt=attempt, time=time.time(),
                                          exit_code=process.returncode, stderr=process.stderr, path=str(path)))
            save()
            if not path.exists():
                raise RuntimeError('native reader produced no observation')
            value = json.loads(path.read_text())
            if process.returncode == 0 and value.get('qualified') and value.get('ready'):
                for side in ('before', 'after'):
                    if pose(value[side]['player']) != measured_pose:
                        raise RuntimeError('actual measured pose or owned transform changed')
                # Preserve every attempt; the once-only request consumes this
                # exact successful observation through its conventional name.
                with (OUT / 'client' / (label + '.json')).open('xb') as output:
                    output.write(path.read_bytes())
                return value
            waiting = (value.get('qualified') and not value.get('ready')) or value.get('refusal') == (
                'RuntimeError: cached filter differs from the exact requested state')
            if not waiting or time.monotonic() >= deadline:
                raise RuntimeError('native qualifier refused or did not settle: ' + str(value.get('refusal')))
            # Read-only application settling, never a second field request.
            attempt += 1
            time.sleep(.15)

    def observe(label, expected):
        return sample(label, expected)

    def request(label, action, field='', value=None):
        if action not in ('inspect', 'capture'):
            # sequence's immediately preceding read has exactly this label.
            before = OUT / 'client' / (label + '-before.json')
            if not before.exists():
                raise RuntimeError('immediate native publication bracket missing')
        result['requests'].append(dict(label=label, action=action, field=field, invoked_unix=time.time()))
        save()
        return request062.send(label, config)

    def capture(label, expected):
        for index, delay in enumerate((.3, 1.2)):
            time.sleep(delay)
            before = sample(label + '-frame' + str(index) + '-before', expected)
            path = OUT / 'client' / (label + '-original' + str(index) + '.png')
            process = subprocess.run(BASE + ['/run/tools/rpcs3ctl.py', 'screenshot',
                '/run/evidence/client/' + path.name, '--full-screen'], capture_output=True, text=True, timeout=10)
            if process.returncode or not path.exists():
                raise RuntimeError('original frame capture failed')
            after = sample(label + '-frame' + str(index) + '-after', expected)
            brackets = path.with_suffix('.brackets.json')
            brackets.write_text(json.dumps([before, after], indent=2) + '\n')
            result['frames'].append(dict(label=label, path=str(path), time=time.time(),
                                         sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                                         brackets=str(brackets)))
            save()

    recorder = None
    with (ROOT / 'controller062.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        (OUT / 'window062.once').open('x').close()
        try:
            argv = ['ffmpeg', '-hide_banner', '-nostdin', '-y',
                    '-thread_queue_size', '1024', '-f', 'x11grab', '-framerate', '30',
                    '-video_size', '1280x720', '-i', ':99.0', '-t', '600', '-c:v', 'libx264',
                    '-preset', 'veryfast', '-threads', '2', '-crf', '20', '-pix_fmt', 'yuv420p',
                    '-an', '/run/evidence/recordings/filter062.mkv']
            recorder = start_recording(argv)
            result['recording'] = dict(argv=argv, namespace_pid=recorder, started_unix=time.time())
            save()
            time.sleep(.5)
            # Inspect is read-only and precedes capture/publication archives.
            request062.send('inspect', config)
            result['sequence'] = sequence062.execute(request, observe, capture,
                lambda cleanup: result.update(cleanup=cleanup))
            result['status'] = 'completed; native/wire/originals require independent interpretation'
        except BaseException as error:
            result.update(status='interrupted; no implicit resend or native teardown',
                          error=repr(error), traceback=traceback.format_exc())
            raise
        finally:
            save()
            if recorder is not None:
                # Preserve a diagnostic tail on observer/request failure; a
                # normal run stops only after all blocks and authored cleanup.
                if result['status'].startswith('interrupted'):
                    time.sleep(20)
                finish_recording(recorder)
                result['recording']['finished_unix'] = time.time()
                save()


if __name__ == '__main__':
    main()
