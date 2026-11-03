#!/usr/bin/env python3
"""Publish one reviewed capacity phase; never advance phases automatically."""
import argparse
import json
import os
from pathlib import Path
import re
import subprocess
import time

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001')
CONTROL = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/publicslots001/runtime003/server/publicslots003-control')


def current_sessions():
    process = subprocess.run(['docker', 'logs', 'd1-equipment-publicslots003-server'],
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
    identity = json.loads((ROOT / 'private/session003/identity-pair-preflight004.json').read_text())
    assert identity['identity_preflight_passed'] and len(identity['roles']) == 2
    scope = current_sessions()
    scope['subject_activity'] = '' # Departed subject must have no live activity; server verifies.
    scope_path = ROOT / 'private/session003/phase-scope003.json'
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
    case_id = 'publicslots003-' + args.phase
    output = ROOT / 'private/session003' / ('phase-' + args.phase + '003.json')
    if output.exists():
        raise ValueError('phase output exists; do not replay')
    receipts = [json.loads(line) for line in (CONTROL / 'receipts.jsonl').read_text().splitlines()]
    if any(row.get('case_id') == case_id for row in receipts):
        raise ValueError('case already consumed')
    request = dict(case_id=case_id, action=phase[0], baseline_id='departed252253-runtime003',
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
              'request': request, 'result': result}
    output.write_text(json.dumps(record, indent=2) + '\n')
    print(json.dumps({'phase': args.phase, 'output': str(output),
                      'status': None if result is None else result['status'],
                      'error': None if result is None else result.get('error'),
                      'whole_write_completed': None if result is None or not result.get('result')
                      else result['result'].get('whole_write_completed')}))
    if result is None or result['status'] != phase[3]:
        raise RuntimeError('phase did not complete; preserve current state and do not retry blindly')


if __name__ == '__main__':
    main()
