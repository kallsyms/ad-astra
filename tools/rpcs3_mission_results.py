#!/usr/bin/env python3
"""Review live mission rewards/summary and hold Continue back to orbit.

Only controller inputs and screenshots. Does not manufacture completion. Each
page is retained, and success requires the actual orbit UI after Continue.
"""
import argparse
import json
import subprocess
import time
from pathlib import Path

from rpcs3_visual_drive import Remote


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--host', default='a7950x')
    p.add_argument('--container', required=True)
    p.add_argument('--output-dir', type=Path, required=True)
    a = p.parse_args()
    a.output_dir.mkdir(parents=True, exist_ok=False)
    r = Remote(a.host, a.container, '/run/tools/rpcs3ctl.py', ':99')
    events = []

    def wait_page(name, words, timeout=75):
        deadline = time.monotonic() + timeout
        while time.monotonic() < deadline:
            shot = a.output_dir / (name + '.png')
            r.shot(shot)
            command = 'tesseract stdin stdout --psm 11'
            if name == 'orbit':
                command = 'convert png:- -crop 300x60+50+510 -resize 300% png:- | tesseract stdin stdout --psm 7'
            result = subprocess.run(
                ['ssh', '-o', 'BatchMode=yes', '-o', 'ConnectTimeout=5', a.host, command],
                input=shot.read_bytes(), capture_output=True, check=True, timeout=20)
            text = result.stdout.decode(errors='replace').lower()
            normalized = ''.join(c for c in text if c.isalnum())
            if all(''.join(c for c in word if c.isalnum()) in normalized for word in words):
                events.append(dict(page=name, time=time.time(), text=text))
                time.sleep(3)
                r.shot(shot)  # Retain the settled page after reveal animations.
                return
            time.sleep(2)
        raise RuntimeError(f'{name} not observed; inspect screenshot')

    def press(button, duration=.15):
        events.append(dict(button=button, duration=duration, time=time.time()))
        r.ctl('pad', 'press', button, '--duration', duration)
        time.sleep(1)

    status, error = 'failed', None
    try:
        wait_page('rewards', ['activity rewards', 'kills', 'deaths'])
        press('r1')
        wait_page('summary', ['mission summary'])
        press('r1')
        wait_page('advancement', ['advancement'])
        press('triangle', 4)
        wait_page('orbit', ['set destination'])
        status = 'returned_to_orbit'
    except Exception as exc:
        error = str(exc)
        raise
    finally:
        r.ctl('pad', 'clear', '--all')
        (a.output_dir / 'result.json').write_text(json.dumps(
            dict(status=status, error=error, events=events), indent=2) + '\n')


if __name__ == '__main__':
    main()
