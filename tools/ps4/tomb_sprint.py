#!/usr/bin/env python3
"""Measure and steer ordinary continuous sprint in an owned X11 Site 6 trial."""

import argparse
from contextlib import ExitStack, closing
import inspect
import json
import math
import os
from pathlib import Path
import signal
import sqlite3
import statistics
import struct
import subprocess
import time

from assist_memory import Memory
from camera_observe import OBSERVER_GLOBALS, ChangingView, sample as camera_sample
from pad_observe import Controller
from route_follow import ActivityTrace, Stopped, controller_lock, expect_keyboard_reply, guard_socket, valid_point


class TombPad(Controller):
    build_id = bytes.fromhex('e20be73b382acc8b44b5c659a1df145f3956114d')
    controllers = 0x42B17D8
    controllers_vtable = 0x4040570
    controller_vtable = 0x40407D8
    handle_map = 0x42DF5C0
    intercept_count = 0x42B15E0
    fingerprints = (
        (0x2708FA8, '488b1d2988ba01'),
        (0x26F56B9, 'c787b80000000000000048c787c000000000000000'),
        (0x26F56F5, '66899720010000'),
        (0x26A7D94, '8b054698c00185c00f95c0c3'),
    )


class Escaped(Exception):
    """The current native run crossed the authored exit and earned the stage."""


def native_fov(memory):
    # The native getter bounds this angle to 1–150 degrees in radians. The
    # projection consumer uses half this same angle before building its basis.
    for address, wanted in ((0xCF4765, 'c5fa1083ac040000'), (0xCEF65D, 'c5f25983ac040000')):
        raw = bytes.fromhex(wanted)
        if memory.read(address, f'{len(raw)}s') != (raw,):
            raise Stopped('native field-of-view consumer fingerprint changed')
    observer = memory.pointer(OBSERVER_GLOBALS)
    if not 0x200000000 <= observer < 0x400000000:
        raise Stopped('owned native camera observer is absent')
    radians, = memory.read(observer + 0x4AC, 'f')
    degrees = math.degrees(radians)
    if memory.pointer(OBSERVER_GLOBALS) != observer or not 1 <= degrees <= 150.01:
        raise Stopped('native field of view is outside the authored range')
    return degrees


def x11_worker(window, pid, ticks, cutoff):
    """Run inside the container. Lost stdin or a missed heartbeat releases input."""
    import os
    import select
    import signal
    import subprocess
    import sys
    import time

    allowed = frozenset('wasdjlnx')
    held = set()
    cutoff = float(cutoff)

    def run(*args):
        return subprocess.check_output(('xdotool', *args), timeout=0.13).decode().strip()

    def check_focus():
        with open(f'/proc/{pid}/stat') as stat:
            actual = stat.read().rsplit(')', 1)[1].split()[19]
        if actual != ticks or run('getwindowfocus') != window or run('getwindowpid', window) != pid:
            raise RuntimeError('owned X11 focus or emulator process changed')

    def stop(_signal, _frame):
        raise SystemExit(1)

    for signum in (signal.SIGHUP, signal.SIGTERM, signal.SIGINT):
        signal.signal(signum, stop)
    try:
        check_focus()
        print('READY', flush=True)
        while True:
            remaining = cutoff - time.monotonic()
            if remaining <= 0:
                raise RuntimeError('controller input deadline elapsed')
            if not select.select([sys.stdin.buffer], [], [], min(0.28, remaining))[0]:
                raise RuntimeError('controller heartbeat expired')
            raw = sys.stdin.buffer.readline(12)
            if not raw:
                break
            text = raw.decode('ascii').rstrip('\n')
            wanted = set(text)
            if not raw.endswith(b'\n') or wanted - allowed or len(wanted) != len(text) or {'j', 'l'} <= wanted:
                raise RuntimeError('unexpected controller command')
            check_focus()
            up = held - wanted
            if up:
                run('keyup', *sorted(up))
                held -= up
            down = wanted - held
            if down:
                if time.monotonic() >= cutoff:
                    raise RuntimeError('controller input deadline elapsed')
                held |= down  # Also clean up if xdotool partially delivers a command.
                run('keydown', *sorted(down))
            print('OK', flush=True)
    finally:
        if held:
            run('keyup', *sorted(held))


