#!/usr/bin/env python3
"""Exercise actual block order/receipt parser with retained real Go results.

Only native observations/frame callbacks are synthetic. No PINE connection,
server, controller, image, or gameplay claim is made by this rehearsal.
"""
import copy
import hashlib
import importlib.util
import io
import json
from pathlib import Path
import tempfile
import threading
import time
import unittest

HERE = Path(__file__).parent
spec = importlib.util.spec_from_file_location("block", HERE / "object-timer-block009.py")
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
fixture = json.loads((HERE / "object-timer-actual-writer-envelopes009.json").read_text())
RESULTS = {r["case_id"].removeprefix(m.PREFIX): r["result"] for r in fixture["envelopes"]}


class Rehearsal:
    def __init__(self, failure=None):
        self.calls, self.failure, self.tick = [], failure, 1000

    def send(self, action, session):
        self.calls.append(("send", action))
        m.request_for(action, session)
        if action == self.failure:
            raise RuntimeError("synthetic publication uncertainty")
        if action in RESULTS:
            return copy.deepcopy(RESULTS[action])
        # Real source context from actual U, disclosed read-only setup seam.
        result = copy.deepcopy(RESULTS["setup_u"])
        for key in ("requested", "committed", "qualification_only", "sensor_sequence_after"):
            result.pop(key, None)
        return result

    def observe(self, stage):
        self.tick += 1
        return dict(clock=dict(address=100, hz=30, tick=self.tick),
                    timer=dict(fraction=int(stage == "b")), synthetic_native=True)

    def prepare(self, u):
        self.calls.append(("prepare", u["committed"]["arguments"][0]["timer"]["Timer"]["Rate"]))
        return self.observe("u")

    def start_bound(self):
        self.calls.append(("bound", 120))

    def wait_native(self, stage, first, seconds):
        self.calls.append(("wait_native", stage, seconds))
        self.tick += seconds * 30
        return self.observe(stage)

    def wait_fraction(self, stage, expected):
        self.calls.append(("fraction", stage, expected))
        return self.observe(stage)

    def frame(self, label):
        self.calls.append(("frame", label))


class BlockTest(unittest.TestCase):
    def test_actual_go_envelope_order_and_native_wait_contract(self):
        io = Rehearsal()
        result = m.execute(io)
        self.assertEqual([c[1] for c in io.calls if c[0] == "send"],
                         ["inspect", "capture_original", "setup_u", "prepare_a", "b", "a2", "cleanup"])
        self.assertEqual([c for c in io.calls if c[0] == "wait_native"],
                         [("wait_native", "u", 11), ("wait_native", "a", 1),
                          ("wait_native", "b", 1), ("wait_native", "a2", 7)])
        self.assertEqual([c for c in io.calls if c[0] == "fraction"],
                         [("fraction", "u", 0), ("fraction", "a", 0), ("fraction", "b", 1), ("fraction", "a2", 0)])
        self.assertEqual(result["cleanup"]["committed"]["generation"], 9)
        self.assertTrue(result["no_kind20_only_pixel_claim"])

    def test_uncertain_write_never_compensates_or_continues(self):
        for failed in ("setup_u", "prepare_a", "b", "a2"):
            with self.subTest(failed=failed):
                io = Rehearsal(failed)
                with self.assertRaises(RuntimeError):
                    m.execute(io)
                sent = [c[1] for c in io.calls if c[0] == "send"]
                self.assertEqual(sent[-1], failed)
                self.assertNotIn("cleanup", sent)

    def test_receipt_scope_and_whole_state_refusals(self):
        good = dict(status="written", result=copy.deepcopy(RESULTS["b"]), request_sha256="q",
                    binary_sha256="b", source_digest=m.HELPER_SHA)
        self.assertEqual(m.acknowledged(good, "b", "q", "b"), RESULTS["b"])
        for key, value in (("request_sha256", "foreign"), ("binary_sha256", "foreign"),
                           ("source_digest", "foreign"), ("status", "publication_error_state_may_be_uncertain")):
            bad = copy.deepcopy(good)
            bad[key] = value
            with self.subTest(key=key), self.assertRaises(RuntimeError):
                m.acknowledged(bad, "b", "q", "b")
        for part in ("committed", "character", "current", "ordinary_oversoul_deadline"):
            bad = copy.deepcopy(good)
            bad["result"][part] = None
            with self.subTest(part=part), self.assertRaises((RuntimeError, AttributeError)):
                m.acknowledged(bad, "b", "q", "b")

    def test_main_used_file_send_with_actual_go_result(self):
        for corrupt in (False, True):
            with self.subTest(corrupt=corrupt), tempfile.TemporaryDirectory() as temp:
                root = Path(temp)
                live = m.Live.__new__(m.Live)
                live.root, live.binary_sha = root, "b" * 64
                live.journal, live.requests = root / "journal", root / "requests"
                live.requests.mkdir()
                live.command_journal = io.StringIO()
                live.prefix = b""
                live.used, live.failed, live.deadline = set(), False, None
                original = m.REQUEST
                m.REQUEST = root / "request.json"
                errors = []
                def writer():
                    try:
                        deadline = time.monotonic() + 2
                        while not m.REQUEST.exists() and time.monotonic() < deadline:
                            time.sleep(.005)
                        blob = m.REQUEST.read_bytes()
                        request = json.loads(blob)
                        row = dict(case_id=request["case_id"], status="written", result=RESULTS["b"],
                                   request_sha256=hashlib.sha256(blob).hexdigest(),
                                   binary_sha256=("foreign" if corrupt else live.binary_sha), source_digest=m.HELPER_SHA)
                        live.journal.write_text(json.dumps(row) + "\n")
                    except Exception as error:
                        errors.append(error)
                thread = threading.Thread(target=writer)
                thread.start()
                try:
                    if corrupt:
                        with self.assertRaises(RuntimeError): live.send("b", "timer-primary")
                        self.assertTrue(live.failed)
                        with self.assertRaises(RuntimeError): live.send("a2", "timer-primary")
                    else:
                        self.assertEqual(live.send("b", "timer-primary"), RESULTS["b"])
                        self.assertTrue((live.requests / "b.receipt.json").is_file())
                    with self.assertRaises(RuntimeError): live.send("b", "timer-primary")
                finally:
                    thread.join()
                    m.REQUEST = original
                self.assertEqual(errors, [])


if __name__ == "__main__":
    unittest.main(verbosity=2)
