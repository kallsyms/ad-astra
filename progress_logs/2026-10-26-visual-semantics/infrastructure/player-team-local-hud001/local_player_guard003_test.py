"""Exercise the actual read-only guard with bounded P17-shaped memory models."""
import unittest

from local_player_guard003 import POOL, POOL_FIELDS, local_player_binding


class Memory:
    def __init__(self, flags=1, generation=2, expected_handle=0x01002000):
        self.values = {}
        self.pool_reads = 0
        self.change_between_reads = None
        self.players = 0x60100000
        self.resource = 0x607BE430
        self.player = {"resource_address": self.resource, "resource_handle": 0x18FA2007}
        self.metadata = dict(index=0, row_address=self.players, guardian=0x44000001,
                             source_handle="18fa2007", nested_handle="18fa2007",
                             nested_offset=0x180, resolved_source=self.resource + 0x180)
        self.character = "2000000021f35ec8"
        self.set32(0x01897C44, 0x01AB9D7C)
        self.set32(0x01AB9D7C, 0x013E7CF0)
        self.set32(0x013E7CF0 + 0x98, 0x01853EC8)
        self.set32(0x01853EC8, 0x002FBA10)
        self.set32(0x01B294F0, 0x60008000)
        self.set32(0x600080CC, 0x12340000)
        words = [0x60009000, self.players, 0x1B0, 20, 0x10000, 4, 7, flags]
        for offset, word in zip(POOL_FIELDS, words):
            self.set32(POOL + offset, word)
        self.set32(0x60009008, 0x6000A000)
        self.set32(0x6000A008, 0x6000B000)
        self.set32(0x6000B000, 1)
        self.generation_address = self.players + 0x10000
        self.set32(self.generation_address, generation)
        self.values[("read64", self.players + 0x18)] = int(self.character, 16)
        self.set32(self.players + 0x50, self.player["resource_handle"])
        self.set32(self.players + 0x54, self.metadata["guardian"])
        self.set32(self.resource + 0x130, expected_handle)
        self.set32(self.resource + 0x13C, self.player["resource_handle"])
        self.set32(self.resource + 0x140, 0x180)
        self.values[("read64", self.resource + 0x180)] = int(self.character, 16)

    def set32(self, address, value):
        self.values[("read32", address)] = value

    def read(self, kind, address):
        return self.values[(kind, address)]

    def read_many(self, requests):
        if requests == [("read32", POOL + offset) for offset in POOL_FIELDS]:
            self.pool_reads += 1
            if self.pool_reads == 2 and self.change_between_reads is not None:
                self.change_between_reads(self)
        return [self.read(kind, address) for kind, address in requests]

    def qualify(self):
        return local_player_binding(self, self.player, self.metadata, self.character)


class LocalPlayerGuardTests(unittest.TestCase):
    def test_actual_team_byte_alias_and_both_native_datum_formats(self):
        cases = [(1, 2, 0x01002000), (0x40000005, 3, 0x9800A000)]
        for flags, generation, expected in cases:
            with self.subTest(flags=flags):
                result = Memory(flags, generation, expected).qualify()
                self.assertEqual(result["full_player_handle"], expected)
                self.assertEqual(result["authority_Team_address"], 0x607BE5B9)
                self.assertEqual(result["getter_Team_address"], 0x607BE5B9)

    def test_wrong_player_generation_or_provider_refuses(self):
        edits = {
            "stale full player handle": lambda m: m.set32(m.resource + 0x130, 0x00802000),
            "different selected player": lambda m: m.set32(0x600080CC, 1),
            "inactive selected player": lambda m: m.set32(0x6000B000, 0),
            "different F12 source": lambda m: m.set32(m.players + 0x50, 0x18FA2008),
            "different nested provider": lambda m: m.set32(m.resource + 0x13C, 0x18FA2008),
            "different provider offset": lambda m: m.set32(m.resource + 0x140, 0x184),
            "different Team byte address": lambda m: m.metadata.update(resolved_source=m.resource + 0x184),
        }
        for name, edit in edits.items():
            with self.subTest(name=name):
                memory = Memory()
                edit(memory)
                with self.assertRaises(RuntimeError):
                    memory.qualify()

    def test_mid_read_generation_active_mask_and_handle_changes_refuse(self):
        edits = {
            "generation word": lambda m: m.set32(m.generation_address, 3),
            "active mask": lambda m: m.set32(0x6000B000, 0),
            "full F12 player handle": lambda m: m.set32(m.resource + 0x130, 0x01802000),
            "pool data pointer": lambda m: m.set32(POOL + 8, m.players + 0x1B0),
            "local input selection": lambda m: m.set32(0x600080CC, 1),
        }
        for name, edit in edits.items():
            with self.subTest(name=name):
                memory = Memory()
                memory.change_between_reads = edit
                with self.assertRaises(RuntimeError):
                    memory.qualify()


if __name__ == "__main__":
    unittest.main()
