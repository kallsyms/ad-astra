import argparse
import contextlib
import io
import sys
import unittest
from pathlib import Path
from unittest.mock import patch, Mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3ctl as ctl


class EmulationStateTests(unittest.TestCase):
    def invoke(self, states, windows="17\n", title="Destiny [NPUB31202]"):
        client = Mock()
        client.status.side_effect = [{"status": state} for state in states]
        client.query_string.return_value = "NPUB31202"
        with patch.object(ctl.sys, "platform", "linux"), \
             patch.dict(ctl.os.environ, DISPLAY=":99"), \
             patch.object(ctl, "read_pid", return_value=123), \
             patch.object(ctl, "PineClient", return_value=client), \
             patch.object(ctl.subprocess, "check_output", side_effect=[windows, title]) as query, \
             patch.object(ctl.subprocess, "run") as run, \
             contextlib.redirect_stdout(io.StringIO()):
            result = ctl.cmd_emulation_state(argparse.Namespace(port=28012, emulation_state="paused"))
            return result, query.call_args_list, run.call_args_list

    def test_idempotent_does_not_toggle(self):
        result, queries, commands = self.invoke(["paused"])
        self.assertEqual(result, 0)
        self.assertEqual(queries, [])
        self.assertEqual(commands, [])

    def test_targets_tracked_game_then_verifies_state(self):
        result, queries, commands = self.invoke(["running", "paused"])
        self.assertEqual(result, 0)
        self.assertIn("123", queries[0].args[0])
        self.assertEqual(len(commands), 1)
        self.assertEqual(commands[0].args[0], ["xdotool", "windowfocus", "--sync", "17",
                                             "key", "--clearmodifiers", "ctrl+p"])

    def test_rejects_unrelated_window(self):
        with self.assertRaisesRegex(RuntimeError, "found 0"):
            self.invoke(["running"], title="Unrelated desktop window")

    def test_rejects_shutdown(self):
        with self.assertRaisesRegex(RuntimeError, "not running or paused"):
            self.invoke(["shutdown"])


if __name__ == "__main__":
    unittest.main()
