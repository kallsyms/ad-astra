#!/usr/bin/env python3
"""Previously executed lossless recorder command/preflight, reused without Council code."""
import argparse
import importlib.util
import json
import math
import os
from pathlib import Path
import signal
import struct
import subprocess
import sys
import time


ROOT = Path('/run/evidence')
UUID = 'PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
os.environ.setdefault('RPCS3_RUNTIME_LOG', '/run/client/rpcs3/RPCS3.log')
sys.path.insert(0, '/run/tools')


def write_new(path, value):
    with path.open('x') as output:
        json.dump(value, output, indent=2)
        output.write('\n')


def exception_details(error):
    return dict(exception_type=type(error).__name__, message=str(error), representation=repr(error))


def raise_sample_failure(failure):
    if failure is not None:
        raise RuntimeError(f"{failure['exception_type']}: {failure['representation']}")


def recording_command():
    return ['ffmpeg', '-nostdin', '-n', '-copyts', '-f', 'x11grab', '-framerate', '60',
            '-video_size', '1280x720', '-use_wallclock_as_timestamps', '1', '-i', ':99.0',
            '-an', '-c:v', 'libx264rgb', '-preset', 'ultrafast', '-crf', '0', '-threads', '2',
            '-fps_mode', 'passthrough', '-stats_period', '0.1', '-progress',
            str(ROOT / 'client/resume003-recording-progress.txt'), str(ROOT / 'client/resume003-original.mkv')]


def recorder_preflight():
    """Execute the identical final argv, then archive its outputs without overwrite."""
    command = recording_command()
    movie = ROOT / 'client/resume003-original.mkv'
    progress = ROOT / 'client/resume003-recording-progress.txt'
    assert not movie.exists() and not progress.exists()
    with (ROOT / 'setup/recorder-preflight003.log').open('x') as log:
        before = time.time()
        process = subprocess.Popen(command, stdout=log, stderr=subprocess.STDOUT)
        time.sleep(2.5)
        if process.poll() is None:
            process.send_signal(signal.SIGINT)
        returncode = process.wait(timeout=10)
        after = time.time()
    result = subprocess.run(['ffprobe', '-v', 'error', '-show_frames', '-show_entries',
              'frame=best_effort_timestamp_time', '-of', 'json', str(movie)],
              check=True, capture_output=True, text=True)
    frames = json.loads(result.stdout)['frames']
    pts = [float(frame['best_effort_timestamp_time']) for frame in frames]
    assert len(pts) >= 60 and before <= pts[0] <= pts[-1] <= after + .05
    counts = [int(line.split('=')[1]) for line in progress.read_text().splitlines()
              if line.startswith('frame=')]
    assert counts and max(counts) >= 60
    for source, name in [(movie, 'recorder-preflight003-original.mkv'),
                         (progress, 'recorder-preflight003-progress.txt')]:
        destination = ROOT / 'setup' / name
        assert not destination.exists()
        source.rename(destination)
    write_new(ROOT / 'setup/recorder-preflight003-frames.json', frames)
    write_new(ROOT / 'setup/recorder-preflight003.json',
              dict(passed=True, command=command, before_unix=before, after_unix=after,
                   returncode=returncode, frames=len(pts), first_pts_unix=pts[0],
                   last_pts_unix=pts[-1], absolute_pts=True, lossless_rgb=True,
                   exact_final_argv=True, progress_max_frame=max(counts),
                   preflight_outputs_archived=True))
    print(json.dumps(dict(passed=True, exact_final_argv=True, frames=len(pts))))



if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("record-preflight",))
    parser.parse_args()
    recorder_preflight()
