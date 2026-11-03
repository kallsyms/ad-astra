"""Stage one Boolean alive, then one real death/index notification per leg."""
from pathlib import Path
import json
import os
import sqlite3
import subprocess
import time
import request027

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment/phase-index021')
LEG = os.environ.get('BOOLEAN027_LEG', 'A')
assert LEG in ('A', 'B')
RUN = ROOT / ('runtime-Boolean' + LEG + '027')
EVIDENCE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/phase-index021') / ('runtime-Boolean' + LEG + '027/evidence')
OUT = EVIDENCE / 'client'
CLIENT = 'd1-environment-phase-boolean027-' + LEG.lower() + '-client'
BASE = ['docker', 'exec', '-e', 'PYTHONPATH=/run/tools:/run/observer',
        '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', CLIENT, 'python3']
RESULT = dict(scope='F16 Boolean6fe14f01 staged alive; synthetic index notification after real death.',
              leg=LEG, boolean=LEG == 'B', ordinary_R1=0, parameter_invocations=0,
              publish_invocations=0, manual_Square=[], samples=[])


def save():
    (OUT / 'window-result027.json').write_text(json.dumps(RESULT, indent=2) + '\n')


def control(*args):
    return subprocess.run(['python3', str(RUN / 'control.py'), *args], check=True)


def state(context):
    with sqlite3.connect('file:' + str(RUN / 'server/working.sqlite') + '?mode=ro', uri=True) as db:
        revision, raw = db.execute('select revision,state_json from game_instances where id=?',
                                  (context['instance'],)).fetchone()
        events = db.execute('select revision,event_json from game_events where instance_id=? order by revision',
                            (context['instance'],)).fetchall()
    return revision, json.loads(raw)['state'], [(r, json.loads(event)) for r, event in events]


def native_sample(name):
    p = subprocess.run(BASE + ['/run/observer/sample027.py', '--binding',
        '/run/evidence/client/alive-eligibility.json', '--output',
        '/run/evidence/client/' + name], capture_output=True, text=True, timeout=12)
    entry = dict(file=name, returncode=p.returncode, stderr=p.stderr, time=time.time())
    path = OUT / name
    if path.exists():
        value = json.loads(path.read_text())
        entry.update(status=value.get('status'), lifetime=value.get('lifetime'),
                     avatar=value.get('eligibility_after', {}).get('avatar_word'),
                     eligible=value.get('eligibility_after', {}).get('eligible'),
                     pending_kind=value.get('eligibility_after', {}).get('pending_kind'))
    RESULT['samples'].append(entry)
    save()
    return p.returncode, json.loads(path.read_text()) if path.exists() else None


def may_publish(context, current, native):
    return (current['phase'] == current['scene'] == 'hellmouth-descent' and
        all(current.get(k) == context[k] for k in ('sceneEpoch', 'observationEpoch')) and
        current['stats']['deaths'] == 1 and current['stats']['kills'] == 0 and
        not current.get('interrupted', False) and not current.get('checkpointRequired', False) and
        native is not None and native.get('status') == 'sampled' and
        native.get('lifetime', {}).get('PhaseIndex') == 0 and
        native.get('eligibility_before', {}).get('avatar_word') == 'ffffffff' and
        native.get('eligibility_after', {}).get('avatar_word') == 'ffffffff' and
        all(native.get(name, {}).get('block_predicate', {}).get('value') is False and
            native.get(name, {}).get('effective_key', {}).get('typed_boolean') is True and
            native.get(name, {}).get('effective_key', {}).get('true') is (LEG == 'B')
            for name in ('eligibility_before', 'eligibility_after')))