def capture(container, *args):
    return subprocess.check_output(['docker', 'exec', container, *args], timeout=2).decode().strip()


class Keys:
    def __init__(self, container, memory, cutoff):
        ns_pid = next(row.split()[-1] for row in (memory.proc / 'status').read_text().splitlines()
                      if row.startswith('NSpid:'))
        window, = capture(container, 'xdotool', 'search', '--onlyvisible', '--class', 'shadPS4').splitlines()
        if capture(container, 'xdotool', 'getwindowpid', window) != ns_pid:
            raise Stopped('owned shadPS4 X11 window PID differs')
        script = inspect.getsource(x11_worker) + '\nimport sys\nx11_worker(*sys.argv[1:])\n'
        self.process = subprocess.Popen(['docker', 'exec', '-i', container, 'python3', '-u', '-c',
                                         script, window, ns_pid, str(memory.start_ticks), str(cutoff)],
                                        stdin=subprocess.PIPE, stdout=subprocess.PIPE)
        try:
            expect_keyboard_reply(self.process, b'READY\n', timeout=1.2)
        except Exception:
            self.close()
            raise

    def set(self, keys):
        self.process.stdin.write((''.join(sorted(keys)) + '\n').encode('ascii'))
        self.process.stdin.flush()
        expect_keyboard_reply(self.process, b'OK\n', timeout=0.26)

    def close(self):
        try:
            self.process.stdin.close()
            self.process.wait(timeout=1)
        except (BrokenPipeError, subprocess.TimeoutExpired):
            self.process.kill()
            self.process.wait()
        finally:
            self.process.stdout.close()


def binding(container, memory, trial):
    template = '{{json .Id}}\n{{json .State.Pid}}\n{{json .Mounts}}'
    identity, pid, mounts = subprocess.check_output(
        ['docker', 'inspect', '--type', 'container', '--format', template, container], timeout=2).splitlines()
    mount, = [row for row in json.loads(mounts) if row['Destination'] == '/trial' and row['Type'] == 'bind']
    if int(pid) != memory.pid or Path(mount['Source']).resolve() != trial:
        raise Stopped('container identity or owned trial mount differs')
    config = trial / 'home/.local/share/shadPS4'
    settings = json.loads((config / 'config.json').read_text())['Input']
    if (not settings['use_unified_input_config'] or settings['background_controller_input'] or
            settings['use_keyboard_as_keyboard']):
        raise Stopped('expected unified controller bindings and focus-sensitive keyboard input')
    expected = dict(l3='x', cross='n', axis_left_y_minus='w', axis_left_y_plus='s',
                    axis_right_x_minus='j', axis_right_x_plus='l')
    inputs = config / 'input_config'
    for option, key in expected.items():
        rows = [value.strip() for line in (inputs / 'default.ini').read_text().splitlines()
                if '=' in line for name, value in [line.split('=', 1)] if name.strip() == option]
        global_rows = (inputs / 'global.ini').read_text().splitlines()
        if key not in rows or any(line.split('=', 1)[0].strip() == option for line in global_rows):
            raise Stopped(f'expected keyboard mapping {option}={key}')
    return json.loads(identity)


def angle_error(wanted, actual):
    return (wanted - actual + 180) % 360 - 180


def leg_position(point, start, goal):
    dx, dy = goal[0] - start[0], goal[1] - start[1]
    length = math.hypot(dx, dy)
    x, y = point[0] - start[0], point[1] - start[1]
    return (x * dx + y * dy) / length, abs(x * dy - y * dx) / length, length


def steering(error):
    if abs(error) <= 3:
        return set()
    return {'j' if error > 0 else 'l'}


def settled_speed(rows):
    end = rows[-1][0]
    rates = [(y2 - y1) / (t2 - t1) for (t1, y1), (t2, y2) in zip(rows, rows[1:])
             if t1 >= end - 0.8 and t2 - t1 > 0.025]
    if len(rates) < 4:
        raise Stopped('insufficient steady native position samples')
    return statistics.median(rates)


