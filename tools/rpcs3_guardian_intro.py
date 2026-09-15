#!/usr/bin/env python3
"""Deterministic title/character/cutscene setup for the guardian-intro seed.

Requires a freshly started server trace and RPCS3 at the title screen. Stops
before in-world movement; use rpcs3_visual_drive.py for the first approach.
"""
import argparse
import json
from pathlib import Path
import subprocess
import time

from analyze_story_sensors import frames
from rpcs3_visual_drive import Remote
from rpcs3_mission_route import ocr


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--container', required=True)
    ap.add_argument('--host', default='a7950x')
    ap.add_argument('--trace', required=True, type=Path)
    ap.add_argument('--output-dir', required=True, type=Path)
    ap.add_argument('--timeout', type=float, default=600)
    args = ap.parse_args()
    args.output_dir.mkdir(parents=True, exist_ok=False)
    r = Remote(args.host, args.container, '/run/tools/rpcs3ctl.py', ':99')
    shot = args.output_dir / 'title.png'
    title_deadline = time.monotonic()+90
    while True:
        r.shot(shot)
        if 'TO PLAY' in ocr(r, shot).upper():
            break
        if time.monotonic() >= title_deadline:
            raise RuntimeError('expected title screen; no input sent')
        time.sleep(3)
    started = time.time()
    r.ctl('pad', 'press', 'cross', '--duration', '.12')
    selected = False
    skipped = False
    last_skip = 0
    try:
        while time.time()-started < args.timeout:
            rows = list(frames(args.trace)) if args.trace.exists() else []
            roster = any(x['frame_ts'] >= started and x['id'] == 0x0b and x['payload_hex'].startswith('00c800ce') for _, x in rows)
            sync = any(x['frame_ts'] >= started and x['id'] == 0x0a and x['payload_hex'].startswith('02be') for _, x in rows)
            intro = any(x['frame_ts'] >= started and x['id'] == 0x0a and x['payload_hex'].startswith('0069') for _, x in rows)
            if roster and not selected:
                time.sleep(3)
                r.shot(args.output_dir / 'characters.png')
                r.ctl('pad', 'stick', 'left', '--x', '.85', '--y', '-.45', '--duration', '1.2')
                r.ctl('pad', 'stick', 'left', '--x', '0', '--y', '.45', '--duration', '.35')
                for _ in range(2):
                    r.ctl('pad', 'press', 'cross', '--duration', '.3')
                    time.sleep(.25)
                selected = True
                print('Selected first character card', flush=True)
            if selected and sync and not skipped:
                time.sleep(8)
                r.ctl('pad', 'press', 'circle', '--duration', '3')
                last_skip = time.time()
                skipped = True
                print('Sent cinematic skip (Circle)', flush=True)
            if intro:
                try:
                    pose = json.loads(r.ctl('memory', 'pose').stdout)
                    if pose['camera_mode'] in (0, 4):
                        actor = json.loads(r.ctl('memory', 'actor').stdout)
                        r.shot(args.output_dir / 'in-world.png')
                        (args.output_dir / 'pose.json').write_text(json.dumps(actor, indent=2)+'\n')
                        print('Playable first-person camera and actor found; movement not sent', flush=True)
                        return
                except subprocess.CalledProcessError:
                    pass
            if skipped and time.time()-last_skip > 15:
                # In this client Circle skips the movie. This is limited to
                # setup; the playable-camera check above always runs first.
                r.ctl('pad', 'press', 'circle', '--duration', '3')
                last_skip = time.time()
                r.shot(args.output_dir / 'loading.png')
            time.sleep(2)
        r.shot(args.output_dir / 'timeout.png')
        raise RuntimeError('intro setup timed out; inspect trace and screenshot')
    finally:
        r.ctl('pad', 'clear', '--all')


if __name__ == '__main__':
    main()
