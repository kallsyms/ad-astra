"""One typed019 staging request. Recording and native trace are independent."""
import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time


def canonical(value):
    return json.dumps(value, separators=(',', ':'), ensure_ascii=False).encode()


def validate_baseline(baseline):
    life = baseline['lifetime']
    if (baseline['lifetime_key'] != {'key': 0x4786c0e0, 'variant': 16, 'index': 3}
            or baseline['current']['Index'] != 8
            or life['Phase'] != 3 or life['PhaseIndex'] != 2
            or life['PhaseHash'] != 0x12e7bbcc or life['MapBubble'] != 1
            or life['SpawnOverrideSlice'] != 8 or life['SpawnPointName'] != 0xe65d6fee
            or hashlib.sha256(canonical(life)).hexdigest() != baseline['lifetime_sha256']):
        raise RuntimeError('actual Go baseline is not the held lower-group source')
    return life


def validate_terminal(row, request, request_hash, before):
    after = copy.deepcopy(before)
    after['SpawnOverrideSlice'] = request['slice']
    after['SpawnPointName'] = 0x4fbe0667
    if (row.get('status') != 'written' or row.get('request') != request
            or row.get('request_sha256') != request_hash
            or row.get('before') != before or row.get('requested') != after
            or row.get('committed') != after
            or row.get('whole_write_confirmed') is not True
            or row.get('uncertain_result') or row.get('do_not_retry')
            or row.get('deferred_snapshot_error')):
        raise RuntimeError('actual complete-write receipt refused or differs; do not resend')
    return after


def same_owned_lifetime(before, after):
    keys = ('process', 'uuid', 'owner', 'native_player_datum', 'character_key_hex',
            'hardware_sha256', 'current_slice_raw', 'fallback_raw')
    if any(before[key] != after[key] for key in keys):
        raise RuntimeError('owned lifetime/current/fallback changed across staging')
    # Position/view and pointer relocation are observations, not stance tests.


def native_read(args, name):
    target = '/run/evidence/client/' + name + '.jsonl'
    command = ['docker', 'exec', '-e', 'PYTHONPATH=/run/tools:/run/observer',
               args.client, 'python3', '/run/observer/read019.py', '--pid', str(args.pid),
               '--start-ticks', str(args.start_ticks), '--fallback', '0xe65d6fee',
               '--output', target]
    try:
        result = subprocess.run(command, capture_output=True, text=True, timeout=15)
    except subprocess.TimeoutExpired as exc:
        (args.evidence / (name + '-read.json')).write_text(json.dumps({
            'argv': command, 'error': 'bounded native read timed out',
            'limit': 'Preserve partial native output and independent recording; no resend.'}, indent=2) + '\n')
        raise RuntimeError('bounded native read timed out; no resend') from exc
    (args.evidence / (name + '-read.json')).write_text(json.dumps({
        'argv': command, 'returncode': result.returncode,
        'stdout': result.stdout, 'stderr': result.stderr}, indent=2) + '\n')
    if result.returncode:
        raise RuntimeError('native read refused; preserve partial output and recording')
    return json.loads((args.evidence / (name + '.jsonl')).read_text().splitlines()[-1])


def server_file(args, name, optional=False):
    if name not in ('baseline.json', 'receipts.jsonl'):
        raise RuntimeError('unapproved private fixture file')
    # Go deliberately creates these0600 files. Read only the two typed probe
    # outputs through our owned server container; do not change profile ACLs.
    script = ("from pathlib import Path;import sys;"
              "p=Path('/run/probe019')/sys.argv[1];"
              "sys.stdout.buffer.write(p.read_bytes()) if p.is_file() else sys.exit(3)")
    result = subprocess.run(['docker', 'exec', args.server, 'python3', '-c', script, name],
                            capture_output=True, timeout=5)
    if optional and result.returncode == 3:
        return b''
    if result.returncode:
        raise RuntimeError('owned server probe read refused')
    return result.stdout


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--client', required=True)
    parser.add_argument('--server', required=True)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--slice', type=int, choices=(8, -1), required=True)
    parser.add_argument('--evidence', type=Path, required=True)
    parser.add_argument('--probe', type=Path, required=True)
    parser.add_argument('--observer-log', type=Path, required=True)
    args = parser.parse_args()
    trace = args.observer_log.read_text()
    if ('trace SIGUSR1 trigger armed' not in trace or 'Traceback' in trace
            or 'Qd1TraceRemoveAll' in trace):
        raise RuntimeError('source-bound observer is not in its active ready window')
    baseline = json.loads(server_file(args, 'baseline.json'))
    before = validate_baseline(baseline)
    native_before = native_read(args, 'staging-before')
    if (native_before['process'] != [args.pid, args.start_ticks]
            or native_before['character_key_hex'] != '2000000011f35ec8'):
        raise RuntimeError('native selected identity differs')
    now = int(time.time() * 1000)
    request = {'case_id': 'ENV-SPAWN019-' + ('A' if args.slice == 8 else 'B'),
               'expected_session_id': baseline['session_id'],
               'expected_lifetime_sha256': baseline['lifetime_sha256'],
               'slice': args.slice, 'deadline_unix_milli': now + 10000,
               'hold_milliseconds': 60000}
    blob = (json.dumps(request, indent=2) + '\n').encode()
    request_hash = hashlib.sha256(blob).hexdigest()
    if (args.probe / 'request.json').exists():
        raise RuntimeError('a request already exists; do not overwrite/resend')
    lock = args.probe / 'once.lock'
    with lock.open('x') as stream:
        stream.write(json.dumps({'request_sha256': request_hash, 'time': time.time()}))
        stream.flush()
        os.fsync(stream.fileno())
    archive = args.evidence / 'staging-request.json'
    with archive.open('xb') as stream:
        stream.write(blob)
        stream.flush()
        os.fsync(stream.fileno())
    temporary = args.probe / 'request.new'
    with temporary.open('xb') as stream:
        stream.write(blob)
        stream.flush()
        os.fsync(stream.fileno())
    temporary.replace(args.probe / 'request.json')
    deadline = request['deadline_unix_milli'] / 1000 + 3
    terminal = None
    while time.time() < deadline:
        for line in server_file(args, 'receipts.jsonl', optional=True).decode().splitlines():
            try:
                row = json.loads(line)
            except json.JSONDecodeError:
                continue
            if row.get('request_sha256') == request_hash and row.get('status') != 'planned':
                terminal = row
        if terminal is not None:
            break
        time.sleep(0.1)
    if terminal is None:
        raise RuntimeError('no terminal receipt; preserve state and never resend')
    (args.evidence / 'staging-terminal.json').write_text(json.dumps(terminal, indent=2) + '\n')
    validate_terminal(terminal, request, request_hash, before)
    native_after = native_read(args, 'staging-after')
    same_owned_lifetime(native_before, native_after)
    (args.evidence / 'staging-qualified.json').write_text(json.dumps({
        'status': 'written and same owned player/fallback in bounded alive window',
        'request': request, 'request_sha256': request_hash,
        'before': native_before, 'after': native_after,
        'caller_stop_before_unix_milli': now + 60000,
        'limit': 'No respawn/landing/visual grade. Actual selection trace remains decisive.'}, indent=2) + '\n')


if __name__ == '__main__':
    main()
