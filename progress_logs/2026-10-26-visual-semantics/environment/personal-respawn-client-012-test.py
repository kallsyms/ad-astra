#!/usr/bin/env python3
"""Rehearse cold012's observation branches; no emulator/controller access."""

import importlib.util
import json
from pathlib import Path
import sys
import tempfile
import types
import unittest
from unittest.mock import patch

sys.modules["rpcs3ctl"] = types.SimpleNamespace(PineClient=object)
path = Path(__file__).with_name("personal-respawn-client-012.py")
spec = importlib.util.spec_from_file_location("respawn_client", path)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class Process:
    def wait(self, timeout):
        return 0


class Counter:
    def __init__(self):
        self.samples = 0

    def stable_subject(self, client, binding):
        assert binding == {"owner": 7}

    def sample(self, client, binding):
        self.stable_subject(client, binding)
        ticks = [0, 89, 43, 0, 0, 0, 0][min(self.samples, 6)]
        self.samples += 1
        return {"start_unix": 1.0, "end_unix": 1.1,
                "player_words": {"30": ticks, "644": 0 if self.samples == 1 else 0xFFFFFFFF},
                "camera": {"camera_mode": 4 if self.samples == 1 else 1}, "clock": {"hz": 30}}


class Effective:
    def __init__(self, wrong=False):
        self.wrong = wrong

    def snapshot(self, client, binding, verify, expected):
        verify(client, binding)
        assert expected == 3
        return {"siblings_sha256": "wrong" if self.wrong else "held"}


class Mirror:
    def snapshot(self, client, binding, verify, expected):
        verify(client, binding)
        return {"siblings_sha256": "mirror-held", "variable_state_hash": 7}


class Rehearsal(unittest.TestCase):
    def run_case(self, wrong=False):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            module.ROOT = root
            args = types.SimpleNamespace(output=root / "samples.jsonl", screens=root / "screens",
                                         expected=3, seconds=210, siblings_sha="held",
                                         mirror_siblings_sha="mirror-held", variable_hash=7)
            clock = [0]

            def monotonic():
                clock[0] += 1
                return clock[0]

            calls = []

            def popen(argv, **kwargs):
                calls.append(argv)
                return Process()

            with patch.object(module.time, "sleep", lambda _: None), \
                    patch.object(module.time, "monotonic", monotonic), \
                    patch.object(module.subprocess, "Popen", popen):
                if wrong:
                    with self.assertRaisesRegex(RuntimeError, "another effective"):
                        module.observe(object(), Counter(), Effective(True), Mirror(), {"owner": 7}, args)
                else:
                    module.observe(object(), Counter(), Effective(), Mirror(), {"owner": 7}, args)
            rows = [json.loads(line) for line in args.output.read_text().splitlines()]
            receipts = json.loads((args.screens / "capture-receipts.json").read_text())
            return rows, receipts, calls

    def test_positive_capture_and_ready_stop(self):
        rows, receipts, calls = self.run_case()
        self.assertGreater(len(rows), 4)
        self.assertEqual([receipt["name"] for receipt in receipts],
                         ["first-dead-camera", "later-countdown", "ready"])
        self.assertEqual(len(calls), 3)
        for argv in calls:
            self.assertEqual(argv[2], "screenshot")
            self.assertEqual(argv[-1], "--full-screen")

    def test_map_drift_stops_before_capture(self):
        rows, receipts, calls = self.run_case(True)
        self.assertEqual(rows[-1]["exception_type"], "RuntimeError")
        self.assertEqual(receipts, [])
        self.assertEqual(calls, [])


if __name__ == "__main__":
    unittest.main()
