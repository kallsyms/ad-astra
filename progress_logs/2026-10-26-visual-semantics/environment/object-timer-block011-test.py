"""Classify only the retained, explicit read-only rejection from real serve010."""
import copy
import importlib.util
import json
from pathlib import Path
import unittest

HERE = Path(__file__).parent
spec = importlib.util.spec_from_file_location("timer_block011_tested", HERE / "object-timer-block011.py")
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)
fixture = json.loads((HERE / "object-timer-actual-file-pending014.json").read_text())
receipt = [row for row in fixture["requests"][0]["receipts"] if row["status"] != "planned"][0]


class ReadOnlyRejectionTests(unittest.TestCase):
    def test_actual_serve_rejection_retains_original_receipt(self):
        with self.assertRaises(m.ReadOnlyInspectionRejected) as caught:
            m.acknowledged(receipt, "inspect", receipt["request_sha256"], receipt["binary_sha256"])
        self.assertIs(caught.exception.receipt, receipt)
        self.assertIn("explicitly rejected", str(caught.exception))

    def test_unknown_receipt_or_publishing_failure_never_gets_read_only_class(self):
        cases = [("source_digest", "0" * 64), ("binary_sha256", "0" * 64),
                 ("request_sha256", "0" * 64), ("status", "publication_error_state_may_be_uncertain"),
                 ("result", {})]
        for key, value in cases:
            row = copy.deepcopy(receipt)
            row[key] = value
            with self.subTest(key=key), self.assertRaises(RuntimeError) as caught:
                m.acknowledged(row, "inspect", receipt["request_sha256"], receipt["binary_sha256"])
            self.assertNotIsInstance(caught.exception, m.ReadOnlyInspectionRejected)
        with self.assertRaises(RuntimeError) as caught:
            m.acknowledged(receipt, "b", receipt["request_sha256"], receipt["binary_sha256"])
        self.assertNotIsInstance(caught.exception, m.ReadOnlyInspectionRejected)


if __name__ == "__main__":
    unittest.main()
