"""One prearmed retirement/create0/retirement/create1/stop measurement."""
import argparse
import fcntl
import hashlib
import json
import math
from pathlib import Path
import subprocess
import time
import traceback

import request071

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/actors/route-parameter071')
RAM = Path('/run/user/1000/d1-route-parameter071-254')
BASE = ['docker', 'exec', '-e', 'PYTHONPATH=/run/tools:/run/observers',
        '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', '-e', 'DISPLAY=:99',
        '-e', 'XDG_CONFIG_HOME=/run/client', 'd1-route071-client', 'python3']
SETTLING = ('received ParameterIndex differs', 'pilot authority is pending',
            'cached actor generation differs', 'received/applied actor generations differ',
            'held authority enums/Enabled differ', 'previous actor has not been removed',
            'new pilot actor is absent', 'native route transform is still pending')


def require(value, message):
    if not value:
        raise RuntimeError(message)


def fixed_identity(value):
    actuator = value['actuator']
    return {name: actuator[name] for name in ('pair', 'controller', 'sensor_handle', 'sensor',
                                             'authority_address', 'applicability')}


def live_identity(value):
    actuator = value['actuator']
    return {name: actuator[name] for name in ('generation', 'actor_handle', 'actor',
                                             'entity_owner', 'unit_handle', 'unit')}, actuator['root']['chain']


