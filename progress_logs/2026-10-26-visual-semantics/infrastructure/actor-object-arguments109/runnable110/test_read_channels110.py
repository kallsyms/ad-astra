"""Independent source/arithmetic and meaningful read-boundary controls."""
import importlib.util
from pathlib import Path
import struct
import sys
import tempfile
import types
import unittest
from unittest.mock import patch

PATH = Path(__file__).with_name("read_channels110.py")
SPEC = importlib.util.spec_from_file_location("door", PATH)
door = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(door)


def float_word(value):
    return struct.unpack(">I", struct.pack(">f", value))[0]


class PhysicalMemory:
    address, handle, owner = 0x61001000, 0x00002011, 0x77FB804F

    def __init__(self):
        self.memory = {}
        self.channel_reads = 0
        self.header_reads = 0
        self.callback_reads = 0
        self.change = None
        prefix = [*door.PREFIX, 0, 0, self.handle, 0, self.owner]
        for index, word in enumerate(prefix):
            self.memory[self.address + index * 4] = word
        for offsets in door.CHANNELS:
            for offset, word in zip(offsets, [float_word(.5), float_word(1), 3, 0]):
                self.memory[self.address + offset] = word
        for index in range(8):
            self.memory[self.address + 0x3FC + index * 4] = 0xFFFFFFFF
        for offset in (0x144, 0x148, 0x16C, 0x170, 0x3A4, 0x3A8, 0x3CC, 0x3D0, 0x60):
            self.memory[self.address + offset] = 0xFFFFFFFF
        self.authority_address = 0x01A21138 + ((self.owner >> 3) & 0x3FC)
        self.memory[self.authority_address] = 1 << (self.owner & 31)

    def read(self, kind, address):
        if kind != "read32":
            raise AssertionError("unexpected read kind")
        return self.memory[address]

    def read_many(self, requests):
        if len(requests) == 8 and requests[0][1] == self.address + 0x144:
            self.callback_reads += 1
            if self.callback_reads == 2 and self.change == "callback":
                self.memory[self.address + 0x144] -= 1
        if len(requests) == 8 and requests[0][1] == self.address:
            self.header_reads += 1
            if self.header_reads == 2 and self.change == "owner":
                self.memory[self.address + 0x1C] += 1
        if len(requests) == 4 and requests[0][1] == self.address + 0x190:
            self.channel_reads += 1
            if self.channel_reads == 2:
                if self.change == "current":
                    self.memory[self.address + 0x190] = float_word(.6)
                elif self.change == "target":
                    self.memory[self.address + 0x198] = float_word(0)
                elif self.change == "revision":
                    self.memory[self.address + 0x3F0] += 1
        return [self.read(kind, address) for kind, address in requests]

    def resolve(self, client, handle):
        if client is not self or handle != self.handle:
            raise RuntimeError("full generation mismatch")
        return self.address

    def sample(self):
        return door.physical(self, self.handle, self.owner, self.resolve)


