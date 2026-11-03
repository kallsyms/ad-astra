#!/usr/bin/env python3
"""One-off exact-script flow check; external I/O, clock and pixels are stubbed.

Frozen018 supplies the Current/C03/S0b/F32/DB/native samples. A retained actual
positive F28 schema body is wrapped in an explicitly synthetic test envelope.
The unchanged native Go inspector decodes that test vector before mocks start.
Synthetic screenshots/OCR/receipts here are never native or visual evidence.
"""
import contextlib
import copy
import hashlib
import io
import json
from pathlib import Path
import shutil
import sqlite3
import subprocess
import sys
import traceback
from unittest.mock import patch

BASE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001')
LANE = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation')
SCRIPTS = Path('/tmp/d1-visual-semantics-20261026/presentation-progress-batch-020')
OUT = BASE / 'server/P09-offline-hostflow-check-002'
assert not OUT.exists()
OUT.mkdir()
FROZEN = BASE / 'server/closed-mask-018'
ACTIVE = json.loads((FROZEN / 'probe/context-active.json').read_text())
NATIVE = json.loads((FROZEN / 'client-originals/P07-mask018-A-control-0-native.json').read_text())
PNG = FROZEN / 'client-originals/P07-mask018-A-control.png'
LOG = (FROZEN / 'server.log').read_text()
ORIGINAL_REPLACE = __import__('os').replace
SOURCE = dict(Registry=0x25211add, Family=4, Index=41)
NULL = dict(Registry=0x811c9dc5, Family=-1, Index=-1)

# This vector is deliberately synthetic framing around retained original schema
# bytes, not a new original packet or a claim that018 had positive occupancy.
retained = json.loads(Path('/tmp/d1-visual-semantics-20261026/P09-positive-reference.json').read_text())
positive = next(sample for sample in retained['samples'] if sample['label'] == 'defend-one-a')
schema = bytes.fromhex(positive['source_c06']['body_hex'])
packet = bytes(9) + (6).to_bytes(4, 'big') + len(schema).to_bytes(4, 'big') + bytes(4) + schema
trace = OUT / 'synthetic-positive-monitor-vector.jsonl'
rows = (FROZEN / 'decrypted_bap.jsonl').read_text()
row = dict(kind='bap_frame', direction='client_to_server', id=8, conn_index=2,
           frame_order=999999, frame_ts=1793101660.0, payload_hex=packet.hex(), synthetic_offline_only=True)
trace.write_text(rows + json.dumps(row) + '\n')
inspection = subprocess.run([str(LANE / 'bin/d1-sensor-inspect-progress-source'), '-input', str(trace),
                             '-conn', '2', '-key', '25211add', '-variant', '28', '-index', '221',
                             '-native-field', '2'], capture_output=True, text=True, check=True)
MONITOR = json.loads(inspection.stdout)
assert not MONITOR['failures'] and MONITOR['latest'][0]['record']['native_fields']['2'] == 0x80000001
MONITOR_SEQUENCE = MONITOR['latest'][0]['record']['sequence']


