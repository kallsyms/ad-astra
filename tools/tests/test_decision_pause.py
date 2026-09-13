import json
from pathlib import Path
import subprocess
import sys
import tempfile
import time
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from rpcs3_decision_pause import thinking_pause


class FakeRemote:
    def __init__(self, fail_pause=False):
        self.calls = []
        self.fail_pause = fail_pause

    def ctl(self, command):
        self.calls.append(command)
        if self.fail_pause and command == "pause":
            raise RuntimeError("pause verification failed")
        return subprocess.CompletedProcess([], 0, json.dumps({"status": command}).encode())


class DecisionPauseTests(unittest.TestCase):
    def test_resumes_after_model_failure(self):
        remote = FakeRemote()
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / "pauses.jsonl"
            with self.assertRaisesRegex(ValueError, "model failed"):
                with thinking_pause(remote, path, True):
                    raise ValueError("model failed")
            self.assertEqual(remote.calls, ["pause", "resume"])
            self.assertEqual([json.loads(x)["command"] for x in path.read_text().splitlines()], remote.calls)

    def test_periodic_network_pumps_and_final_resume(self):
        remote = FakeRemote()
        with tempfile.TemporaryDirectory() as folder:
            with thinking_pause(remote, Path(folder) / "pauses.jsonl", True, .01, .005):
                time.sleep(.055)
        self.assertGreaterEqual(remote.calls.count("resume"), 2)
        self.assertEqual(remote.calls[0], "pause")
        self.assertEqual(remote.calls[-1], "resume")

    def test_failed_pause_still_attempts_resume(self):
        remote = FakeRemote(True)
        with tempfile.TemporaryDirectory() as folder:
            with self.assertRaisesRegex(RuntimeError, "verification"):
                with thinking_pause(remote, Path(folder) / "pauses.jsonl", True):
                    self.fail("model must not run after a failed pause")
        self.assertEqual(remote.calls, ["pause", "resume"])

    def test_disabled_does_not_touch_emulator_or_log(self):
        remote = FakeRemote()
        with tempfile.TemporaryDirectory() as folder:
            path = Path(folder) / "pauses.jsonl"
            with thinking_pause(remote, path):
                pass
            self.assertFalse(path.exists())
        self.assertEqual(remote.calls, [])


if __name__ == "__main__":
    unittest.main()
