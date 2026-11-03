"""Read-only fixed-process/body/source guards for the bounded Gold1 approach."""
import hashlib
import json
import math
import os
from pathlib import Path
import sqlite3
import subprocess
import sys
import time

os.environ['XDG_RUNTIME_DIR'] = '/tmp/runtime-root'
sys.dont_write_bytecode = True
TOOLS = Path('/run/tools') if Path('/run/tools').exists() else Path(__file__).resolve().parents[5] / 'tools'
sys.path.insert(0, str(TOOLS))

INSTANCE = 'dread-patrol-c26771dedb6ecb4b5e69e2190eca030f'
OWNER = 'generated-destination/generated-destination:titan-light8'
SCRIPT = 'bd374ad118b49964d84573befaac7ba63bd19d3f9eec2b0e937b0e87e764739d'
UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
START = [240.44944763183594, 37.692562103271484, 8.944256782531738]


class Control:
    @staticmethod
    def ctl(*args):
        return subprocess.run([sys.executable, '/run/tools/rpcs3ctl.py', *map(str, args)],
                              capture_output=True, text=True, check=True, timeout=20)


def validate(sample, fixed=None):
    actor, mission = sample['actor'], sample['mission']
    state = mission['state']
    if (mission['instance_id'] != INSTANCE or mission['owner'] != OWNER or
            mission['activity_hash'] != 2084307227 or mission['script_hash'] != SCRIPT):
        raise RuntimeError('fixed baseline100 earned source/owner changed')
    if (sample['current'] != 152 or actor['camera']['camera_mode'] != 4 or actor['uuid'] != UUID or
            state['scene'] != 'mausoleum' or state['phase'] != 'plant1' or state['needsRestore'] or
            state['beacons'] != [True, True, False] or not state['scoutComplete'] or
            state['raceArmed'] or state['raceCharge'] != 0 or state['raceCheckpoints'] or
            state['raceComplete'] or state['completed'] or state['interrupted']):
        raise RuntimeError('ordinary unarmed Mausoleum approach context changed')
    position = actor['position']
    if (len(position) != 3 or not all(math.isfinite(v) for v in position) or
            math.dist(position[:2], START[:2]) > 110):
        raise RuntimeError('position escaped the bounded Gold1 approach area')
    identity = {'process': sample['process'], 'selector': sample['selector'],
                'connection': sample['connection'], 'admission_sha256': sample['admission_sha256'], 'uuid': actor['uuid'],
                'physics_owner': actor['physics']['owner'], 'scene_epoch': state['sceneEpoch'],
                'observation_epoch': state['observationEpoch']}
    if not 0 < identity['physics_owner'] < 0xffffffff:
        raise RuntimeError('full body identity unavailable')
    if fixed is not None and identity != fixed:
        raise RuntimeError('fixed process/body/admission/scene lifetime changed')
    return identity


def _sample(pid, trace, database, fixed=None):
    from rpcs3_assist_probe import process_identity
    from rpcs3_mission_route import latest_selection, live_context
    from verify_bubble_roundtrip import read_activity_sessions
    before = list(process_identity())
    if before[0] != pid:
        raise RuntimeError('owned native PID changed')
    selector, selected_at = latest_selection(trace)
    connection, current, _ = live_context(Control(), trace, selector,
                                         None if fixed is None else fixed['connection'], since=selected_at)
    session = read_activity_sessions(trace, decode_sensor_state=False)[connection]
    token = session['admission_token']
    if not isinstance(token, str) or not token:
        raise RuntimeError('actual primary admission unavailable')
    actor = json.loads(Control.ctl('memory', 'actor', '--physics-component', 'auto').stdout)
    with sqlite3.connect('file:' + str(database) + '?mode=ro', uri=True) as db:
        revision, raw = db.execute('SELECT revision,state_json FROM game_instances WHERE id=?', (INSTANCE,)).fetchone()
    mission = json.loads(raw)
    if list(process_identity()) != before:
        raise RuntimeError('process changed during observation')
    result = {'unix': time.time(), 'process': before, 'selector': selector,
              'connection': connection, 'admission_sha256': hashlib.sha256(token.encode()).hexdigest(),
              'current': current, 'actor': actor,
              'revision': revision, 'mission': mission}
    validate(result, fixed)
    return result


def sample(pid, trace, database, fixed=None, diagnostic=None, *, clock=time.monotonic, sleep=time.sleep):
    """Retry only failed read subprocesses; never retry a control action.

    Source/owner/current validation errors remain immediately fatal. Each retry
    runs the entire unchanged read and its final identity/source validation.
    """
    deadline = clock() + 2
    while True:
        try:
            return _sample(pid, trace, database, fixed)
        except subprocess.CalledProcessError as error:
            detail = {'returncode': error.returncode, 'argv': error.cmd,
                      'stdout': error.stdout, 'stderr': error.stderr}
            if diagnostic is not None:
                diagnostic('read-interval-unavailable', **detail)
            else:
                folder = Path('/run/evidence/gold-approach107')
                if folder.is_dir():
                    with (folder / 'read-errors.jsonl').open('a') as output:
                        output.write(json.dumps({'unix': time.time(), **detail}) + '\n')
            if clock() >= deadline:
                raise
            sleep(0.1)
