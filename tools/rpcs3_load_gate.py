#!/usr/bin/env python3
"""Wait for normal first-person loading before starting a short trial deadline.

Run on the container host. This observes only the owned process, existing camera
cache, Current and ordinary BAP traffic. It does not qualify a field recipient,
write memory, send input or replace the trial's full owner/source checks.
"""
import argparse
import ipaddress
import json
from pathlib import Path
import subprocess
import time


UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
OBSERVE = '''import json,sys
from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity
from rpcs3_memory import pose_snapshot
from rpcs3_transition_state import verify_peer
c=PineClient(28012)
before=list(process_identity())
verify_peer(28012,int(sys.argv[1]))
identity={k:c.query_string(k) for k in ('id','game-version','uuid')}
root=c.read('read32',0x01abc8ac)
ordinal=c.read('read32',root+0x90) if 0x10000<=root<0x70000000-0x94 and root%4==0 else None
camera=None;loading=None
try:
 camera=pose_snapshot(c)
except RuntimeError as error:
 if str(error) not in ('no active director/player pose','no local player index'):raise
 loading=str(error)
verify_peer(28012,int(sys.argv[1]))
print(json.dumps(dict(process=before,process_after=list(process_identity()),identity=identity,
 ordinal=ordinal,camera=camera,loading=loading)))
'''


def wait_for_playable(observe, traffic, expected_process, ordinal, records,
                      seconds=120, clock=time.monotonic, sleep=time.sleep):
    """A loading camera may settle; process/executable changes never do."""
    if not 0 < seconds <= 120:
        raise ValueError('normal-load gate must be bounded by120 seconds')
    started = clock()
    first_cursor = None
    while True:
        row = observe()
        wire = traffic()
        elapsed = clock() - started
        records.append(dict(elapsed_seconds=elapsed, observation=row, ordinary_traffic=wire))
        if (row['process'] != list(expected_process)
                or row['process_after'] != list(expected_process)):
            raise RuntimeError('owned native process identity changed during normal loading')
        if row['identity'] != {'id': 'NPUB31202', 'game-version': '01.24', 'uuid': UUID}:
            raise RuntimeError('owned executable identity changed during normal loading')
        camera = row.get('camera')
        if camera is not None and camera['player_index'] != 0:
            raise RuntimeError('normal-load gate observed another local player slot')
        order = wire.get('frame_order')
        cursor = (wire.get('connection'), order) if order is not None else None
        if first_cursor is None and cursor is not None:
            first_cursor = cursor
        traffic_advanced = cursor is not None and first_cursor is not None and cursor != first_cursor
        if (elapsed <= seconds and row['ordinal'] == ordinal and camera is not None
                and camera['camera_mode'] == 4 and traffic_advanced
                and 0 <= wire.get('age_seconds', float('inf')) <= 10):
            return dict(status='playable_before_experiment', elapsed_seconds=elapsed,
                        process=list(expected_process), ordinal=ordinal,
                        observation=row, ordinary_traffic=wire,
                        limit='Loading admission only; full trial owner/source checks still required.')
        if elapsed >= seconds:
            raise RuntimeError('normal loading did not reach playable camera with current ordinary traffic within120s')
        sleep(min(.5, seconds - elapsed))


def ordinary_traffic(path, client_ip):
    """Inspect a bounded tail, retaining metadata rather than private payloads."""
    headers = sorted(path.parent.glob('connection-*.bap.jsonl'))
    if len(headers) > 256:
        raise RuntimeError('normal-load connection metadata exceeds bounded256 files')
    own_connections = set()
    for header_path in headers:
        with header_path.open('rb') as stream:
            line = stream.readline(4096)
        if not line.endswith(b'\n'):
            continue  # A live connection header may not be complete yet.
        header = json.loads(line)
        if header.get('client', '').rsplit(':', 1)[0] == client_ip:
            own_connections.add(int(header_path.name.removeprefix('connection-').split('.')[0]))
    try:
        with path.open('rb') as stream:
            size = path.stat().st_size
            start = max(0, size - 1024 * 1024)
            stream.seek(start)
            lines = stream.read().splitlines()
        if start:
            lines = lines[1:]
        for line in reversed(lines):
            try:
                row = json.loads(line)
            except (ValueError, UnicodeDecodeError):
                continue
            if (row.get('kind') == 'bap_frame' and row.get('conn_index') in own_connections
                    and isinstance(row.get('frame_ts'), (int, float))):
                return dict(bytes=size, frame_order=row['frame_order'], frame_ts=row['frame_ts'],
                            connection=row['conn_index'], direction=row['direction'],
                            client_ip=client_ip, age_seconds=time.time() - row['frame_ts'])
        return dict(bytes=size, frame_order=None, client_ip=client_ip)
    except FileNotFoundError:
        return dict(bytes=0, frame_order=None, client_ip=client_ip)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--client', required=True)
    parser.add_argument('--environment', type=Path, required=True)
    parser.add_argument('--pid', type=int, required=True)
    parser.add_argument('--start', type=int, required=True)
    parser.add_argument('--ordinal', type=int, required=True,
                        help='Expected Current+0x90 Ordinal; not the general Index field.')
    parser.add_argument('--client-ip', type=lambda value: str(ipaddress.IPv4Address(value)), required=True)
    parser.add_argument('--trace', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--seconds', type=float, default=120)
    args = parser.parse_args()
    if args.output.exists():
        raise RuntimeError('preserve earlier normal-load observations; fresh output required')
    environment = json.loads(args.environment.read_text())
    environment['PYTHONPATH'] = '/run/tools'
    guest = ['docker', 'exec']
    for key, value in sorted(environment.items()):
        guest += ['-e', key + '=' + value]
    guest += [args.client, 'python3', '-c', OBSERVE, str(args.pid)]
    records = []
    result = dict(status='refused', records=records, command=guest)

    def observe():
        process = subprocess.run(guest, capture_output=True, text=True, timeout=4)
        if process.returncode:
            records.append(dict(stderr=process.stderr, stdout=process.stdout,
                                returncode=process.returncode))
            raise RuntimeError('normal-load observation failed: ' + process.stderr)
        return json.loads(process.stdout)

    try:
        result.update(wait_for_playable(observe, lambda: ordinary_traffic(args.trace, args.client_ip),
            (args.pid, args.start), args.ordinal, records, args.seconds))
    except BaseException as error:
        result['error'] = type(error).__name__ + ': ' + str(error)
        raise
    finally:
        result['finished_unix'] = time.time()
        args.output.write_text(json.dumps(result, indent=2) + '\n')


if __name__ == '__main__':
    main()
