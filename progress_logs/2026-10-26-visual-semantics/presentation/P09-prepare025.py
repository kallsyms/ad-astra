#!/usr/bin/env python3
"""Prepared safe-floor route, positive Deploy gate and existing field block."""
from pathlib import Path
import json
import re
import sqlite3
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation')
EVIDENCE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001')
SCRIPTS = Path('/tmp/d1-visual-semantics-20261026/presentation-progress-batch-025')
CLIENT = 'd1-visual-semantics-presentation-20261026-client'
EXEC = ['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
        '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', CLIENT]
RESULT = EVIDENCE / 'client/P09-source025-preparation-result.json'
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
    program = "import subprocess,json,time; from pathlib import Path; p=subprocess.Popen(['python3','/run/tools/rpcs3_vitality_assist.py','--refresh-seconds','90','--output','/run/evidence/client/P09-source025-vitality.jsonl'],stdout=Path('/run/evidence/client/P09-source025-vitality-stdout.log').open('x'),stderr=subprocess.STDOUT); x={'pid':p.pid,'assist_started_unix':time.time(),'mode':'bounded90sdamage_pool_refresh'}; Path('/run/evidence/client/P09-source025-vitality-process.json').write_text(json.dumps(x,indent=2)); print(json.dumps(x))"
    reply = subprocess.run(EXEC + ['python3', '-c', program],
                           capture_output=True, text=True, timeout=15, check=True)
    started = json.loads(reply.stdout)
    assist_pid = started['pid']
    record('fixed_assist_started', **started)
    command = ['python3', str(SCRIPTS / 'P09-local-route.py'), 'replay',
               '/tmp/d1-visual-semantics-20261026/source/tools/input_examples/routes/moon_patrol_warsat_approach.json',
               '--host', 'owned-local-docker', '--container', CLIENT,
               '--control', '/run/server/visual-probe-source-025/P09-rpcs3ctl.py',
               '--trace', str(EVIDENCE / 'server/traces-source-025/decrypted_bap.jsonl'),
               '--output-dir', str(EVIDENCE / 'client/P09-source025-warsat-approach')]
    record('unchanged_guarded_route_begin', command=command)
    reply = subprocess.run(command, capture_output=True, text=True, timeout=90)
    record('unchanged_guarded_route_return', exit=reply.returncode,
           stdout=reply.stdout, stderr=reply.stderr)
    if reply.returncode:
        raise RuntimeError('standard guarded route refused; no automatic write retry')
    # Stay at the qualified floor. No approach, Ghost input or camera action.
    until = time.monotonic() + 60
    while True:
        logs = subprocess.check_output(['docker', 'logs', 'd1-visual-semantics-presentation-source025-20261026-server'],
                                       stderr=subprocess.STDOUT, text=True, timeout=15)
        instances = re.findall(r'msg="mission instance created" instance_id=(moon-patrol-[a-z0-9]+)', logs)
        assert len(instances) == 1, 'fresh Moon instance not uniquely joined'
        database = sqlite3.connect('file:' + str(ROOT / 'server/server-source025.sqlite') + '?mode=ro', uri=True)
        row = database.execute('select state_json from game_instances where id=?', (instances[0],)).fetchone()
        database.close()
        event = json.loads(row[0]).get('state', {}).get('public_events', {}).get('state', {}).get('8') if row else None
        if event and event['phase'] == 'deploy':
            remaining = event['deadline'] - time.time()*1000
            assert remaining >= 45000, 'less than45seconds of original Deploy remain; no field request'
            inspector = [str(ROOT / 'bin/d1-sensor-inspect-progress-source'), '-input',
                         str(EVIDENCE / 'server/traces-source-025/decrypted_bap.jsonl'),
                         '-key', '25211add', '-variant', '28', '-index', '221', '-native-field', '2']
            report = json.loads(subprocess.run(inspector, capture_output=True, text=True, check=True, timeout=15).stdout)
            positive = [x for x in report['latest'] if x['record']['native_fields']['0'] == 1 and
                        x['record']['native_fields']['2'] == 0x80000001 and
                        x['record']['native_fields']['3'] == 0x80000000 + event['occurrence']]
            if not report['failures'] and len(positive) == 1:
                monitor_path = EVIDENCE / 'server/P09-source025-positive-monitor.json'
                with monitor_path.open('x') as stream:
                    json.dump(report, stream, indent=2)
                    stream.write('\n')
                record('positive_deploy_gate', remaining_millis=remaining, event=event, monitor=positive[0],
                       saved_monitor_report=str(monitor_path))
                break
        if event and event['phase'] not in ('scheduled', 'deploy'):
            raise RuntimeError('ordinary Deploy ended before sensitive baseline')
        if time.monotonic() >= until:
            raise RuntimeError('bounded positive Deploy readiness wait expired')
        time.sleep(.2)
    record('automatic_field_block_begin')
    reply = subprocess.run(['python3', str(SCRIPTS / 'P09-run025.py')],
                           capture_output=True, text=True, timeout=60)
    record('automatic_field_block_return', exit=reply.returncode, stdout=reply.stdout, stderr=reply.stderr)
    if reply.returncode:
        raise RuntimeError('field block command failed; no retry')
    outcome = json.loads((EVIDENCE / 'server/P09-source025-batch-result.json').read_text())
    record('field_block_result', status=outcome['status'], explicit_restore=outcome['explicit_restore_completed'])
    if outcome['status'] != 'completed_for_offline_review':
        raise RuntimeError('field block reports failure/partial result; original receipts retained')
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
                       control_limit='No controller action after the unchanged safe-floor route. Exact field result remains pending independent native wire/frame review.'), stream, indent=2)
        stream.write('\n')
    record('preparation_controller_released', result=str(RESULT))
