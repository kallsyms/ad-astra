#!/usr/bin/env python3
# /// script
# requires-python = ">=3.10"
# dependencies = ["Pillow"]
# ///
"""Replay measured intro travel, then finish combat with one Luna conversation.

Requires an isolated guardian-intro server and the custom headless RPCS3 build.
Menus are deterministic. Neither travel nor the driver's prose proves mission
completion: inspect the saved result screen and the server's completion receipt.
"""
import argparse
import json
import math
import os
from pathlib import Path
import signal
import subprocess
import sys
import threading
import time

from rpcs3_visual_drive import Remote
from analyze_story_sensors import frames
from analyze_collection_trial import incident
from verify_bubble_roundtrip import Bits

TOOLS = Path(__file__).resolve().parent
SELECTOR = '0889ddb6f00610f4b3a6a406'


def ship_movie_events(trace, since):
    events = {}
    for _, row in frames(trace):
        if row['id'] != 8 or row['frame_ts'] < since:
            continue
        payload = bytes.fromhex(row['payload_hex'])
        if payload[9:13] != bytes.fromhex('00000012'):
            continue
        try:
            value = incident(payload[21:])
            if value['events'] not in ([2120], [1393], [734]):
                continue
            data = bytes.fromhex(value['payload_hex'])
            if len(data) != 53:
                continue
            bits = Bits(data)
            bits.pos = 303
            if (bits.u(32), bits.u(7)-1, bits.u(16)-32768) != (0x992bb471, 6, 29):
                continue
            events[str(value['events'][0])] = dict(frame=row['frame_order'], time=row['frame_ts'])
        except (ValueError, IndexError, KeyError):
            continue
    return events


