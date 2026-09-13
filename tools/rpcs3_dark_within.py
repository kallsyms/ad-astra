#!/usr/bin/env python3
"""Deterministic Dark Within launch/approach, then optional persistent Luna driving.

Start the v2 server and custom headless RPCS3 first. The default is a survey;
--boss-super with the wizard route and --finish-results verifies return to orbit.
The recorded Titan-super baseline requires a fresh emulator start.
"""
import argparse
import json
from pathlib import Path
import subprocess
import sys
import time

from rpcs3_visual_drive import Remote
from rpcs3_mission_route import latest_selector

SELECTOR = '08c295f3cf0b10f4b3a6a406'
TOOLS = Path(__file__).resolve().parent


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--host', default='a7950x')
    ap.add_argument('--container', required=True)
    ap.add_argument('--trace', type=Path, required=True)
    ap.add_argument('--output-dir', type=Path, required=True)
    ap.add_argument('--explore', action='store_true')
    ap.add_argument('--stop-after-load', action='store_true', help='Save the Steppes spawn checkpoint and stop before route movement')
    ap.add_argument('--boss-super', action='store_true', help='Resolve live Gotra position and issue the recorded close-range controller super')
    ap.add_argument('--finish-results', action='store_true', help='Review results and hold Continue, requiring verified return to orbit')
    ap.add_argument('--from-screen', choices=['title', 'character', 'orbit'], default='title')
    ap.add_argument('--visual-route', type=Path, default=TOOLS/'input_examples/routes/dark_within_explore.md')
    ap.add_argument('--resume', help='persistent visual-controller thread ID')
    ap.add_argument('--pause-while-thinking', action='store_true')
    ap.add_argument('--vitality-scale', type=float,
                    help='Explicit diagnostic assistance: raise known player vitality limits, at most100x')
    ap.add_argument('--route', type=Path, default=TOOLS/'input_examples/routes/dark_within_approach.json')
    args = ap.parse_args()
    if args.vitality_scale is not None and not 1 < args.vitality_scale <= 100:
        ap.error('--vitality-scale must be greater than1 and at most100')
    out = args.output_dir.resolve()
    out.mkdir(parents=True, exist_ok=False)
    remote = Remote(args.host, args.container, '/run/tools/rpcs3ctl.py', ':99')
    common = ['--host', args.host, '--container', args.container, '--trace', str(args.trace.resolve())]
    def run(tool, *rest):
        subprocess.run([sys.executable, str(TOOLS/tool), *rest], check=True)
    def pad(*command):
        started = time.time()
        result = remote.ctl(*command)
        with (out/'controller.jsonl').open('a') as f:
            f.write(json.dumps(dict(time=started, command=command, result=result.stdout.decode(errors='replace')))+'\n')
    def press(button):
        pad('pad', 'press', button, '--duration', .15)
    def move(x, y, duration):
        pad('pad', 'stick', 'left', '--x', x, '--y', y, '--duration', duration)
    run('rpcs3_tower_setup.py', *common, '--output-dir', str(out/'setup'), '--stop-at-orbit', '--from-screen', args.from_screen)
    def wait_menu(name, *expected):
        deadline = time.monotonic()+25
        while time.monotonic() < deadline:
            remote.shot(out/(name+'.png'))
            result = subprocess.run(
                ['ssh', '-o', 'BatchMode=yes', '-o', 'ConnectTimeout=5', args.host,
                 'tesseract stdin stdout --psm 11'],
                input=(out/(name+'.png')).read_bytes(), capture_output=True,
                check=True, timeout=20)
            text = ''.join(c for c in result.stdout.decode(errors='replace').lower() if c.isalnum())
            if all(''.join(c for c in value.lower() if c.isalnum()) in text for value in expected):
                time.sleep(1)  # Let the cursor settle after the page transition.
                return
            time.sleep(1)
        raise RuntimeError(f'{name} menu not verified; inspect its screenshot')
    time.sleep(5)
    press('cross'); time.sleep(1); move(-1, .45, .6); press('cross')
    wait_menu('solar', 'solar system')
    move(0, 1, .39); press('cross')
    wait_menu('earth', 'the cosmodrome')
    move(-1, -.76, .39); time.sleep(1); press('cross')
    wait_menu('selected', 'the dark within', 'launch')
    move(1, .45, .7); press('cross')
    deadline = time.monotonic()+120
    actor = None
    while time.monotonic() < deadline:
        time.sleep(3)
        try:
            actor = json.loads(remote.ctl('memory', 'actor').stdout)
            if actor['camera']['camera_mode'] == 4 and latest_selector(args.trace) == SELECTOR:
                break
        except (RuntimeError, ValueError, subprocess.SubprocessError, KeyError):
            pass
    else:
        remote.shot(out/'load-failed.png')
        raise RuntimeError('Dark Within did not load with a playable actor')
    (out/'spawn.json').write_text(json.dumps(actor, indent=2)+'\n')
    press('circle'); time.sleep(1)
    remote.shot(out/'spawn.png')
    if args.stop_after_load:
        print(json.dumps(dict(status='loaded', spawn=str(out/'spawn.png'))))
        return
    if args.vitality_scale is not None:
        helper = '/run/tools/rpcs3_vitality_assist.py'
        remote.command(['python3', '-c',
                        'from pathlib import Path; import sys; Path(sys.argv[1]).write_text(sys.argv[2])',
                        helper, (TOOLS/'rpcs3_vitality_assist.py').read_text()])
        receipt = f'/run/shots/dark-within-vitality-{time.time_ns()}.json'
        result = remote.command(['python3', helper, '--scale', str(args.vitality_scale),
                                 '--output', receipt], capture_output=True)
        (out/'vitality-assist.jsonl').write_bytes(result.stdout)
        with (out/'vitality-assist.json').open('xb') as f:
            remote.command(['cat', receipt], stdout=f)
    run('rpcs3_mission_route.py', 'replay', str(args.route.resolve()),
        *common, '--output-dir', str(out/'approach'))
    if args.vitality_scale is not None:
        # Scene construction can replace a component. Inspect the current
        # owner again before combat; never silently multiply an existing boost.
        from rpcs3_vitality_assist import BASELINE
        current = remote.command(['python3', helper], capture_output=True)
        (out/'vitality-after-route.json').write_bytes(current.stdout)
        limits = json.loads(current.stdout)['limits']
        if limits == list(BASELINE):
            receipt = f'/run/shots/dark-within-vitality-reapply-{time.time_ns()}.json'
            result = remote.command(['python3', helper, '--scale', str(args.vitality_scale),
                                     '--output', receipt], capture_output=True)
            (out/'vitality-reapplied.jsonl').write_bytes(result.stdout)
            with (out/'vitality-reapplied.json').open('xb') as f:
                remote.command(['cat', receipt], stdout=f)
        elif limits != [value*args.vitality_scale for value in BASELINE]:
            raise RuntimeError('unexpected vitality limits after mission route')
    if args.boss_super:
        run('rpcs3_dark_within_boss.py', *common, '--output-dir', str(out/'boss'))
    if args.finish_results:
        run('rpcs3_mission_results.py', '--host', args.host, '--container', args.container,
            '--output-dir', str(out/'results'))
    if args.explore:
        visual_options = []
        if args.resume:
            visual_options += ['--resume', args.resume]
        if args.pause_while_thinking:
            visual_options += ['--pause-while-thinking']
        run('rpcs3_visual_drive.py', str(args.visual_route.resolve()), *visual_options,
            *common, '--output-dir', str(out/'luna'), '--model', 'gpt-5.6-luna',
            '--reasoning-effort', 'low', '--objective-survey', '--selector-hex', SELECTOR,
            '--navigation-telemetry',
            '--bubble', str(json.loads(args.route.read_text())['hops'][-1]['to_bubble']), '--camera-mode', '4', '--max-seconds', '400', '--max-steps', '45',
            '--session-note', 'The deterministic route just finished. Use the latest screenshot and route instructions; earlier session deaths and ammunition do not carry into a fresh launch. No menu driving. Ignore the emulator pause overlay; inputs run after automatic resume. Stop on death, disconnection, or the route stopping condition.')


if __name__ == '__main__':
    main()