def main():
    recorder = None
    try:
        (OUT / 'window-once.lock').open('x').close()
        context = json.loads((OUT / 'crota-context027.json').read_text())
        alive = json.loads((OUT / 'alive-eligibility.json').read_text())
        ammo = json.loads((OUT / 'ammo-ready.json').read_text())
        heavy = next(w for w in ammo['weapons'] if w['slot'] == 2)
        assert ammo['owner'] == alive['owned_before']['owner'] and ammo['active_slot'] == 2
        assert heavy['definition'] == '80a6a0a0' and heavy['loaded'] == 2
        _, initial, _ = state(context)
        assert initial['phase'] == 'hellmouth-descent' and initial['stats']['deaths'] == 0
        # First freeze the empty parameter baseline while actually alive.
        for label in ('inspect', 'capture'):
            subprocess.run(['python3', str(ROOT / 'tools/request027.py'), label, LEG], check=True)
        rc, native = native_sample('alive-before-parameter027.json')
        assert rc == 0
        request027.native_matches(native, LEG, True, time.time())
        RESULT['parameter_invocations'] = 1
        subprocess.run(['python3', str(ROOT / 'tools/request027.py'), 'parameters', LEG], check=True, timeout=8)
        rc, staged = native_sample('parameter-staged027.json')
        assert rc == 0
        request027.parameter_matches(staged, LEG)
        for label in ('inspect-index', 'capture-index'):
            subprocess.run(['python3', str(ROOT / 'tools/request027.py'), label, LEG], check=True)
        rc, native = native_sample('immediate-before-death027.json')
        assert rc == 0 and native['lifetime']['PhaseIndex'] == 0
        request027.parameter_matches(native, LEG)
        assert all(native[name]['avatar_word'] != 'ffffffff'
                   for name in ('eligibility_before', 'eligibility_after'))
        argv = ['docker', 'exec', CLIENT, 'ffmpeg', '-hide_banner', '-nostdin', '-y',
                '-thread_queue_size', '1024', '-f', 'x11grab', '-framerate', '30',
                '-video_size', '1280x720', '-i', ':99.0', '-t', '45', '-c:v', 'libx264',
                '-preset', 'veryfast', '-threads', '2', '-crf', '20', '-pix_fmt', 'yuv420p',
                '-an', '/run/evidence/client/boolean-index027.mkv']
        recorder = subprocess.Popen(argv, stdout=(OUT / 'recording027.log').open('x'), stderr=subprocess.STDOUT)
        RESULT['recording'] = dict(time=time.time(), argv=argv, pid=recorder.pid)
        time.sleep(.5)
        control('pad', 'press', 'r1', '--duration', '.2')
        RESULT['ordinary_R1'] = 1
        time.sleep(4)
        revision, current, _ = state(context)
        RESULT['death_revision'], RESULT['before_publish_state'] = revision, current
        rc, native = native_sample('before-publish027.json')
        if rc == 0 and may_publish(context, current, native):
            request027.parameter_matches(native, LEG)
            # Exactly one invocation. An absent/uncertain terminal never causes
            # a second request, a compensating write, or shortened recording.
            RESULT['publish_invocations'] = 1
            p = subprocess.run(['python3', str(ROOT / 'tools/request027.py'), 'publish', LEG],
                               capture_output=True, text=True, timeout=8)
            RESULT['publish_result'] = dict(returncode=p.returncode, stdout=p.stdout, stderr=p.stderr)
        else:
            RESULT['publication_skipped'] = 'actual ordinary death/native eligibility not qualified'
        measured = time.monotonic()
        for index, after in enumerate((.3, 1, 3, 8, 16), 1):
            while time.monotonic() - measured < after:
                time.sleep(.05)
            try:
                native_sample('after-publish-' + str(index) + '.json')
            except Exception as error:
                RESULT['samples'].append(dict(after=after, error=str(error)))
                save()
        # One real owned-body read after the measured no-controller window.
        process = alive['process']
        p = subprocess.run(BASE + ['/run/observer/read_crota_binding023.py', '--pid', str(process[0]),
            '--start-ticks', str(process[1]), '--output', '/run/evidence/client/after-body027.jsonl'],
            capture_output=True, text=True, timeout=12)
        RESULT['after_body'] = dict(returncode=p.returncode, stderr=p.stderr, time=time.time())
        control('screenshot', '--full-screen', '/run/evidence/client/after-measured027.png')
        revision, current, events = state(context)
        respawn = next((dict(revision=r, event=e) for r, e in events
                        if r > RESULT['death_revision'] and e['type'] == 'player.respawned'), None)
        RESULT['automatic_respawn_receipt'] = respawn
        if respawn is None and p.returncode != 0:
            # Ordinary recovery is outside the measured field-effect window.
            for _ in range(3):
                control('pad', 'press', 'square', '--duration', '.8')
                RESULT['manual_Square'].append(time.time())
                time.sleep(3)
                _, _, events = state(context)
                if any(r > RESULT['death_revision'] and e['type'] == 'player.respawned' for r, e in events):
                    break
        RESULT['final_revision'], RESULT['final_state'], _ = state(context)
    except Exception as error:
        RESULT['error'] = str(error)
    finally:
        if recorder is not None:
            try:
                RESULT['recorder_exit'] = recorder.wait(timeout=50)
            except Exception as error:
                RESULT['recorder_error'] = str(error)
        control('pad', 'clear', '--all')
        RESULT['client_left_running_for_supervisor'] = True
        save()
        print(json.dumps(RESULT), flush=True)


if __name__ == '__main__':
    main()
