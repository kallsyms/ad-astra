"""One real-death, held-index eligibility baseline; no private field request."""
from pathlib import Path
import json
import sqlite3
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment/phase-index021')
RUN = ROOT / 'runtime-eligibility'
EVIDENCE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/phase-index021/runtime-eligibility/evidence')
OUT = EVIDENCE / 'client'
CLIENT = 'd1-environment-phase-index021-client'
SERVER = 'd1-environment-phase-index021-server'
INSTANCE = 'cayde-stash-8131638d9dc4ec237c3981863afcc82f'
BASE = ['docker', 'exec', '-e', 'PYTHONPATH=/run/tools:/run/observer',
        '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', CLIENT, 'python3']
RESULT = {'scope': 'Held-index read-only baseline; no F16 request or treatment.',
          'normal_fire_count': 0, 'manual_recovery_inputs': [], 'samples': []}
recorder = None


def save():
    (OUT / 'control-result.json').write_text(json.dumps(RESULT, indent=2) + '\n')


def control(*args, check=True):
    return subprocess.run(['python3', str(RUN / 'control.py'), *args], check=check)


def state():
    with sqlite3.connect('file:' + str(RUN / 'server/working.sqlite') + '?mode=ro', uri=True) as database:
        revision, raw = database.execute('select revision,state_json from game_instances where id=?', (INSTANCE,)).fetchone()
        events = database.execute('select revision,event_json from game_events where instance_id=? order by revision', (INSTANCE,)).fetchall()
    return revision, json.loads(raw)['state'], [(r, json.loads(v)) for r, v in events]


def respawn_after(revision):
    return next(({'revision': r, 'event': event} for r, event in state()[2]
                 if r > revision and event['type'] == 'player.respawned'), None)


def held_scene(current):
    return (current['observationEpoch'] == 7 and current['sceneEpoch'] == 9 and
            current['scene'] == 'spire' and current['phase'] == 'climb' and
            not current['completed'] and current['stats']['kills'] == 7)


try:
    with (OUT / 'control-once.lock').open('x') as lock:
        lock.write(str(time.time()))
    assert not (EVIDENCE / 'probe/request.json').exists()
    alive = json.loads((OUT / 'alive-eligibility.json').read_text())
    assert alive['effective_key']['true']
    ammo = json.loads((OUT / 'ammo-ready.json').read_text())
    heavy = next(w for w in ammo['weapons'] if w['slot'] == 2)
    assert ammo['owner'] == alive['owned_before']['owner'] and ammo['active_slot'] == 2
    assert heavy['definition'] == '80a6a0a0' and heavy['loaded'] == 2
    initial_revision, initial_state, _ = state()
    assert held_scene(initial_state) and initial_state['stats']['deaths'] == 5
    pre = subprocess.run(BASE + ['/run/observer/read_eligibility021.py', '--binding',
                         '/run/evidence/client/alive-eligibility.json', '--output',
                         '/run/evidence/client/immediate-before-death.json'], capture_output=True, text=True)
    RESULT['before_read'] = {'returncode': pre.returncode, 'stderr': pre.stderr}
    pre.check_returncode()
    native = json.loads((OUT / 'immediate-before-death.json').read_text())
    assert native['effective_key']['true'] and native['avatar_word'] != 'ffffffff'
    argv = ['docker', 'exec', CLIENT, 'ffmpeg', '-hide_banner', '-nostdin', '-y',
            '-thread_queue_size', '1024', '-f', 'x11grab', '-framerate', '30',
            '-video_size', '1280x720', '-i', ':99.0', '-t', '45', '-c:v', 'libx264',
            '-preset', 'veryfast', '-threads', '2', '-crf', '20', '-pix_fmt', 'yuv420p',
            '-an', '/run/evidence/client/held-index021.mkv']
    recorder = subprocess.Popen(argv, stdout=(OUT / 'recording.log').open('x'), stderr=subprocess.STDOUT)
    RESULT['recording'] = {'host_pid': recorder.pid, 'time': time.time(), 'argv': argv}
    control('pad', 'press', 'r1', '--duration', '.2')
    RESULT['normal_fire_count'] = 1
    fired = time.monotonic()
    for index, scheduled in enumerate((4, 10, 16, 20), 1):
        while time.monotonic() - fired < scheduled:
            time.sleep(.1)
        revision, current, _ = state()
        assert held_scene(current), 'activity/scene/epoch changed'
        assert current['stats']['deaths'] == 6, 'one real ordinary death not observed'
        spontaneous = respawn_after(initial_revision)
        if spontaneous:
            RESULT['spontaneous_respawn_without_index_change'] = spontaneous
            break
        output = 'death-eligibility-' + str(index) + '.json'
        read = subprocess.run(BASE + ['/run/observer/read_eligibility021.py', '--binding',
                              '/run/evidence/client/alive-eligibility.json', '--output',
                              '/run/evidence/client/' + output], capture_output=True, text=True)
        RESULT['samples'].append({'scheduled_after_fire': scheduled, 'file': output,
                                  'returncode': read.returncode, 'stderr': read.stderr})
        save()
        if read.returncode:
            break
    control('screenshot', '--full-screen', '/run/evidence/client/held-index-end.png')
    # Ordinary recovery follows the measured no-input window. It is not an
    # index treatment and does not turn ineligible samples into a positive result.
    if not RESULT.get('spontaneous_respawn_without_index_change'):
        for attempt in range(2):
            _, current, _ = state()
            if not held_scene(current) or current['stats']['deaths'] != 6:
                break
            receipt = respawn_after(initial_revision)
            if receipt:
                RESULT['manual_recovery_receipt'] = receipt
                break
            control('pad', 'press', 'square', '--duration', '.8')
            RESULT['manual_recovery_inputs'].append(time.time())
            for _ in range(80):
                receipt = respawn_after(initial_revision)
                if receipt:
                    break
                time.sleep(.1)
            if receipt:
                RESULT['manual_recovery_receipt'] = receipt
                break
    RESULT['final_revision'], RESULT['final_state'], _ = state()
    assert not (EVIDENCE / 'probe/request.json').exists()
except Exception as error:
    RESULT['error'] = str(error)
finally:
    if recorder is not None:
        try:
            recorder.wait(timeout=50)
        except Exception as error:
            RESULT['recording_error'] = str(error)
    RESULT['capture_finished_unix'] = time.time()
    save()
    for args in [('pad', 'clear', '--all'), ('stop',), ('status',)]:
        control(*args, check=False)
    states = {}
    for name in [SERVER, CLIENT]:
        subprocess.run(['docker', 'stop', '-t', '15', name], stdout=subprocess.DEVNULL, check=True)
        obj = json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]
        assert obj['State']['Pid'] == 0
        states[name] = {'id': obj['Id'], 'state': obj['State']}
    (EVIDENCE / 'closure.json').write_text(json.dumps({'reason': 'held-index eligibility baseline ended',
        'time': time.time(), 'states': states, 'private_field_requests': 0,
        'assist': 'one guarded ammo fill only if performed; no maintenance/vitality/super/pose/flag write',
        'decoder': 'LLVM both unchanged'}, indent=2) + '\n')
    print(json.dumps(RESULT), flush=True)
