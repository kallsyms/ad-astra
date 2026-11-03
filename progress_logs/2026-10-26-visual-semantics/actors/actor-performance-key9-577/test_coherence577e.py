"""Target allocation bitmap, complete reader CLI, and one-publication controls."""
import contextlib
import io
import json
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

import read_performance577e as reader
import run577e as caller
import test_reader577 as prior_reader
import test_caller577 as prior_caller


class RetainedReaderControls(prior_reader.Controls):
    def setUp(self):
        replacement = patch.object(prior_reader, "reader", reader)
        replacement.start()
        self.addCleanup(replacement.stop)


class RetainedCallerControls(prior_caller.WindowControls):
    def setUp(self):
        replacement = patch.object(prior_caller, "run577", caller)
        replacement.start()
        self.addCleanup(replacement.stop)


class CoherenceControls(unittest.TestCase):
    def run_reader(self, mutate):
        client, binding, at = prior_reader.native_fixture("active")
        original = client.read
        counts = {}

        def read(kind, address):
            counts[(kind, address)] = counts.get((kind, address), 0) + 1
            mutate(client, at, kind, address, counts[(kind, address)])
            return original(kind, address)

        client.read = read
        with tempfile.TemporaryDirectory() as tmp, prior_reader.runtime_modules(client, at):
            root = Path(tmp)
            (root / "binding.json").write_text(json.dumps(binding))
            output = root / "sample.json"
            with contextlib.redirect_stdout(io.StringIO()):
                code = reader.main(["--binding", str(root / "binding.json"), "--source",
                                    str(prior_reader.HERE / "native_source577.json"),
                                    "--generation", "3", "--mode", "active", "--output", str(output)])
            return code, json.loads(output.read_text())

    def test_neighbor_bit_change_keeps_complete_cli_qualified_and_raw_words(self):
        def neighbor(client, at, kind, address, count):
            if kind == "read32" and address == 0x01A21138 and count == 2:
                client.put(address, client.memory[address] | 1)

        code, value = self.run_reader(neighbor)
        self.assertEqual(code, 0, value.get("error"))
        self.assertTrue(value["qualified"])
        self.assertEqual(value["current_task"], 6)
        checks = [x for x in value["reads"] if x.get("kind") == "active_bitmap_recheck"]
        self.assertTrue(any(x["before"] == 2 and x["after"] == 3 and x["mask"] == 2 for x in checks))
        self.assertEqual((value["writes"], value["controls"]), (0, 0))

    def test_target_bit_change_refuses_without_retry_permission(self):
        def target(client, at, kind, address, count):
            if kind == "read32" and address == 0x01A21138 and count == 2:
                client.put(address, 0)

        code, value = self.run_reader(target)
        self.assertEqual(code, 1)
        self.assertIn("target active bit changed", value["error"])
        self.assertFalse(value.get("retryable_read_coherence", False))
        checks = [x for x in value["reads"] if x.get("kind") == "active_bitmap_recheck"]
        self.assertEqual(checks[-1]["before"], 2)
        self.assertEqual(checks[-1]["after"], 0)

    def test_full_owner_change_remains_terminal_with_neighbor_change(self):
        def owner(client, at, kind, address, count):
            if kind == "read32" and address == 0x01A21138 and count == 2:
                client.put(address, 3)
                client.put(at["task"] + 0x1C, at["owner"] + 0x800000)

        code, value = self.run_reader(owner)
        self.assertEqual(code, 1)
        self.assertIn("owner", value["error"])
        self.assertFalse(value.get("retryable_read_coherence", False))

    def test_task_observation_miss_retains_exact_before_after(self):
        def task(client, at, kind, address, count):
            if kind == "read32" and address == at["child"] + 0x31C and count == 2:
                client.put(address, 5)

        code, value = self.run_reader(task)
        self.assertEqual(code, 1)
        self.assertTrue(value["retryable_read_coherence"])
        self.assertEqual(value["coherence_mismatch"]["expected"], [6])
        self.assertEqual(value["coherence_mismatch"]["observed"], [5])

    def test_source_word_change_stays_terminal(self):
        address = int(prior_reader.SOURCE["native_spans"][0]["start"], 16)

        def source(client, at, kind, current, count):
            if kind == "read32" and current == address and count == 2:
                client.put(address, client.memory[address] ^ 1)

        code, value = self.run_reader(source)
        self.assertEqual(code, 1)
        self.assertIn("identity/source changed", value["error"])
        self.assertFalse(value.get("retryable_read_coherence", False))

    def test_whole_read_retry_has_deadline_and_never_sends(self):
        with tempfile.TemporaryDirectory() as tmp:
            window = caller.Window(prior_caller.config(Path(tmp)))
            with patch.object(window, "sample", side_effect=[caller.ReadOnlyCoherenceMiss("recorded miss"), {"qualified": True}]) as sample, \
                    patch.object(window, "send") as send, patch.object(caller.time, "sleep"):
                self.assertTrue(window.observe("active", 3, "active")["qualified"])
                self.assertEqual(sample.call_count, 2)
                send.assert_not_called()
            with patch.object(window, "sample", side_effect=caller.ReadOnlyCoherenceMiss("persistent miss")) as sample, \
                    patch.object(window, "send") as send, \
                    patch.object(caller.time, "monotonic", side_effect=[0, 6]):
                with self.assertRaisesRegex(RuntimeError, "no field resend"):
                    window.observe("active", 3, "active")
                self.assertEqual(sample.call_count, 1)
                send.assert_not_called()
            with patch.object(window, "sample", side_effect=RuntimeError("full owner changed")) as sample:
                with self.assertRaisesRegex(RuntimeError, "full owner changed"):
                    window.observe("active", 3, "active")
                self.assertEqual(sample.call_count, 1)


if __name__ == "__main__":
    unittest.main()
