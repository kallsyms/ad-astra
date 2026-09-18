#!/usr/bin/env python3
# /// script
# requires-python = ">=3.10"
# dependencies = ["Pillow"]
# ///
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
    ap.add_argument('--from-screen', choices=['title', 'setup'], default='title')
    args = ap.parse_args()
    args.output_dir.mkdir(parents=True, exist_ok=False)
    r = Remote(args.host, args.container, '/run/tools/rpcs3ctl.py', ':99')
    shot = args.output_dir / 'title.png'
    title_deadline = time.monotonic()+90
    while args.from_screen == 'title':
        r.shot(shot)
        if 'TO PLAY' in ocr(r, shot).upper():
            break
        if time.monotonic() >= title_deadline:
            raise RuntimeError('expected title screen; no input sent')
        time.sleep(3)
    started = time.time()
    trace_since = started if args.from_screen == 'title' else 0
    if args.from_screen == 'title':
        r.ctl('pad', 'press', 'cross', '--duration', '.12')
    selected = False
    skipped = False
    last_skip = 0
    try:
        while time.time()-started < args.timeout:
            rows = list(frames(args.trace)) if args.trace.exists() else []
            roster = any(x['frame_ts'] >= trace_since and x['id'] == 0x0b and x['payload_hex'].startswith('00c800ce') for _, x in rows)
            sync = any(x['frame_ts'] >= trace_since and x['id'] == 0x0a and x['payload_hex'].startswith('02be') for _, x in rows)
            intro = any(x['frame_ts'] >= trace_since and x['id'] == 0x0a and x['payload_hex'].startswith('0069') for _, x in rows)
            selected = selected or intro or sync
            text = ""
            if not intro:
                r.shot(args.output_dir / 'setup.png')
                text = ocr(r, args.output_dir / 'setup.png').upper()
                button = None
                if 'ADJUST BRIGHTNESS' in text or 'SUBTITLES' in text:
                    from PIL import Image
                    with Image.open(args.output_dir / 'setup.png') as image:
                        width, height = image.size
                    # Dismiss returns to the preceding setup page. Select a
                    # value to commit this page and advance instead.
                    y = .65 if 'ADJUST BRIGHTNESS' in text else .67
                    try:
                        r.ctl('cursor', '--full-screen', 'goto', '--x', round(width*.5),
                              '--y', round(height*y), '--tolerance', '20', '--samples', '1',
                              '--max-steps', '10', '--gain', '1', '--min-axis', '.55',
                              '--step-duration', '.3', '--nudge-duration', '.1')
                    except subprocess.CalledProcessError:
                        # Menu magnetism may select the row before the cursor
                        # reaches its center. Require its visible Select prompt
                        # rather than accepting an arbitrary failed movement.
                        r.shot(args.output_dir / 'setup-hover.png')
                        hover = ocr(r, args.output_dir / 'setup-hover.png').upper()
                        if 'SELECT' not in hover or not any(x in hover for x in ('SUBTITLES', 'ADJUST BRIGHTNESS')):
                            raise
                    button = 'cross'
                elif any(x in text for x in ('JOIN AND CONQUER', 'WELCOME TO AD ASTRA')):
                    button = 'circle'
                elif 'SET SCREEN BOUNDS' in text:
                    button = 'cross'
                if button:
                    print(f'Setup input {button}: {text[:100]!r}', flush=True)
                    r.ctl('pad', 'press', button, '--duration', '.12')
                    selected = False
                    time.sleep(4)
                    continue
            if roster and not selected and not intro:
                if not any(x in text for x in ('TITAN', 'HUNTER', 'WARLOCK')):
                    time.sleep(4)
                    continue
                r.shot(args.output_dir / 'characters.png')
                from PIL import Image
                with Image.open(args.output_dir / 'characters.png') as image:
                    width, height = image.size
                if 'SELECT CHARACTER' not in text:
                    try:
                        r.ctl('cursor', '--full-screen', 'goto', '--x', round(width*.62),
                              '--y', round(height*.46), '--tolerance', '65', '--samples', '1',
                              '--max-steps', '8', '--gain', '1', '--slow-radius', '100',
                              '--min-axis', '.55', '--step-duration', '.4', '--nudge-duration', '.2')
                    except subprocess.CalledProcessError:
                        # Character-card magnetism can stop at its edge. The
                        # hover prompt below must still confirm the selection.
                        pass
                    r.shot(args.output_dir / 'hover.png')
                    if 'SELECT CHARACTER' not in ocr(r, args.output_dir / 'hover.png').upper():
                        raise RuntimeError('first character hover not confirmed; refusing blind selection')
                r.ctl('pad', 'press', 'cross', '--duration', '.3')
                selected = True
                print('Selected first character card', flush=True)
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
            if selected and sync and not skipped:
                r.ctl('pad', 'press', 'circle', '--duration', '4')
                last_skip = time.time()
                skipped = True
                print('Held cinematic skip (Circle,4s)', flush=True)
            if skipped and time.time()-last_skip > 15:
                # In this client holding Circle skips the movie. This is limited to
                # setup; the playable-camera check above always runs first.
                r.ctl('pad', 'press', 'circle', '--duration', '4')
                last_skip = time.time()
                r.shot(args.output_dir / 'loading.png')
            time.sleep(2)
        r.shot(args.output_dir / 'timeout.png')
        raise RuntimeError('intro setup timed out; inspect trace and screenshot')
    finally:
        r.ctl('pad', 'clear', '--all')


if __name__ == '__main__':
    main()