def sample(config, label, index, generation, mode, *, player_only=False):
    path = RAM / 'observations' / (label + '.json')
    argv = BASE + ['/run/observers/read_route071.py', '--binding', '/run/evidence/binding071.json',
                   '--source', '/run/observers/native-source071.json', '--index', str(index),
                   '--mode', mode, '--output', '/run/observations/' + path.name]
    if player_only:
        argv.append('--player-only')
    else:
        argv += ['--generation', str(generation)]
    response = subprocess.run(argv, capture_output=True, text=True, timeout=15)
    value = json.loads(path.read_text())
    require(response.returncode == 0 and value.get('qualified'),
            'native qualifier refused: ' + str(value.get('error')))
    require(value['process'] == config['process'] and value['character'] == config['character'],
            'exact native process/character differs')
    return value


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--original-image', type=Path, required=True)
    args = parser.parse_args()
    config = json.loads((ROOT / 'evidence/config071.json').read_text())
    clocks = json.loads((ROOT / 'evidence/input-feedback071.json').read_text())
    require(clocks['both_categories_observed'] and clocks['combined_advanced']
            and 0 <= time.time() - clocks['finished_unix'] <= 15,
            'fresh actual digital/analog/combined clock feedback required')
    result = dict(status='running', started_unix=time.time(), samples=[], frames=[], requests=[],
                  input_feedback=clocks, original_image=str(args.original_image),
                  original_sha256=hashlib.sha256(args.original_image.read_bytes()).hexdigest(),
                  scope='disclosed F2 retirement/fresh allocations at legal exit67 indices0/1; no mission progress or hot-index claim')
    report = ROOT / 'evidence/window071.json'
    deadline = time.monotonic() + 60
    anchor = None
    current_live = None

    def save():
        report.write_text(json.dumps(result, indent=2) + '\n')

    def within_window():
        require(time.monotonic() < deadline, 'finite measurement deadline elapsed; no resend')

    def observe(label, index, generation, mode, *, player_only=False):
        nonlocal anchor
        settle_deadline, attempt = time.monotonic() + 5, 0
        while True:
            within_window()
            name = label + '-attempt' + str(attempt)
            try:
                value = sample(config, name, index, generation, mode, player_only=player_only)
                result['samples'].append(dict(label=label, name=name, qualified=True,
                                              finished_unix=value['finished_unix']))
                if anchor is None:
                    anchor = value
                require(value['table'] == anchor['table'] and value['registry'] == anchor['registry']
                        and value['applicability'] == anchor['applicability'],
                        'installed source/selected activity-context identity changed')
                require(math.dist(value['player']['position'], anchor['player']['position']) < .05
                        and value['player']['angles'] == anchor['player']['angles'],
                        'held measurement view changed')
                if not player_only and result.get('fixed_actuator') is not None:
                    require(fixed_identity(value) == result['fixed_actuator'],
                            'fixed pilot controller/sensor/authority identity changed')
                save()
                return value
            except RuntimeError as error:
                result['samples'].append(dict(label=label, name=name, qualified=False,
                                              error=str(error), time_unix=time.time()))
                save()
                require(any(message in str(error) for message in SETTLING)
                        and time.monotonic() < settle_deadline,
                        str(error) + '; no field resend')
                attempt += 1
                time.sleep(.1)

    def publish(label, native):
        within_window()
        receipt = request071.send(config, label, native)
        result['requests'].append(dict(label=label, written_unix=time.time(), result=receipt))
        save()
        return receipt

    def frame(label, index, generation):
        before = observe(label + '-before', index, generation, 'present')
        require(live_identity(before) == current_live, 'comparison lifetime changed before original frame')
        path = RAM / 'observations' / (label + '.png')
        subprocess.run(BASE + ['/run/tools/rpcs3ctl.py', 'screenshot',
                              '/run/observations/' + path.name, '--full-screen'], check=True,
                       capture_output=True, timeout=10)
        captured = time.time()
        after = observe(label + '-after', index, generation, 'present')
        require(live_identity(after) == current_live, 'comparison lifetime changed after original frame')
        bracket = RAM / 'observations' / (label + '-brackets.json')
        bracket.write_text(json.dumps([before, after], indent=2) + '\n')
        result['frames'].append(dict(label=label, path=str(path), captured_unix=captured,
                                     sha256=hashlib.sha256(path.read_bytes()).hexdigest(), brackets=str(bracket)))
        save()

    recorder = None
    with (ROOT / 'controller071.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        (ROOT / 'evidence/window071.once').open('x').close()
        try:
            movie = '/run/observations/route071.mkv'
            argv = ['ffmpeg', '-hide_banner', '-nostdin', '-n', '-f', 'x11grab', '-framerate', '30',
                    '-video_size', '1280x720', '-i', ':99.0', '-t', '75', '-c:v', 'libx264',
                    '-preset', 'veryfast', '-threads', '2', '-crf', '20', '-pix_fmt', 'yuv420p', '-an', movie]
            script = ('import json,subprocess,sys\n'
                      'with open("/run/observations/ffmpeg071.log","xb") as f:\n'
                      ' p=subprocess.Popen(json.loads(sys.argv[1]),stdin=subprocess.DEVNULL,stdout=f,stderr=subprocess.STDOUT,start_new_session=True)\n'
                      'print(p.pid)\n')
            recorder = int(subprocess.check_output(BASE + ['-c', script, json.dumps(argv)], text=True))
            result['recording'] = dict(pid=recorder, argv=argv, started_unix=time.time())
            save()
            publish('inspect', None)
            initial = observe('capture-before', 0, 0, 'present', player_only=True)
            publish('capture', initial)
            publish('setup', observe('setup-before', 0, 0, 'present', player_only=True))
            setup = result['requests'][-1]['result']['committed']['actor']
            native = observe('setup-applied', 0, setup['Generation'], 'present')
            result['fixed_actuator'] = fixed_identity(native)
            old_bodies = {(native['actuator']['actor_handle'], native['actuator']['entity_owner'])}
            for leg, index in (('A', 0), ('B', 1)):
                retired = publish('retire-' + leg, native)['committed']['actor']
                absent = observe('retire-' + leg + '-applied', retired['Route']['Operation'],
                                 retired['Generation'], 'absent')
                created = publish('create-' + leg, absent)['committed']['actor']
                native = observe('create-' + leg + '-applied', index, created['Generation'], 'present')
                body = (native['actuator']['actor_handle'], native['actuator']['entity_owner'])
                require(all(body[0] != old[0] and body[1] != old[1] for old in old_bodies),
                        'fresh allocation lacks distinct full actor/body generation')
                old_bodies.add(body)
                current_live = live_identity(native)
                frame(leg + '-early', index, created['Generation'])
                time.sleep(2)
                frame(leg + '-held', index, created['Generation'])
                native = observe(leg + '-retire-before', index, created['Generation'], 'present')
            stopped = publish('stop', native)['committed']['actor']
            result['stopped_native'] = observe('stop-applied', stopped['Route']['Operation'],
                                                stopped['Generation'], 'absent')
            result['status'] = 'matched fresh allocations0/1 recorded and typed F2 retirement completed; independent proof pending'
        except BaseException as error:
            result.update(status='interrupted; partial evidence retained; no resend',
                          error=repr(error), traceback=traceback.format_exc())
            raise
        finally:
            if recorder is not None:
                script = ('import os,signal,sys,time\nfrom pathlib import Path\n'
                          'p=Path("/proc")/sys.argv[1]\n'
                          'if p.exists() and p.joinpath("stat").read_text().split()[2]!="Z":\n'
                          ' assert b"/run/observations/route071.mkv" in p.joinpath("cmdline").read_bytes()\n'
                          ' os.kill(int(sys.argv[1]),signal.SIGINT)\n'
                          ' for _ in range(100):\n'
                          '  if not p.exists() or p.joinpath("stat").read_text().split()[2]=="Z":break\n'
                          '  time.sleep(.1)\n'
                          ' else:raise RuntimeError("owned recorder failed to finish")\n')
                subprocess.run(BASE + ['-c', script, str(recorder)], check=True, timeout=15)
                result['recording']['finished_unix'] = time.time()
            result['finished_unix'] = time.time()
            save()


if __name__ == '__main__':
    main()