class DoorReadControls(unittest.TestCase):
    def test_callback_change_is_discarded(self):
        memory = PhysicalMemory()
        memory.change = "callback"
        with self.assertRaisesRegex(door.CoherenceRead, "callback"):
            memory.sample()

    def test_actual_cli_wrong_process_is_zero_pine(self):
        calls = []
        modules = {
            "rpcs3ctl": types.SimpleNamespace(PineClient=lambda *args: calls.append(args)),
            "rpcs3_assist_probe": types.SimpleNamespace(process_identity=lambda: (1, 1), player_snapshot=None, resolve_component=None),
            "rpcs3_transition_state": types.SimpleNamespace(verify_peer=None),
            "rpcs3_interaction_target": types.SimpleNamespace(read_target=None),
        }
        with tempfile.TemporaryDirectory() as tmp:
            argv = ["read_channels110.py", "prepare", "--pid", "2", "--start-ticks", "1", "--guardian", "0x47fb8000", "--binding", str(Path(tmp)/"binding.json"), "--output", str(Path(tmp)/"output.json")]
            with patch.dict(sys.modules, modules), patch.object(sys, "argv", argv):
                with self.assertRaisesRegex(RuntimeError, "before PINE"):
                    door.main()
        self.assertEqual(calls, [])

    def test_native_code_guards_match_original_elf(self):
        # Fixed canonical ELF PT_LOAD VA mapping, independent of helper mocks.
        path = Path(".d1/ps3-capture/EBOOT.1.24.ca.elf")
        data = path.read_bytes()
        phoff = struct.unpack_from(">Q", data, 32)[0]
        phsize, phcount = struct.unpack_from(">HH", data, 54)
        for address, expected in door.CODE.items():
            matches = []
            for index in range(phcount):
                offset = phoff + index * phsize
                kind, _, file_offset, virtual, _, size = struct.unpack_from(">IIQQQQ", data, offset)
                if kind == 1 and virtual <= address < virtual + size - 3:
                    matches.append(struct.unpack_from(">I", data, file_offset + address - virtual)[0])
            self.assertEqual(matches, [expected])

    def test_exact_physical_source_and_applicability(self):
        state = PhysicalMemory().sample()
        self.assertTrue(state["applicable"])
        self.assertEqual(state["channels"][2]["revision"], 3)

    def test_ordinary_current_motion_is_recorded(self):
        memory = PhysicalMemory()
        memory.change = "current"
        state = memory.sample()
        self.assertEqual(state["channels"][2]["current"], .5)
        self.assertEqual(state["channel_after_raw"][2][0], float_word(.6))

    def test_owner_change_is_fatal_not_transient(self):
        memory = PhysicalMemory()
        memory.change = "owner"
        with self.assertRaisesRegex(RuntimeError, "owner changed") as caught:
            memory.sample()
        self.assertNotIsInstance(caught.exception, door.CoherenceRead)

    def test_wrong_component_full_generation_refuses(self):
        memory = PhysicalMemory()
        memory.memory[memory.address + 0x14] += 0x2000
        with self.assertRaisesRegex(RuntimeError, "generation/owner"):
            memory.sample()

    def test_wrong_source_refuses(self):
        for offset in (0, 4, 8):
            with self.subTest(offset=offset):
                memory = PhysicalMemory()
                memory.memory[memory.address + offset] += 4
                with self.assertRaisesRegex(RuntimeError, "physical source"):
                    memory.sample()

    def test_unrelated_authority_bit_does_not_qualify(self):
        memory = PhysicalMemory()
        memory.memory[memory.authority_address] = 1 << ((memory.owner + 1) & 31)
        with self.assertRaisesRegex(RuntimeError, "authority bit is false"):
            memory.sample()

    def test_changed_input_tuple_is_discarded(self):
        for change in ("target", "revision"):
            with self.subTest(change=change):
                memory = PhysicalMemory()
                memory.change = change
                with self.assertRaises(door.CoherenceRead):
                    memory.sample()

    def test_invalid_current_is_fatal(self):
        memory = PhysicalMemory()
        memory.memory[memory.address + 0x190] = float_word(float("nan"))
        with self.assertRaisesRegex(RuntimeError, "invalid physical"):
            memory.sample()

    def test_storage_compaction_is_discarded(self):
        memory = PhysicalMemory()
        calls = 0

        def resolve(client, handle):
            nonlocal calls
            calls += 1
            return memory.address if calls == 1 else memory.address + 0x1000

        with self.assertRaises(door.CoherenceRead):
            door.physical(memory, memory.handle, memory.owner, resolve)

    def test_resource_bank_uses_signed_native_arithmetic(self):
        seen = []
        table_base = 0x40000000

        class ResourceMemory:
            def read(self, kind, address):
                mapping = {0x01896D50: 0x10000, 0x10000: table_base}
                if address in mapping:
                    return mapping[address]
                seen.append(address)
                if address == table_base + 0x661 * 64 + 0x10:
                    return 0x70000000
                if address == 0x70000000 + 16 + 8:
                    return 0
                raise AssertionError(hex(address))

            def read_many(self, requests):
                self_test.assertEqual(requests, [("read32", table_base + 0x661 * 64 + 0x30),
                                                 ("read32", table_base + 0x661 * 64 + 0x34)])
                return [16, 0xFFFFFFFF]

        self_test = self
        self.assertEqual(door.resolve_resource(ResourceMemory(), 0x80CC2001), 0x70000010)
        self.assertIn(table_base + 0x661 * 64 + 0x10, seen)


if __name__ == "__main__":
    unittest.main()
