import sys
import json
import tempfile
import threading
import unittest
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from unittest.mock import Mock, patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_visual_drive import Remote, execute_action_batch


class RemoteTimeoutTests(unittest.TestCase):
    def test_following_camera_requires_owned_player_before_heading_input(self):
        turn = dict(kind='face', control='right', x=0, y=1, seconds=4)
        for owned in (False, True):
            with self.subTest(owned=owned):
                remote = Remote('host', 'container', '/run/tools/rpcs3ctl.py', ':99')
                sent = []

                def control(*args):
                    sent.append(args)
                    if args == ('memory', 'pose'):
                        return Mock(stdout=json.dumps(dict(camera_mode=0, forward=[0, 1, 0])))
                    if args == ('memory', 'actor'):
                        if not owned:
                            raise RuntimeError('transform does not match the following camera owner')
                        return Mock(stdout=json.dumps(dict(camera=dict(camera_mode=0, forward=[0, 1, 0]))))
                    return Mock(stdout='')

                with patch.object(remote, 'ctl', side_effect=control):
                    if owned:
                        self.assertTrue(remote.action(turn)['reached'])
                    else:
                        with self.assertRaisesRegex(RuntimeError, 'camera owner'):
                            remote.action(turn)
                self.assertIn(('memory', 'actor'), sent)
                self.assertFalse(any(call[:2] == ('pad', 'stick') for call in sent))
                self.assertEqual(sent[-1], ('pad', 'clear'))

    def test_failed_heading_does_not_execute_dependent_movement(self):
        turn = dict(kind='face', control='right', x=0, y=-1, seconds=4)
        walk = dict(kind='stick', control='left', x=0, y=-1, seconds=4)
        for reached in (False, True):
            with self.subTest(reached=reached), tempfile.TemporaryDirectory() as folder:
                remote = Mock(action_details=None)
                remote.action.side_effect = [dict(reached=reached), None]
                decision = dict(actions=[turn, walk])
                log = Path(folder)/'inputs.jsonl'
                execute_action_batch(remote, decision, 0, log, 4)
                sent = [call.args[0] for call in remote.action.call_args_list]
                self.assertEqual(sent, [turn, walk] if reached else [turn])
                records = [json.loads(line) for line in log.read_text().splitlines()]
                self.assertEqual(records[0]['status'], 'completed' if reached else 'heading_not_reached')
                self.assertEqual(bool(decision.get('remaining_actions_skipped')), not reached)

    def test_bounded_hint_timeout_and_default(self):
        remote = Remote('host', 'container', '/run/tools/rpcs3ctl.py', ':99')
        with patch('rpcs3_visual_drive.subprocess.run') as run:
            remote.command(['python3', '-c', 'pass'], capture_output=True, timeout=20)
            self.assertEqual(run.call_args.kwargs['timeout'], 20)
            self.assertTrue(run.call_args.kwargs['check'])
            remote.command(['true'])
            self.assertEqual(run.call_args.kwargs['timeout'], 45)

    def test_concurrent_screenshots_keep_each_observation(self):
        remote = Remote('host', 'container', '/run/tools/rpcs3ctl.py', ':99')
        captures = {}
        ready = threading.Barrier(2)

        def capture(_command, path, _mode):
            captures[path] = threading.current_thread().name.encode()
            ready.wait(timeout=5)

        def command(args, **kwargs):
            if args[0] == 'cat':
                kwargs['stdout'].write(captures[args[1]])
            elif args[0] == 'rm':
                captures.pop(args[-1], None)
            else:
                self.fail(f'unexpected command: {args}')

        def observe(path):
            expected = threading.current_thread().name.encode()
            remote.shot(path)
            return path.read_bytes(), expected

        with tempfile.TemporaryDirectory() as folder:
            with patch.object(remote, 'ctl', side_effect=capture), \
                    patch.object(remote, 'command', side_effect=command), \
                    ThreadPoolExecutor(max_workers=2) as pool:
                results = list(pool.map(observe, [Path(folder)/'driver.png',
                                                 Path(folder)/'supervisor.png']))
        for actual, expected in results:
            self.assertEqual(actual, expected)
        self.assertEqual(captures, {})


if __name__ == '__main__':
    unittest.main()
