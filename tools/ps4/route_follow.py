#!/usr/bin/env python3
"""Replay short, measured build 56578 floor legs using ordinary shadPS4 input."""

import argparse
from contextlib import contextmanager, nullcontext
import fcntl
import json
import math
import os
from pathlib import Path
import re
import select
import signal
import socket
import struct
import subprocess
import sys
import time

from assist_memory import Memory

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from verify_bubble_roundtrip import authority


PULSE_MIN_MS = 150
PULSE_MAX_MS = 650
EXTENDED_PULSE_MAX_MS = 2000
EXTENDED_LEG_MAX_DISTANCE = 12
PULSE_BUDGET = 16
START_TOLERANCE = 0.85
GOAL_TOLERANCE = 0.65
HEIGHT_TOLERANCE = 0.85
CORRIDOR_RADIUS = 0.9
MIN_PROGRESS = 0.12
SELECTED_REQUEST = 8
SELECTED_RESPONSE = 9
ADMISSION = 4
DEPARTURE = 0x0E
CLIENT_AUTHORITY = 0x15


class Stopped(Exception):
    """A route guard requested a stop."""


class ActivityTrace:
    """Observe the client's Current report on one owned activity connection."""

    def __init__(self, path, stream, started):
        match = re.fullmatch(r"connection-(\d+)\.bap\.jsonl", path.name)
        if not match:
            raise ValueError("use the owned per-connection BAP trace")
        self.path = path
        self.stream = stream
        self.connection = int(match[1])
        self.started = started
        self.file_identity = self.file_key(os.fstat(stream.fileno()))
        self.endpoints = None
        self.order = -1
        self.admission = None
        self.current = None
        self.requested = None
        self.request_frame = None
        self.current_frame = None
        self.last_client = 0
        self.departed = False

    @staticmethod
    def file_key(stat):
        return stat.st_dev, stat.st_ino

    def consume(self, row):
        if row['kind'] == 'bap_connection':
            if self.endpoints is not None:
                raise Stopped('activity trace includes more than one connection')
            self.endpoints = row['client'], row['server']
            return
        if row['kind'] != 'bap_frame':
            return
        if row['conn_index'] != self.connection or row['frame_order'] <= self.order:
            raise Stopped('activity trace connection or frame ordering changed')
        self.order = row['frame_order']
        client = row['direction'] == 'client_to_server'
        stamp = row['frame_ts']
        if client:
            self.last_client = stamp
        if row['id'] != (SELECTED_REQUEST if client else SELECTED_RESPONSE):
            return
        payload = bytes.fromhex(row['payload_hex'])
        if len(payload) < (21 if client else 17):
            raise Stopped('malformed selected-account frame')
        if len(payload) != int.from_bytes(payload[13:17], 'big') + (21 if client else 17):
            raise Stopped('malformed selected-account length')
        kind = int.from_bytes(payload[9:13], 'big')
        if not client and kind == ADMISSION:
            self.admission = self.order, stamp
            self.current = self.requested = self.current_frame = self.request_frame = None
            self.departed = False
        if client and kind == DEPARTURE:
            self.departed = True
        if client and kind == CLIENT_AUTHORITY:
            report = authority(payload[21:], allow_unparsed_tail=True)
            if 'current' in report:
                current = report['current']
                identity = current['index'], current['ordinal'], current['hash']
                if identity != self.current:
                    self.current_frame = self.order
                self.current = identity
            if 'requested' in report:
                self.requested = report['requested']['index']
                if self.requested >= 0:
                    self.request_frame = self.order

    def observe(self):
        stat = self.path.stat()
        if self.file_key(stat) != self.file_identity or stat.st_size < self.stream.tell():
            raise Stopped('owned activity trace was replaced or truncated')
        while True:
            offset = self.stream.tell()
            line = self.stream.readline()
            if not line.endswith(b'\n'):
                self.stream.seek(offset)
                break
            self.consume(json.loads(line))
        if (self.endpoints is None or self.admission is None or
                self.admission[1] < self.started - 1 or self.departed or
                self.current_frame is None or self.current is None or
                min(self.current[:2]) < 0 or self.last_client < time.time() - 12):
            raise Stopped('owned activity has no fresh native Current after admission')
        if self.requested is not None and self.requested >= 0:
            raise Stopped('client has a pending world request')
        return dict(connection=self.connection, admission_frame=self.admission[0],
                    request_frame=self.request_frame,
                    current_frame=self.current_frame, current_slice=self.current[0],
                    current_ordinal=self.current[1], current_hash=f'{self.current[2]:08x}')


