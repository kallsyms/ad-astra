"""Focused real-envelope caller checks; native reads and screenshots are fixtures."""
import hashlib
import importlib.util
import io
import json
from pathlib import Path
import subprocess
import tempfile
import threading
import time
from types import SimpleNamespace
import unittest
from unittest.mock import patch


HERE = Path(__file__).parent
spec = importlib.util.spec_from_file_location("timer_block010", HERE / "object-timer-block010.py")
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
fixture = json.loads((HERE / "object-timer-actual-writer-envelopes009.json").read_text())
RESULTS = {row["case_id"].removeprefix(m.PREFIX): row["result"] for row in fixture["envelopes"]}


class Pending(RuntimeError):
    def __init__(self, message, partial=None):
        super().__init__(message)
        self.partial, self.cause_type = partial, "TimerAuthorityPending"


class CallerCleanupTests(unittest.TestCase):
    def test_direct_and_nested_pending_raw_records_serialize_without_losing_bytes(self):
        spec = importlib.util.spec_from_file_location("timer_reader010_test", HERE / "object-timer-reader010.py")
        reader = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(reader)

        def direct(*, raw):
            raw["core_words"] = [0, 300, 0, 300, 7, 0]
            raise reader.TimerAuthorityPending("qualified pending", raw, "TimerAuthorityPending")

        def nested(*, raw):
            raw["outer"] = "retained"
            return reader.retained_call(direct)

        for function in (direct, nested):
            with self.subTest(function=function.__name__):
                with self.assertRaises(reader.TimerAuthorityPending) as raised:
                    reader.retained_call(function)
                saved = json.loads(json.dumps(raised.exception.partial))
                direct_raw = saved if function is direct else saved["nested_refusal"]["partial"]
                self.assertEqual(direct_raw["core_words"], [0, 300, 0, 300, 7, 0])

    def live(self, root):
        live = m.Live.__new__(m.Live)
        live.root, live.binary_sha = root, "b" * 64
        live.journal, live.requests = root / "receipts.jsonl", root / "requests"
        live.requests.mkdir()
        live.command_journal, live.observations = io.StringIO(), io.StringIO()
        live.prefix = b""
        live.used, live.failed = set(), False
        live.deadline = time.monotonic() + 120
        live.binding, live.last_acknowledged_stage = {"session_id": "timer-primary"}, None
        live.reader = SimpleNamespace(TimerAuthorityPending=Pending, ObservationRefused=Pending)
        live.last_native_authority = None
        return live

    def reply(self, live, actions, status="written"):
        errors, captured = [], []

        def writer():
            try:
                for action in actions:
                    deadline = time.monotonic() + 2
                    while time.monotonic() < deadline:
                        if m.REQUEST.exists():
                            blob = m.REQUEST.read_bytes()
                            request = json.loads(blob)
                            if request["action"] == action:
                                break
                        time.sleep(.002)
                    else:
                        raise RuntimeError("expected private action did not arrive: " + action)
                    captured.append(request)
                    # Exercise receipt lag after the actual request publication.
                    time.sleep(.03)
                    row = dict(case_id=request["case_id"], status=status, result=RESULTS[action],
                               request_sha256=hashlib.sha256(blob).hexdigest(),
                               binary_sha256=live.binary_sha, source_digest=m.HELPER_SHA)
                    with live.journal.open("a") as output:
                        output.write(json.dumps(row) + "\n")
            except Exception as error:
                errors.append(error)

        thread = threading.Thread(target=writer)
        thread.start()
        return thread, errors, captured

    def test_acknowledged_b_then_screenshot_failure_cleans_once_after_pending_guard(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            live = self.live(root)
            live.observe = lambda stage: (_ for _ in ()).throw(Pending("final guards passed; apply pending"))
            with patch.object(m, "REQUEST", root / "request.json"):
                thread, errors, captured = self.reply(live, ["b", "cleanup"])

                def actual_actions(io):
                    io.send("b", "timer-primary")
                    io.frame("B-authored-expiry-response")

                try:
                    with patch.object(m, "execute_block", actual_actions), \
                            patch.object(m.subprocess, "run", return_value=subprocess.CompletedProcess([], 1, b"", b"capture refused")):
                        with self.assertRaises(m.KnownReadOnlyFailure) as raised:
                            m.execute(live)
                    self.assertEqual(raised.exception.known_failure_cleanup["cleanup"]["committed"]["generation"], 9)
                    self.assertEqual([row["action"] for row in captured], ["b", "cleanup"])
                    self.assertTrue((root / "known-failure-cleanup.json").is_file())
                finally:
                    thread.join()
                self.assertEqual(errors, [])

    def test_uncertain_b_never_cleans_or_republishes(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            live = self.live(root)
            with patch.object(m, "REQUEST", root / "request.json"):
                thread, errors, captured = self.reply(live, ["b"], "publication_error_state_may_be_uncertain")
                try:
                    with patch.object(m, "execute_block", lambda io: io.send("b", "timer-primary")):
                        with self.assertRaises(RuntimeError):
                            m.execute(live)
                    self.assertTrue(live.failed)
                    self.assertEqual(live.used, {"b"})
                    self.assertEqual([row["action"] for row in captured], ["b"])
                    self.assertFalse((root / "known-failure-cleanup.json").exists())
                finally:
                    thread.join()
                self.assertEqual(errors, [])

    def test_failed_fresh_owner_guard_blocks_cleanup(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            live = self.live(root)
            live.last_acknowledged_stage = "b"
            live.observe = lambda stage: (_ for _ in ()).throw(RuntimeError("owner changed"))
            with self.assertRaisesRegex(RuntimeError, "owner changed"):
                live.cleanup_after_known_failure()
            self.assertNotIn("cleanup", live.used)

    def test_only_retained_native_authority_is_a_pending_predecessor(self):
        with tempfile.TemporaryDirectory() as temporary:
            live = self.live(Path(temporary))
            timer = dict(enabled=0, running=1, unknown20=0, core_words=[0, 300, 300, 0, 0, 0])
            live.last_native_authority = m.timer_authority(timer)

            def pending():
                raise Pending("all source guards passed", {"timer": timer})

            with self.assertRaises(Pending):
                live.read(pending)
            self.assertFalse(live.failed)
            timer = dict(timer, core_words=[0, 300, 123, 177, 0, 0])
            with self.assertRaisesRegex(RuntimeError, "not the retained qualified predecessor"):
                live.read(pending)
            self.assertTrue(live.failed)
            self.assertNotIn("cleanup", live.used)

    def test_request_validity_and_frame_timeout_use_original_remaining_bound(self):
        with tempfile.TemporaryDirectory() as temporary:
            root = Path(temporary)
            live = self.live(root)
            live.deadline = 100.75
            fixed_time = SimpleNamespace(time=lambda: 1000, monotonic=lambda: 100, sleep=time.sleep)
            with patch.object(m, "REQUEST", root / "request.json"), patch.object(m, "time", fixed_time):
                thread, errors, captured = self.reply(live, ["b"])
                try:
                    live.send("b", "timer-primary")
                    self.assertEqual(captured[0]["deadline_unix_milli"], 1000750)
                finally:
                    thread.join()
                self.assertEqual(errors, [])
                timeouts = []

                def timeout(command, **kwargs):
                    timeouts.append(kwargs["timeout"])
                    raise subprocess.TimeoutExpired(command, kwargs["timeout"])

                with patch.object(m.subprocess, "run", side_effect=timeout):
                    with self.assertRaises(m.KnownReadOnlyFailure):
                        live.frame("bounded-frame")
                self.assertEqual(timeouts, [.75])


if __name__ == "__main__":
    unittest.main(verbosity=2)
