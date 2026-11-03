"""Retained577e controls plus moving command clocks and adjacent identity fences."""
from unittest.mock import patch

import read_performance577f as reader
import run577f as caller
import test_coherence577e as prior


class RetainedReaderControls(prior.RetainedReaderControls):
    def setUp(self):
        replacement = patch.object(prior, "reader", reader)
        replacement.start()
        self.addCleanup(replacement.stop)
        super().setUp()


class RetainedCallerControls(prior.RetainedCallerControls):
    def setUp(self):
        replacement = patch.object(prior, "caller", caller)
        replacement.start()
        self.addCleanup(replacement.stop)
        super().setUp()


class CoherenceControls(prior.CoherenceControls):
    def setUp(self):
        for name, value in (("reader", reader), ("caller", caller)):
            replacement = patch.object(prior, name, value)
            replacement.start()
            self.addCleanup(replacement.stop)

    def test_changing_command_clocks_qualify_with_exact_raw_diagnostics(self):
        address = 0x61001000 + 0x180 + 0x820

        def clocks(client, at, kind, current, count):
            if kind == "read32" and current in (address + 4, address + 8):
                client.put(current, client.memory[current] + 1)

        code, value = self.run_reader(clocks)
        self.assertEqual(code, 0, value.get("error"))
        self.assertTrue(value["qualified"])
        self.assertEqual(value["recipient"]["command_identity"],
                         [0x013E7478, 0x12340004, 0x00A20008, 0])
        records = [x for x in value["reads"] if x.get("kind") == "command_clock_diagnostic"]
        self.assertEqual(len(records), 2)
        self.assertTrue(all(x["before"] != x["after"] and not x["identity_guard"] for x in records))

    def test_adjacent_full_actor_change_stays_terminal(self):
        address = 0x61001000 + 0x180 + 0x820

        def actor(client, at, kind, current, count):
            if kind == "read32" and current == address + 8 and count == 2:
                client.put(address + 0xC, 0x12340005)

        code, value = self.run_reader(actor)
        self.assertEqual(code, 1)
        self.assertIn("actor", value["error"])
        self.assertFalse(value.get("retryable_read_coherence", False))

    def test_adjacent_payload_offset_change_stays_terminal(self):
        address = 0x61001000 + 0x180 + 0x820

        def payload(client, at, kind, current, count):
            if kind == "read32" and current == address + 8 and count == 2:
                client.put(address + 0x14, 4)

        code, value = self.run_reader(payload)
        self.assertEqual(code, 1)
        self.assertFalse(value.get("retryable_read_coherence", False))


if __name__ == "__main__":
    import unittest
    unittest.main()
