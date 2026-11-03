#!/usr/bin/env python3
"""One bounded private Moon mask batch; no semantic acceptance is automated."""
from pathlib import Path
import hashlib
import json
import os
import re
import signal
import sqlite3
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation')
EVIDENCE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001')
SCRIPTS = Path('/tmp/d1-visual-semantics-20261026/presentation-mask-batch-017')
PROBE = ROOT / 'server/visual-probe-mask-017'
CLIENT = 'd1-visual-semantics-presentation-20261026-client'
SERVER = 'd1-visual-semantics-presentation-mask017-20261026-server'
EXEC = ['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
        '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', '-e', 'PYTHONPATH=/run/tools', CLIENT]
RESULT = EVIDENCE / 'server/P07-mask017-r2-batch-result.json'
events = []


def run(command, timeout=15):
    result = subprocess.run(command, capture_output=True, text=True, timeout=timeout)
    if result.returncode:
        raise RuntimeError({'command': command, 'exit': result.returncode,
                            'stdout': result.stdout[-1800:], 'stderr': result.stderr[-1800:]})
    return result.stdout


def ctl(*arguments):
    return run(EXEC + ['python3', '/run/tools/rpcs3ctl.py', *map(str, arguments)])


def record(kind, **values):
    entry = dict(kind=kind, time_unix=time.time(), **values)
    events.append(entry)
    print(json.dumps(entry), flush=True)


def event_state():
    logs = subprocess.check_output(['docker', 'logs', SERVER], stderr=subprocess.STDOUT,
                                   text=True, timeout=15)
    ids = re.findall(r'msg="mission instance created" instance_id=(moon-patrol-[a-z0-9]+)', logs)
    if len(ids) != 1:
        return None
    db = sqlite3.connect('file:' + str(ROOT / 'server/server-mask-017.sqlite') + '?mode=ro', uri=True)
    row = db.execute('select state_json from game_instances where id=?', (ids[0],)).fetchone()
    db.close()
    if row is None:
        return None
    return json.loads(row[0]).get('state', {}).get('public_events', {}).get('state', {}).get('8')


def scope(tag):
    run(['python3', str(SCRIPTS / 'P07-scope.py'), tag])
    return json.loads((PROBE / ('context-' + tag + '.json')).read_text())


def native(label, context, cached=None):
    output = EVIDENCE / 'client' / ('P07-mask017-' + label + '-native.json')
    expect = context['expect']
    command = EXEC + ['python3', '/run/server/visual-probe-mask-017/P07-read-native.py',
                      '--pid', str(pid), '--character', expect['character_key_hex'],
                      '--hardware-sha256', expect['hardware_sha256'], '--group', str(expect['group']),
                      '--output', '/run/evidence/client/' + output.name]
    if cached:
        command += ['--entry', '/run/evidence/client/' + cached.name]
    run(command)
    return output, json.loads(output.read_text())


def shot(label):
    path = EVIDENCE / 'client' / ('P07-mask017-' + label + '.png')
    assert not path.exists(), 'preserve every original frame'
    started = time.time()
    ctl('screenshot', '/run/evidence/client/' + path.name, '--full-screen')
    result = dict(path=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                  capture_start=started, capture_end=time.time())
    with path.with_suffix('.json').open('x') as stream:
        json.dump(result, stream, indent=2)
    record('screenshot', **result)
    return path


def send(suffix, action, previous, desired):
    output = run(['python3', str(SCRIPTS / 'P07-send.py'), 'P07-MASK-017-' + suffix,
                  action, str(previous), str(desired)])
    result = json.loads(output)
    record('request_result', **result)
    return result


def await_native(label, context, cached, mask, eligible):
    for index in range(8):
        path, sample = native(label + '-' + str(index), context, cached)
        state = sample['native_f32']
        if state['phase'] == 3 and state['show_timer'] == 1 and state['group_mask_hex'] == f'{mask:08x}' and state['local_eligible'] == eligible:
            record('native_qualified', sample=str(path), **state)
            return path
        time.sleep(.1)
    raise RuntimeError('native state did not reach the requested mask/eligibility in the bounded window')


