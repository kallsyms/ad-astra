import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3ctl import D1_PAD_BUTTON_BITS, run_input_script
from rpcs3_visual_drive import Remote, execute_action_batch, lift_jump_script, validate


class LiftJumpTests(unittest.TestCase):
    def action(self):
        return dict(kind='press', control='lift_jump', x=0, y=-1, seconds=1.2)

    def test_preset_is_opt_in_and_cannot_exceed_controller_bound(self):
        action = self.action()
        decision = dict(status='continue', actions=[action])
        with self.assertRaisesRegex(ValueError, 'explicit'):
            validate(decision)
        validate(decision, allow_lift_jump=True)
        for duration in (0.35, 4.01, float('nan')):
            with self.subTest(duration=duration), self.assertRaises(ValueError):
                lift_jump_script(dict(action, seconds=duration))
        for kind in ('wait', 'face', 'stick'):
            with self.subTest(kind=kind), self.assertRaises(ValueError):
                validate(dict(status='continue', actions=[dict(action, kind=kind)]),
                         allow_lift_jump=True, allow_face=True)
        remote = Remote('host', 'container', '/run/tools/rpcs3ctl.py', ':99')
        with patch.object(remote, 'command') as command:
            with self.assertRaisesRegex(ValueError, 'not enabled'):
                remote.action(action)
            command.assert_not_called()

    def test_ctl_replay_preserves_airborne_second_press_and_continuous_movement(self):
        # Native stationary acceptance used a 0.12-second press, 0.12 release,
        # second press; separate remote actions could miss the airborne window.
        clock = 0.0
        states = []

        def sleep(seconds):
            nonlocal clock
            clock += seconds

        def state(**values):
            states.append((round(clock, 9), values))

        client = Mock()
        client.d1_pad_set.side_effect = state
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / 'lift.d1script'
            path.write_text(lift_jump_script(self.action()))
            with patch('rpcs3ctl.PineClient', return_value=client), \
                    patch('rpcs3ctl.time.sleep', side_effect=sleep):
                run_input_script(path)
        cross = 1 << D1_PAD_BUTTON_BITS['cross']
        self.assertEqual([(at, values['buttons']) for at, values in states],
                         [(0.0, cross), (0.12, 0), (0.24, cross), (0.36, 0)])
        self.assertTrue(all(values['lx'] == 128 and values['ly'] == 0
                            for _, values in states))
        self.assertAlmostEqual(clock, 1.2)
        self.assertTrue(all(values['ttl_ms'] == 1700 for _, values in states))
        self.assertGreaterEqual(client.d1_pad_clear.call_count, 2)

    def test_one_remote_replay_and_durable_completed_or_failed_receipt(self):
        for failed in (False, True):
            with self.subTest(failed=failed), tempfile.TemporaryDirectory() as folder:
                remote = Remote('host', 'container', '/run/tools/rpcs3ctl.py', ':99',
                                allow_lift_jump=True)
                failure = subprocess.CalledProcessError(1, ['replay'])
                result = failure if failed else Mock(stdout=b'pad script finished\n')
                log = Path(folder) / 'inputs.jsonl'
                decision = dict(actions=[self.action()])
                with patch.object(remote, 'command', side_effect=[result]) as command:
                    if failed:
                        with self.assertRaises(subprocess.CalledProcessError):
                            execute_action_batch(remote, decision, 0, log, 4)
                    else:
                        execute_action_batch(remote, decision, 0, log, 4)
                command.assert_called_once()
                argv = command.call_args.args[0]
                self.assertEqual(argv[:2], ['python3', '-c'])
                self.assertIn("sys.argv=[control,'script',str(path)]", argv[2])
                self.assertIn('finally: path.unlink(missing_ok=True)', argv[2])
                self.assertEqual(argv[3], remote.control)
                self.assertTrue(argv[4].startswith('/run/shots/lift-jump-'))
                self.assertEqual(argv[5], lift_jump_script(self.action()))
                receipt = json.loads(log.read_text())
                self.assertEqual(receipt['detail']['preset'], 'lift_jump')
                self.assertEqual(receipt['detail']['script'], argv[5])
                self.assertEqual(receipt['status'], 'interrupted_or_failed' if failed else 'completed')
                self.assertEqual(receipt['detail']['status'], 'unverified' if failed else 'completed')


if __name__ == '__main__':
    unittest.main()
