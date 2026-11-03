"""Offline negative ownership/type/readback gates for the read-only canary."""

import unittest

from read_owned_stat_source import CHARACTER, PRIMARY, sample


class Memory:
    def __init__(self):
        self.values = {}
        self.mutate_readback = False
        self.reads = {}
        self.put(0x01AD5FA4, [0x20000000])
        self.put(0x200493A8, [0, 1, 0x908, 0x808017FD])
        self.key(0x200040A0, CHARACTER)
        vector = [0xFF000000, 0] * 16
        vector[:2] = [0x0B000000, 2]
        self.put(0x20004818, vector)
        self.put(0x01B29450, [0x21000000])
        self.put(0x21000000, [0x21000100, 0x22000000, 0x2930, 1])
        self.put(0x21000100, [1])
        self.put(0x22000000, [0x12340000])
        self.key(0x22000710, 0x4000000007BAD13F)
        self.key(0x22000718, CHARACTER)
        self.key(0x22001890, PRIMARY)
        self.put(0x22001390, vector)
        self.put(0x22001B90, [0x38D1B717])

    def put(self, address, words):
        self.values.update({address + index * 4: word for index, word in enumerate(words)})

    def key(self, address, value):
        self.put(address, [value >> 32, value & 0xFFFFFFFF])

    def read_many(self, requests):
        result = []
        for operation, address in requests:
            if operation != "read32":
                raise AssertionError("canary attempted a non-read operation")
            self.reads[address] = self.reads.get(address, 0) + 1
            value = self.values[address]
            if self.mutate_readback and address == 0x22000000 and self.reads[address] > 1:
                value ^= 0x10000
            result.append(value)
        return result


class SourceGuardTests(unittest.TestCase):
    def test_exact_owned_sample_has_bound_keys_and_vectors(self):
        result = sample(Memory())
        self.assertEqual(result["player_handle"], 0x12340000)
        self.assertEqual(result["primary_runtime_key"], f"{PRIMARY:016x}")
        self.assertEqual(result["world_primary_stats"][0], {"index": 11, "value": 2})
        self.assertTrue(result["world_and_assembled_vectors_equal"])

    def test_wrong_native_schema_rejects_before_pool_read(self):
        memory = Memory()
        memory.values[0x200493B4] = 0x80801954
        with self.assertRaisesRegex(RuntimeError, "descriptor"):
            sample(memory)
        self.assertNotIn(0x01B29450, memory.reads)

    def test_wrong_primary_identity_rejects_before_rating_read(self):
        memory = Memory()
        memory.key(0x22001890, PRIMARY + 1)
        with self.assertRaisesRegex(RuntimeError, "runtime key"):
            sample(memory)
        self.assertNotIn(0x22001B90, memory.reads)

    def test_generation_change_invalidates_completed_sample(self):
        memory = Memory()
        memory.mutate_readback = True
        with self.assertRaisesRegex(RuntimeError, "readbacks|sampled value changed"):
            sample(memory)


if __name__ == "__main__":
    unittest.main()