def guard_socket(proc, endpoints):
    """Require the trace's TCP tuple to belong to an open emulator descriptor."""
    open_sockets = set()
    for fd in (proc / 'fd').iterdir():
        try:
            target = os.readlink(fd)
        except FileNotFoundError:  # A transient unrelated file can close during iteration.
            continue
        if target.startswith('socket:['):
            open_sockets.add(target[8:-1])

    def address(field):
        host, port = field.split(':')
        return f'{socket.inet_ntoa(bytes.fromhex(host)[::-1])}:{int(port, 16)}'

    for line in (proc / 'net' / 'tcp').read_text().splitlines()[1:]:
        row = line.split()
        if row[3] == '01' and row[9] in open_sockets:
            if (address(row[1]), address(row[2])) == endpoints:
                return
    raise Stopped('activity trace is not bound to the owned emulator TCP connection')


def docker_json(*args):
    return json.loads(subprocess.check_output(['docker', *args], timeout=5))


class Pad:
    """Use the owned container's keyboard mapping and Sway socket."""

    def __init__(self, container, memory):
        fmt = '{{json .Id}} {{json .State.Pid}} {{json .Mounts}}'
        binding = subprocess.check_output(['docker', 'inspect', '--type', 'container',
                                           '--format', fmt, container], timeout=5)
        container_id, pid, mounts = binding.split(None, 2)
        if int(pid) != memory.pid:
            raise Stopped('container main PID does not match the owned emulator')
        self.container = json.loads(container_id)
        self.memory = memory
        mount, = [m for m in json.loads(mounts) if m['Destination'] == '/trial' and m['Type'] == 'bind']
        self.trial = Path(mount['Source']).resolve(strict=True)
        ns_pid = next(line for line in (memory.proc / 'status').read_text().splitlines()
                      if line.startswith('NSpid:'))
        self.ns_pid = int(ns_pid.split()[-1])

    def focus(self):
        self.memory.check_process()
        tree = docker_json('exec', self.container, 'sh', '-c',
                           'set -- "$XDG_RUNTIME_DIR"/sway-ipc*.sock; '
                           'test "$#" -eq 1 && exec swaymsg -s "$1" -t get_tree')
        nodes = [tree]
        while nodes:
            node = nodes.pop()
            if (node.get('focused') is True and node.get('pid') == self.ns_pid and
                    node.get('app_id') == 'shadps4' and node.get('shell') == 'xdg_shell'):
                return
            nodes.extend(node.get('nodes', []))
            nodes.extend(node.get('floating_nodes', []))
        raise Stopped('owned shadPS4 Wayland surface does not have focus')

    def pulse(self, key, milliseconds):
        # Keep the whole down/hold/up transaction on one virtual keyboard.
        # The guest-side timeout bounds it even if the docker command loses its client.
        script = (
            'pgrep -x "wtype|d1-pad-keyboard" >/dev/null; '
            'if [ "$?" -ne 1 ]; then echo "wtype is active or could not be checked" >&2; exit 2; fi; '
            'timeout -k 1 4 wtype -s 700 -P "$1" -s "$2" -p "$1" -s 280; status=$?; '
            'if [ "$status" -ne 0 ]; then timeout -k 1 2 wtype -s 700 -p "$1"; fi; '
            'exit "$status"'
        )
        subprocess.run(['docker', 'exec', self.container, 'sh', '-c', script, 'route-input',
                        key, str(milliseconds)], check=True, timeout=10, start_new_session=True)

    @contextmanager
    def keyboard_session(self, lease, observe):
        """Keep one virtual keyboard alive inside an already leased trial."""
        lock = self.trial / '.controller.lock'
        if not os.path.samestat(os.fstat(lease.fileno()), lock.stat()):
            raise Stopped('keyboard session requires the owned trial controller lease')
        fcntl.flock(lease, fcntl.LOCK_EX | fcntl.LOCK_NB)
        self.focus()
        observe()
        if not (self.trial / 'd1-pad-keyboard').is_file():
            raise Stopped('install the compiled d1-pad-keyboard in the owned trial directory')
        script = (
            'pgrep -x "wtype|d1-pad-keyboard" >/dev/null; '
            'if [ "$?" -ne 1 ]; then echo "trial keyboard already active" >&2; exit 2; fi; '
            'exec /trial/d1-pad-keyboard'
        )
        proc = subprocess.Popen(['docker', 'exec', '-i', self.container, 'sh', '-c', script],
                                stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                start_new_session=True)
        try:
            expect_keyboard_reply(proc, b'READY\n', timeout=4)

            def pulse(key, milliseconds, *, sprint=False):
                self.focus()
                observe()
                if (key not in ('w', 'a', 's', 'd', 'v', 'j', 'l', 'n') or
                        type(milliseconds) is not int or not 1 <= milliseconds <= 2000 or
                        (sprint and (key != 'w' or milliseconds <= 100))):
                    raise ValueError('invalid bounded key pulse')
                proc.stdin.write(f'{key} {milliseconds} {int(bool(sprint))}\n'.encode('ascii'))
                proc.stdin.flush()
                expect_keyboard_reply(proc, b'RELEASED\n', timeout=3)
                observe()

            yield pulse
        finally:
            failed = sys.exc_info()[0] is not None
            try:
                proc.stdin.close()  # The native helper polls for pipe loss while keys are held.
            except BrokenPipeError:
                pass
            try:
                status = proc.wait(timeout=3)
                if status and not failed:
                    raise Stopped('trial keyboard exited abnormally')
            except subprocess.TimeoutExpired:
                proc.kill()
                proc.wait()
                raise Stopped('trial keyboard did not exit after closing its command pipe')
            finally:
                proc.stdout.close()


