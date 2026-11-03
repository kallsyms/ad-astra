#!/usr/bin/env python3
"""Publish one reviewed capacity phase; never advance phases automatically."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001')
CONTROL = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/publicslots001/runtime004/server/publicslots004-control')


def current_sessions():
    process = subprocess.run(['docker', 'logs', 'd1-equipment-publicslots004-server'],
                             capture_output=True, text=True, check=True)
    sessions = {}
    for line in (process.stdout + process.stderr).splitlines():
        match = re.search(r'msg="v2 bap client connected" session_id=(\S+) role=(main|activity) remote=(172\.30\.252\.(?:20|21)):', line)
        if match:
            session, role, address = match.groups()
            owner = 'subject' if address.endswith('.20') else 'observer'
            sessions[owner + '_' + role] = session
    assert set(sessions) == {'subject_main', 'subject_activity', 'observer_main'}
    sessions['observer_activity'] = ''
    return sessions



def native_guard(phase, expected):
    identity = json.loads((ROOT / 'private/session004/native-identities004.json').read_text())
    native = next(x for x in identity['clients'] if x['role'] == 'observer')
    name = 'd1-equipment-publicslots004-observer'
    output = '/run/evidence/client/pre-native-' + phase + '004.json'
    subprocess.run(['docker', 'exec', name, 'python3', '/run/run_received_cache_read003.py',
                    '--pid', str(native['pid']), '--start-ticks', str(native['start_ticks']),
                    '--source-fixture', '/run/received-cache-probe-source-fixture018.json', '--output', output],
                   check=True, capture_output=True, text=True)
    root = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/publicslots001/runtime004/observer/client')
    cache = json.loads((root / ('pre-native-' + phase + '004.json')).read_text())
    assert cache['status'] == 'observed'
    raw = bytes.fromhex(cache['native']['row_hex'])
    assert list(raw[0x20:0x24]) == [expected, 5, 0, 0]
    selector = '/run/evidence/client/selector-' + phase + '004.json'
    p = subprocess.run(['docker', 'exec', name, 'python3', '/run/read_selection_count004.py',
                        '--expected-pid', str(native['pid']), '--expected-start-ticks', str(native['start_ticks']),
                        '--source', '/run/selector-source002.json', '--output', selector],
                       check=True, capture_output=True, text=True)
    sample = json.loads(p.stdout)
    assert sample['source_process_guards_passed']
    for snap in sample['snapshots']:
        selected = {x['domain']: x for x in snap['banks'] if x['selected']}
        assert selected[0]['mode'] == 6 and selected[0]['incoming_count_local_only_case'] == 1
        assert selected[1]['mode'] == 0 and selected[1]['session_guard'] == 0xffffffff
    return {'native': native, 'before_cache': output, 'selector': selector,
            'default_PublicSlots_unconditionally_selected': True, 'incoming_count': 1}


def after_write(phase, desired, guard):
    name = 'd1-equipment-publicslots004-observer'
    native = guard['native']
    root = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/publicslots001/runtime004/observer/client')
    output = '/run/evidence/client/native-' + phase + '004.json'
    subprocess.run(['docker', 'exec', name, 'python3', '/run/run_received_cache_read003.py',
                    '--pid', str(native['pid']), '--start-ticks', str(native['start_ticks']),
                    '--source-fixture', '/run/received-cache-probe-source-fixture018.json', '--output', output],
                   check=True, capture_output=True, text=True)
    cache = json.loads((root / ('native-' + phase + '004.json')).read_text())
    assert cache['status'] == 'observed'
    assert list(bytes.fromhex(cache['native']['row_hex'])[0x20:0x24]) == [desired, 5, 0, 0]
    image = root / ('publicslots004-' + phase + '.png')
    started = time.time()
    subprocess.run(['docker', 'exec', name, 'python3', '/run/tools/rpcs3ctl.py', 'screenshot',
                    '/run/evidence/client/' + image.name, '--full-screen'], check=True, capture_output=True, text=True)
    finished = time.time()
    return {'native_after': output, 'native_policy_confirmed': [desired, 5, 0, 0],
            'screenshot': {'path': str(image), 'sha256': hashlib.sha256(image.read_bytes()).hexdigest(),
                           'bytes': image.stat().st_size, 'start_unix': started, 'end_unix': finished}}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--phase', choices=('capture', 'A', 'B', 'A2'), required=True)
    args = parser.parse_args()
    identity = json.loads((ROOT / 'private/session004/identity-pair-preflight004.json').read_text())
    assert identity['identity_preflight_passed'] and len(identity['roles']) == 2
    scope = current_sessions()
    scope_path = ROOT / 'private/session004/phase-scope004.json'
    if args.phase == 'capture':
        if scope_path.exists():
            raise ValueError('scope already captured; no blind repeated capture')
        scope_path.write_text(json.dumps(scope, indent=2) + '\n')
    elif scope != json.loads(scope_path.read_text()):
        raise ValueError('actual main/activity connections changed')
    phase = {
        'capture': ('capture', 5, None, 'observed'),
        'A': ('publish', 5, 5, 'written'),
        'B': ('publish', 5, 0, 'written'),
        'A2': ('restore', 0, None, 'written'),
    }[args.phase]
    guard = native_guard(args.phase, phase[1])
    case_id = 'publicslots004-' + args.phase
    output = ROOT / 'private/session004' / ('phase-' + args.phase + '004.json')
    if output.exists():
        raise ValueError('phase output exists; do not replay')
    receipts = [json.loads(line) for line in (CONTROL / 'receipts.jsonl').read_text().splitlines()]
    if any(row.get('case_id') == case_id for row in receipts):
        raise ValueError('case already consumed')
    request = dict(case_id=case_id, action=phase[0], baseline_id='tower-subject-orbit-observer004',
                   account_key='4000000007bad13f', character_key='200000000ef35ec8',
                   expected_public_slots=phase[1], deadline_unix_milli=int(time.time() * 1000) + 15000,
                   **scope)
    if phase[2] is not None:
        request['public_slots'] = phase[2]
    before = time.time()
    temporary = CONTROL / 'request.pending'
    with temporary.open('x') as handle:
        handle.write(json.dumps(request) + '\n')
        handle.flush()
        os.fsync(handle.fileno())
    temporary.replace(CONTROL / 'request.json')
    directory = os.open(CONTROL, os.O_RDONLY | os.O_DIRECTORY)
    os.fsync(directory)
    os.close(directory)
    result = None
    while time.time() < before + 18:
        rows = [json.loads(line) for line in (CONTROL / 'receipts.jsonl').read_text().splitlines()]
        matches = [row for row in rows if row.get('case_id') == case_id and row.get('status') in
                   ('observed', 'written', 'rejected', 'publication_error_state_may_be_uncertain')]
        if matches:
            result = matches[-1]
            break
        time.sleep(0.2)
    record = {'phase': args.phase, 'request_time_unix': before, 'result_time_unix': time.time(),
              'request': request, 'result': result, 'native_preconditions': guard}
    output.write_text(json.dumps(record, indent=2) + '\n')
    print(json.dumps({'phase': args.phase, 'output': str(output),
                      'status': None if result is None else result['status'],
                      'error': None if result is None else result.get('error'),
                      'whole_write_completed': None if result is None or not result.get('result')
                      else result['result'].get('whole_write_completed')}))
    if result is None or result['status'] != phase[3]:
        raise RuntimeError('phase did not complete; preserve current state and do not retry blindly')
    if args.phase != 'capture':
        try:
            record['after_write'] = after_write(args.phase, 0 if args.phase == 'B' else 5, guard)
        except Exception as error:
            record['after_write_refusal'] = type(error).__name__ + ': ' + str(error)
            raise
        finally:
            output.write_text(json.dumps(record, indent=2) + '\n')


if __name__ == '__main__':
    main()
