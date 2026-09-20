import sys
import unittest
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


if __name__ == '__main__':
    unittest.main()
