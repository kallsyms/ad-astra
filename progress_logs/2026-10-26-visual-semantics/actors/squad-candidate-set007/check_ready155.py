"""Sequence controls for the existing-assist/known-floor readiness wrapper."""
import copy
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import enter_ready155 as ready


class Client:
    def read(self, operation, address):
        return 0x60010000 if address == 0x01ABC8AC else 32


class ReadyControls(unittest.TestCase):
    def execute(self, changed_owner=False, floor_failure=False, late_ready=False, transport_failure=False):
        initial = dict(pid=55, owner=701, limits=[65, 65, 85, 85],
                       actor=dict(position=[-704, 782, -1134], angles=[0, 0]))
        scaled = copy.deepcopy(initial)
        scaled['limits'] = [6500, 6500, 8500, 8500]
        if changed_owner:
            scaled['owner'] = 702
        commands = []
        with tempfile.TemporaryDirectory() as temporary:
            output = Path(temporary) / 'ready'

            def invoke(argv, **kwargs):
                commands.append(argv)
                if '--scale' in argv:
                    target = Path(argv[argv.index('--output') + 1])
                    target.write_text(json.dumps(dict(status='applied', owner=701,
                                                       requested=[6500, 6500, 8500, 8500])))
                if '--position' in argv and floor_failure:
                    raise ready.subprocess.CalledProcessError(1, argv)
                return type('Result', (), {'returncode': 0})()

            states = [initial, scaled, scaled]
            if late_ready:
                states.insert(0, RuntimeError('owned component not initialized'))
            if transport_failure:
                states = [OSError('transport unavailable')]
            with patch.object(ready, 'inspect', side_effect=states), \
                    patch.object(ready.subprocess, 'run', invoke), \
                    patch.object(ready, 'start_ticks', return_value=1234), \
                    patch.object(ready.time, 'sleep', return_value=None), \
                    patch.object(ready.subprocess, 'Popen', return_value=type('Process', (), {
                        'pid': 900, 'poll': lambda self: None})()):
                if transport_failure:
                    with self.assertRaisesRegex(OSError, 'transport unavailable'):
                        ready.run(Client(), output)
                elif changed_owner:
                    with self.assertRaisesRegex(RuntimeError, 'no floor hop'):
                        ready.run(Client(), output)
                elif floor_failure:
                    with self.assertRaises(ready.subprocess.CalledProcessError):
                        ready.run(Client(), output)
                else:
                    result = ready.run(Client(), output)
                    self.assertEqual(result['after']['owner'], 701)
                    self.assertEqual(result['helper']['deadline_unix'] - result['helper']['started_unix'], 180)
            return commands

    def test_real_hop_command_requires_fresh_expected_pose_and_physics(self):
        commands = self.execute()
        hops = [argv for argv in commands if '--position' in argv]
        self.assertEqual(len(hops), 1)
        self.assertEqual(hops[0][hops[0].index('--expect') + 1:hops[0].index('--expect') + 4],
                         ['-704', '782', '-1134'])
        self.assertEqual(list(map(float, hops[0][hops[0].index('--position') + 1:hops[0].index('--position') + 4])), [-667.9793090820312, 822.145263671875, -1134.1141357421875])
        self.assertIn('--expect-angles', hops[0])
        self.assertEqual(hops[0][hops[0].index('--physics-component') + 1], 'auto')

    def test_scale_lifetime_change_never_hops_or_sends_inputs(self):
        commands = self.execute(changed_owner=True)
        self.assertEqual(len(commands), 1)
        self.assertIn('--scale', commands[0])

    def test_failed_hop_is_not_retried_and_no_inputs_follow(self):
        commands = self.execute(floor_failure=True)
        self.assertEqual(len(commands), 2)
        self.assertEqual(sum('--position' in argv for argv in commands), 1)

    def test_prebind_body_readiness_can_settle_before_first_write(self):
        commands = self.execute(late_ready=True)
        self.assertEqual(sum('--scale' in argv for argv in commands), 1)
        self.assertEqual(sum('--position' in argv for argv in commands), 1)

    def test_transport_failure_is_not_swallowed_by_readiness_wait(self):
        self.assertEqual(self.execute(transport_failure=True), [])


if __name__ == '__main__':
    unittest.main()
