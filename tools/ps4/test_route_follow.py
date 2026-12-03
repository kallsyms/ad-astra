import json
import os
from pathlib import Path
import tempfile
import time
from types import SimpleNamespace
import unittest

from route_follow import (
    ActivityTrace, Stopped, controller_lock, expect_keyboard_reply, follow, guard_socket, read_route,
)


class NativeTraceTests(unittest.TestCase):
    def test_native_current_cannot_be_inherited_across_pending_load_or_withdrawal(self):
        stamp = time.time()

        def write(kind, body=''):
            client = kind != 4
            byte_count = len(body) // 2
            packet = '00' * 9 + f'{kind:08x}{byte_count:08x}' + ('00' * 4 if client else '') + body
            nonlocal frame
            frame += 1
            row = dict(kind='bap_frame', direction='client_to_server' if client else 'server_to_client',
                       id=8 if client else 9, conn_index=1, frame_order=frame, frame_ts=stamp,
                       payload_hex=packet)
            with path.open('a') as stream:
                stream.write(json.dumps(row) + '\n')

        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / 'connection-001.bap.jsonl'
            path.write_text(json.dumps(dict(kind='bap_connection', client='127.0.0.1:50286',
                                            server='127.0.0.1:30001')) + '\n')
            frame = 90
            write(4)
            # Foundry's client Current and Requested reports. The synthetic
            # envelope omits identity and ticket fields.
            request = 'a95302393b8b00000150a40560'
            current = 'b2a604727716000002a1480102393b8afffffffea120'
            withdrawal = 'b00204727715fffffffd440000'
            with path.open('rb') as stream:
                trace = ActivityTrace(path, stream, stamp - 1)
                write(0x15, request)
                with self.assertRaisesRegex(Stopped, 'no fresh native Current'):
                    trace.observe()
                write(0x15, current)
                ready = trace.observe()
                self.assertEqual(ready['current_slice'], 168)
                write(0x15, request)
                with self.assertRaisesRegex(Stopped, 'pending world request'):
                    trace.observe()
                write(0x15, withdrawal)
                with self.assertRaisesRegex(Stopped, 'no fresh native Current'):
                    trace.observe()

    def test_open_emulator_descriptor_must_match_both_trace_endpoints(self):
        with tempfile.TemporaryDirectory() as directory:
            proc = Path(directory)
            (proc / 'fd').mkdir()
            (proc / 'fd' / '6').symlink_to('socket:[313]')
            (proc / 'net').mkdir()
            (proc / 'net' / 'tcp').write_text(
                'header\n'
                '0: 0100007F:C46E 0100007F:7531 01 0 0 0 0 0 313\n'
                '1: 0100007F:C46F 0100007F:7531 01 0 0 0 0 0 314\n'
            )
            guard_socket(proc, ('127.0.0.1:50286', '127.0.0.1:30001'))
            with self.assertRaisesRegex(Stopped, 'not bound'):
                guard_socket(proc, ('127.0.0.1:50287', '127.0.0.1:30001'))

    def test_controller_lease_excludes_a_second_owner_and_reopens_after_exit(self):
        with tempfile.TemporaryDirectory() as directory:
            trial = Path(directory)
            with controller_lock(trial):
                with self.assertRaisesRegex(Stopped, 'already leased'):
                    with controller_lock(trial):
                        self.fail('second lease was granted')
            with controller_lock(trial):
                self.assertTrue((trial / '.controller.lock').is_file())


class FollowerTests(unittest.TestCase):
    def drive(self, direction, *, goal=3.2, fixed_progress=None, max_hold=None):
        start = [0, 0, 3]
        route = dict(legs=[dict(start=start, goal=[goal, 0, 3], key='w', speed=3)])
        if max_hold is not None:
            route['legs'][0]['max_hold_ms'] = max_hold
        self.position = tuple(start)
        self.inputs = []
        self.records = []

        def observe():
            return dict(position=self.position)

        def pulse(key, hold):
            self.inputs.append((key, hold))
            movement = fixed_progress if fixed_progress is not None else 3 * hold / 1000
            self.position = (self.position[0] + direction * movement, 0, 3)

        follow(route, observe, lambda: None, pulse,
               lambda event, **data: self.records.append((event, data)), lambda: None)

    def test_measured_progress_reduces_pulses_and_stops_at_the_goal(self):
        self.drive(1)
        self.assertEqual([event for event, _ in self.records],
                         ['pulse', 'released', 'pulse', 'released', 'reached'])
        self.assertEqual([key for key, _ in self.inputs], ['w', 'w'])
        self.assertLess(self.inputs[1][1], self.inputs[0][1])
        self.assertAlmostEqual(self.position[0], 3.2, delta=0.65)

    def test_wrong_heading_refuses_another_pulse(self):
        with self.assertRaises(Stopped):
            self.drive(-1)
        self.assertEqual(len(self.inputs), 1)
        self.assertEqual(self.records[-1][0], 'released')

    def test_arrival_on_the_last_permitted_pulse_succeeds(self):
        self.drive(1, goal=3.7, fixed_progress=0.2)
        self.assertEqual(len(self.inputs), 16)
        self.assertEqual(self.records[-1][0], 'reached')

    def test_short_final_step_only_succeeds_inside_arrival_tolerance(self):
        self.drive(1, goal=0.7, fixed_progress=0.08)
        self.assertEqual(len(self.inputs), 1)
        self.assertEqual(self.records[-1][0], 'reached')

        with self.assertRaisesRegex(Stopped, 'did not advance'):
            self.drive(1, goal=1.0, fixed_progress=0.08)
        self.assertEqual(len(self.inputs), 1)

    def test_long_calibrated_segment_uses_explicit_hold_then_shortens(self):
        self.drive(1, goal=9, max_hold=2000)
        self.assertEqual(self.inputs[0], ('w', 2000))
        self.assertLess(self.inputs[1][1], 2000)

    def test_extended_holds_require_short_measured_legs(self):
        with tempfile.TemporaryDirectory() as directory:
            route_path = Path(directory) / 'route.json'
            route = dict(version=1, slice=168, evidence='native floor receipt',
                         legs=[dict(start=[0, 0, 3], goal=[13, 0, 3], key='w', speed=3)])
            route_path.write_text(json.dumps(route))
            self.assertEqual(read_route(route_path), route)
            route['legs'][0]['max_hold_ms'] = 2000
            route_path.write_text(json.dumps(route))
            with self.assertRaisesRegex(ValueError, 'too long'):
                read_route(route_path)


class KeyboardAcknowledgementTests(unittest.TestCase):
    def test_waits_for_a_complete_release_acknowledgement(self):
        reader, writer = os.pipe()
        with os.fdopen(reader, 'rb') as stdout, os.fdopen(writer, 'wb') as stdin:
            stdin.write(b'RELEASED\n')
            stdin.flush()
            expect_keyboard_reply(SimpleNamespace(stdout=stdout), b'RELEASED\n', timeout=1)

    def test_closed_pipe_with_partial_reply_fails(self):
        reader, writer = os.pipe()
        with os.fdopen(writer, 'wb') as stdin:
            stdin.write(b'RELE')
        with os.fdopen(reader, 'rb') as stdout:
            with self.assertRaisesRegex(Stopped, 'ended before acknowledging'):
                expect_keyboard_reply(SimpleNamespace(stdout=stdout), b'RELEASED\n', timeout=1)


if __name__ == '__main__':
    unittest.main()