def expect_keyboard_reply(process, expected, *, timeout):
    deadline = time.monotonic() + timeout
    received = b''
    while len(received) < len(expected):
        remaining = max(0, deadline - time.monotonic())
        if not select.select([process.stdout], [], [], remaining)[0]:
            raise Stopped('trial keyboard acknowledgement timed out')
        chunk = os.read(process.stdout.fileno(), len(expected) - len(received))
        if not chunk:
            raise Stopped('trial keyboard ended before acknowledging release')
        received += chunk
    if received != expected:
        raise Stopped('unexpected trial keyboard acknowledgement')


@contextmanager
def controller_lock(trial):
    # Keep one stable inode for this trial, including after normal release.
    path = trial / '.controller.lock'
    with os.fdopen(os.open(path, os.O_RDWR | os.O_CREAT | os.O_NOFOLLOW, 0o600)) as lock:
        try:
            fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError as exc:
            raise Stopped(f'trial controller already leased at {path}') from exc
        yield lock


def valid_point(point):
    return (isinstance(point, list) and len(point) == 3 and
            all(type(v) in (int, float) and math.isfinite(v) and abs(v) < 10000 for v in point))


def read_route(path):
    route = json.loads(path.read_text())
    scene = route['slice']
    scene_hash = route.get('current_hash')
    legs = route['legs']
    if (route['version'] != 1 or type(scene) is not int or not 0 <= scene < 1024 or
            not isinstance(route['evidence'], str) or not route['evidence'].strip() or
            not isinstance(legs, list) or not 1 <= len(legs) <= 8):
        raise ValueError('expected version 1, source slice, measured floor evidence and 1–8 legs')
    if scene_hash is not None and (not isinstance(scene_hash, str) or
                                   not re.fullmatch(r'[0-9a-f]{8}', scene_hash)):
        raise ValueError('current_hash must be an eight-digit lowercase hexadecimal value')
    for index, leg in enumerate(legs):
        start, goal = leg['start'], leg['goal']
        speed = leg['speed']
        max_hold = leg.get('max_hold_ms', PULSE_MAX_MS)
        if (not valid_point(start) or not valid_point(goal) or leg['key'] not in ('w', 'a', 's', 'd') or
                type(speed) not in (int, float) or not 0.75 <= speed <= 8 or
                type(max_hold) is not int or not PULSE_MIN_MS <= max_hold <= EXTENDED_PULSE_MAX_MS or
                not 1.5 <= math.dist(start[:2], goal[:2]) <= 14 or abs(goal[2] - start[2]) > 2):
            raise ValueError(f'leg {index + 1} is outside the measured floor bounds')
        if max_hold > PULSE_MAX_MS and math.dist(start[:2], goal[:2]) > EXTENDED_LEG_MAX_DISTANCE:
            raise ValueError(f'leg {index + 1} is too long for extended controller holds')
        if index and math.dist(start, legs[index - 1]['goal']) > START_TOLERANCE:
            raise ValueError(f'leg {index + 1} is disconnected from the previous leg')
    return route


def corridor(point, start, goal):
    x, y = goal[0] - start[0], goal[1] - start[1]
    length = math.hypot(x, y)
    dx, dy = point[0] - start[0], point[1] - start[1]
    along = (dx * x + dy * y) / length
    distance = abs(dx * y - dy * x) / length
    floor = start[2] + (goal[2] - start[2]) * min(1, max(0, along / length))
    if (distance > CORRIDOR_RADIUS or not -START_TOLERANCE <= along <= length + GOAL_TOLERANCE or
            abs(point[2] - floor) > HEIGHT_TOLERANCE):
        raise Stopped('player left the measured floor corridor')
    return along


