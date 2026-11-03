#!/usr/bin/env python3
"""One-off combined021 flow check; external I/O, clock and pixels are stubbed.

Original020 pre-death prefix supplies actual Current/C03/S0b/F32/positive F28.
The unchanged Go inspector decodes that prefix before mocks start. The prepared
route/Deploy gate and exact batch/scope/sender execute with external operations
stubbed. Synthetic captures/receipts are never native or visual evidence.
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
SCRIPTS = Path('/tmp/d1-visual-semantics-20261026/presentation-progress-batch-024')
OUT = BASE / 'server/P09-offline-combined-check-005'
assert not OUT.exists()
OUT.mkdir()
FROZEN = BASE / 'server/closed-source-020'
NATIVE = json.loads((BASE / 'server/closed-mask-018/client-originals/P07-mask018-A-control-0-native.json').read_text())
PNG = FROZEN / 'client-originals/P09-source020-warsat-landing-gate-001.png'
LOG = (FROZEN / 'server.log').read_text()
ORIGINAL_REPLACE = __import__('os').replace
SOURCE = dict(Registry=0x25211add, Family=4, Index=41)
NULL = dict(Registry=0x811c9dc5, Family=-1, Index=-1)
trace = FROZEN / 'positive-deploy-prefix-001.jsonl'
inspection = subprocess.run([str(LANE / 'bin/d1-sensor-inspect-progress-source'), '-input', str(trace),
                             '-conn', '2', '-key', '25211add', '-variant', '28', '-index', '221',
                             '-native-field', '2'], capture_output=True, text=True, check=True)
MONITOR = json.loads(inspection.stdout)
assert not MONITOR['failures'] and MONITOR['latest'][0]['record']['native_fields']['2'] == 0x80000001
MONITOR_SEQUENCE = MONITOR['latest'][0]['record']['sequence']


def scenario(mode):
    directory = OUT / mode
    root, evidence, scripts = directory / 'root', directory / 'evidence', directory / 'scripts'
    probe = root / 'server/visual-probe-source-024'
    for path in (probe, evidence / 'server/traces-source-024', evidence / 'client', scripts):
        path.mkdir(parents=True)
    dbpath = root / 'server/server-source024.sqlite'
    source = sqlite3.connect(f'file:{FROZEN / "server.sqlite"}?mode=ro', uri=True)
    destination = sqlite3.connect(dbpath)
    source.backup(destination)
    source.close()
    instance = __import__('re').findall(r'msg="mission instance created" instance_id=(moon-patrol-[a-z0-9]+)',LOG)[0]
    snapshot = json.loads(destination.execute('select state_json from game_instances where id=?', (instance,)).fetchone()[0])
    event = snapshot['state']['public_events']['state']['8']
    event.update(phase='scheduled', participated=False, rewarded=False, percent=0, wave=-1,
                 progress_millis=0, completed_at=0, deadline=1793106002991)
    destination.execute('update game_instances set state_json=? where id=?', (json.dumps(snapshot), instance))
    destination.commit()
    destination.close()
    state = dict(now=1793105942.0, source=SOURCE, requests=[], restore_ocr=0, screenshot_calls=0, world_reads=0, routes=0, log_reads=0, gate_reads=0, cleanup=0)
    if mode=='insufficient_deadline':
        connection=sqlite3.connect(dbpath);event['deadline']=int(state['now']*1000)+35000
        snapshot['state']['public_events']['state']['8']=event
        connection.execute('update game_instances set state_json=? where id=?',(json.dumps(snapshot),instance));connection.commit();connection.close()
    replacements = [(str(LANE), str(root)), (str(BASE), str(evidence)), (str(SCRIPTS), str(scripts))]

    def relocated(text):
        for index, (old, _) in enumerate(replacements):
            text = text.replace(old, '__OFFLINE_PATH_' + str(index) + '__')
        for index, (_, new) in enumerate(replacements):
            text = text.replace('__OFFLINE_PATH_' + str(index) + '__', new)
        return text

    names = ('P09-run024.py', 'P09-scope024.py', 'P09-send024.py', 'P09-prepare024.py')
    for name in names:
        (scripts / name).write_text(relocated((SCRIPTS / name).read_text()))
    shutil.copyfile(FROZEN / 'probe/P07-decode-membership.py', probe / 'P07-decode-membership.py')
    (evidence / 'server/traces-source-024/decrypted_bap.jsonl').write_bytes(trace.read_bytes())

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
        captured=json.loads((probe/'context-active.json').read_text())['expect']
        assert expect['character_key_hex']=='2000000021f35ec8'
        for key in ['session_id','activity_id','current_hash_hex','hardware_sha256','generation','epoch','group','monitor_sequence','deadline']:
            assert expect[key]==captured[key],key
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
        state['log_reads']+=1
        if state['log_reads']==2:
            connection=sqlite3.connect(dbpath);event['phase']='deploy';snapshot['state']['public_events']['state']['8']=event
            connection.execute('update game_instances set state_json=? where id=?',(json.dumps(snapshot),instance));connection.commit();connection.close()
        return LOG

    def run(command, **kwargs):
        if command[0]=='python3' and command[1].endswith('P09-local-route.py'):
            assert command[2]=='replay' and command[command.index('--control')+1]=='/run/server/visual-probe-source-024/P09-rpcs3ctl.py'
            state['routes']+=1;advance(2)
            return subprocess.CompletedProcess(command,0,'synthetic unchanged route pass','')
        if command[0] == 'python3':
            return execute(Path(command[1]), command[2:])
        if command[0].endswith('d1-sensor-inspect-progress-source'):
            report=copy.deepcopy(MONITOR)
            if '-conn' not in command:
                state['gate_reads']+=1
                if state['gate_reads']==1:
                    report['latest'][0]['record']['native_fields'].update({'0':0,'2':0x80000000})
            return subprocess.CompletedProcess(command, 0, json.dumps(report), '')
        if command[0] == 'tesseract':
            suffix = state['requests'][-1]['case_id'].split('024-')[-1] if state['requests'] else ''
            if suffix == 'A-restore' and state['restore_ocr'] < 2:
                state['restore_ocr'] += 1
                text = 'JOINED PUBLIC EVENT'
            else:
                text = 'DEFEND THE WARSAT\nGuardians Linked: ' + ('0' if state['source'] == NULL else '1')
            advance(.3)
            return subprocess.CompletedProcess(command, 0, text, '')
        assert command[:2] == ['docker', 'exec'], command
        if '/run/tools/rpcs3ctl.py' in command:
            arguments = command[command.index('/run/tools/rpcs3ctl.py') + 1:]
            if arguments==['memory','actor']:
                state['world_reads']+=1;sample=copy.deepcopy(NATIVE['pose'])
                sample['camera']['camera_mode']=9 if state['world_reads']<3 else 4
                return subprocess.CompletedProcess(command,0,json.dumps(sample),'')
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
        if command[-2]=='-c':
            if 'subprocess.Popen' in command[-1]:
                return subprocess.CompletedProcess(command,0,json.dumps({'pid':777777,'assist_started_unix':state['now'],'mode':'bounded90sdamage_pool_refresh'}),'')
            assert 'os.kill' in command[-1] and '777777' in command[-1]
            state['cleanup']+=1
            return subprocess.CompletedProcess(command,0,'','')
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
        result = execute(scripts / 'P09-prepare024.py', [])
    (directory / 'stdout.log').write_text(result.stdout)
    (directory / 'stderr.log').write_text(result.stderr)
    assert result.returncode == 0, result.stderr
    preparation=json.loads((evidence/'client/P09-source024-preparation-result.json').read_text())
    assert state['world_reads']==3 and state['routes']==1 and state['cleanup']==1
    if mode=='insufficient_deadline':
        assert preparation['status']=='failed_stop' and not state['requests']
        assert not (evidence/'server/P09-source024-batch-result.json').exists()
        return dict(mode=mode,status='passed',requests=[],preparation_status=preparation['status'],synthetic_offline_only=True)
    outcome = json.loads((evidence / 'server/P09-source024-batch-result.json').read_text())
    suffixes = [request['case_id'].removeprefix('P09-SOURCE-024-') for request in state['requests']]
    if mode == 'success':
        assert suffixes == ['capture', 'A-control', 'B-null', 'A-restore'], (suffixes, outcome)
        assert outcome['status'] == 'completed_for_offline_review' and outcome['explicit_restore_completed']
        assert state['source'] == SOURCE and state['restore_ocr'] == 0 and state['screenshot_calls'] == 3
        assert preparation['status']=='bounded_path_complete_pending_independent_review' and state['gate_reads']>=2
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


results = [scenario(mode) for mode in ('success', 'capture_failure_after_B', 'uncertain_B', 'insufficient_deadline')]
receipt = dict(status='passed', scenarios=results,
               source_files={name: hashlib.sha256((SCRIPTS / name).read_bytes()).hexdigest()
                             for name in ('P09-run024.py', 'P09-scope024.py', 'P09-send024.py', 'P09-prepare024.py')},
               frozen_inputs='Original020 pre-death positive prefix: real Current/C03/S0b/F32/F28 and positive image; simulated clock/DB readiness and native samples' ,
               limit='Control-flow/payload-shape only. Stubbed native states, OCR, receipts and PNGs are not current native/visual evidence.')
(OUT / 'receipt.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps(dict(status='passed', modes=[x['mode'] for x in results], receipt=str(OUT / 'receipt.json'))))
