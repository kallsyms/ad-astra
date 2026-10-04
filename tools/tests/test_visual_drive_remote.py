import sys
import tempfile
import threading
import unittest
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_visual_drive import Remote


class RemoteTimeoutTests(unittest.TestCase):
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
