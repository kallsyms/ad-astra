"""One ordinary shot and fixed45s observation on the exact owned109 fixture."""
import argparse
import fcntl
import hashlib
import json
from pathlib import Path
import sqlite3
import subprocess
import sys
import time

ROOT = Path(__file__).resolve().parent.parent
RAM = Path('/dev/shm/d1-solo-wipe109-254')
sys.path[:0] = [str(RAM / 'tools'), str(ROOT / 'input')]
import control112 as control
import read_wire109 as wire

INSTANCE = 'devils-lair-760355278d91ee667aa95e2a77aa04b9'
OWNER = 'local-account/titan-light8'
SCRIPT = 'a14f6e5bfecf0e5aea7d0bb96f1d81fc7b562958ab8fb73b1910e651dff8322e'
OUT = RAM / 'evidence/client/window112'


def state():
    with sqlite3.connect((ROOT / 'server/working.sqlite').as_uri() + '?mode=ro', uri=True) as db:
        revision, raw = db.execute('select revision,state_json from game_instances where id=?', (INSTANCE,)).fetchone()
        events = [(number, json.loads(event)) for number, event in db.execute(
            'select revision,event_json from game_events where instance_id=? order by revision', (INSTANCE,))]
    snapshot = json.loads(raw)
    if (snapshot['instance_id'], snapshot['owner'], snapshot['script_hash']) != (INSTANCE, OWNER, SCRIPT):
        raise RuntimeError('exact earned source changed')
    return revision, snapshot, events


def guest_json(code):
    return json.loads(control.execute(['python3', '-c', code], timeout=12).stdout)


def qualify(process, fixed=None):
    code = '''import json
from pathlib import Path
from rpcs3_assist_probe import process_identity
from rpcs3ctl import PineClient
from rpcs3_respawn_state import inspect
from rpcs3_mission_route import latest_selection,live_context
from verify_bubble_roundtrip import read_activity_sessions
class C:
 def ctl(self,*args):
  import subprocess
  return subprocess.run(['python3','/run/tools/rpcs3ctl.py',*map(str,args)],check=True,capture_output=True,text=True,timeout=12)
p=list(process_identity());trace=Path('/run/active-traces112/decrypted_bap.jsonl');selector,since=latest_selection(trace)
connection,current,detail=live_context(C(),trace,selector,since=since)
session=read_activity_sessions(trace,decode_sensor_state=False)[connection]
print(json.dumps(dict(process=p,selector=selector,connection=connection,current=current,admission=session['admission_token'],native=inspect(PineClient(28012),process_identity))))
'''
    context = guest_json(code)
    native = context['native']
    if (context['process'] != process or context['current'] != 16 or native['process'] != process
            or not native['restricted'] or native['timer_running']):
        raise RuntimeError('fresh owned Blast/native restriction differs')
    args = ['memory', 'actor', '--physics-component', 'auto' if fixed is None else str(fixed['component'])]
    # The default stationary reader rechecks its current native full owner.
    # Compare that returned full owner/component to the fixed admission below.
    actor = json.loads(control.ctl(*args).stdout)
    if actor['camera']['camera_mode'] != 4 or actor['uuid'] != native['uuid']:
        raise RuntimeError('fresh first-person owned body required')
    identity = dict(process=process, selector=context['selector'], connection=context['connection'],
                    admission_sha256=hashlib.sha256(context['admission'].encode()).hexdigest(),
                    owner=actor['physics']['owner'], component=actor['physics']['component'])
    if fixed is not None and identity != fixed:
        raise RuntimeError('immutable primary/body identity changed before action')
    _, snapshot, _ = state()
    if snapshot.get('pending'):
        raise RuntimeError('earned source still has pending gameplay publication')
    earned = snapshot['state']
    if (earned['phase'], earned['scene'], earned['sceneEpoch'], earned['ready'], earned['interrupted']) != ('walker', 'blast', 2, True, False):
        raise RuntimeError('actual earned Blast state differs')
    if hashlib.sha256((RAM / 'schema.elf').read_bytes()).hexdigest() != wire.ELF_SHA:
        raise RuntimeError('qualified offline schema image changed')
    decoded = wire.scan(wire.NativeSchemaReader(wire.ElfImageClient(RAM / 'schema.elf', 0x10000)),
                        ROOT / 'active-traces112/decrypted_bap.jsonl', context['connection'])
    if not wire.ready(decoded):
        raise RuntimeError('actual complete Playing/map2/restriction wire not qualified')
    return dict(unix=time.time(), identity=identity, actor=actor, native=native,
                snapshot=snapshot, wire=decoded)


