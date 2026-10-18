from pathlib import Path
import struct
import sys
import unittest
from unittest.mock import Mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_respawn_state as probe


class ReadOnlyClient:
    def __init__(self):
        self.root, self.controller = 0x30030000, 0x30020000
        self.values = {**probe.OPCODE_GUARDS, probe.STATUS_ROOT: self.root,
                       0x01ABC89C: self.controller, self.controller + 0x118: 36,
                       0x01897C48: 0x30010000, 0x3001033C: 0,
                       self.root + 0xB41: 1, self.root + 0xB44: 0,
                       self.root + 0xC10: 1, self.root + 0xC11: 1}
        for offset, value in ((0xC14, 2.5), (0xC18, 4.0)):
            self.values[self.root + offset] = struct.unpack(">I", struct.pack(">f", value))[0]

    def status(self):
        return {"status": "running"}

    def query_string(self, name):
        return {"uuid": probe.UUID, "id": "NPUB31202", "game-version": "01.24"}[name]

    def read(self, operation, address):
        return self.values[address]

    def read_many(self, operations):
        return [self.read(operation, address) for operation, address in operations]


class RespawnStateTests(unittest.TestCase):
    def setUp(self):
        self.client = ReadOnlyClient()
        self.mapping = Mock()
        self.identity = lambda: (12, 34)

    def inspect(self):
        return probe.inspect(self.client, self.identity, self.mapping)

    def test_native_flags_and_big_endian_timer_are_independent(self):
        state = self.inspect()
        self.assertTrue(state["restricted"])
        self.assertFalse(state["outside_map_status"])
        self.assertTrue(state["timer_boolean0"])
        self.assertEqual((state["timer_remaining"], state["timer_total"]), (2.5, 4.0))
        self.client.values[self.client.root + 0xC10] = 0
        state = self.inspect()
        self.assertFalse(state["timer_boolean0"])
        self.assertTrue(state["timer_running"])
        self.client.values[self.client.root + 0xB41] = 0
        self.client.values[self.client.root + 0xB44] = 1
        self.client.values[self.client.root + 0xC11] = 0
        state = self.inspect()
        self.assertFalse(state["restricted"])
        self.assertTrue(state["outside_map_status"])
        self.assertFalse(state["timer_running"])
        self.assertEqual((state["memory_writes"], state["inputs_sent"]), (0, 0))

    def test_cold_invalid_pointer_and_wrong_stage_fail_before_status_read(self):
        for address, value in ((probe.STATUS_ROOT, 0), (probe.STATUS_ROOT, 0x30030001),
                               (self.client.controller + 0x118, 27)):
            with self.subTest(address=address, value=value):
                original = self.client.values[address]
                self.client.values[address] = value
                with self.assertRaises(RuntimeError):
                    self.inspect()
                self.client.values[address] = original

    def test_build_mismatch_and_invalid_bool_fail(self):
        for address, value in ((0x00C07CE0, 0), (self.client.root + 0xB41, 2),
                               (self.client.root + 0xC14, 0x7FC00000)):
            original = self.client.values[address]
            self.client.values[address] = value
            with self.assertRaises(RuntimeError):
                self.inspect()
            self.client.values[address] = original

    def test_mapping_failure_is_not_bypassed(self):
        self.mapping.side_effect = RuntimeError("PINE/host mapping mismatch")
        with self.assertRaisesRegex(RuntimeError, "mapping mismatch"):
            self.inspect()

    def test_another_selected_user_cannot_be_attributed_the_local_zero_cache(self):
        self.client.values[0x3001033C] = 1
        with self.assertRaisesRegex(RuntimeError, "user zero"):
            self.inspect()

    def test_process_or_root_replacement_during_read_refuses_sample(self):
        identities = iter([(12, 34), (12, 35)])
        with self.assertRaisesRegex(RuntimeError, "changed during sample"):
            probe.inspect(self.client, lambda: next(identities), self.mapping)
        original_read = self.client.read
        count = 0

        def replace_root(operation, address):
            nonlocal count
            if address == probe.STATUS_ROOT:
                count += 1
                if count == 2:
                    return self.client.root + 0x10000
            return original_read(operation, address)

        self.client.read = replace_root
        with self.assertRaisesRegex(RuntimeError, "changed during sample"):
            self.inspect()


if __name__ == "__main__":
    unittest.main()
