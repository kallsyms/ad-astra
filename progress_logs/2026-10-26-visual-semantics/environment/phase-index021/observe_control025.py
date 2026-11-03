"""One real-death, held-index eligibility baseline; no private field request."""
from pathlib import Path
import json
import sqlite3
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment/phase-index021')
RUN = ROOT / 'runtime-crota025'
EVIDENCE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/phase-index021/runtime-crota025/evidence')
OUT = EVIDENCE / 'client'
CLIENT = 'd1-environment-phase-index025-client'
SERVER = 'd1-environment-phase-index025-server'
CONTEXT = json.loads((OUT / 'crota-context025.json').read_text())
INSTANCE = CONTEXT['instance']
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
    return (all(current[key] == CONTEXT[key] for key in
                ('observationEpoch', 'sceneEpoch', 'scene', 'phase')) and
            current['phase'] == 'hellmouth-descent' and not current.get('completed', False) and
            not current.get('interrupted', False) and not current.get('checkpointRequired', False) and
            current['stats']['kills'] == 0)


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
    native_life = json.loads((OUT / 'alive-lifetime023.json').read_text())
    assert native_life['lifetime']['PhaseIndex'] == 0
    assert native_life['lifetime']['Phase'] == 3
    assert native_life['lifetime']['PhaseHash'] == '904f3e56'
    initial_revision, initial_state, _ = state()
    assert held_scene(initial_state) and initial_state['stats']['deaths'] == 0
    pre = subprocess.run(BASE + ['/run/observer/read_eligibility023.py', '--binding',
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
            '-an', '/run/evidence/client/held-index025.mkv']
    recorder = subprocess.Popen(argv, stdout=(OUT / 'recording.log').open('x'), stderr=subprocess.STDOUT)
    RESULT['recording'] = {'host_pid': recorder.pid, 'time': time.time(), 'argv': argv}
    time.sleep(.5)  # Retain the ordinary pre-fire view in the independent clip.
    control('pad', 'press', 'r1', '--duration', '.2')
    RESULT['normal_fire_count'] = 1
    fired = time.monotonic()
    for index, scheduled in enumerate((4, 10, 16, 20), 1):
        while time.monotonic() - fired < scheduled:
            time.sleep(.1)
        revision, current, _ = state()
        lifecycle = {key: current.get(key) for key in
                     ('phase', 'scene', 'sceneEpoch', 'observationEpoch',
                      'stats', 'interrupted', 'checkpointRequired')}
        RESULT.setdefault('observed_lifecycle', []).append(
            dict(scheduled_after_fire=scheduled, revision=revision, state=lifecycle))
        # These are observations. Ordinary death/connection progress is not
        # permission to discard the read-only window or stop a healthy client.
        spontaneous = respawn_after(initial_revision)
        if spontaneous:
            RESULT['spontaneous_respawn_without_index_change'] = spontaneous
            break
        output = 'death-eligibility-' + str(index) + '.json'
        read = subprocess.run(BASE + ['/run/observer/sample023.py', '--binding',
                              '/run/evidence/client/alive-eligibility.json', '--output',
                              '/run/evidence/client/' + output], capture_output=True, text=True)
        RESULT['samples'].append({'scheduled_after_fire': scheduled, 'file': output,
                                  'returncode': read.returncode, 'stderr': read.stderr})
        save()
        measured = json.loads((OUT / output).read_text())
        RESULT['samples'][-1]['native_status'] = measured.get('status')
        RESULT['samples'][-1]['native_index'] = measured.get('lifetime', {}).get('PhaseIndex')
        RESULT['samples'][-1]['eligible'] = measured.get('eligibility_after', {}).get('eligible')
        # Preserve refusals and continue recording. The supervisor can rebind
        # a real new admission with the existing owned reader after this window.
        save()
    control('screenshot', '--full-screen', '/run/evidence/client/held-index-end.png')
    # Ordinary recovery follows the measured no-input window. It is not an
    # index treatment and does not turn ineligible samples into a positive result.
    if not RESULT.get('spontaneous_respawn_without_index_change'):
        for attempt in range(3):
            _, current, _ = state()
            if (current.get('phase') != 'hellmouth-descent' or
                    current.get('scene') != CONTEXT['scene'] or
                    current.get('sceneEpoch') != CONTEXT['sceneEpoch'] or
                    current['stats']['deaths'] != 1):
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
    control('pad', 'clear', '--all', check=False)
    RESULT['client_left_running_for_supervisor'] = True
    save()
    print(json.dumps(RESULT), flush=True)
