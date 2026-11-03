"""Offline safety ordering/failure controls. No RPCS3 or Docker invocation."""
import importlib.machinery
import importlib.util
import json
from pathlib import Path
from types import SimpleNamespace
import unittest

ROOT = Path(__file__).parent
PATH = ROOT / 'ownerteam_corridor_pulses_actor004.py'
loader = importlib.machinery.SourceFileLoader('corridor', str(PATH))
spec = importlib.util.spec_from_loader(loader.name, loader)
route = importlib.util.module_from_spec(spec)
loader.exec_module(route)


def pose(position):
    return {'guardian': {'owner': 7}, 'player': {'address': 1613613968,
            'position': position, 'angles': [4.63, 0.0]}}


START = pose([-296.38336181640625, -348.9523620605469, -.8055])
GOAL = pose([-296.6947, -352.7205, -.864])
OVERSHOOT = pose([-296.8663, -354.8010, -.8354])


class FakeCall:
    def __init__(self, readings, fail=None):
        self.readings = iter(readings)
        self.calls = []
        self.fail = fail

    def __call__(self, label, argv):
        self.calls.append((label, argv))
        if label == self.fail:
            raise TimeoutError('simulated helper failure')
        return SimpleNamespace(stdout=json.dumps(next(self.readings)) if argv == ['guard'] else '')


def execute(call):
    return route.walk_capture_corridor(call, ['guard'], START, docker=['owned'],
                                      control='ctl', now=lambda: 0, sleep=lambda value: None)


class Ordering(unittest.TestCase):
    def assert_neutral_before_reads(self, call):
        for index, (label, argv) in enumerate(call.calls):
            if argv == ['guard']:
                previous = call.calls[index - 1]
                self.assertEqual(previous[0], label + '-neutral')
                for flag in ['--lx', '--ly', '--rx', '--ry']:
                    self.assertEqual(previous[1][previous[1].index(flag) + 1], '128')

    def test_success_stops_stick_before_every_read_and_after_pulse(self):
        call = FakeCall([START, GOAL, GOAL])
        self.assertTrue(execute(call)['near_waypoint'])
        self.assert_neutral_before_reads(call)
        for index, (label, argv) in enumerate(call.calls):
            if label.startswith('bounded-stick-pulse'):
                self.assertEqual(argv[argv.index('--duration') + 1], '0.18')
                self.assertTrue(call.calls[index + 1][0].startswith('after-pulse-neutral'))
        self.assertEqual([label for label, _ in call.calls[-2:]], ['final-neutral', 'clear-owned-input'])

    def test_uncertain_pulse_failure_neutralizes_and_never_reads_again(self):
        call = FakeCall([START], fail='bounded-stick-pulse-00')
        with self.assertRaises(TimeoutError):
            execute(call)
        labels = [label for label, _ in call.calls]
        self.assertEqual(labels[-3:], ['after-pulse-neutral-00', 'final-neutral', 'clear-owned-input'])
        self.assertEqual(sum(argv == ['guard'] for _, argv in call.calls), 1)

    def test_failed_neutral_prevents_expensive_read(self):
        call = FakeCall([], fail='walk-pose-00-neutral')
        with self.assertRaises(TimeoutError):
            execute(call)
        self.assertFalse(any(argv == ['guard'] for _, argv in call.calls))
        self.assertEqual([label for label, _ in call.calls[-2:]], ['final-neutral', 'clear-owned-input'])

    def test_failed_owner_read_always_neutralizes_finally(self):
        call = FakeCall([], fail='walk-pose-00')
        with self.assertRaises(TimeoutError):
            execute(call)
        self.assertEqual([label for label, _ in call.calls[-2:]], ['final-neutral', 'clear-owned-input'])
        self.assertFalse(any(label.startswith('bounded-stick') for label, _ in call.calls))

    def test_actual002_overshoot_remains_rejected(self):
        call = FakeCall([START, GOAL, OVERSHOOT])
        with self.assertRaisesRegex(RuntimeError, 'measured supported corridor'):
            execute(call)
        self.assert_neutral_before_reads(call)
        self.assertEqual([label for label, _ in call.calls[-2:]], ['final-neutral', 'clear-owned-input'])


if __name__ == '__main__':
    unittest.main(verbosity=2)