def calibrate(observe, keys, log, start, goal):
    def restore():
        deadline = time.monotonic() + 6
        while time.monotonic() < deadline:
            now, position, _, _, _ = observe()
            along, cross, _ = leg_position(position, start, goal)
            if cross > 1.1 or abs(position[2] - start[2]) > 0.9:
                raise Stopped('calibration restore left the measured floor')
            if along <= 0.40:
                keys.set(set())
                time.sleep(0.12)
                return
            keys.set({'s'})
            time.sleep(min(0.055, max(0, deadline - now)))
        raise Stopped('ordinary reverse did not recover the calibration origin')

    speed = {}
    for sprint in (False, True):
        _, position, yaw, _, _ = observe()
        heading = math.degrees(math.atan2(goal[1] - start[1], goal[0] - start[0]))
        if math.dist(start, position) > 0.9 or abs(angle_error(heading, yaw)) > 4:
            raise Stopped('start the calibration aimed down the measured straight floor')
        tag = 'sprint' if sprint else 'walk'
        begins = time.monotonic()
        rows, views, l3 = [], [], False
        keys.set({'w'})
        while True:
            now, position, _, pad, fov = observe()
            age = now - begins
            along, cross, length = leg_position(position, start, goal)
            if cross > 1.1 or abs(position[2] - start[2]) > 0.9 or along > length - 1.2:
                raise Stopped('calibration is outside the measured floor')
            if age > 0.22 and pad['left'][1] > 10:
                raise Stopped('keyboard W did not sustain full native forward stick')
            l3 |= bool(int(pad['buttons'], 16) & 2)
            rows.append((age, along))
            views.append((age, fov))
            log('pace-sample', mode=tag, elapsed=age, position=position, pad=pad, fov_degrees=fov)
            if age >= 1.65:
                keys.set(set())
                break
            keys.set({'w', 'x'} if sprint and 0.14 <= age < 0.38 else {'w'})
            time.sleep(0.052)
        speed[tag] = settled_speed(rows)
        log('pace-leg', mode=tag, speed=speed[tag], native_l3=l3,
            settled_fov_degrees=statistics.median(fov for elapsed, fov in views if elapsed >= 0.85))
        restore()
        if l3 != sprint:
            raise Stopped('native L3 bit did not match the calibration action')
    log('pace-result', **speed, sustained_acceleration=speed['sprint'] >= 1.2 * speed['walk'])


def follow(observe, keys, log, points):
    forward_since = None
    prior = time.monotonic(), None
    for number, (start, goal) in enumerate(zip(points, points[1:]), 1):
        while True:
            now, position, yaw, pad, fov = observe()
            along, cross, length = leg_position(position, start, goal)
            if cross > 2.25 or min(abs(position[2] - start[2]), abs(position[2] - goal[2])) > 2.4 or along < -2:
                raise Stopped('left the measured escape corridor')
            remaining = math.dist(position[:2], goal[:2])
            if remaining <= min(1.3, length * 0.4) or (along >= length and cross <= 1.15):
                log('reach', leg=number, position=position, goal=goal)
                break
            desired = math.degrees(math.atan2(goal[1] - position[1], goal[0] - position[0]))
            error = angle_error(desired, yaw)
            controls = steering(error)
            if abs(error) < 30:
                controls.add('w')
                if forward_since is None:
                    forward_since = now
                    prior = now, position
                if 0.14 <= now - forward_since < 0.38:
                    controls.add('x')
                if now - prior[0] >= 0.75:
                    distance = math.dist(prior[1][:2], position[:2])
                    log('sprint-motion', leg=number, position=position, speed=distance / (now - prior[0]),
                        pad=pad, fov_degrees=fov)
                    if distance < 0.45:
                        raise Stopped('continuous forward input stopped advancing')
                    prior = now, position
            else:
                forward_since = None
            keys.set(controls)
            time.sleep(0.045)
    keys.set(set())


