"""Independent native-layout fixtures for the finite Malok scalar reader."""

import copy
import unittest

from read_scalar001 import ScalarReader, ActorPending, IncoherentRead, immediate_post_write


class Memory:
    def __init__(self):
        # Explicit native words, independent of the reader's address expression.
        self.words = {0x60001000: 0x80D580D1, 0x60001004: 184,
                      0x60001008: 0x808005A8, 0x60001014: 0x602010,
                      0x6000101C: 0x770020, 0x60001020: 1,
                      0x60001024: 28, 0x60001060: 0x3F800000}

    def read(self, operation, address):
        if operation != "read32":
            raise AssertionError("reader attempted a non-read operation")
        return self.words[address]

    def read_many(self, requests):
        return [self.read(*request) for request in requests]


class ScalarTests(unittest.TestCase):
    def setUp(self):
        self.memory = Memory()
        self.state = dict(owner=0x770020, unit_handle=0x501010,
                          definition=0x80D580B7, actor_handle=0x100020,
                          generation=1, retired=False)
        self.address = 0x60001000
        self.reader = ScalarReader(self.memory, lambda _c, _h: self.address,
                                   lambda: self.state, 0x602010, 0x770020)

    def test_exact_cell_and_bracket(self):
        result = self.reader.read()
        self.assertEqual((result["scalar_address"], result["word"], result["value"]),
                         (0x60001060, 0x3F800000, 1.0))
        self.assertLessEqual(result["read_start_monotonic"], result["read_end_monotonic"])

    def test_wrong_owner_generation_retirement_and_definition(self):
        before = copy.deepcopy(self.state)
        for field, value in [("owner", 0x770021), ("generation", 2),
                             ("retired", True), ("definition", 0x80CC20BF)]:
            with self.subTest(field=field):
                self.state.clear()
                self.state.update(before)
                self.state[field] = value
                with self.assertRaises(RuntimeError):
                    self.reader.read()

    def test_component_layout_and_handle_refuse(self):
        for address, value in [(0x60001014, 0x602011), (0x6000101C, 0x770021),
                               (0x60001020, 2), (0x60001024, 32),
                               (0x60001008, 0x808005A9)]:
            with self.subTest(address=hex(address)):
                old = self.memory.words[address]
                self.memory.words[address] = value
                with self.assertRaises(RuntimeError):
                    self.reader.read()
                self.memory.words[address] = old

    def test_compaction_between_samples_allowed_but_torn_bracket_refuses(self):
        first = self.reader.read()
        self.memory.words.update({address + 0x1000: value
                                  for address, value in list(self.memory.words.items())})
        self.address = 0x60002000
        second = self.reader.read()
        self.assertEqual(first["component_handle"], second["component_handle"])
        self.assertNotEqual(first["component_address"], second["component_address"])
        locations = iter([0x60002000, 0x60001000])
        self.reader.resolve = lambda _c, _h: next(locations)
        with self.assertRaises(RuntimeError):
            self.reader.read()

    def test_pending_dispatch_is_not_a_valid_scalar_sample(self):
        self.state["update_pending"] = True
        with self.assertRaises(ActorPending):
            self.reader.read()
        self.state["update_pending"] = False
        self.assertEqual(self.reader.read()["value"], 1.0)

    def test_post_read_latency_does_not_shift_word_read_brackets(self):
        ticks = iter([1.0, 1.1, 1.2, 9.0])
        walls = iter([100.1, 100.2])
        self.reader.monotonic = lambda: next(ticks)
        self.reader.wall = lambda: next(walls)
        sample = self.reader.read()
        self.assertEqual(sample["sample_end_monotonic"], 9.0)
        self.assertEqual(sample["read_end_monotonic"], 1.2)
        immediate_post_write(sample, 100.0, 1.0)

    def test_prewrite_overlap_late_and_wrong_value_do_not_qualify(self):
        for sample in [dict(value=1., read_start_unix=99.9, read_end_unix=100.1),
                       dict(value=1., read_start_unix=100.4, read_end_unix=100.6),
                       dict(value=0., read_start_unix=100.1, read_end_unix=100.2)]:
            with self.subTest(sample=sample), self.assertRaises(RuntimeError):
                immediate_post_write(sample, 100.0, 1.0)


if __name__ == "__main__":
    unittest.main()
