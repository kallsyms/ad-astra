#!/usr/bin/env python3
"""One-off control-flow check. Every external operation and clock is stubbed.

The real final batch, scope parser and sender execute unchanged apart from
three absolute path prefixes. Frozen016 supplies the trace, DB, native pose,
caption and original PNG. Synthetic outputs are never native/visual evidence.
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
SCRIPTS = Path('/tmp/d1-visual-semantics-20261026/presentation-mask-batch-017')
OUT = BASE / 'server/P07-offline-hostflow-check-002'
assert not OUT.exists(), 'preserve previous checks'
OUT.mkdir()
sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/presentation-mask-source/tools')
ACTIVE = json.loads((BASE / 'server/closed-mask-016/probe/context-active.json').read_text())
INITIAL = json.loads((BASE / 'server/closed-mask-016/probe/context-initial.json').read_text())
NATIVE = json.loads((BASE / 'client/P07-mask016-initial-native.json').read_text())
MOVED = json.loads((BASE / 'client/P07-mask016-predeploy-apply-0-native.json').read_text())
BATCH = json.loads((BASE / 'server/closed-mask-016/batch-result.json').read_text())
CAPTION = next(event['ocr'] for event in BATCH['events'] if event['kind'] == 'fresh_caption_qualified')
PNG = BASE / 'client/P07-mask016-before-0.png'
SERVER_LOG = (BASE / 'server/closed-mask-016/server.log').read_text()
SOURCE_DB = BASE / 'server/closed-mask-016/server.sqlite'
DEPLOY = ACTIVE['expect']['deadline'] / 1000 - 60
ORIGINAL_REPLACE = __import__('os').replace


def scenario(mode):
    directory = OUT / mode
    root, evidence, scripts = directory / 'root', directory / 'evidence', directory / 'scripts'
    probe = root / 'server/visual-probe-mask-017'
    for path in (probe, evidence / 'server/traces-mask-017', evidence / 'client', scripts):
        path.mkdir(parents=True)
    source = sqlite3.connect(f'file:{SOURCE_DB}?mode=ro', uri=True)
    dbpath = root / 'server/server-mask-017.sqlite'
    destination = sqlite3.connect(dbpath)
    source.backup(destination)
    destination.close()
    source.close()
    state = dict(now=DEPLOY - 5, mask=1, moved=False, requests=[], caption_calls=0,
                 native_calls=0, control_calls=[], assist_cleanup=0)
    replacements = [(str(LANE), str(root)), (str(BASE), str(evidence)), (str(SCRIPTS), str(scripts))]

    def relocated(text):
        for index, (old, _) in enumerate(replacements):
            text = text.replace(old, '__OFFLINE_PATH_' + str(index) + '__')
        for index, (_, new) in enumerate(replacements):
            text = text.replace('__OFFLINE_PATH_' + str(index) + '__', new)
        return text

    for name in ('P07-run017-r2.py', 'P07-scope.py', 'P07-send.py'):
        (scripts / name).write_text(relocated((SCRIPTS / name).read_text()))
    helper = LANE / 'server/visual-probe-mask-016/P07-decode-membership.py'
    (probe / helper.name).write_text(relocated(helper.read_text()))

    def advance(seconds):
        state['now'] += seconds

    def update_event():
        value = INITIAL['event'] if state['now'] < DEPLOY else ACTIVE['event']
        connection = sqlite3.connect(dbpath)
        instance = ACTIVE['expect']['activity_id']
        snapshot = json.loads(connection.execute('select state_json from game_instances where id=?', (instance,)).fetchone()[0])
        snapshot['state']['public_events']['state']['8'] = value
        connection.execute('update game_instances set state_json=? where id=?', (json.dumps(snapshot), instance))
        connection.commit()
        connection.close()

    def execute(path, arguments):
        stdout, stderr = io.StringIO(), io.StringIO()
        result = 0
        with patch.object(sys, 'argv', [str(path), *arguments]), contextlib.redirect_stdout(stdout), contextlib.redirect_stderr(stderr):
            try:
                exec(compile(path.read_text(), str(path), 'exec'), {'__name__': '__main__', '__file__': str(path)})
            except SystemExit as error:
                result = error.code or 0
            except Exception:
                result = 1
                traceback.print_exc()
        return subprocess.CompletedProcess([str(path), *arguments], result, stdout.getvalue(), stderr.getvalue())

    def request_replace(source, destination):
        ORIGINAL_REPLACE(source, destination)
        if Path(destination) != probe / 'request.json':
            return
        request = json.loads(Path(destination).read_text())
        expect = request['expect']
        assert expect['current_hash_hex'] == '811c9dc5'
        assert expect['character_key_hex'] == ACTIVE['expect']['character_key_hex']
        assert expect['session_id'] == ACTIVE['expect']['session_id']
        assert expect['activity_id'] == ACTIVE['expect']['activity_id']
        assert expect['generation'] == 1 and expect['epoch'] == 0 and expect['group'] == 0
        assert expect['deadline'] == ACTIVE['expect']['deadline']
        assert expect['previous_mask'] == state['mask']
        assert state['now'] * 1000 < expect['expires_unix_milli'] <= expect['deadline']
        assert request['mask'] in (0, 1)
        state['requests'].append(request)
        state['mask'] = request['mask']
        uncertain = mode == 'uncertain_B' and request['case_id'].endswith('B-zero')
        response = dict(case_id=request['case_id'], status='captured' if request['action'] == 'capture' else 'written',
                        time_unix_milli=int(state['now'] * 1000), actual_whole_write_committed=not uncertain,
                        intent={'after': {'Unknown2C0': request['mask']}}, synthetic_offline_only=True,
                        actual_generated_row={'body_sha256': 'OFFLINE_STUB_NO_WIRE'})
        if uncertain:
            response['status'] = 'publication_uncertain'
        with (probe / (request['case_id'] + '-result.json')).open('x') as stream:
            json.dump(response, stream)
        advance(.1)

    def check_output(command, **kwargs):
        assert command[:2] == ['docker', 'logs'], command
        update_event()
        return SERVER_LOG

    def run(command, **kwargs):
        if command[0] == 'python3':
            path = Path(command[1])
            if path.name == 'P07-scope.py':
                tag = command[2]
                prefix = BASE / ('server/P07-mask016-' + tag + '-scope-prefix.jsonl')
                (evidence / 'server/traces-mask-017/decrypted_bap.jsonl').write_bytes(prefix.read_bytes())
                update_event()
            return execute(path, command[2:])
        if command[0] == 'tesseract':
            state['caption_calls'] += 1
            advance(.3)
            text = '' if state['caption_calls'] == 1 else CAPTION
            return subprocess.CompletedProcess(command, 0, text, '')
        assert command[:2] == ['docker', 'exec'], command
        if '/run/tools/rpcs3ctl.py' in command:
            arguments = command[command.index('/run/tools/rpcs3ctl.py') + 1:]
            if arguments == ['memory', 'actor']:
                value = MOVED['pose'] if state['moved'] else NATIVE['pose']
                return subprocess.CompletedProcess(command, 0, json.dumps(value), '')
            if arguments == ['status']:
                return subprocess.CompletedProcess(command, 0, json.dumps({'tracked_pid': NATIVE['lifetime']['process'][0]}), '')
            if arguments[:3] == ['pad', 'stick', 'left']:
                assert arguments == ['pad', 'stick', 'left', '--x', '0', '--y', '-1', '--duration', '.65']
                state['control_calls'].append(arguments)
                state['moved'] = True
                advance(1)
                return subprocess.CompletedProcess(command, 0, 'ok', '')
            assert arguments[0] == 'screenshot', arguments
            target = evidence / arguments[1].removeprefix('/run/evidence/')
            if mode == 'capture_failure_after_B' and target.name.endswith('B-zero.png'):
                return subprocess.CompletedProcess(command, 1, '', 'synthetic capture failure')
            shutil.copyfile(PNG, target)
            advance(.4)
            return subprocess.CompletedProcess(command, 0, str(target), '')
        if any(value.endswith('/P07-read-native.py') for value in command):
            state['native_calls'] += 1
            sample = copy.deepcopy(NATIVE if state['now'] < DEPLOY else MOVED)
            label = command[command.index('--output') + 1]
            target = evidence / label.removeprefix('/run/evidence/')
            assert command[command.index('--character') + 1] == ACTIVE['expect']['character_key_hex']
            assert command[command.index('--hardware-sha256') + 1] == ACTIVE['expect']['hardware_sha256']
            mask = state['mask'] if state['now'] >= DEPLOY else 0
            sample['native_f32'] = dict(phase=3 if state['now'] >= DEPLOY else 0,
                                       show_timer=int(state['now'] >= DEPLOY), group_mask_hex=f'{mask:08x}',
                                       player_pool_mask_hex=f'{mask:08x}', local_eligible=int(bool(mask)))
            sample['synthetic_offline_only'] = True
            with target.open('x') as stream:
                json.dump(sample, stream)
            advance(.2)
            return subprocess.CompletedProcess(command, 0, '', '')
        assert command[-2] == '-c', command
        if 'subprocess.Popen' in command[-1]:
            return subprocess.CompletedProcess(command, 0, '999999', '')
        assert 'os.kill' in command[-1]
        state['assist_cleanup'] += 1
        return subprocess.CompletedProcess(command, 0, '', '')

    with patch('subprocess.run', run), patch('subprocess.check_output', check_output), \
            patch('os.replace', request_replace), patch('time.time', lambda: state['now']), \
            patch('time.monotonic', lambda: state['now']), patch('time.sleep', advance):
        result = execute(scripts / 'P07-run017-r2.py', [])
    (directory / 'stdout.log').write_text(result.stdout)
    (directory / 'stderr.log').write_text(result.stderr)
    assert result.returncode == 0, result.stderr
    outcome = json.loads((evidence / 'server/P07-mask017-r2-batch-result.json').read_text())
    suffixes = [request['case_id'].removeprefix('P07-MASK-017-') for request in state['requests']]
    if mode == 'success':
        assert suffixes == ['capture', 'A-control', 'B-zero', 'A-restore'], suffixes
        assert outcome['status'] == 'completed_for_offline_review' and outcome['explicit_restore_completed']
        assert state['mask'] == 1
    elif mode == 'capture_failure_after_B':
        assert suffixes == ['capture', 'A-control', 'B-zero', 'A-cleanup'], suffixes
        assert outcome['status'] == 'failed_or_partial' and outcome['explicit_restore_completed']
        assert state['mask'] == 1
    else:
        assert suffixes == ['capture', 'A-control', 'B-zero'], suffixes
        assert outcome['status'] == 'failed_or_partial' and not outcome['explicit_restore_completed']
    assert state['caption_calls'] >= 2 and len(state['control_calls']) == 1 and state['assist_cleanup'] == 1
    return dict(mode=mode, status='passed', requests=state['requests'], final_mask=state['mask'],
                batch_status=outcome['status'], explicit_restore=outcome['explicit_restore_completed'],
                output=str(directory), synthetic_offline_only=True)


results = [scenario(mode) for mode in ('success', 'capture_failure_after_B', 'uncertain_B')]
receipt = dict(status='passed', scenarios=results, source_files={name: hashlib.sha256((SCRIPTS / name).read_bytes()).hexdigest()
               for name in ('P07-run017-r2.py', 'P07-scope.py', 'P07-send.py')},
               frozen_inputs='closed016 originals and qualified pre-refusal PNG/native data',
               limit='Control-flow and payload-shape check only. Stubbed receipts/native values/PNGs are not wire, native or visual evidence.')
(OUT / 'receipt.json').write_text(json.dumps(receipt, indent=2) + '\n')
print(json.dumps({'status': receipt['status'], 'modes': [result['mode'] for result in results], 'receipt': str(OUT / 'receipt.json')}))
