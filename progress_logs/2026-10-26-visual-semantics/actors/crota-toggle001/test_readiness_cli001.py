import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

import compare_when_ready001 as wrapper


class ReadinessCLICases(unittest.TestCase):
    def replay(self, failed_readiness=False):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        root = Path(directory.name)
        (root / "evidence").mkdir()
        proof = root / "proof.json"
        proof.write_text(json.dumps(dict(pid=123, start_ticks=456, guardian=789, client_container="owned")))
        (root / "runtime-environment001.json").write_text(json.dumps(dict(DISPLAY=":99", XDG_CONFIG_HOME="/run/client")))
        calls = []

        def run(command, **kwargs):
            calls.append(command)
            if command[:2] == ["docker", "exec"]:
                self.assertIn("DISPLAY=:99", command)
                self.assertIn("XDG_CONFIG_HOME=/run/client", command)
                if "/run/local-tools/read_crota_toggle002.py" in command:
                    output = root / command[-1].removeprefix("/run/")
                    native = json.loads(Path(__file__).with_name("fixtures").joinpath("native-qualified007.json").read_text())
                    output.write_text(json.dumps(native) + "\n")
                elif failed_readiness:
                    return subprocess.CompletedProcess(command, 1, "", "lane timeout")
            return subprocess.CompletedProcess(command, 0, "", "")

        arguments = ["wrapper", "--root", str(root), "--proof", str(proof), "--run-id", "fresh"]
        with patch.object(sys, "argv", arguments), patch.object(wrapper.subprocess, "run", run):
            if failed_readiness:
                with self.assertRaises(subprocess.CalledProcessError):
                    wrapper.main()
            else:
                with self.assertRaises(SystemExit) as stopped:
                    wrapper.main()
                self.assertEqual(stopped.exception.code, 0)
        return calls

    def test_fresh_source_then_readiness_then_comparison(self):
        calls = self.replay()
        self.assertIn("/run/local-tools/read_crota_toggle002.py", calls[0])
        self.assertIn("/run/local-tools/wait_firing_readiness001.py", calls[1])
        self.assertTrue(calls[2][1].endswith("run_toggle014.py"))
        self.assertEqual(calls[2][-2:], ["--run-id", "fresh"])

    def test_readiness_failure_cannot_start_comparison(self):
        self.assertEqual(len(self.replay(failed_readiness=True)), 2)


if __name__ == "__main__":
    unittest.main()
