#!/usr/bin/env python3
"""One prepared world-ready, fixed assist and unchanged guarded-route command."""
from pathlib import Path
import json
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation')
EVIDENCE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001')
SCRIPTS = Path('/tmp/d1-visual-semantics-20261026/presentation-progress-batch-020')
CLIENT = 'd1-visual-semantics-presentation-20261026-client'
EXEC = ['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
        '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', CLIENT]
RESULT = EVIDENCE / 'client/P09-source020-preparation-result.json'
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
    program = "import subprocess,json,time; from pathlib import Path; p=subprocess.Popen(['python3','/run/tools/rpcs3_vitality_assist.py','--refresh-seconds','90','--output','/run/evidence/client/P09-source020-vitality.jsonl'],stdout=Path('/run/evidence/client/P09-source020-vitality-stdout.log').open('x'),stderr=subprocess.STDOUT); x={'pid':p.pid,'assist_started_unix':time.time(),'mode':'bounded90sdamage_pool_refresh'}; Path('/run/evidence/client/P09-source020-vitality-process.json').write_text(json.dumps(x,indent=2)); print(json.dumps(x))"
    reply = subprocess.run(EXEC + ['python3', '-c', program],
                           capture_output=True, text=True, timeout=15, check=True)
    started = json.loads(reply.stdout)
    assist_pid = started['pid']
    record('fixed_assist_started', **started)
    command = ['python3', str(SCRIPTS / 'P09-local-route.py'), 'replay',
               '/tmp/d1-visual-semantics-20261026/source/tools/input_examples/routes/moon_patrol_warsat_approach.json',
               '--host', 'owned-local-docker', '--container', CLIENT,
               '--control', '/run/server/visual-probe-source-020/P09-rpcs3ctl.py',
               '--trace', str(EVIDENCE / 'server/traces-source-020/decrypted_bap.jsonl'),
               '--output-dir', str(EVIDENCE / 'client/P09-source020-warsat-approach')]
    record('unchanged_guarded_route_begin', command=command)
    reply = subprocess.run(command, capture_output=True, text=True, timeout=90)
    record('unchanged_guarded_route_return', exit=reply.returncode,
           stdout=reply.stdout, stderr=reply.stderr)
    if reply.returncode:
        raise RuntimeError('standard guarded route refused; no automatic write retry')
except Exception as error:
    failure = repr(error)
    record('failed_stop', error=failure)
finally:
    if failure and assist_pid:
        cleanup = "from pathlib import Path; import os,signal; p=" + str(assist_pid) + "; f=Path('/proc')/str(p)/'cmdline'; data=f.read_bytes() if f.exists() else b''; assert not data or b'rpcs3_vitality_assist.py' in data; os.kill(p,signal.SIGINT) if data else None"
        try:
            subprocess.run(EXEC + ['python3', '-c', cleanup], check=True,
                           capture_output=True, text=True, timeout=15)
        except Exception as error:
            record('assist_cleanup_error', error=repr(error))
    with RESULT.open('x') as stream:
        json.dump(dict(status='ready_for_actual_landing_gate' if failure is None else 'failed_stop',
                       failure=failure, events=events,
                       control_limit='No ordinary approach/Ghost interaction or field requests in this command.'), stream, indent=2)
        stream.write('\n')
    record('preparation_controller_released', result=str(RESULT))
