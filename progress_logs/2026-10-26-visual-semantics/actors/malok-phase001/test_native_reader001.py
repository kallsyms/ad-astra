"""Synthetic word fixtures check guard behavior, not a live native ABI claim."""

import sys
from types import SimpleNamespace
import unittest
from unittest.mock import patch

from native_reader001 import SelectedController, resolve_resource


class Memory:
    def __init__(self):
        self.words = {}
        self.calls = []

    def read(self, operation, address):
        self.calls.append((operation, address))
        return self.words[operation, address]

    def read_many(self, requests):
        return [self.read(*request) for request in requests]

    def put(self, address, values):
        for i, value in enumerate(values):
            self.words["read32", address + i * 4] = value


class NativeTests(unittest.TestCase):
    def setUp(self):
        self.memory = Memory()
        m = self.memory
        m.words["read32", 0x01896D50] = 0x1000000
        m.words["read32", 0x1000000] = 0x1001000
        for table, data in [(0x1001040, 0x60000000), (0x1001080, 0x60002000)]:
            m.words["read32", table + 0x10] = data
            m.put(table + 0x30, [0x100, 0])
        m.words["read32", 0x60000508] = 0
        m.words["read32", 0x60002608] = 0x808005D9
        m.words["read16", 0x01A1DEC0] = 1
        m.put(0x01917100, [0x100, 0, 0x40])
        self.pointer = 0x01917100 + 0x100 + 0x40 + 0x30
        m.words["read32", self.pointer] = 0x60008000
        m.words["read32", 0x60008004] = 1
        m.put(0x60008008, [7, 0, 0x41A5545B])
        self.slot = 0x60008000 + 0x510 + 28 * 6
        m.put(self.slot, [0x2005, 0, 0])
        m.put(0x60000500, [0x80D576D3, 0xA64, 0x80800904])
        m.words["read32", 0x60000604] = 0x4006
        m.words["read32", 0x60000608] = 1
        m.words["read32", 0x60000674] = 0x2001
        m.words["read8", 0x6000064C] = 0
        m.words["read32", 0x60000644] = 0x40000000
        m.put(0x60002600, [0x41A5545B, 0x02000006, 0x808005D9, 0x80800868])
        m.words["read8", 0x60002615] = 0
        m.words["read8", 0x60002642] = 0
        m.put(0x01A1E168, [0x61000000, 0x28E0])
        self.actor = 0x610028E0
        m.put(self.actor + 0x2C, [0x2001, 0x770020])
        self.target = SimpleNamespace(current_target=lambda _c, owner, definition: {
            "owner": owner, "definition": definition, "unit_handle": 0x500010})
        self.binding = dict(index=1, header=[0x100, 0, 0x40], count=1,
                            key_index=0, key=[7, 0, 0x41A5545B], slot=[0x2005, 0, 0])

    def read(self):
        with patch.dict(sys.modules, rpcs3_mission_target=self.target):
            return SelectedController(self.memory, expected=self.binding).read()

    def test_native_unsigned_pool_subtraction_and_invalid_root(self):
        self.memory.words["read32", 0x1001074] = 0xFFFFFFFF
        self.memory.words["read32", 0x60000508] = 0xFFFFF000
        self.assertEqual(resolve_resource(self.memory, 0x2005), 0x60001500)
        self.memory.words["read32", 0x01896D50] = 0
        self.memory.calls.clear()
        with self.assertRaises(RuntimeError):
            resolve_resource(self.memory, 0x2005)
        self.assertEqual(self.memory.calls, [("read32", 0x01896D50)])

    def test_exact_bound_controller(self):
        value = self.read()
        self.assertEqual((value["owner"], value["generation"], value["actor_handle"]),
                         (0x770020, 1, 0x2001))

    def test_wrong_definition_resource_or_offset_refuses(self):
        for prefix in ([0x80D57644, 0xA64, 0x80800904],
                       [0x80D576D3, 0xA68, 0x80800904]):
            with self.subTest(prefix=prefix):
                self.memory.put(0x60000500, prefix)
                with self.assertRaisesRegex(RuntimeError, "source identity changed"):
                    self.read()

    def test_retired_stale_allocation_and_changed_slot_refuse(self):
        for address, operation, replacement in [(0x6000064C, "read8", 1),
                                                 (self.actor + 0x2C, "read32", 0x2002),
                                                 (self.slot, "read32", 0x2006)]:
            with self.subTest(address=hex(address)):
                old = self.memory.words[operation, address]
                self.memory.words[operation, address] = replacement
                with self.assertRaises(RuntimeError):
                    self.read()
                self.memory.words[operation, address] = old

    def test_new_physical_controller_storage_preserves_same_identity(self):
        before = self.read()
        for (operation, address), value in list(self.memory.words.items()):
            if 0x60000500 <= address <= 0x60000674:
                self.memory.words[operation, address + 0x1000] = value
        self.memory.words["read32", 0x1001050] = 0x60001000
        after = self.read()
        self.assertNotEqual(before["resource_address"], after["resource_address"])
        for field in ("owner", "unit_handle", "actor_handle", "generation", "resource_handle", "sensor_handle"):
            self.assertEqual(before[field], after[field])

    def test_torn_registry_binding_refuses(self):
        def change_registry(_client, owner, definition):
            self.memory.words["read32", self.pointer] = 0x60009000
            return {"owner": owner, "definition": definition, "unit_handle": 0x500010}
        self.target.current_target = change_registry
        with self.assertRaises(RuntimeError):
            self.read()

    def test_exact_failed_final_bracket_is_discardable(self):
        import native_reader001
        def moved(_client, _owner, _definition):
            raise RuntimeError("target moved during observation")
        self.target.current_target = moved
        with self.assertRaises(native_reader001.IncoherentRead):
            self.read()

    def test_initial_owner_and_transport_errors_propagate(self):
        import native_reader001
        for error in (RuntimeError("target owner generation changed"), OSError("PINE stopped")):
            with self.subTest(error=type(error).__name__):
                def failed(_client, _owner, _definition):
                    raise error
                self.target.current_target = failed
                with self.assertRaises(type(error)) as caught:
                    self.read()
                self.assertNotIsInstance(caught.exception, native_reader001.IncoherentRead)

    def test_declared_150_second_parser_bound(self):
        import native_reader001
        import tempfile
        from pathlib import Path
        class EntryReached(Exception):
            pass
        def stopped(_port):
            raise EntryReached()
        with tempfile.TemporaryDirectory() as temporary:
            for duration, expected in [(150, EntryReached), (151, RuntimeError)]:
                arguments = ["native_reader001.py", "sample", "--pid", "12", "--start-ticks", "34",
                             "--guardian", "56", "--binding", str(Path(temporary) / "binding.json"),
                             "--output", str(Path(temporary) / "output.json"), "--seconds", str(duration)]
                with self.subTest(duration=duration), patch.object(sys, "argv", arguments), \
                        patch.dict(sys.modules, rpcs3ctl=SimpleNamespace(PineClient=stopped)):
                    with self.assertRaises(expected):
                        native_reader001.main()


if __name__ == "__main__":
    unittest.main()
