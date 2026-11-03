"""Run one already-prepared019 field window, then close the owned lifetime."""
import json
from pathlib import Path
import re
import signal
import sqlite3
import subprocess
import sys
import time

trial, native_pid, start_ticks, requested_slice, database_name = sys.argv[1:]
assert (trial, requested_slice) in (('B2', '-1'),)
assert database_name in ('working.sqlite', 'working-gjall.sqlite')
root = Path('/home/nickgregory/d1-visual-semantics-20261026/environment/spawn-slice019')
run = root / ('runtime-' + trial)
evidence = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/spawn-slice019') / ('runtime-' + trial) / 'evidence'
out = evidence / 'client'
client = 'd1-environment-spawn-slice019-' + trial + '-client'
server = 'd1-environment-spawn-slice019-' + trial + '-server'
instance = 'cayde-stash-8131638d9dc4ec237c3981863afcc82f'
observer = None
helper_pid = None
recorder = None
result = {'trial': trial, 'started_unix': time.time(), 'normal_fire_count': 0,
          'database': database_name, 'square_attempts': [], 'limit': 'Native/wire/clip join remains independent.'}


def save():
    (out / 'window-result.json').write_text(json.dumps(result, indent=2) + '\n')


def control(*arguments):
    subprocess.run(['python3', str(run / 'control.py'), *arguments], check=True)


def snapshot():
    with sqlite3.connect('file:' + str(run / 'server' / database_name) + '?mode=ro', uri=True, timeout=1) as database:
        revision, raw = database.execute('select revision,state_json from game_instances where id=?', (instance,)).fetchone()
    return revision, json.loads(raw)['state']


def respawn_receipt(after_revision):
    with sqlite3.connect('file:' + str(run / 'server' / database_name) + '?mode=ro', uri=True, timeout=1) as database:
        rows = database.execute('select revision,event_json from game_events where instance_id=? and revision>? order by revision', (instance, after_revision)).fetchall()
    for revision, raw in rows:
        event = json.loads(raw)
        if event['type'] == 'player.respawned':
            return {'revision': revision, 'event': event, 'observed_unix': time.time()}
    return None


def respawn_prompt_ready(returncode, prompt, already_requested=False):
    return not already_requested and returncode == 0 and 'RESPAWN' in prompt and re.search(r'\bRESPAWN\s+IN\b', prompt) is None


