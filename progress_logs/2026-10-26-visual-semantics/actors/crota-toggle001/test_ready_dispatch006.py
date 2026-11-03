"""Run prequalification/readiness/real caller orchestration without guest I/O."""
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

import compare_when_ready006 as dispatch
import run_toggle019 as caller
from test_cli019 import Replay


class DispatchReplay(Replay):
    def run(self, command, **kwargs):
        if "/run/local-tools/wait_firing_readiness002.py" in command:
            arguments = self.guest_arguments(command)
            self.advance(36)
            destination = self.guest_path(arguments[arguments.index("--output") + 1])
            ready = dict(status="ready", time=self.now, pools=self.row(1)["pools"])
            destination.write_text(json.dumps(ready) + "\n")
            status = 1 if self.mode == "readiness_failure" else 0
            return subprocess.CompletedProcess(command, status, "", "")
        return super().run(command, **kwargs)


class DispatchCases(unittest.TestCase):
    def replay(self, mode):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        root = Path(directory.name)
        replay = DispatchReplay(root, mode)
        proof_path = root / "proof.json"
        proof = json.loads(proof_path.read_text())
        proof["client_container"] = "owned-client"
        proof_path.write_text(json.dumps(proof))
        qualification = root / "evidence/approved-sensitive008/qualification.json"
        qualification.parent.mkdir(parents=True)
        qualification.write_bytes((root / "qualification.json").read_bytes())
        arguments = ["dispatch", "--root", str(root), "--proof", str(proof_path), "--run-id", "dispatch"]
        with patch.object(sys, "argv", arguments), patch.object(caller.time, "time", lambda: replay.now), \
                patch.object(caller.time, "monotonic", lambda: replay.now), \
                patch.object(caller.time, "sleep", replay.advance), \
                patch.object(caller.subprocess, "Popen", replay.popen), \
                patch.object(caller.subprocess, "run", replay.run), \
                patch.object(caller.os, "replace", replay.replace):
            if mode == "readiness_failure":
                with self.assertRaises(subprocess.CalledProcessError):
                    dispatch.main()
            else:
                dispatch.main()
        return replay, root

    def test_qualification_is_before_wait_and_A_dispatch_is_immediate(self):
        replay, root = self.replay("success")
        ready = json.loads((root / "evidence/readiness-dispatch/readiness.jsonl").read_text())
        camera = root / "evidence/toggle-comparedispatch/camera-A-true.jsonl"
        first_fire = json.loads(camera.read_text())
        self.assertLess(first_fire["time"] - ready["time"], .2)
        self.assertEqual([request["action"] for request in replay.requests], ["inspect", "capture", "publish", "restore"])
        before = [json.loads(line) for line in
                  (root / "evidence/toggle-preflightdispatch/events.jsonl").read_text().splitlines()]
        completed = next(row for row in before if row["kind"] == "qualification_completed_before_readiness")
        self.assertLess(completed["unix"], ready["time"] - 35)

    def test_readiness_refusal_has_no_private_capture_or_field_request(self):
        replay, root = self.replay("readiness_failure")
        self.assertEqual(replay.requests, [])
        self.assertFalse((root / "evidence/toggle-comparedispatch").exists())


if __name__ == "__main__":
    unittest.main()
