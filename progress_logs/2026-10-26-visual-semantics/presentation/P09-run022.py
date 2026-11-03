#!/usr/bin/env python3
"""Prepared private source-reference block; semantic review remains independent."""
from pathlib import Path
import hashlib
import json
import re
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation')
EVIDENCE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001')
SCRIPTS = Path('/tmp/d1-visual-semantics-20261026/presentation-progress-batch-022')
PROBE = ROOT / 'server/visual-probe-source-022'
CLIENT = 'd1-visual-semantics-presentation-20261026-client'
EXEC = ['docker', 'exec', '-e', 'DISPLAY=:99', '-e', 'XDG_CONFIG_HOME=/run/client',
        '-e', 'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', '-e', 'PYTHONPATH=/run/tools', CLIENT]
RESULT = EVIDENCE / 'server/P09-source022-batch-result.json'
events = []


def run(command, timeout=15):
    result = subprocess.run(command, capture_output=True, text=True, timeout=timeout)
    if result.returncode:
        raise RuntimeError(dict(command=command, exit=result.returncode,
                                stdout=result.stdout[-1800:], stderr=result.stderr[-1800:]))
    return result.stdout


def record(kind, **values):
    entry = dict(kind=kind, time_unix=time.time(), **values)
    events.append(entry)
    print(json.dumps(entry), flush=True)


def native(label, cached=None):
    path = EVIDENCE / 'client' / ('P09-source022-' + label + '-native.json')
    expect = context['expect']
    command = EXEC + ['python3', '/run/server/visual-probe-source-022/P07-read-native.py',
                      '--pid', str(pid), '--character', expect['character_key_hex'],
                      '--hardware-sha256', expect['hardware_sha256'], '--group', str(expect['group']),
                      '--output', '/run/evidence/client/' + path.name]
    if cached:
        command += ['--entry', '/run/evidence/client/' + cached.name]
    run(command)
    sample = json.loads(path.read_text())
    state = sample['native_f32']
    mask = f"{1 << expect['group']:08x}"
    assert state['phase'] == 3 and state['show_timer'] == 1
    assert state['group_mask_hex'] == mask and state['local_eligible'] == 1
    record('native_context', path=str(path), state=state, start=sample['start_unix'], end=sample['end_unix'])
    return path


def shot(label):
    path = EVIDENCE / 'client' / ('P09-source022-' + label + '.png')
    assert not path.exists(), 'preserve every original frame'
    started = time.time()
    run(EXEC + ['python3', '/run/tools/rpcs3ctl.py', 'screenshot',
                '/run/evidence/client/' + path.name, '--full-screen'])
    result = dict(path=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                  capture_start=started, capture_end=time.time())
    with path.with_suffix('.json').open('x') as stream:
        json.dump(result, stream, indent=2)
    record('screenshot', **result)
    return path


def settled_count(label, expected):
    until = time.monotonic() + 6
    attempt = 0
    while True:
        path = shot(label + '-' + str(attempt))
        text = run(['tesseract', str(path), 'stdout', '--psm', '11'])
        counts = re.findall(r'LINKED\s*[:.]?\s*(\d+)\b', text.upper())
        heading = re.sub(r'[^A-Z0-9]', '', text.upper())
        if 'DEFENDTHEWARSAT' in heading and counts == [str(expected)]:
            record('caption_qualified', phase=label, expected=expected, frame=str(path), ocr=text)
            return path
        if time.monotonic() >= until:
            raise RuntimeError('sensitive count did not settle during ' + label)
        time.sleep(.3)
        attempt += 1


def send(suffix, action, previous, desired):
    result = json.loads(run(['python3', str(SCRIPTS / 'P09-send022.py'),
                            'P09-SOURCE-022-' + suffix, action, previous, desired]))
    record('request_result', **result)


assert not RESULT.exists(), 'preserve prior batch result'
failure = None
b_written = False
restored = False
context = None
try:
    run(['python3', str(SCRIPTS / 'P09-scope022.py'), 'active'])
    context = json.loads((PROBE / 'context-active.json').read_text())
    pid = json.loads(run(EXEC + ['python3', '/run/tools/rpcs3ctl.py', 'status']))['tracked_pid']
    cached = native('initial')
    settled_count('before', 1)
    send('capture', 'capture', 'source', 'source')
    send('A-control', 'publish', 'source', 'source')
    native('A-control-before', cached)
    settled_count('A-control', 1)
    native('A-control-after', cached)
    send('B-null', 'publish', 'source', 'null')
    b_written = True
    native('B-null-before', cached)
    settled_count('B-null', 0)
    native('B-null-after', cached)
    send('A-restore', 'restore', 'null', 'source')
    restored = True
    native('A-restore-before', cached)
    settled_count('A-restore', 1)
    native('A-restore-after', cached)
except Exception as error:
    failure = repr(error)
    record('failed_stop', error=failure)
finally:
    if b_written and not restored and context and context['expect']['deadline'] - time.time()*1000 > 1000:
        try:
            send('A-cleanup', 'restore', 'null', 'source')
            restored = True
            settled_count('A-cleanup', 1)
        except Exception as error:
            record('cleanup_refused_or_uncertain', error=repr(error))
    result = dict(status='completed_for_offline_review' if failure is None else 'failed_or_partial',
                  failure=failure, b_whole_write_completed=b_written, explicit_restore_completed=restored,
                  semantic_acceptance='pending independent original wire/frame review', events=events,
                  controller_policy='No gameplay input in this block; ordinary approach/interaction and fixed assist are separate preparation receipts.')
    with RESULT.open('x') as stream:
        json.dump(result, stream, indent=2)
        stream.write('\n')
    record('controller_released', result=str(RESULT))