assert not RESULT.exists(), 'preserve prior batch result'
failure = None
assist_pid = None
b_written = False
restored = False
context = None
try:
    record('armed_read_only_wait')
    until = time.monotonic() + 180
    while True:
        state = event_state()
        if state and state['phase'] in ('scheduled', 'deploy'):
            try:
                before = json.loads(ctl('memory', 'actor'))
            except RuntimeError:
                before = None
            if before and before['camera']['camera_mode'] == 4:
                break
        if time.monotonic() >= until:
            raise RuntimeError('bounded world/Current/player readiness window expired without a field send')
        time.sleep(.4)
    pid = json.loads(ctl('status'))['tracked_pid']
    initial = scope('initial')
    cached, initial_native = native('initial', initial)
    record('initial_join_qualified', group=initial['expect']['group'], native_sample=str(cached))
    before = json.loads(ctl('memory', 'actor'))
    ctl('pad', 'stick', 'left', '--x', '0', '--y', '-1', '--duration', '.65')
    time.sleep(.25)
    settled = json.loads(ctl('memory', 'actor'))
    displacement = sum((a-b)**2 for a,b in zip(before['position'][:2],settled['position'][:2]))**.5
    assert displacement > .3, 'ordinary walk had no observed stable displacement'
    record('ordinary_walk_observed', before=before['position'], settled=settled['position'], displacement=displacement)
    program = "import subprocess,json; from pathlib import Path; p=subprocess.Popen(['python3','/run/tools/rpcs3_vitality_assist.py','--refresh-seconds','90','--output','/run/evidence/client/P07-mask017-vitality.jsonl'],stdout=Path('/run/evidence/client/P07-mask017-vitality-stdout.log').open('x'),stderr=subprocess.STDOUT); print(p.pid)"
    assist_pid = int(run(EXEC + ['python3', '-c', program]))
    record('fixed_bounded_vitality_refresh_started', pid=assist_pid)
    until = time.monotonic() + 50
    while True:
        state = event_state()
        if state and state['phase'] == 'deploy':
            break
        if time.monotonic() >= until:
            raise RuntimeError('normal deploy did not arrive in the bounded source window')
        time.sleep(.15)
    assert state['deadline'] - time.time()*1000 >= 20000, 'insufficient original deploy window; no field send'
    base = initial['expect']['previous_mask']
    await_native('predeploy-apply', initial, cached, base, 1)
    context = scope('active')
    assert context['expect']['group'] == initial['expect']['group']
    for caption_attempt in range(8):
        qualified = shot('before-' + str(caption_attempt))
        text = run(['tesseract', str(qualified), 'stdout', '--psm', '11'])
        if 'DEFENDTHEWARSAT' in re.sub(r'[^A-Z0-9]', '', text.upper()):
            break
        time.sleep(.2)
    else:
        raise RuntimeError('fresh visible objective caption is not qualified')
    record('fresh_caption_qualified', ocr=text, frame=str(qualified))
    send('capture', 'capture', base, base)
    send('A-control', 'publish', base, base)
    await_native('A-control', context, cached, base, 1)
    shot('A-control')
    assert context['expect']['deadline'] - time.time()*1000 >= 12000, 'insufficient time before B; original mask retained'
    send('B-zero', 'publish', base, 0)
    b_written = True
    await_native('B-zero', context, cached, 0, 0)
    shot('B-zero')
    send('A-restore', 'restore', 0, base)
    restored = True
    await_native('A-restore', context, cached, base, 1)
    shot('A-restore')
except Exception as error:
    failure = repr(error)
    record('failed_stop', error=failure)
finally:
    if b_written and not restored and context and context['expect']['deadline'] - time.time()*1000 > 1000:
        try:
            send('A-cleanup', 'restore', 0, context['expect']['previous_mask'])
            restored = True
            shot('A-cleanup')
        except Exception as error:
            record('cleanup_refused_or_uncertain', error=repr(error))
    if assist_pid:
        cleanup = "from pathlib import Path; import os,signal; p=" + str(assist_pid) + "; f=Path('/proc')/str(p)/'cmdline'; data=f.read_bytes() if f.exists() else b''; assert not data or b'rpcs3_vitality_assist.py' in data; os.kill(p,signal.SIGINT) if data else None"
        try:
            run(EXEC + ['python3', '-c', cleanup])
        except Exception as error:
            record('assist_cleanup_error', error=repr(error))
    result = dict(status='completed_for_offline_review' if failure is None else 'failed_or_partial',
                  failure=failure, b_whole_write_completed=b_written, explicit_restore_completed=restored,
                  semantic_acceptance='pending original wire/frame review', events=events)
    with RESULT.open('x') as stream:
        json.dump(result, stream, indent=2)
        stream.write('\n')
    record('controller_released', result=str(RESULT))
