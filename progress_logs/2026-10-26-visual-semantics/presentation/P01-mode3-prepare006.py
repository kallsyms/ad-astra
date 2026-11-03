#!/usr/bin/env python3
"""Prepared same safe floor, natural Deploy and automatic mode3 map block."""
from pathlib import Path
import json
import re
import sqlite3
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation')
EVIDENCE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001')
SCRIPTS = ROOT / 'server/visual-probe-map-mode3-006'
CLIENT = 'd1-visual-semantics-presentation-20261026-client'
EXEC = ['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
        '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', CLIENT]
RESULT = EVIDENCE / 'client/P01-mode3-006-preparation-result.json'
assert not RESULT.exists()
events = []


def record(kind, **values):
    entry = dict(kind=kind, time_unix=time.time(), **values)
    events.append(entry)
    print(json.dumps(entry), flush=True)


failure = None
assist_pid = None
try:
    record('armed_read_only_world_wait')
    until = time.monotonic() + 180
    while True:
        reply = subprocess.run(EXEC + ['python3', '/run/tools/rpcs3ctl.py', 'memory', 'actor'],
                               capture_output=True, text=True, timeout=15)
        if reply.returncode == 0:
            pose = json.loads(reply.stdout)
            if pose['camera']['camera_mode'] == 4:
                record('world_ready', pose=pose)
                break
        if time.monotonic() >= until:
            raise RuntimeError('bounded world-ready wait expired')
        time.sleep(.4)
    program = "import subprocess,json,time; from pathlib import Path; p=subprocess.Popen(['python3','/run/tools/rpcs3_vitality_assist.py','--refresh-seconds','90','--output','/run/evidence/client/P01-mode3-006-vitality.jsonl'],stdout=Path('/run/evidence/client/P01-mode3-006-vitality-stdout.log').open('x'),stderr=subprocess.STDOUT); x={'pid':p.pid,'assist_started_unix':time.time(),'mode':'bounded90sdamage_pool_refresh'}; Path('/run/evidence/client/P01-mode3-006-vitality-process.json').write_text(json.dumps(x,indent=2)); print(json.dumps(x))"
    reply = subprocess.run(EXEC + ['python3', '-c', program],
                           capture_output=True, text=True, timeout=15, check=True)
    started = json.loads(reply.stdout)
    assist_pid = started['pid']
    record('fixed_assist_started', **started)
    command = ['python3', str(SCRIPTS / 'P09-local-route.py'), 'replay',
               '/tmp/d1-visual-semantics-20261026/source/tools/input_examples/routes/moon_patrol_warsat_approach.json',
               '--host', 'owned-local-docker', '--container', CLIENT,
               '--control', '/run/server/visual-probe-map-mode3-006/P09-rpcs3ctl.py',
               '--trace', str(EVIDENCE / 'server/traces-waypoint-mode3-006/decrypted_bap.jsonl'),
               '--output-dir', str(EVIDENCE / 'client/P01-mode3-006-warsat-approach')]
    record('unchanged_guarded_route_begin', command=command)
    reply = subprocess.run(command, capture_output=True, text=True, timeout=90)
    record('unchanged_guarded_route_return', exit=reply.returncode,
           stdout=reply.stdout, stderr=reply.stderr)
    if reply.returncode:
        raise RuntimeError('standard guarded route refused; no automatic write retry')
    # Stay at this floor. Open ordinary NavMode once before the field block.
    nav = subprocess.run(EXEC + ['python3', '/run/tools/rpcs3ctl.py', 'pad', 'press', 'select', '--duration', '0.12'], check=True, capture_output=True, text=True, timeout=10)
    record('ordinary_navmode_input', output=nav.stdout)
    time.sleep(.5)
    # No approach, Ghost, view adjustment or controller action follows.
    until = time.monotonic() + 60
    while True:
        logs = subprocess.check_output(['docker', 'logs', 'd1-visual-semantics-presentation-20261026-waypointmode3006-server'],
                                       stderr=subprocess.STDOUT, text=True, timeout=15)
        instances = re.findall(r'msg="mission instance created" instance_id=(moon-patrol-[a-z0-9]+)', logs)
        assert len(instances) == 1, 'fresh Moon instance not uniquely joined'
        database = sqlite3.connect('file:' + str(ROOT / 'server/server-map-mode3-006.sqlite') + '?mode=ro', uri=True)
        row = database.execute('select state_json from game_instances where id=?', (instances[0],)).fetchone()
        database.close()
        event = json.loads(row[0]).get('state', {}).get('public_events', {}).get('state', {}).get('8') if row else None
        if event and event['phase'] == 'deploy':
            remaining = event['deadline'] - time.time()*1000
            assert remaining >= 45000, 'less than45seconds of original Deploy remain; no field request'
            record('natural_deploy_gate', remaining_millis=remaining, event=event)
            break
        if event and event['phase'] not in ('scheduled', 'deploy'):
            raise RuntimeError('ordinary Deploy ended before sensitive baseline')
        if time.monotonic() >= until:
            raise RuntimeError('bounded positive Deploy readiness wait expired')
        time.sleep(.2)
    scope = subprocess.run(['python3', str(SCRIPTS / 'P01-mode3-scope006.py')], capture_output=True, text=True, check=True, timeout=15)
    record('exact_scope_bound', output=scope.stdout)
    subprocess.run(['docker', 'cp', str(SCRIPTS / 'native-admission.json'), CLIENT + ':/tmp/P01-mode3-006-admission.json'], check=True, timeout=10)
    record('automatic_field_block_begin')
    reply = subprocess.run(['python3', str(SCRIPTS / 'P01-map-mode3-batch006.py')],
                           capture_output=True, text=True, timeout=60)
    record('automatic_field_block_return', exit=reply.returncode, stdout=reply.stdout, stderr=reply.stderr)
    if reply.returncode:
        raise RuntimeError('field block command failed; no retry')
    rows = [json.loads(line) for line in (SCRIPTS / 'host-batch.jsonl').read_text().splitlines()]
    outcome, = [row for row in rows if row['kind'] == 'batch_closed']
    record('field_block_result', result=outcome)
    if outcome['failure'] or not outcome['explicit_original_cleanup']:
        raise RuntimeError('field block partial/failed; original receipts retained')
except Exception as error:
    failure = repr(error)
    record('failed_stop', error=failure)
finally:
    if assist_pid:
        cleanup = "from pathlib import Path; import os,signal; p=" + str(assist_pid) + "; f=Path('/proc')/str(p)/'cmdline'; data=f.read_bytes() if f.exists() else b''; assert not data or b'rpcs3_vitality_assist.py' in data; os.kill(p,signal.SIGINT) if data else None"
        try:
            subprocess.run(EXEC + ['python3', '-c', cleanup], check=True,
                           capture_output=True, text=True, timeout=15)
        except Exception as error:
            record('assist_cleanup_error', error=repr(error))
    with RESULT.open('x') as stream:
        json.dump(dict(status='bounded_path_complete_pending_independent_review' if failure is None else 'failed_stop',
                       failure=failure, events=events,
                       control_limit='No controller action after the unchanged safe-floor route. Exact mode3 map result remains pending independent original native wire/frame review.'), stream, indent=2)
        stream.write('\n')
    record('preparation_controller_released', result=str(RESULT))
