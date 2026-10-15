import copy
import json
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_inactivity_probe as probe


class ReadOnlyClient:
    def __init__(self, ready=1):
        self.values = dict(probe.OPCODE_GUARDS)
        self.values.update({
            0x01897C48: 0x30010000, 0x01ABC89C: 0x30020000,
            0x01A1D2E4: 0x30030000, 0x01A1D670: ready,
            0x3001033C: 0, 0x30020118: 36, 0x30020120: 500,
            0x01ABF3E4: 2, 0x01ABF3EC: 1, 0x01B6AF80: 1,
            0x3003315C: 60000, 0x30033174: 900000,
            0x30033178: 600000, 0x3003317C: 300000,
            0x30033180: 1200000, 0x01A1D678: 5000,
            0x01B6B160: 1000, 0x01B6B170: 2000, 0x01B6B178: 1000,
            0x01B6B168: 0, 0x01B6B16C: 4,
        })
        for index in range(21):
            self.values[0x01B6B0A4 + index] = 0
            self.values[0x01B6B0BA + index * 2] = 0

    def status(self):
        return {"status": "running"}

    def query_string(self, name):
        return {"id": "NPUB31202", "game-version": "01.24", "uuid": probe.UUID}[name]

    def read(self, name, address):
        return self.values[address]

    def read_many(self, requests):
        return [self.read(name, address) for name, address in requests]


class InactivityProbeTests(unittest.TestCase):
    def inspect(self, client, **kwargs):
        return probe.inspect(client, lambda: (123, 456), **kwargs)

    def test_live_cached_age_and_selected_policy(self):
        sample = self.inspect(ReadOnlyClient())
        self.assertEqual(sample["inactivity_threshold_ms"], 600000)
        self.assertEqual(sample["inactivity_age_ms"], 4000)
        self.assertEqual(sample["stage_age_ms"], 4500)
        self.assertTrue(sample["age_available"])
        self.assertEqual((sample["writes"], sample["inputs_sent"]), (0, 0))

    def test_unavailable_cached_clock_requires_explicit_mode(self):
        client = ReadOnlyClient(ready=0)
        with self.assertRaisesRegex(RuntimeError, "cached native clock"):
            self.inspect(client)
        sample = self.inspect(client, input_clocks_only=True)
        self.assertFalse(sample["age_available"])
        for field in ("clock_ms", "inactivity_age_ms", "stage_age_ms",
                      "stage_threshold_passed", "inactivity_threshold_passed"):
            self.assertIsNone(sample[field])
        self.assertEqual(sample["inactivity_threshold_ms"], 600000)

    def test_input_feedback_does_not_imply_combined_refresh(self):
        first = self.inspect(ReadOnlyClient(ready=0), input_clocks_only=True)
        next_sample = copy.deepcopy(first)
        next_sample.update(digital_ms=2000, analog_ms=3000)
        feedback = probe.changes(first, next_sample)
        self.assertTrue(feedback["both_categories_observed"])
        self.assertFalse(feedback["combined_advanced"])
        next_sample["combined_ms"] = 2000
        self.assertTrue(probe.changes(first, next_sample)["combined_advanced"])

    def test_stale_category_and_regression_are_not_qualified(self):
        first = self.inspect(ReadOnlyClient())
        next_sample = copy.deepcopy(first)
        next_sample["analog_ms"] = 4000
        self.assertFalse(probe.changes(first, next_sample)["both_categories_observed"])
        next_sample["combined_ms"] = 999
        with self.assertRaisesRegex(RuntimeError, "regressed"):
            probe.changes(first, next_sample)

    def test_lifetime_change_rejects_cross_sample_comparison(self):
        first = self.inspect(ReadOnlyClient())
        next_sample = copy.deepcopy(first)
        next_sample["process"] = [123, 457]
        with self.assertRaisesRegex(RuntimeError, "lifetime"):
            probe.changes(first, next_sample)

    def test_opcode_absent_user_and_future_timestamp_guards(self):
        client = ReadOnlyClient()
        client.values[0x008B3B20] ^= 1
        with self.assertRaisesRegex(RuntimeError, "opcode"):
            self.inspect(client)
        client = ReadOnlyClient()
        client.values[0x01B6AF80] = 0
        with self.assertRaisesRegex(RuntimeError, "absent"):
            self.inspect(client)
        client = ReadOnlyClient()
        client.values[0x01B6B170] = 5001
        with self.assertRaisesRegex(RuntimeError, "signature"):
            self.inspect(client)

    def test_opcode_guards_match_independent_native_spans(self):
        fixture = json.loads((Path(__file__).resolve().parents[2]
                              / "testdata/research/rpcs3/analysis/20261009-client-inactivity"
                              / "native-input-watchdog-contract.json").read_text())
        for address, opcode in probe.OPCODE_GUARDS.items():
            matches = []
            for span in fixture["native_spans"]:
                start = int(span["address"], 16)
                raw = bytes.fromhex(span["hex"])
                if start <= address and address + 4 <= start + len(raw):
                    matches.append(raw[address - start:address - start + 4])
            self.assertEqual(matches, [opcode.to_bytes(4, "big")])


if __name__ == "__main__":
    unittest.main()