def run(args):
    def shutdown(_signal, _frame):
        raise Stopped('operator or connection interrupted the controller')

    for signum in (signal.SIGINT, signal.SIGTERM, signal.SIGHUP):
        signal.signal(signum, shutdown)
    trial = args.trial.resolve(strict=True)
    with ExitStack() as stack:
        memory = stack.enter_context(closing(Memory(args.pid, writable=False)))
        if memory.start_ticks != args.start_ticks:
            raise Stopped('explicit emulator process lifetime changed')
        container = binding(args.container, memory, trial)
        stream = stack.enter_context(args.trace.open('rb'))
        boot = time.time() - time.clock_gettime(time.CLOCK_BOOTTIME)
        trace = ActivityTrace(args.trace, stream, boot + memory.start_ticks / os.sysconf('SC_CLK_TCK'))

        def current():
            try:
                trace.observe()
            except Stopped as exc:
                if str(exc) != 'client has a pending world request' or (trace.current[0], trace.requested) != (152, 64):
                    raise
            if trace.current[0] != 152 or trace.current[2] != args.current_hash:
                raise Stopped('expected the current qualified Site 6 slice')

        current()
        admission = trace.admission
        player = memory.player()
        if player['body'] != args.body:
            raise Stopped('explicit Guardian body changed')
        guard_socket(memory.proc, trace.endpoints)
        controller = TombPad(memory)
        pad_binding = controller.open_pad()
        database = stack.enter_context(closing(sqlite3.connect(args.state_db.resolve(strict=True).as_uri() + '?mode=ro',
                                                             uri=True, timeout=0.08)))

        def state():
            row = database.execute('SELECT state_json FROM game_instances WHERE id=?', (args.instance,)).fetchone()
            if row is None:
                raise Stopped('the exact Tomb instance is absent')
            return json.loads(row[0])['state']

        output = stack.enter_context(args.output.open('x'))

        def log(kind, **fields):
            print(json.dumps(dict(kind=kind, unix=time.time(), **fields)), file=output, flush=True)

        snapshot = state()
        if args.wait_for_scan:
            if (snapshot['phase'] != 'resume-self-destruct' or snapshot.get('escapeDeadline') or
                    not snapshot['earnedStages'].get('defeat-remaining-iron-lords')):
                raise Stopped('arming requires the real completed Remnants and final scan prompt')
            log('armed', body=f'{args.body:08x}', start_ticks=args.start_ticks, phase=snapshot['phase'])
            arm_cutoff = time.monotonic() + args.wait_for_scan
            while snapshot['phase'] == 'resume-self-destruct' and time.monotonic() < arm_cutoff:
                current()
                if trace.admission != admission:
                    raise Stopped('owned activity admission changed before final scan')
                memory.guard_player(player)
                guard_socket(memory.proc, trace.endpoints)
                time.sleep(0.048)
                snapshot = state()
            if snapshot['phase'] == 'resume-self-destruct':
                raise Stopped('arming expired before the genuine final scan')
        phase = snapshot['phase']
        deadline = snapshot.get('escapeDeadline')
        if args.mode == 'follow':
            if phase != 'escape-explosion' or not snapshot['earnedStages'].get('resume-self-destruct') or not deadline:
                raise Stopped('the real final scan and escape countdown are required')
            cutoff = time.monotonic() + deadline / 1000 - time.time() - 0.32
            points = []
            for row in json.loads(args.route.read_text())['legs']:
                points.append(row['pos'])
                if row.get('inside') is True:
                    break
            if (not 2 <= len(points) <= 40 or not all(map(valid_point, points)) or
                    any(not 0.35 <= math.dist(a[:2], b[:2]) <= 65 for a, b in zip(points, points[1:])) or
                    math.dist(memory.guard_player(player)['position'], points[0]) > 2.2):
                raise Stopped('current body must be at the start of a measured escape route')
        else:
            if phase == 'escape-explosion' or deadline or snapshot.get('escapeExpired'):
                raise Stopped('calibration needs an owned body before the final scan')
            if not 13 <= math.dist(args.start[:2], args.goal[:2]) <= 24 or abs(args.start[2] - args.goal[2]) > 0.6:
                raise Stopped('calibration needs 13–24 metres of measured straight, near-level floor')
            cutoff = time.monotonic() + 16
        lease_cutoff = min(cutoff, time.monotonic() + (2.0 if args.wait_for_scan else 0))
        while True:
            try:
                lease = stack.enter_context(controller_lock(trial))
                break
            except Stopped:
                if time.monotonic() >= lease_cutoff:
                    raise
                time.sleep(0.045)

        def observe():
            now = time.monotonic()
            if now >= cutoff or deadline and time.time() * 1000 >= deadline - 320:
                raise Stopped('native or calibration input deadline reached')
            if not os.path.samestat(os.fstat(lease.fileno()), (trial / '.controller.lock').stat()):
                raise Stopped('owned controller lease inode changed')
            current()
            if trace.admission != admission:
                raise Stopped('owned activity admission changed')
            guard_socket(memory.proc, trace.endpoints)
            latest = state()
            if phase == 'escape-explosion' and latest['phase'] == 'replicator-destroyed' and latest['earnedStages'].get('escape-explosion'):
                raise Escaped()
            if (latest['phase'] != phase or latest.get('escapeExpired') or
                    latest.get('escapeDeadline') != deadline):
                raise Stopped(f"Tomb phase or countdown changed to {latest['phase']}")
            if controller.open_pad() != pad_binding:
                raise Stopped('native controller handle changed')
            _, pad = controller.sample(pad_binding[2])
            if pad['intercepted']:
                raise Stopped('emulator overlay captured controller input')
            for _ in range(3):
                try:
                    camera = camera_sample(memory, args.body)
                    break
                except ChangingView:
                    continue
            else:
                raise Stopped('could not obtain a stable owned native camera')
            fov = native_fov(memory)
            return now, camera['position'], camera['yaw_degrees'], pad, fov

        _, _, _, neutral, baseline_fov = observe()
        if int(neutral['buttons'], 16) or any(abs(value - 128) > 12 for value in neutral['left'] + neutral['right']):
            raise Stopped('expected neutral native controls before acquiring the keyboard')
        log('start', body=f'{args.body:08x}', start_ticks=args.start_ticks, phase=phase, deadline_ms=deadline,
            fov_degrees=baseline_fov)
        keys = Keys(container, memory, cutoff)
        stack.callback(keys.close)
        try:
            if args.mode == 'calibrate':
                calibrate(observe, keys, log, args.start, args.goal)
            else:
                follow(observe, keys, log, points)
                ended = time.monotonic() + 1.2
                while time.monotonic() < ended:
                    observe()
                    keys.set(set())
                    time.sleep(0.07)
                raise Stopped('route finished without an earned native exit')
        except Escaped:
            log('native-exit', phase='replicator-destroyed')
            keys.set(set())
        except (Stopped, OSError, ValueError, sqlite3.Error, subprocess.SubprocessError) as error:
            log('stop', reason=str(error))
            raise
        log('input-released')


