"""Bounded lossless display recording to stdout for the owned SSH archive pipe.

Only the recording destination differs from recorder048.py: the original video
is streamed to a unique NAS file through the supervisor, with no local media.
Metadata and logs stay in the owned trial. No controller or guest-memory access.
"""
import argparse
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import time

ROOT = Path('/run/evidence')


def identity(pid):
    path = Path('/proc') / str(pid)
    if not path.exists():
        return None
    fields = (path / 'stat').read_text().rsplit(')', 1)[1].split()
    return fields[0], int(fields[19]), (path / 'cmdline').read_bytes()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=('record', 'stop'))
    parser.add_argument('--case', required=True, choices=('preflight', 'preflight2', 'treatment', 'continuation'))
    args = parser.parse_args()
    metadata = ROOT / 'setup' / ('stream-' + args.case + '048.json')
    if args.action == 'stop':
        value = json.loads(metadata.read_text())
        current = identity(value['pid'])
        if current is not None and current[0] != 'Z':
            if current[1] != value['start_ticks'] or b'pipe:1' not in current[2]:
                raise RuntimeError('owned recorder PID/argv changed')
            os.kill(value['pid'], signal.SIGINT)
        return
    if metadata.exists():
        raise RuntimeError('fresh stream metadata required')
    command = ['ffmpeg', '-nostdin', '-copyts', '-f', 'x11grab', '-framerate', '30',
               '-video_size', '1280x720', '-use_wallclock_as_timestamps', '1',
               '-i', ':99.0', '-an', '-frames:v', '2100', '-c:v', 'libx264rgb', '-preset',
               'ultrafast', '-crf', '0', '-threads', '2', '-fps_mode', 'passthrough',
               '-f', 'matroska', 'pipe:1']
    environment = dict(os.environ, **json.loads(Path('/run/runtime048.json').read_text()))
    log_path = ROOT / 'client' / ('stream-' + args.case + '048.log')
    before = time.time()
    with log_path.open('xb') as log:
        process = subprocess.Popen(command, env=environment, stdin=subprocess.DEVNULL,
                                   stdout=sys.stdout.buffer, stderr=log)
        current = identity(process.pid)
        if current is None:
            raise RuntimeError('stream recorder exited before identity capture')
        value = dict(pid=process.pid, start_ticks=current[1], before=before,
                     after=time.time(), argv=command, video_only=True,
                     destination='stdout via SSH to exclusive NAS file', maximum_seconds=70)
        with metadata.open('x') as stream:
            json.dump(value, stream, indent=2)
            stream.write('\n')
        code = process.wait()
    value.update(finished=time.time(), exit_code=code)
    with metadata.with_name(metadata.stem + '-finished.json').open('x') as stream:
        json.dump(value, stream, indent=2)
        stream.write('\n')
    if code not in (0, 255):
        raise SystemExit(code)


if __name__ == '__main__':
    main()