def scale_route_movement(route, factor):
    """Scale measured walking for slow emulation without relaxing input limits."""
    if not math.isfinite(factor) or not 1 <= factor <= 2:
        raise ValueError('movement time scale must be between 1 and 2')
    route = json.loads(json.dumps(route))
    for hop in route['hops']:
        actions = []
        for action in hop.get('actions', []):
            if action['kind'] == 'stick' and action['control'] == 'left':
                duration = action['seconds'] * factor
                count = math.ceil(duration / 4)
                actions.extend(dict(action, seconds=duration/count) for _ in range(count))
            else:
                actions.append(action)
        if len(actions) > 4:
            raise ValueError(f"scaled movement exceeds four actions at {hop['id']}")
        hop['actions'] = actions
    route['movement_time_scale'] = factor
    return route


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--host', default='a7950x')
    p.add_argument('--container', required=True)
    p.add_argument('--trace', type=Path, required=True)
    p.add_argument('--output-dir', type=Path, required=True)
    p.add_argument('--from-world', action='store_true', help='Skip menu/cinematic setup')
    p.add_argument('--start-hop', help='Resume at a measured hop in the current bubble')
    p.add_argument('--route', type=Path, default=TOOLS/'input_examples/routes/guardian_complete.json', help='Measured checkpoint route; normal route validation still applies')
    p.add_argument('--route-only', action='store_true', help='Stop at the final fight, without visual driving')
    p.add_argument('--tower-arrival', action='store_true', help='Continue rewards and verify automatic Tower arrival')
    p.add_argument('--skip-arrival-cinematics', action='store_true', help='Use normal skip controls during City arrival')
    p.add_argument('--god-mode', action='store_true', help='Opt-in bounded player vitality assistance')
    p.add_argument('--movement-time-scale', type=float, default=1, help='Scale walking duration 1..2 for slow emulation; camera/buttons unchanged')
    p.add_argument('--resume', help='Resume the existing Luna controller conversation')
    p.add_argument('--steering-file', type=Path, help='Live supervisor guidance for the same visual conversation')
    p.add_argument('--max-seconds', type=int, default=1800, help='Visual combat time limit')
    args = p.parse_args()
    if args.tower_arrival and args.route_only:
        p.error('--tower-arrival requires combat completion')
    if args.skip_arrival_cinematics and not args.tower_arrival:
        p.error('--skip-arrival-cinematics requires --tower-arrival')
    if args.start_hop and not args.from_world:
        p.error('--start-hop requires --from-world')
    if not math.isfinite(args.movement_time_scale) or not 1 <= args.movement_time_scale <= 2:
        p.error('--movement-time-scale must be between 1 and 2')
    if not 1 <= args.max_seconds <= 3600:
        p.error('--max-seconds must be 1..3600')
    out = args.output_dir.resolve()
    out.mkdir(parents=True, exist_ok=False)
    steering = args.steering_file.resolve() if args.steering_file else out/'steering.md'
    if not steering.exists():
        steering.write_text('')
    remote = Remote(args.host, args.container, '/run/tools/rpcs3ctl.py', ':99')
    common = ['--host', args.host, '--container', args.container,
              '--trace', str(args.trace.resolve())]
    stop = threading.Event()
    health_errors = []
    health = None
    receipt = None
    assisted_owner = None

    def run(name, tool, *rest):
        with (out/(name+'.log')).open('wb') as log:
            child = subprocess.Popen([sys.executable, str(TOOLS/tool), *rest],
                                     stdout=log, stderr=subprocess.STDOUT,
                                     start_new_session=True)
            try:
                while child.poll() is None:
                    if health_errors and not stop.is_set():
                        raise RuntimeError('vitality refresh failed; inspect health-error.txt')
                    time.sleep(.2)
                if child.returncode:
                    raise RuntimeError(f'{name} stopped; inspect {name}.log')
            finally:
                if child.poll() is None:
                    os.killpg(child.pid, signal.SIGINT)
                    try:
                        child.wait(timeout=15)
                    except subprocess.TimeoutExpired:
                        os.killpg(child.pid, signal.SIGTERM)
                        child.wait(timeout=5)

    def refresh():
        # Short bounded remote calls allow clean shutdown and re-resolve the
        # current component every tick. No daemon survives this orchestration.
        i = 0
        while not stop.is_set():
            evidence = f'/run/shots/guardian-refresh-{time.time_ns()}.jsonl'
            try:
                state = json.loads(remote.command(
                    ['python3', '/run/tools/rpcs3_vitality_assist.py'],
                    capture_output=True).stdout)
                if state['owner'] != assisted_owner:
                    raise RuntimeError('player respawned; refusing to renew vitality assistance')
                remote.command(['python3', '/run/tools/rpcs3_vitality_assist.py',
                                '--refresh-seconds', '20', '--output', evidence],
                               capture_output=True)
                with (out/f'health-{i:03}.jsonl').open('wb') as f:
                    remote.command(['cat', evidence], stdout=f)
            except Exception as exc:
                health_errors.append(str(exc))
                details = getattr(exc, 'stderr', b'') or b''
                if isinstance(details, bytes):
                    details = details.decode(errors='replace')
                (out/'health-error.txt').write_text(str(exc)+'\n'+details)
                return
            i += 1

    try:
        if not args.from_world:
            run('setup', 'rpcs3_guardian_intro.py', *common,
                '--output-dir', str(out/'setup'), '--timeout', '900')
        route = scale_route_movement(json.loads(args.route.read_text()), args.movement_time_scale)
        if args.start_hop:
            indices = [i for i, h in enumerate(route['hops']) if h['id'] == args.start_hop]
            if len(indices) != 1:
                raise RuntimeError('unknown start hop')
            route['hops'] = route['hops'][indices[0]:]
        # The original 24-hop acquisition route remains independently testable.
        # Apply assistance after the gun, once the regular player build exists.
        split = next((i for i, h in enumerate(route['hops']) if h['id'] == 'south_corridor'), 0)
        if split:
            first = dict(route, hops=route['hops'][:split])
            (out/'first-weapon.json').write_text(json.dumps(first, indent=2)+'\n')
            run('first-weapon', 'rpcs3_mission_route.py', 'replay', str(out/'first-weapon.json'),
                *common, '--output-dir', str(out/'first-weapon'))
            route['hops'] = route['hops'][split:]
        if args.god_mode:
            receipt = f'/run/shots/guardian-vitality-{time.time_ns()}.json'
            remote.command(['python3', '/run/tools/rpcs3_vitality_assist.py',
                            '--scale', '100', '--output', receipt], capture_output=True)
            with (out/'vitality.json').open('wb') as f:
                remote.command(['cat', receipt], stdout=f)
            assisted_owner = json.loads((out/'vitality.json').read_text())['owner']
            health = threading.Thread(target=refresh, daemon=False)
            health.start()
        (out/'travel.json').write_text(json.dumps(route, indent=2)+'\n')
        run('travel', 'rpcs3_mission_route.py', 'replay', str(out/'travel.json'),
            *common, '--output-dir', str(out/'travel'))
        if not args.route_only:
            options = ['--resume', args.resume] if args.resume else []
            combat_start = time.time()
            driver_error = None
            try:
                run('combat', 'rpcs3_visual_drive.py',
                    str(TOOLS/'input_examples/routes/guardian_complete.md'), *common,
                    '--output-dir', str(out/'combat'), '--model', 'gpt-5.6-luna',
                    '--reasoning-effort', 'low', '--objective-survey', '--navigation-telemetry',
                    '--selector-hex', SELECTOR, '--bubble', '104', '--camera-mode', '4',
                    '--max-steps', '120', '--max-seconds', str(args.max_seconds), *options,
                    '--steering-file', str(steering),
                    '--session-note',
                    'Measured travel ended at the ship-room fight. Clear all Fallen including Rahn. '
                    'Move within 3m before melee; whole-body enemies only 200px tall are still too far. '
                    'Use repeated R2 taps with .6s gaps, or sustained aimed fire. Follow actual current screenshots. '
                    'Stop when the departure movie/results starts; no menu inputs. '
                    'Earlier attempts are history; only this run proves current progress.')
            except RuntimeError as exc:
                # The visual driver must stop when the first-person camera
                # disappears. Independently verify the resulting movie rather
                # than turning every camera-guard failure into a success.
                driver_error = str(exc)
            stop.set()
            deadline = time.monotonic()+180
            while True:
                events = ship_movie_events(args.trace, combat_start)
                if '2120' in events and '734' in events:
                    break
                if time.monotonic() >= deadline:
                    raise RuntimeError(driver_error or 'ship movie did not start and retire')
                time.sleep(2)
            (out/'departure.json').write_text(json.dumps(dict(
                movie_events=events, driver_stop=driver_error,
                reward_delivery_verified=False), indent=2)+'\n')
            time.sleep(5)
        if args.tower_arrival:
            options = ['--skip-cinematics'] if args.skip_arrival_cinematics else []
            run('arrival', 'rpcs3_guardian_arrival.py', *common,
                '--output-dir', str(out/'arrival'), *options)
        remote.shot(out/'final.png')
    finally:
        stop.set()
        if health:
            health.join(timeout=50)
        try:
            remote.ctl('pad', 'clear', '--all')
        except subprocess.CalledProcessError as exc:
            # A dead emulator must not hide the original failure or prevent
            # the guarded vitality-restoration attempt below.
            (out/'pad-cleanup-error.txt').write_text(str(exc)+'\n')
        if receipt:
            try:
                result = remote.command(['python3', '/run/tools/rpcs3_vitality_assist.py',
                                         '--restore', receipt, '--output', receipt+'.restored'],
                                        capture_output=True)
                (out/'vitality-restored.jsonl').write_bytes(result.stdout)
            except Exception as exc:
                # The final movie can remove the player component. Never write
                # a stale address in an attempt to restore that previous owner.
                (out/'vitality-restore-skipped.txt').write_text(str(exc)+'\n')


if __name__ == '__main__':
    main()
