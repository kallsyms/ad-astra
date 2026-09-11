from pathlib import Path
import sys
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3ctl import pid_alive


class ProcessTests(unittest.TestCase):
    def test_linux_zombie_is_not_a_live_emulator(self):
        with (
            patch("rpcs3ctl.sys.platform", "linux"),
            patch("rpcs3ctl.os.kill"),
            patch("rpcs3ctl.Path.read_text") as read,
        ):
            read.return_value = "6405 (rpcs3) Z 1 0 0"
            self.assertFalse(pid_alive(6405))
            read.return_value = "6405 (rpcs3) S 1 0 0"
            self.assertTrue(pid_alive(6405))
            read.side_effect = FileNotFoundError
            self.assertFalse(pid_alive(6405))
