#!/usr/bin/env python3
"""Drive stable orbit to level8 Devils' Lair with OCR checkpoints (1280x720)."""
from __future__ import annotations

import argparse
import json
from pathlib import Path
import re
import subprocess
import time

from rpcs3_visual_drive import Remote


def main() -> None:
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--host', default='a7950x')
    ap.add_argument('--container', required=True)
    ap.add_argument('--output-dir', type=Path, required=True)
    ap.add_argument('--control', default='/run/tools/rpcs3ctl.py')
    ap.add_argument('--display', default=':99')
    ap.add_argument('--stop-before-launch', action='store_true')
    ap.add_argument('--from-screen', choices=['orbit', 'earth', 'confirmation'], default='orbit')
    args = ap.parse_args()
    args.output_dir.mkdir(parents=True, exist_ok=False)
    remote = Remote(args.host, args.container, args.control, args.display)
    events = []

    def press():
        remote.ctl('pad', 'press', 'cross', '--duration', .3)

    def stick(x, y, duration):
        remote.ctl('pad', 'stick', 'left', '--x', x, '--y', y, '--duration', duration)

    def screen(name):
        path = args.output_dir / (name + '.png')
        remote.shot(path)
        ocr = 'tesseract stdin stdout --psm 11'
        if name == 'searching':
            ocr = 'convert png:- -crop 450x65+215+85 -resize 300% png:- | tesseract stdin stdout --psm 7'
        elif name == 'confirmation':
            ocr = 'convert png:- -crop 600x70+155+577 -resize 200% png:- | tesseract stdin stdout --psm 7'
        result = subprocess.run(['ssh', '-o', 'BatchMode=yes', '-o', 'ConnectTimeout=5', args.host,
                                 ocr],
                                input=path.read_bytes(), capture_output=True, check=True, timeout=25)
        text = result.stdout.decode(errors='replace')
        if name == 'confirmation':
            launch = subprocess.run(
                ['ssh', '-o', 'BatchMode=yes', '-o', 'ConnectTimeout=5', args.host,
                 'convert png:- -crop 240x50+922+524 -resize 300% -colorspace gray -threshold 70% png:- | tesseract stdin stdout --psm 7'],
                input=path.read_bytes(), capture_output=True, check=True, timeout=25)
            text += '\n' + launch.stdout.decode(errors='replace')
        events.append({'screen': name, 'time': time.time(), 'text': text})
        return re.sub('[^a-z0-9]', '', text.lower())

    status = 'failed'
    try:
        remote.ctl('pad', 'clear', '--all')
        if args.from_screen == 'orbit':
            for attempt in range(4):
                # Clamp/recenter is independent of the previous orbit cursor.
                stick(-1, .43, 2)
                stick(1, -.45, .55)
                press()
                time.sleep(3)
                text = screen(f'director-{attempt}')
                if 'solarsystem' in text:
                    break
                # The first Director fetch can publish catch-up progression and
                # one-time unlock popups. Dismiss those before retrying the button.
                if 'setdestination' not in text:
                    press()
                time.sleep(10)
            else:
                raise RuntimeError('Director did not open; inspect checkpoints')
            stick(0, 1, .42)
            press()
            time.sleep(3)
        if args.from_screen != 'confirmation':
            text = screen('earth')
            if 'earth' not in text or not any(word in text for word in ('gateway', 'divide', 'mothyards', 'cosmodrome')):
                raise RuntimeError('Earth map not reached')
            stick(-.075, -1, .60)
            press()
            time.sleep(3)
        text = screen('confirmation')
        # Read the title and Launch button separately; whole-frame OCR loses
        # the button against its green background.
        if 'devilslai' not in text or 'launch' not in text:
            raise RuntimeError('Devils Lair confirmation not reached; check eligibility')
        if args.stop_before_launch:
            status = 'ready_to_launch'
        else:
            stick(1, .45, .90)
            press()
            time.sleep(5)
            text = screen('searching')
            # White search text over the sun can defeat OCR. Retain the
            # screenshot and report uncertainty rather than inventing success
            # or retrying Launch on a client that may already be searching.
            status = 'searching' if 'searching' in text or 'guardians' in text else 'launch_requested'
    finally:
        (args.output_dir / 'summary.json').write_text(json.dumps({'status': status, 'events': events}, indent=2) + '\n')
        remote.ctl('pad', 'clear', '--all')
    print(json.dumps({'status': status, 'output': str(args.output_dir)}))


if __name__ == '__main__':
    main()
