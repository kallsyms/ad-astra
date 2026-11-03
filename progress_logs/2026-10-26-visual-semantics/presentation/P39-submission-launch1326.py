"""One prepared ordinary Dark Within approach and full natural audio window."""
import importlib.util
import json
from pathlib import Path
import subprocess
import time

from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity
import rpcs3_vitality_assist as vitality

ROOT = Path('/run/evidence/client001')
CTL = ['python3', '/run/tools/rpcs3ctl.py']
result = {'id': 'P39-submission-launch1326', 'started_unix': time.time(), 'stages': []}


def run(argv, timeout=30):
    start = time.time()
    call = subprocess.run(argv, capture_output=True, text=True, timeout=timeout)
    result['stages'].append({'argv': argv, 'started_unix': start,
                             'finished_unix': time.time(), 'returncode': call.returncode,
                             'stdout': call.stdout, 'stderr': call.stderr})
    if call.returncode:
        raise ValueError('prepared ordinary stage refused: ' + str(argv))
    return call


assist = ROOT / 'assist1326.json'
try:
    deadline = time.monotonic() + 180
    client = PineClient(28012, timeout=3)
    while True:
        try:
            pid, start = process_identity()
            outer = client.read('read32', 0x01ABC8AC)
            if not 0x10000 <= outer < 0x80000000 - 0x94:
                raise ValueError('waiting for owned activity')
            if client.read('read32', outer + 0x90) != 56:
                raise ValueError('waiting for ordinary initial Current56')
            actor = json.loads(run(CTL + ['memory', 'actor', '--physics-component', 'auto'], 10).stdout)
            if actor['camera']['camera_mode'] != 4:
                raise ValueError('waiting for playable camera4')
            break
        except Exception as error:
            with (ROOT / 'readiness1326.jsonl').open('a') as stream:
                stream.write(json.dumps({'time_unix': time.time(), 'error': str(error)}) + '\n')
            if time.monotonic() >= deadline:
                raise
            time.sleep(.5)
    result['native'] = {'pid': pid, 'start_ticks': start}
    route = ['python3', '/run/private/P39-known-route824.py', '--pid', str(pid),
             '--start-ticks', str(start)]
    run(route + ['--label', 'approach1326', '--start-index', '0', '--end-index', '5'], 150)
    # Scale only after the private room loads, avoiding a stale pre-transition
    # assist journal. This does not supply or edit a mission sensor/event.
    owned = vitality.inspect(client)
    if owned['limits'] != [65.0, 65.0, 85.0, 85.0]:
        raise ValueError('fresh private-room original vitality differs')
    result['guardian'] = owned['owner']
    run(['python3', '/run/tools/rpcs3_vitality_assist.py', '--scale', '100',
         '--output', str(assist)])
    run(route + ['--label', 'ghost1326', '--start-index', '5', '--end-index', '6'], 45)
    if process_identity() != (pid, start) or vitality.inspect(client)['owner'] != owned['owner']:
        raise ValueError('owner changed after ordinary Ghost setup')
    run(['python3', '/run/private/P39-submission-window1324.py', '--pid', str(pid),
         '--start-ticks', str(start), '--guardian', str(owned['owner']),
         '--label', 'natural1326'], 75)
    result['status'] = 'natural_complete_requires_queued_command_media_origin_review'
except Exception as error:
    result.update(status='refused_or_incomplete', error=f'{type(error).__name__}: {error}')
finally:
    if assist.exists():
        try:
            run(['python3', '/run/tools/rpcs3_vitality_assist.py', '--restore', str(assist),
                 '--output', str(ROOT / 'restore1326.json')])
        except Exception as error:
            result['restore_error'] = str(error)
    try:
        run(CTL + ['pad', 'clear', '--all'])
    except Exception as error:
        result['pad_clear_error'] = str(error)
    result['finished_unix'] = time.time()
    (ROOT / 'natural-launch1326.json').open('x').write(json.dumps(result, indent=2) + '\n')
print(json.dumps({k: v for k, v in result.items() if k != 'stages'}))
raise SystemExit(0 if result['status'].startswith('natural_complete') else 2)
