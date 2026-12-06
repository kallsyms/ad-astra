import inspect
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import unittest

from route_follow import expect_keyboard_reply
from tomb_sprint import angle_error, leg_position, settled_speed, steering, x11_worker


@unittest.skipUnless(sys.platform.startswith("linux"), "X11 worker checks process ownership through Linux procfs")
class GuardedX11Tests(unittest.TestCase):
    def worker(self, root, duration=5):
        window = root / 'window'
        window.write_text('42')
        events = root / 'events'
        fake = root / 'xdotool'
        fake.write_text('#!/bin/sh\n'
                        'case "$1" in\n'
                        'getwindowfocus) cat "$TOMB_TEST_WINDOW";;\n'
                        'getwindowpid) echo "$TOMB_TEST_PID";;\n'
                        'keydown|keyup) printf "%s\\n" "$*" >> "$TOMB_TEST_EVENTS";;\n'
                        '*) exit 3;;\n'
                        'esac\n')
        fake.chmod(0o700)
        pid = os.getpid()
        ticks = Path(f'/proc/{pid}/stat').read_text().rsplit(')', 1)[1].split()[19]
        script = inspect.getsource(x11_worker) + '\nimport sys\nx11_worker(*sys.argv[1:])\n'
        env = dict(os.environ, PATH=f'{root}:{os.environ["PATH"]}', TOMB_TEST_PID=str(pid),
                   TOMB_TEST_WINDOW=str(window), TOMB_TEST_EVENTS=str(events))
        process = subprocess.Popen([sys.executable, '-u', '-c', script, '42', str(pid), ticks,
                                    str(time.monotonic() + duration)],
                                   stdin=subprocess.PIPE, stdout=subprocess.PIPE,
                                   stderr=subprocess.PIPE, env=env)
        self.addCleanup(process.__exit__, None, None, None)
        expect_keyboard_reply(process, b'READY\n', timeout=1)
        return process, window, events

    def send(self, process, keys):
        process.stdin.write(keys + b'\n')
        process.stdin.flush()
        expect_keyboard_reply(process, b'OK\n', timeout=0.25)

    def test_forward_remains_held_during_sprint_tap_and_steering(self):
        with tempfile.TemporaryDirectory() as root:
            process, _, events = self.worker(Path(root))
            self.send(process, b'w')
            self.send(process, b'wx')
            self.send(process, b'jw')
            self.send(process, b'w')
            process.stdin.close()
            self.assertEqual(process.wait(timeout=1), 0)
            self.assertEqual(events.read_text().splitlines(),
                             ['keydown w', 'keydown x', 'keyup x', 'keydown j', 'keyup j', 'keyup w'])

    def test_expired_heartbeat_releases_held_control(self):
        with tempfile.TemporaryDirectory() as root:
            process, _, events = self.worker(Path(root))
            self.send(process, b'w')
            start = time.monotonic()
            self.assertNotEqual(process.wait(timeout=0.65), 0)
            self.assertLess(time.monotonic() - start, 0.55)
            self.assertEqual(events.read_text().splitlines(), ['keydown w', 'keyup w'])

    def test_focus_loss_refuses_new_control_and_releases_existing_key(self):
        with tempfile.TemporaryDirectory() as root:
            process, window, events = self.worker(Path(root))
            self.send(process, b'w')
            window.write_text('99')
            process.stdin.write(b'wx\n')
            process.stdin.flush()
            self.assertNotEqual(process.wait(timeout=0.6), 0)
            self.assertEqual(events.read_text().splitlines(), ['keydown w', 'keyup w'])

    def test_absolute_deadline_releases_input_even_with_healthy_heartbeat(self):
        with tempfile.TemporaryDirectory() as root:
            process, _, events = self.worker(Path(root), duration=0.32)
            self.send(process, b'w')
            time.sleep(0.18)
            self.send(process, b'w')
            self.assertNotEqual(process.wait(timeout=0.30), 0)
            self.assertEqual(events.read_text().splitlines(), ['keydown w', 'keyup w'])


class SprintGeometryTests(unittest.TestCase):
    def test_wrapped_heading_selects_one_camera_axis(self):
        self.assertEqual(steering(angle_error(-170, 175)), {'j'})
        self.assertEqual(steering(angle_error(170, -175)), {'l'})
        self.assertEqual(steering(angle_error(179, -179)), set())

    def test_true_along_track_motion_measures_tail_after_startup(self):
        self.assertEqual(leg_position((3, 1, 0), (1, 0, 0), (6, 0, 0)), (2, 1, 5))
        rows = [(index / 10, max(0, index - 3) * 0.5) for index in range(17)]
        self.assertAlmostEqual(settled_speed(rows), 5)


if __name__ == '__main__':
    unittest.main()