def point(value):
    result = [float(part) for part in value.split(',')]
    if not valid_point(result):
        raise argparse.ArgumentTypeError('expected finite x,y,z in the measured map')
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('mode', choices=['calibrate', 'follow'])
    parser.add_argument('pid', type=int)
    parser.add_argument('container')
    parser.add_argument('trial', type=Path)
    parser.add_argument('trace', type=Path)
    parser.add_argument('--start-ticks', type=int, required=True)
    parser.add_argument('--body', type=lambda value: int(value, 16), required=True)
    parser.add_argument('--current-hash', type=lambda value: int(value, 16), required=True)
    parser.add_argument('--state-db', type=Path, required=True)
    parser.add_argument('--instance', required=True)
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--start', type=point)
    parser.add_argument('--goal', type=point)
    parser.add_argument('--route', type=Path)
    parser.add_argument('--wait-for-scan', type=int, default=0, metavar='SECONDS')
    args = parser.parse_args()
    if args.mode == 'calibrate' and (args.start is None or args.goal is None) or args.mode == 'follow' and args.route is None:
        parser.error('calibrate requires --start/--goal and follow requires --route')
    if not 0 <= args.wait_for_scan <= 90 or (args.wait_for_scan and args.mode != 'follow'):
        parser.error('use up to 90 seconds of pre-scan arming in follow mode')
    try:
        run(args)
    except (OSError, Stopped, ValueError, KeyError, sqlite3.Error, struct.error, subprocess.SubprocessError) as error:
        parser.exit(1, f'{error}\n')


if __name__ == '__main__':
    main()