try:
    initial_revision, initial_state = snapshot()
    assert initial_state['stats']['deaths'] == 5 and initial_state['stats']['kills'] == 7
    recargv = ['docker', 'exec', client, 'ffmpeg', '-hide_banner', '-nostdin', '-y',
               '-thread_queue_size', '1024', '-f', 'x11grab', '-framerate', '30',
               '-video_size', '1280x720', '-i', ':99.0', '-t', '50', '-c:v',
               'libx264', '-preset', 'veryfast', '-threads', '2', '-crf', '20',
               '-pix_fmt', 'yuv420p', '-an', '/run/evidence/client/ordinary019-' + trial + '.mkv']
    recorder = subprocess.Popen(recargv, stdout=(out / 'recording.log').open('x'), stderr=subprocess.STDOUT)
    (out / 'recording-start.json').write_text(json.dumps({'host_pid': recorder.pid, 'time': time.time(), 'argv': recargv}))
    trace = out / 'selection-trace.log'
    argv = ['docker', 'exec', '-e', 'PYTHONPATH=/run/tools:/run/observer', client,
            'python3', '-u', '/run/observer/trace019.py', 'trace', '--binding',
            '/run/evidence/client/selection-binding.json']
    observer = subprocess.Popen(argv, stdout=trace.open('x'), stderr=subprocess.STDOUT)
    for _ in range(150):
        text = trace.read_text(errors='replace')
        if observer.poll() is not None:
            raise RuntimeError('observer exited; stage and fire suppressed')
        match = re.search(r'trace SIGUSR1 trigger armed for pid (\d+)', text)
        if match:
            additions = [line for line in text.splitlines() if line.startswith('Qd1TraceAdd:')]
            assert len(additions) == 11 and all(line.endswith(' -> OK') for line in additions)
            helper_pid = int(match.group(1))
            break
        time.sleep(.1)
    else:
        raise RuntimeError('observer readiness timeout; stage and fire suppressed')
    (out / 'observer-start.json').write_text(json.dumps({'host_pid': observer.pid, 'helper_pid': helper_pid, 'argv': argv, 'time': time.time()}))
    subprocess.run(['python3', str(root / 'tools/once019.py'), '--client', client,
                    '--server', server, '--pid', native_pid, '--start-ticks', start_ticks,
                    '--slice', requested_slice, '--evidence', str(out), '--probe', str(evidence / 'probe'),
                    '--observer-log', str(trace)], check=True)
    result['stage_qualified'] = True
    control('pad', 'press', 'r1', '--duration', '.2')
    result['normal_fire_count'] = 1
    fired = time.monotonic()
    time.sleep(3)
    control('screenshot', '--full-screen', '/run/evidence/client/after-one-rocket.png')
    # Timings schedule ordinary inputs; only the actual journal and native
    # recipient establish death and respawn. The publisher is never retried.
    death_revision = None
    receipt = None
    for attempt, scheduled in enumerate((10, 16, 22, 28), 1):
        while time.monotonic() - fired < scheduled:
            time.sleep(.1)
        revision, state = snapshot()
        if state.get('observationEpoch') != initial_state.get('observationEpoch'):
            raise RuntimeError('activity observation restarted; no further control')
        if state['stats']['deaths'] != 6 or state['stats']['kills'] != 7:
            raise RuntimeError('one actual death with held kills not observed; no more attacks')
        death_revision = death_revision or revision
        receipt = respawn_receipt(initial_revision)
        if receipt:
            break
        image = '/run/evidence/client/before-square-' + str(attempt) + '.png'
        control('screenshot', '--full-screen', image)
        ocr = subprocess.run(['docker', 'exec', client, 'tesseract', image, 'stdout', '--psm', '11'], capture_output=True, text=True, timeout=5)
        (out / ('square-prompt-' + str(attempt) + '.json')).write_text(json.dumps({'returncode': ocr.returncode, 'stdout': ocr.stdout, 'stderr': ocr.stderr}))
        prompt = ocr.stdout.upper()
        # The retained B original says RESPawn IN 2 while OCR omits the
        # Guardian Down title. A countdown or unreadable image is not an end
        # condition: retain it and try the next bounded ordinary prompt sample.
        if not respawn_prompt_ready(ocr.returncode, prompt, bool(result['square_attempts'])):
            result.setdefault('square_prompt_unavailable', []).append(attempt)
            continue
        control('pad', 'press', 'square', '--duration', '.8')
        result['square_attempts'].append({'attempt': attempt, 'time': time.time(), 'death_revision': revision})
        save()
        for _ in range(80):
            receipt = respawn_receipt(initial_revision)
            if receipt:
                break
            time.sleep(.1)
        if receipt:
            break
    while receipt is None and death_revision is not None and time.monotonic() - fired < 35:
        receipt = respawn_receipt(initial_revision)
        if receipt:
            break
        time.sleep(.2)
    result['respawn_receipt'] = receipt
    if receipt:
        time.sleep(2)
        control('screenshot', '--full-screen', '/run/evidence/client/respawn.png')
        result['post_reads'] = []
        for attempt in range(1, 4):
            filename = 'respawn-owned-' + str(attempt) + '.jsonl'
            argv = ['docker', 'exec', '-e', 'PYTHONPATH=/run/tools:/run/observer', client,
                    'python3', '/run/observer/read019.py', '--pid', native_pid,
                    '--start-ticks', start_ticks, '--output', '/run/evidence/client/' + filename]
            read = subprocess.run(argv, capture_output=True, text=True, timeout=10)
            result['post_reads'].append({'file': filename, 'returncode': read.returncode, 'stdout': read.stdout, 'stderr': read.stderr})
            if read.returncode == 0:
                raw = (out / filename).read_text()
                (out / 'respawn-owned.jsonl').write_text(raw)
                native = json.loads(raw.splitlines()[-1])
                result['fresh_body'] = {'owner': native['owner'], 'position': native['actor']['position'], 'fallback': native['fallback_hex']}
                break
            if 'playable camera required' not in read.stderr:
                break
            # This is a bounded read after an actual respawn receipt. Only the
            # known transition-camera refusal is retried; all identity guards hold.
            time.sleep(1)
    result['final_revision'], result['final_state'] = snapshot()
    save()
except Exception as error:
    result['error'] = str(error)
    save()
finally:
    result['cleanup_errors'] = []
    if helper_pid is not None and observer.poll() is None:
        code = ("from pathlib import Path;import os,signal;pid=" + str(helper_pid) +
                ";c=Path('/proc',str(pid),'cmdline').read_bytes();assert b'trace019.py' in c and b'selection-binding.json' in c;os.kill(pid,signal.SIGUSR1)")
        try:
            subprocess.run(['docker', 'exec', client, 'python3', '-c', code], check=True)
            observer.wait(timeout=10)
        except Exception as error:
            result['cleanup_errors'].append('observer: ' + str(error))
    if recorder is not None:
        try:
            recorder.wait(timeout=55)
        except Exception as error:
            result['cleanup_errors'].append('recorder: ' + str(error))
    result['capture_finished_unix'] = time.time()
    save()
    for arguments in (('pad', 'clear', '--all'), ('stop',), ('status',)):
        try:
            control(*arguments)
        except Exception as error:
            result['cleanup_errors'].append('control: ' + str(error))
    config = run / 'client/client/rpcs3/config.yml'
    text = config.read_text()
    if 'PPU Decoder: Interpreter (static)' in text:
        config.write_text(text.replace('PPU Decoder: Interpreter (static)', 'PPU Decoder: Recompiler (LLVM)'))
    states = {}
    for name in (server, client):
        subprocess.run(['docker', 'stop', '-t', '15', name], check=True, stdout=subprocess.DEVNULL)
        item = json.loads(subprocess.check_output(['docker', 'inspect', name]))[0]
        assert item['State']['Pid'] == 0
        states[name] = {'id': item['Id'], 'state': item['State']}
    (evidence / 'closure.json').write_text(json.dumps({'time': time.time(), 'native': [int(native_pid), int(start_ticks)],
        'states': states, 'decoder_restored': 'Recompiler (LLVM)', 'assist': 'One guarded ammo refill; no maintenance/vitality/super/teleport',
        'normal_fire_count': result['normal_fire_count'], 'result': 'window-result.json; native/wire/clip join pending'}, indent=2) + '\n')
    print(json.dumps({'trial': trial, 'closed': True, 'result': result}), flush=True)