def follow(route, observe, focus, pulse, record, check_stop):
    for index, leg in enumerate(route['legs'], 1):
        start, goal = leg['start'], leg['goal']
        max_hold = leg.get('max_hold_ms', PULSE_MAX_MS)
        position = observe()['position']
        if math.dist(position, start) > START_TOLERANCE:
            raise Stopped(f'player is outside the start of leg {index}')
        previous = None
        for attempt in range(1, PULSE_BUDGET + 2):
            check_stop()
            along = corridor(position, start, goal)
            remaining = math.dist(position[:2], goal[:2])
            if remaining <= GOAL_TOLERANCE and abs(position[2] - goal[2]) <= HEIGHT_TOLERANCE:
                record('reached', leg=index, position=position, goal=goal)
                break
            if previous is not None:
                last_along, last_remaining = previous
                if along - last_along < MIN_PROGRESS or remaining >= last_remaining:
                    raise Stopped('controller did not advance along the measured floor leg')
            if attempt > PULSE_BUDGET:
                raise Stopped(f'bounded input budget exhausted for leg {index}')
            milliseconds = max(PULSE_MIN_MS, min(max_hold, int(800 * remaining / leg['speed'])))
            focus()
            if math.dist(observe()['position'], position) > 0.2:
                raise Stopped('owned body moved before the next pulse')
            check_stop()
            record('pulse', leg=index, attempt=attempt, key=leg['key'], hold_ms=milliseconds,
                   before=position, remaining=remaining)
            started = time.monotonic()
            pulse(leg['key'], milliseconds)
            elapsed_ms = round((time.monotonic() - started) * 1000)
            previous = along, remaining
            position = observe()['position']
            record('released', leg=index, attempt=attempt, after=position, elapsed_ms=elapsed_ms,
                   remaining=math.dist(position[:2], goal[:2]))


def run(args, memory):
    route = read_route(args.route) if args.route else None
    if bool(route) != bool(args.output):
        raise ValueError('--route and --output are required together')
    pad = Pad(args.container, memory)
    check_stop = stop_on_signal()
    started = time.time() - time.clock_gettime(time.CLOCK_BOOTTIME)
    started += memory.start_ticks / os.sysconf('SC_CLK_TCK')
    with args.trace.open('rb') as stream, controller_lock(pad.trial) as lease:
        trace = ActivityTrace(args.trace, stream, started)
        scene = trace.observe()
        guard_socket(memory.proc, trace.endpoints)
        player = memory.player()
        pad.focus()
        if route is None:
            print(json.dumps(dict(scene=scene, player=player, trial=str(pad.trial)), allow_nan=False))
            return
        if (scene['current_slice'] != route['slice'] or
                scene['current_hash'] != route.get('current_hash', scene['current_hash'])):
            raise Stopped('native Current does not match the measured route')

        def observe():
            if trace.observe() != scene:
                raise Stopped('native Current or activity admission changed')
            guard_socket(memory.proc, trace.endpoints)
            return memory.guard_player(player)

        with args.output.open('x') as journal:
            def record(event, **fields):
                row = dict(event=event, time=time.time(), **fields)
                journal.write(json.dumps(row, allow_nan=False) + '\n')
                journal.flush()
                print(json.dumps(row, allow_nan=False), flush=True)

            record('start', scene=scene, player=player, trial=str(pad.trial), route=route)
            try:
                time.sleep(0.2)
                if math.dist(observe()['position'], player['position']) > 0.2:
                    raise Stopped('owned body was moving before first input')
                input_session = (pad.keyboard_session(lease, observe) if args.persistent_keyboard
                                 else nullcontext(pad.pulse))
                with input_session as pulse:
                    follow(route, observe, pad.focus, pulse, record, check_stop)
                check_stop()
                record('complete', position=observe()['position'])
            except (OSError, ValueError, Stopped, struct.error, subprocess.SubprocessError) as exc:
                record('stop', reason=str(exc))
                raise


def stop_on_signal():
    stopping = None

    def stop(signum, _):
        nonlocal stopping
        # Let the in-flight wtype finish sending key-up before relinquishing control.
        stopping = signal.Signals(signum).name

    def check():
        if stopping:
            raise Stopped(f'controller stopped by {stopping}')

    for signum in (signal.SIGINT, signal.SIGTERM, signal.SIGHUP):
        signal.signal(signum, stop)
    return check


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('pid', type=int, help='host PID of the owned shadPS4 main process')
    parser.add_argument('container', help='owned Docker client container')
    parser.add_argument('trace', type=Path, help='owned live per-connection BAP JSONL')
    parser.add_argument('--route', type=Path, help='measured floor legs. Omit for read-only status')
    parser.add_argument('--output', type=Path, help='new JSONL receipt for a route')
    parser.add_argument('--persistent-keyboard', action='store_true',
                        help='reuse one compiled d1-pad-keyboard for all route pulses')
    args = parser.parse_args()
    if args.persistent_keyboard and not args.route:
        parser.error('--persistent-keyboard requires --route')
    try:
        memory = Memory(args.pid)
        try:
            run(args, memory)
        finally:
            memory.close()
    except (KeyError, OSError, StopIteration, Stopped, ValueError, struct.error, subprocess.SubprocessError) as exc:
        parser.exit(1, f'{exc}\n')


if __name__ == '__main__':
    main()
