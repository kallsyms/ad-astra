"""Prearmed short route-index block; no navigation, input, or native teardown."""
import argparse
import fcntl
import hashlib
import json
import math
from pathlib import Path
import subprocess
import time
import traceback

import request066

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/route-parameter066')
RAM = Path('/run/user/1000/d1-route-parameter066-254')
BASE = ['docker', 'exec', '-e', 'PYTHONPATH=/run/tools:/run/observers',
        '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', '-e', 'DISPLAY=:99',
        '-e', 'XDG_CONFIG_HOME=/run/client', 'd1-route066-client', 'python3']


def require(value, message):
    if not value:
        raise RuntimeError(message)


def actuator_identity(value):
    a = value['actuator']
    return {k: a[k] for k in ('pair', 'controller', 'sensor_handle', 'sensor', 'generation',
                              'actor_handle', 'actor', 'entity_owner', 'unit_handle', 'unit')}, a['root']['chain']


def sample(config, label, index, *, player_only=False):
    path = RAM / 'observations' / (label + '.json')
    argv = BASE + ['/run/observers/read_route068.py', '--binding', '/run/evidence/binding066.json',
                   '--source', '/run/observers/installed-source065.json', '--index', str(index),
                   '--output', '/run/observations/' + path.name]
    if player_only:
        argv.append('--player-only')
    result = subprocess.run(argv, capture_output=True, text=True, timeout=15)
    value = json.loads(path.read_text())
    require(result.returncode == 0 and value.get('qualified'),
            'native qualifier refused: ' + str(value.get('error')))
    require(value['process'] == config['process'] and value['character'] == config['character'],
            'exact native binding changed')
    return value


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--original-image', type=Path, required=True)
    args = parser.parse_args()
    config = json.loads((ROOT / 'evidence/config066.json').read_text())
    initial = json.loads((RAM / 'observations/continuation-A-qualified.json').read_text())
    input_feedback = json.loads((ROOT / 'evidence/input-feedback066.json').read_text())
    require(initial['qualified'] and not initial['player_only']
            and initial['actuator']['parameter_index'] == 0
            , 'settled same-pilot index0 required')
    require(input_feedback['both_categories_observed'] and input_feedback['combined_advanced']
            and 0 <= time.time() - input_feedback['finished_unix'] <= 30,
            'fresh actual digital/analog/combined clock feedback required')
    original_sha = hashlib.sha256(args.original_image.read_bytes()).hexdigest()
    result = dict(status='running', started_unix=time.time(), samples=[], frames=[], requests=[],
                  original_image=str(args.original_image), original_sha256=original_sha,
                  initial_native=initial, input_feedback=input_feedback,
                  scope='continuation after written equal-index A0/nonmovement; distinct B1 then0; predicted endpoints remain observations, not prerequisites')
    report = ROOT / 'evidence/window068.json'

    def save():
        report.write_text(json.dumps(result, indent=2) + '\n')

    def observe(label, index, *, settled=True):
        deadline, attempt = time.monotonic() + 3, 0
        while True:
            name = label + '-attempt' + str(attempt)
            try:
                value = sample(config, name, index)
                result['samples'].append(dict(label=label, name=name, qualified=True,
                                               finished_unix=value['finished_unix']))
                save()
                require(actuator_identity(value) == actuator_identity(initial)
                        and value['table'] == initial['table'], 'same pilot/root/table identity changed')
                require(math.dist(value['player']['position'], initial['player']['position']) < .05
                        and value['player']['angles'] == initial['player']['angles'], 'held measurement view changed')
                if value['qualified']:
                    return value
                waiting = True
            except RuntimeError as error:
                result['samples'].append(dict(label=label, name=name, qualified=False, error=str(error),
                                               time_unix=time.time()))
                save()
                waiting = ('received ParameterIndex differs' in str(error)
                           or 'pilot authority is pending' in str(error))
                if not waiting:
                    raise
            require(waiting and time.monotonic() < deadline, 'written parameter did not settle; no resend')
            attempt += 1
            time.sleep(.1)

    def frame(label, index):
        before = observe(label + '-before', index)
        path = RAM / 'observations' / (label + '.png')
        subprocess.run(BASE + ['/run/tools/rpcs3ctl.py', 'screenshot',
                              '/run/observations/' + path.name, '--full-screen'], check=True,
                       capture_output=True, timeout=10)
        captured = time.time()
        after = observe(label + '-after', index)
        bracket = RAM / 'observations' / (label + '-brackets.json')
        bracket.write_text(json.dumps([before, after], indent=2) + '\n')
        result['frames'].append(dict(label=label, path=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                                      captured_unix=captured, brackets=str(bracket)))
        save()

    recorder = None
    with (ROOT / 'controller066.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        (ROOT / 'evidence/window068.once').open('x').close()
        try:
            movie = '/run/observations/route068.mkv'
            argv = ['ffmpeg', '-hide_banner', '-nostdin', '-y', '-f', 'x11grab', '-framerate', '30',
                    '-video_size', '1280x720', '-i', ':99.0', '-t', '120', '-c:v', 'libx264',
                    '-preset', 'veryfast', '-threads', '2', '-crf', '20', '-pix_fmt', 'yuv420p', '-an', movie]
            script = 'import json,subprocess,sys\nwith open("/run/observations/ffmpeg068.log","xb") as f:\n p=subprocess.Popen(json.loads(sys.argv[1]),stdin=subprocess.DEVNULL,stdout=f,stderr=subprocess.STDOUT,start_new_session=True)\nprint(p.pid)\n'
            recorder = int(subprocess.check_output(BASE + ['-c', script, json.dumps(argv)], text=True))
            result['recording'] = dict(pid=recorder, argv=argv, started_unix=time.time())
            save()
            frame('continuation-A0-control', 0)
            for label, before_index, after_index in [('B', 0, 1), ('A2', 1, 0)]:
                before = observe(label + '-publication-before', before_index, settled=label != 'A')
                written = request066.send(config, label, before)
                result['requests'].append(dict(label=label, written_unix=time.time(), result=written))
                config['last_known_index'] = after_index
                save()
                observe(label + '-applied', after_index)
                frame(label + '-early', after_index)
                time.sleep(2)
                frame(label + '-held', after_index)
            before = observe('stop-before', 0)
            result['stop'] = request066.send(config, 'stop', before)
            result['status'] = 'distinct B1/A2=0 delivered and bracketed; typed stop completed; independent review pending'
        except BaseException as error:
            result.update(status='interrupted; partial evidence retained; no resend or automatic native teardown',
                          error=repr(error), traceback=traceback.format_exc())
            raise
        finally:
            if recorder is not None:
                script = 'import os,signal,sys,time\nfrom pathlib import Path\np=Path("/proc")/sys.argv[1]\nif p.exists() and p.joinpath("stat").read_text().split()[2]!="Z":\n assert b"/run/observations/route068.mkv" in p.joinpath("cmdline").read_bytes()\n os.kill(int(sys.argv[1]),signal.SIGINT)\n for _ in range(100):\n  if not p.exists() or p.joinpath("stat").read_text().split()[2]=="Z":break\n  time.sleep(.1)\n else:raise RuntimeError("owned recorder failed to finish")\n'
                subprocess.run(BASE + ['-c', script, str(recorder)], check=True, timeout=15)
                result['recording']['finished_unix'] = time.time()
            result['finished_unix'] = time.time()
            save()


if __name__ == '__main__':
    main()
