#!/usr/bin/env python3
"""Fixed70s recording and read-only observer for one60s ordinary approach."""
import argparse
import json
from pathlib import Path
import subprocess
import time

from gold_guard107 import START, sample, validate


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--pid', required=True, type=int)
    parser.add_argument('--trace', required=True, type=Path)
    parser.add_argument('--database', required=True, type=Path)
    args = parser.parse_args()
    folder = Path('/run/evidence/gold-approach107')
    folder.mkdir()
    timeline = folder / 'observer.jsonl'

    def emit(kind, **data):
        row = {'unix': time.time(), 'kind': kind, **data}
        with timeline.open('a') as stream:
            stream.write(json.dumps(row) + '\n')
        print(json.dumps({'unix': row['unix'], 'kind': kind}), flush=True)

    readiness_deadline = time.monotonic() + 140
    while True:
        try:
            initial = sample(args.pid, args.trace, args.database, diagnostic=emit)
            break
        except Exception as error:
            emit('read-only-readiness-refusal', error=str(error))
            if time.monotonic() >= readiness_deadline:
                raise
            time.sleep(1)
    if sum((a - b) ** 2 for a, b in zip(initial['actor']['position'], START)) > 4:
        raise RuntimeError('fresh measured spawn floor is not the actual start')
    identity = validate(initial)
    emit('qualified-original-start', observation=initial)
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity
    from rpcs3_inactivity_probe import inspect as input_snapshot, changes as input_changes
    clock_client = PineClient(28012)
    input_before = None
    try:
        input_before = input_snapshot(clock_client, process_identity, input_clocks_only=True)
        emit('input-clocks-before', observation=input_before)
    except Exception as error:
        emit('input-clock-observation-unavailable', error=str(error))
    command = ['ffmpeg', '-hide_banner', '-nostdin', '-n', '-loglevel', 'error',
               '-f', 'x11grab', '-framerate', '15', '-video_size', '1280x720', '-i', ':99.0',
               '-t', '70', '-c:v', 'libx264', '-preset', 'veryfast', '-threads', '2',
               '-crf', '23', '-pix_fmt', 'yuv420p', '-an', str(folder / 'continuous.mkv')]
    with (folder / 'recorder.log').open('xb') as log:
        recorder = subprocess.Popen(command, stdin=subprocess.DEVNULL, stdout=log, stderr=subprocess.STDOUT)
        started = time.time()
        rules = {'pid': args.pid, 'trace': str(args.trace), 'database': str(args.database),
                 'identity': identity, 'controls_deadline_unix': started + 60}
        with (folder / 'rules.json').open('x') as stream:
            stream.write(json.dumps(rules, indent=2) + '\n')
        emit('recorder-and-controls-ready', argv=command, controls_deadline_unix=started + 60)
        failed = False
        positions = []
        try:
            while time.time() < started + 63:
                try:
                    observed = sample(args.pid, args.trace, args.database, identity, diagnostic=emit)
                    positions.append(observed['actor']['position'])
                    emit('native-source-position', observation=observed)
                except Exception as error:
                    emit('fatal-lifetime-or-source-refusal', error=str(error))
                    (folder / 'guard-refused.json').write_text(json.dumps({'unix': time.time(), 'error': str(error)}) + '\n')
                    failed = True
                    break
                time.sleep(0.5)
        finally:
            try:
                input_after = input_snapshot(clock_client, process_identity, input_clocks_only=True)
                emit('input-clocks-after', observation=input_after,
                     changes=None if input_before is None else input_changes(input_before, input_after))
            except Exception as error:
                emit('input-clock-observation-unavailable', error=str(error))
            emit('measured-position-summary', samples=len(positions),
                 maximum_displacement_from_start=max((sum((a-b)**2 for a,b in zip(p, START))**0.5 for p in positions), default=0))
            emit('independent-recording-wait', guard_failed=failed)
            recorder.wait(timeout=80)
            emit('recording-finished', returncode=recorder.returncode)
            if recorder.returncode:
                raise RuntimeError('fixed original recording failed')
    if failed:
        raise RuntimeError('approach ownership/source guard refused; original recording retained')


if __name__ == '__main__':
    main()
