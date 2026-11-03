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
CONTROL = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/publicslots001/runtime002/server/friendslots002-control')


def current_sessions():
    process = subprocess.run(['docker', 'logs', 'd1-equipment-publicfields002-server'],
                             capture_output=True, text=True, check=True)
    sessions = {}
    for line in (process.stdout + process.stderr).splitlines():
        match = re.search(r'msg="v2 bap client connected" session_id=(\S+) role=(main|activity) remote=(172\.30\.252\.(?:20|21)):', line)
        if match:
            session, role, address = match.groups()
            owner = 'subject' if address.endswith('.20') else 'observer'
            sessions[owner + '_' + role] = session
    assert set(sessions) == {'subject_main', 'subject_activity', 'observer_main', 'observer_activity'}
    return sessions


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--phase', choices=('capture', 'A', 'B', 'A2'), required=True)
    args = parser.parse_args()
    identity = json.loads((ROOT / 'private/fields002/identity-pair-preflight002.json').read_text())
    assert identity['identity_preflight_passed'] and len(identity['roles']) == 2

    if args.phase == 'capture':
        proof_path = CONTROL.parents[1] / 'observer/client/native-friend-baseline002.json'
        proof = json.loads(proof_path.read_text())
        assert proof['status'] == 'observed'
        assert proof['native']['target_key'] == '200000000ef35ec8'
        assert bytes.fromhex(proof['native']['row_hex'])[0x20:0x24] == bytes([5, 5, 0, 0])
        assert 0 <= time.time() - proof['finished'] <= 120
        command = ['docker', 'exec', 'd1-equipment-publicfields002-observer', 'env',
                   'XDG_CONFIG_HOME=/run/client', 'PYTHONPATH=/run/tools', 'python3', '-c',
                   'import json; from rpcs3_assist_probe import process_identity; print(json.dumps(process_identity()))']
        actual_process = json.loads(subprocess.check_output(command, text=True))
        assert actual_process == [proof['pid'], proof['start_ticks']]
        restored = json.loads((ROOT / 'private/fields002/phase-flags-A2002.json').read_text())
        restored_native = json.loads((CONTROL.parents[1] / 'observer/client/native-flags-A2002.json').read_text())
        assert restored['result']['status'] == 'written'
        assert restored['result']['result']['whole_write_completed']
        assert restored['request']['action'] == 'restore'
        assert restored_native['status'] == 'observed'
        assert bytes.fromhex(restored_native['native']['row_hex'])[0x20:0x24] == bytes([5, 5, 0, 0])
        assert [restored_native['pid'], restored_native['start_ticks']] == actual_process
        assert restored_native['finished'] <= proof['finished']
        assert current_sessions() == json.loads((ROOT / 'private/fields002/phase-flags-scope002.json').read_text())
    scope = current_sessions()
    scope_path = ROOT / 'private/fields002/phase-friend-scope002.json'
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
    case_id = 'friendslots002-' + args.phase
    output = ROOT / ('private/fields002/phase-friend-' + args.phase + '002.json')
    if output.exists():
        raise ValueError('phase output exists; do not replay')
    receipts = [json.loads(line) for line in (CONTROL / 'receipts.jsonl').read_text().splitlines()]
    if any(row.get('case_id') == case_id for row in receipts):
        raise ValueError('case already consumed')
    request = dict(case_id=case_id, action=phase[0], baseline_id='tower252253-friend002',
                   account_key='4000000007bad13f', character_key='200000000ef35ec8',
                   expected_friend_slots=phase[1], deadline_unix_milli=int(time.time() * 1000) + 15000,
                   **scope)
    if phase[2] is not None:
        request['friend_slots'] = phase[2]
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
              'request': request, 'result': result}
    if args.phase != 'capture' and result is not None and result['status'] == 'written':
        proof = json.loads((CONTROL.parents[1] / 'observer/client/native-friend-baseline002.json').read_text())
        native_name = 'native-friend-' + args.phase + '002.json'
        native_path = CONTROL.parents[1] / 'observer/client' / native_name
        command = ['docker', 'exec', 'd1-equipment-publicfields002-observer', 'env',
                   'XDG_CONFIG_HOME=/run/client', 'python3', '/run/run_received_cache_read003.py',
                   '--pid', str(proof['pid']), '--start-ticks', str(proof['start_ticks']),
                   '--source-fixture', '/run/received-cache-probe-source-fixture018.json',
                   '--output', '/run/evidence/client/' + native_name]
        process = subprocess.run(command, capture_output=True, text=True)
        native = json.loads(native_path.read_text()) if native_path.exists() else None
        record['native_probe'] = {'returncode': process.returncode, 'path': str(native_path),
                                  'status': None if native is None else native.get('status')}
        if native is not None and native.get('status') == 'observed':
            record['native_probe']['policy_bytes_0x20'] = list(bytes.fromhex(native['native']['row_hex'])[0x20:0x24])
        image_name = 'friendslots002-' + args.phase + '.png'
        image_path = CONTROL.parents[1] / 'observer/client' / image_name
        started = time.time()
        process = subprocess.run(['docker', 'exec', 'd1-equipment-publicfields002-observer', 'env',
                                  'XDG_CONFIG_HOME=/run/client', 'DISPLAY=:99',
                                  'RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log', 'python3',
                                  '/run/tools/rpcs3ctl.py', 'screenshot',
                                  '/run/evidence/client/' + image_name, '--full-screen'],
                                 capture_output=True, text=True)
        record['screenshot'] = {'started': started, 'finished': time.time(),
                                'returncode': process.returncode, 'path': str(image_path)}
        if image_path.exists():
            record['screenshot'].update(bytes=image_path.stat().st_size,
                mtime_ns=image_path.stat().st_mtime_ns,
                sha256=hashlib.sha256(image_path.read_bytes()).hexdigest())
    output.write_text(json.dumps(record, indent=2) + '\n')
    print(json.dumps({'phase': args.phase, 'output': str(output),
                      'status': None if result is None else result['status'],
                      'error': None if result is None else result.get('error'),
                      'whole_write_completed': None if result is None or not result.get('result')
                      else result['result'].get('whole_write_completed')}))
    if args.phase != 'capture' and result is not None and result['status'] == 'written':
        assert record['native_probe'].get('policy_bytes_0x20') == [5, request.get('friend_slots', 5), 0, 0]
        assert record['screenshot']['returncode'] == 0
    if result is None or result['status'] != phase[3]:
        raise RuntimeError('phase did not complete; preserve current state and do not retry blindly')


if __name__ == '__main__':
    main()