def main(process, expected_owner):
    OUT.mkdir()
    result = dict(process=process, ordinary_R1_invocations=0, field_writes=0,
                  synthetic_death_or_timer=0, source_samples=[], unavailable=[])
    recorder = status_probe = None

    def save():
        (OUT / 'result112.json').write_text(json.dumps(result, indent=2) + '\n')

    try:
        initial = qualify(process)
        if initial['identity']['owner'] != expected_owner:
            raise RuntimeError('prepared full body owner changed before window')
        # The existing guarded ammo CLI supplies actual physical ownership.
        ammo = json.loads(control.execute(['python3', '/run/tools/rpcs3_ammo_assist.py']).stdout)
        heavy = next(row for row in ammo['weapons'] if row['slot'] == 2)
        if ammo['owner'] != initial['identity']['owner'] or ammo['active_slot'] != 2 or heavy['definition'] != '80a6a0a0' or heavy['loaded'] != 2:
            raise RuntimeError('qualified connected heavy action is not prepared')
        result['preflight'] = initial
        baseline_revision, baseline, _ = state()
        result['baseline_revision'] = baseline_revision
        result['baseline_deaths'] = baseline['state']['stats']['deaths']
        client = control.metadata('client')['Id']
        argv = ['docker', 'exec', client, 'ffmpeg', '-hide_banner', '-nostdin', '-n', '-loglevel', 'error',
                '-f', 'x11grab', '-framerate', '15', '-video_size', '1280x720', '-i', ':99.0', '-t', '45',
                '-c:v', 'libx264', '-preset', 'veryfast', '-threads', '2', '-crf', '21', '-pix_fmt', 'yuv420p',
                '-an', '/run/evidence/window112/continuous.mkv']
        recorder = subprocess.Popen(argv, stdout=(OUT / 'recorder.log').open('x'), stderr=subprocess.STDOUT)
        started = time.monotonic()
        result['recording_started_unix'] = time.time()
        probe = ['docker', 'exec', client, 'env', 'PYTHONPATH=/run/tools',
                 'python3', '/run/tools/rpcs3_respawn_state.py', '--seconds', '38', '--interval', '.2',
                 '--output', '/run/evidence/window112/native-respawn112.jsonl']
        status_probe = subprocess.Popen(probe, stdout=(OUT / 'native-probe.log').open('x'), stderr=subprocess.STDOUT)
        result['immediate_preaction'] = qualify(process, initial['identity'])
        result['ordinary_R1_invocations'] = 1  # Before invocation: uncertain execution is never replayed.
        result['ordinary_R1_unix'] = time.time()
        save()
        action = control.ctl('flow', '/run/input/r1-112.yml', '--output-dir', '/run/evidence/window112/r1-flow', '--full-screen', timeout=10, check=False)
        result['ordinary_R1_result'] = dict(returncode=action.returncode, stdout=action.stdout, stderr=action.stderr)
        last_revision = None
        while time.monotonic() - started < 43:
            try:
                revision, snapshot, events = state()
                if revision != last_revision:
                    result['source_samples'].append(dict(unix=time.time(), revision=revision, snapshot=snapshot,
                        events=[dict(revision=r, event=e) for r, e in events if r > baseline_revision]))
                    last_revision = revision
                    save()
            except Exception as error:
                result['unavailable'].append(dict(unix=time.time(), reader='source', error=repr(error)))
            time.sleep(.2)
        control.ctl('screenshot', '--full-screen', '/run/evidence/window112/final.png')
    except Exception as error:
        result['error'] = repr(error)
    finally:
        # Readiness/read failures do not truncate an already-started recording.
        if recorder is not None:
            result['recorder_exit'] = recorder.wait(timeout=55)
        if status_probe is not None:
            result['native_probe_exit'] = status_probe.wait(timeout=15)
        control.ctl('pad', 'clear', '--all', check=False)
        control.execute(['/bin/bash', '-lc', 'xdotool keyup Left Right Up Down Return space Shift_L Shift_R Control_L Control_R Alt_L Alt_R; xdotool mouseup 1 mouseup 2 mouseup 3'], check=False)
        control.ctl('stop')
        result['native_after'] = json.loads(control.ctl('status').stdout)
        if result['native_after']['processes'] or result['native_after']['tracked_pid'] is not None:
            raise RuntimeError('owned112 native closure incomplete')
        result['containers'] = {}
        for role in ('client', 'server'):
            current = control.metadata(role)
            subprocess.run(['docker', 'stop', '-t', '15', current['Id']], check=True, stdout=subprocess.DEVNULL)
            after = control.metadata(role)
            if after['State']['Pid'] != 0 or after['State']['OOMKilled']:
                raise RuntimeError('owned112 container closure incomplete')
            result['containers'][role] = {'Id': after['Id'], 'State': after['State']}
        result['finished_unix'] = time.time()
        save()
        (ROOT / 'evidence/closure112.json').write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps({key: result.get(key) for key in ('ordinary_R1_invocations', 'error', 'recorder_exit', 'native_probe_exit', 'finished_unix')}))


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--owner', type=int, required=True)
    args = parser.parse_args()
    with (ROOT / 'controller112.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        main([args.pid, args.start_ticks], args.owner)
