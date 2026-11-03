import importlib.util
from pathlib import Path
import unittest

SPEC = importlib.util.spec_from_file_location("toggle_words", Path(__file__).with_name("read_toggle_words001.py"))
READER = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(READER)
ACTOR = 0x60010000


class NativeFixture:
    def __init__(self):
        self.data = {ACTOR + 0x1C: 0x12345001}
        for index, value in enumerate((0, 0, 0, 0, 0, 0, 0)):
            self.data[ACTOR + 0x1E78 + 4 * index] = value
        # Inactive nonzero tails are retained, not counted as active names.
        for index, value in enumerate((1, 0x1702F77D, 9, 8, 7, 6, 5)):
            self.data[ACTOR + 0x1E94 + 4 * index] = value
        self.data.update({ACTOR + 0x1E70: 0x00000200, ACTOR + 0x1E74: 0})

    def read(self, operation, address):
        assert operation == "read32"
        return self.data[address]

    def read_many(self, operations):
        return [self.read(operation, address) for operation, address in operations]


class ToggleWordsTests(unittest.TestCase):
    def test_big_endian_row41_and_active_count(self):
        actual = READER.sample(NativeFixture(), ACTOR)
        self.assertEqual(actual["retained_names"], [0x1702F77D])
        self.assertTrue(actual["named_input_present"])
        self.assertEqual(actual["mask_hex"], "0000020000000000")
        self.assertTrue(actual["interface_row41_selected"])
        self.assertEqual(actual["retained_raw"][2:], [9, 8, 7, 6, 5])

    def test_over_capacity_refuses(self):
        fixture = NativeFixture()
        fixture.data[ACTOR + 0x1E94] = 7
        with self.assertRaisesRegex(RuntimeError, "six-entry"):
            READER.sample(fixture, ACTOR)

    def test_changed_mask_retains_both_reads(self):
        fixture = NativeFixture()
        original = fixture.read_many
        calls = []

        def changing(operations):
            result = original(operations)
            if operations[0][1] == ACTOR + 0x1E70:
                calls.append(True)
                if len(calls) == 1:
                    fixture.data[ACTOR + 0x1E70] = 0
            return result

        fixture.read_many = changing
        with self.assertRaises(READER.ToggleReadRace) as caught:
            READER.sample(fixture, ACTOR)
        self.assertTrue(caught.exception.partial["before"]["interface_row41_selected"])
        self.assertFalse(caught.exception.partial["after"]["interface_row41_selected"])


if __name__ == "__main__":
    unittest.main()