def scenario(mode):
    directory = OUT / mode
    root, evidence, scripts = directory / 'root', directory / 'evidence', directory / 'scripts'
    probe = root / 'server/visual-probe-source-020'
    for path in (probe, evidence / 'server/traces-source-020', evidence / 'client', scripts):
        path.mkdir(parents=True)
    dbpath = root / 'server/server-source020.sqlite'
    source = sqlite3.connect(f'file:{FROZEN / "server.sqlite"}?mode=ro', uri=True)
    destination = sqlite3.connect(dbpath)
    source.backup(destination)
    source.close()
    instance = ACTIVE['expect']['activity_id']
    snapshot = json.loads(destination.execute('select state_json from game_instances where id=?', (instance,)).fetchone()[0])
    event = snapshot['state']['public_events']['state']['8']
    event.update(phase='defend', participated=True, rewarded=False, percent=5, wave=0,
                 progress_millis=9000, deadline=ACTIVE['expect']['deadline'] + 180000)
    destination.execute('update game_instances set state_json=? where id=?', (json.dumps(snapshot), instance))
    destination.commit()
    destination.close()
    state = dict(now=1793101661.0, source=SOURCE, requests=[], restore_ocr=0, screenshot_calls=0)
    replacements = [(str(LANE), str(root)), (str(BASE), str(evidence)), (str(SCRIPTS), str(scripts))]

    def relocated(text):
        for index, (old, _) in enumerate(replacements):
            text = text.replace(old, '__OFFLINE_PATH_' + str(index) + '__')
        for index, (_, new) in enumerate(replacements):
            text = text.replace('__OFFLINE_PATH_' + str(index) + '__', new)
        return text

    names = ('P09-run020.py', 'P09-scope020.py', 'P09-send020.py')
    for name in names:
        (scripts / name).write_text(relocated((SCRIPTS / name).read_text()))
    shutil.copyfile(FROZEN / 'probe/P07-decode-membership.py', probe / 'P07-decode-membership.py')
    (evidence / 'server/traces-source-020/decrypted_bap.jsonl').write_bytes(trace.read_bytes())

    def advance(seconds):
        state['now'] += seconds

    def execute(path, arguments):
        stdout, stderr = io.StringIO(), io.StringIO()
        code = 0
        with patch.object(sys, 'argv', [str(path), *arguments]), contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr):
            try:
                exec(compile(path.read_text(), str(path), 'exec'), {'__name__': '__main__', '__file__': str(path)})
            except SystemExit as error:
                code = error.code or 0
            except Exception:
                code = 1
                traceback.print_exc()
        return subprocess.CompletedProcess([str(path), *arguments], code, stdout.getvalue(), stderr.getvalue())

    def request_replace(source, destination):
        ORIGINAL_REPLACE(source, destination)
        if Path(destination) != probe / 'request.json':
            return
        request = json.loads(Path(destination).read_text())
        expect = request['expect']
        assert expect['previous_source'] == state['source']
        assert expect['current_hash_hex'] == '811c9dc5'
        assert expect['character_key_hex'] == ACTIVE['expect']['character_key_hex']
        assert expect['session_id'] == ACTIVE['expect']['session_id']
        assert expect['activity_id'] == instance and expect['monitor_sequence'] == MONITOR_SEQUENCE
        assert expect['deadline'] == event['deadline'] and expect['group'] == 0 and expect['epoch'] == 0
        assert request['progress_source'] in (SOURCE, NULL)
        assert state['now'] * 1000 < expect['expires_unix_milli'] <= event['deadline']
        state['requests'].append(request)
        state['source'] = request['progress_source']
        uncertain = mode == 'uncertain_B' and request['case_id'].endswith('B-null')
        response = dict(case_id=request['case_id'], status='captured' if request['action'] == 'capture' else 'written',
                        time_unix_milli=int(state['now'] * 1000), actual_whole_write_committed=not uncertain,
                        intent={'after': {'Unknown38': state['source']}}, synthetic_offline_only=True,
                        actual_generated_row={'body_sha256': 'OFFLINE_STUB_NO_WIRE'})
        if uncertain:
            response['status'] = 'publication_uncertain'
        with (probe / (request['case_id'] + '-result.json')).open('x') as stream:
            json.dump(response, stream)
        advance(.1)

    def check_output(command, **kwargs):
        assert command[:2] == ['docker', 'logs'], command
        return LOG

    def run(command, **kwargs):
        if command[0] == 'python3':
            return execute(Path(command[1]), command[2:])
        if command[0].endswith('d1-sensor-inspect-progress-source'):
            return subprocess.CompletedProcess(command, 0, json.dumps(MONITOR), '')
        if command[0] == 'tesseract':
            suffix = state['requests'][-1]['case_id'].split('020-')[-1] if state['requests'] else ''
            if suffix == 'A-restore' and state['restore_ocr'] < 2:
                state['restore_ocr'] += 1
                text = 'JOINED PUBLIC EVENT'
            else:
                text = 'Guardians Linked: ' + ('0' if state['source'] == NULL else '1')
            advance(.3)
            return subprocess.CompletedProcess(command, 0, text, '')
        assert command[:2] == ['docker', 'exec'], command
        if '/run/tools/rpcs3ctl.py' in command:
            arguments = command[command.index('/run/tools/rpcs3ctl.py') + 1:]
            if arguments == ['status']:
                return subprocess.CompletedProcess(command, 0, json.dumps({'tracked_pid': NATIVE['lifetime']['process'][0]}), '')
            assert arguments[0] == 'screenshot', arguments
            target = evidence / arguments[1].removeprefix('/run/evidence/')
            if mode == 'capture_failure_after_B' and 'B-null' in target.name:
                return subprocess.CompletedProcess(command, 1, '', 'synthetic capture failure')
            shutil.copyfile(PNG, target)
            state['screenshot_calls'] += 1
            advance(.4)
            return subprocess.CompletedProcess(command, 0, str(target), '')
        assert any(value.endswith('/P07-read-native.py') for value in command), command
        target = evidence / command[command.index('--output') + 1].removeprefix('/run/evidence/')
        sample = copy.deepcopy(NATIVE)
        sample['start_unix'], sample['end_unix'] = state['now'], state['now'] + .1
        sample['synthetic_offline_only'] = True
        with target.open('x') as stream:
            json.dump(sample, stream)
        advance(.2)
        return subprocess.CompletedProcess(command, 0, '', '')

    with patch('subprocess.run', run), patch('subprocess.check_output', check_output), \
            patch('os.replace', request_replace), patch('time.time', lambda: state['now']), \
            patch('time.monotonic', lambda: state['now']), patch('time.sleep', advance):
        result = execute(scripts / 'P09-run020.py', [])
    (directory / 'stdout.log').write_text(result.stdout)
    (directory / 'stderr.log').write_text(result.stderr)
    assert result.returncode == 0, result.stderr
    outcome = json.loads((evidence / 'server/P09-source020-batch-result.json').read_text())
    suffixes = [request['case_id'].removeprefix('P09-SOURCE-020-') for request in state['requests']]
    if mode == 'success':
        assert suffixes == ['capture', 'A-control', 'B-null', 'A-restore'], (suffixes, outcome)
        assert outcome['status'] == 'completed_for_offline_review' and outcome['explicit_restore_completed']
        assert state['source'] == SOURCE and state['restore_ocr'] == 2
    elif mode == 'capture_failure_after_B':
        assert suffixes == ['capture', 'A-control', 'B-null', 'A-cleanup'], (suffixes, outcome)
        assert outcome['status'] == 'failed_or_partial' and outcome['explicit_restore_completed']
        assert state['source'] == SOURCE
    else:
        assert suffixes == ['capture', 'A-control', 'B-null'], (suffixes, outcome)
        assert outcome['status'] == 'failed_or_partial' and not outcome['explicit_restore_completed']
    return dict(mode=mode, status='passed', requests=state['requests'], final_source=state['source'],
                batch_status=outcome['status'], explicit_restore=outcome['explicit_restore_completed'],
                delayed_restore_frames=state['restore_ocr'], output=str(directory), synthetic_offline_only=True)


results = [scenario(mode) for mode in ('success', 'capture_failure_after_B', 'uncertain_B')]
receipt = dict(status='passed', scenarios=results,
               source_files={name: hashlib.sha256((SCRIPTS / name).read_bytes()).hexdigest()
                             for name in ('P09-run020.py', 'P09-scope020.py', 'P09-send020.py')},
               frozen_inputs='closed018 Current/C03/S0b/F32/DB/native; actual historical positive F28 schema in explicitly synthetic envelope',
               limit='Control-flow/payload-shape only. Stubbed native states, OCR, receipts and PNGs are not current native/visual evidence.')
(OUT / 'receipt.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(dict(status='passed', modes=[x['mode'] for x in results], receipt=str(OUT / 'receipt.json'))))
