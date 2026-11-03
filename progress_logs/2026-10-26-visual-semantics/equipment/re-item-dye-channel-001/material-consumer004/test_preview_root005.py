#!/usr/bin/env python3
"""Offline memory fixtures for finite typed preview traversal and refusal guards."""

import ast
import hashlib
import importlib.util
from pathlib import Path
import unittest
from unittest.mock import patch


PATH = Path(__file__).with_name("read_preview_root005.py")
SPEC = importlib.util.spec_from_file_location("preview_reader", PATH)
reader = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(reader)

SCREEN = 0x30000000
WIDGET = 0x30001000
PROVIDER = 0x30002000
PAYLOAD = 0x30003000


class Memory:
    def __init__(self):
        self.words = {}
        self.addresses = []

    def block(self, address, size):
        self.words.update({a: 0 for a in range(address, address + size, 4)})

    def read_many(self, operations):
        assert all(operation == "read32" for operation, _ in operations)
        self.addresses.extend(address for _, address in operations)
        return [self.words[address] for _, address in operations]

    def component(self, address, size=0x30):
        self.block(address, size)
        self.words[address + 0x28] = address + 0x28
        self.words[address + 0x2C] = address + 0x28

    def child(self, parent, child):
        self.words[parent + 0x28] = child + 0x20
        self.words[parent + 0x2C] = child + 0x20
        self.words[child + 0x20] = parent + 0x28
        self.words[child + 0x24] = parent + 0x28
        self.words[child + 0x1C] = parent


def fixture():
    memory = Memory()
    memory.words[reader.MANAGER + 0x880] = 0x01000000
    for offset in (0x78, 0xA0):
        head = reader.MANAGER + offset
        memory.words.update({head: head, head + 4: head})
    memory.component(SCREEN, 0x368)
    head = reader.MANAGER + 0x78
    memory.words.update({head: SCREEN + 0x360, head + 4: SCREEN + 0x360,
                         SCREEN + 0x360: head, SCREEN + 0x364: head})
    memory.component(WIDGET, 0x128)
    memory.child(SCREEN, WIDGET)
    memory.words[WIDGET] = reader.VTABLE
    memory.words[WIDGET + 8] = reader.METADATA
    memory.words[WIDGET + 0x94] = PROVIDER
    memory.block(PROVIDER, 0x5C)
    memory.words[PROVIDER] = reader.PROVIDER_VTABLE
    memory.words[PROVIDER + 8] = reader.PROVIDER_METADATA
    memory.words[PROVIDER + 0x54] = PAYLOAD
    memory.block(PAYLOAD, 0x48)
    memory.words[PAYLOAD + 0x44] = 0x811C9DC5
    return memory


class PreviewReaderTests(unittest.TestCase):
    def test_exact_widget_provider_and_opaque_payload(self):
        memory = fixture()
        read = reader.ReadBudget(memory)
        result = reader.snapshot(read)
        read.recheck()
        self.assertEqual((result["screens"], result["components"]), (1, 2))
        candidate, = result["candidates"]
        self.assertEqual(candidate["widget_address"], WIDGET)
        self.assertEqual(candidate["provider_address"], PROVIDER)
        self.assertEqual(candidate["payload_address"], PAYLOAD)
        self.assertEqual(len(candidate["widget_words"]), 74)
        self.assertEqual(len(candidate["provider_words"]), 23)
        self.assertEqual(len(candidate["payload_words"]), 18)
        self.assertEqual(candidate["output_identifier_word44"], 0x811C9DC5)
        self.assertNotIn(0x811C9DC5, memory.addresses)
        self.assertEqual([p["address"] for p in candidate["path"]], [SCREEN, WIDGET])

    def test_wrong_provider_type_is_not_followed(self):
        memory = fixture()
        memory.words[PROVIDER + 8] = 0x12345678
        result = reader.snapshot(reader.ReadBudget(memory))
        candidate, = result["candidates"]
        self.assertIn("provider_limit", candidate)
        self.assertNotIn("provider_words", candidate)
        self.assertNotIn(PROVIDER + 0x54, memory.addresses)
        self.assertNotIn(PAYLOAD, memory.addresses)

    def test_null_provider_is_not_followed(self):
        memory = fixture()
        memory.words[WIDGET + 0x94] = 0
        candidate, = reader.snapshot(reader.ReadBudget(memory))["candidates"]
        self.assertNotIn("provider_header_words", candidate)
        self.assertNotIn(PROVIDER, memory.addresses)

    def test_wrong_widget_metadata_does_not_read_source_pointer(self):
        memory = fixture()
        memory.words[WIDGET + 8] = reader.METADATA + 4
        result = reader.snapshot(reader.ReadBudget(memory))
        self.assertEqual(result["candidates"], [])
        self.assertNotIn(WIDGET + 0x94, memory.addresses)

    def test_uninitialized_manager_refuses_before_tree(self):
        memory = fixture()
        memory.words[reader.MANAGER + 0x880] = 0
        with self.assertRaisesRegex(RuntimeError, "not initialized"):
            reader.snapshot(reader.ReadBudget(memory))
        self.assertEqual(memory.addresses, [reader.MANAGER + 0x880])

    def test_broken_screen_backlink_refuses(self):
        memory = fixture()
        memory.words[SCREEN + 0x364] += 4
        with self.assertRaisesRegex(RuntimeError, "screen backlink"):
            reader.snapshot(reader.ReadBudget(memory))

    def test_broken_child_parent_refuses(self):
        memory = fixture()
        memory.words[WIDGET + 0x1C] += 4
        with self.assertRaisesRegex(RuntimeError, "ancestry"):
            reader.snapshot(reader.ReadBudget(memory))

    def test_child_cycle_refuses_and_retains_exact_partial_candidate(self):
        memory = fixture()
        memory.words[WIDGET + 0x20] = WIDGET + 0x20
        partial = {}
        with self.assertRaisesRegex(RuntimeError, "cycle"):
            reader.snapshot(reader.ReadBudget(memory), partial)
        self.assertEqual(partial["candidates"][0]["payload_address"], PAYLOAD)

    def test_depth_cap_refuses(self):
        memory = fixture()
        previous = WIDGET
        for index in range(33):
            child = 0x31000000 + index * 0x100
            memory.component(child)
            memory.child(previous, child)
            previous = child
        with self.assertRaisesRegex(RuntimeError, "tree cap"):
            reader.snapshot(reader.ReadBudget(memory))

    def test_payload_race_refuses_recheck(self):
        memory = fixture()
        read = reader.ReadBudget(memory)
        reader.snapshot(read)
        memory.words[PAYLOAD + 0x44] ^= 1
        with self.assertRaisesRegex(RuntimeError, "changed"):
            read.recheck()

    def test_budget_and_alignment_refusals(self):
        memory = fixture()
        with patch.object(reader, "MAX_BYTES", 64):
            with self.assertRaisesRegex(RuntimeError, "budget"):
                reader.snapshot(reader.ReadBudget(memory))
        with self.assertRaisesRegex(RuntimeError, "aligned"):
            reader.ReadBudget(memory).words(WIDGET + 1, 1)

    def test_elapsed_limit_refuses(self):
        memory = fixture()
        read = reader.ReadBudget(memory)
        with patch.object(reader.time, "monotonic", return_value=read.started + 9):
            with self.assertRaisesRegex(RuntimeError, "budget"):
                reader.snapshot(read)

    def test_source_match_and_changed_instructions(self):
        memory = Memory()
        address, word = 0x10000, 0x4E800020
        memory.words[address] = word
        raw = word.to_bytes(4, "big")
        source = {"raw_spans": [{"start": f"{address:08x}", "hex": raw.hex(),
                                  "sha256": hashlib.sha256(raw).hexdigest()}]}
        read = reader.ReadBudget(memory)
        reader.verify_source(read, source)
        read.recheck()
        memory.words[address] ^= 1
        with self.assertRaisesRegex(RuntimeError, "instructions differ"):
            reader.verify_source(reader.ReadBudget(memory), source)

    def test_only_read32_guest_operations(self):
        tree = ast.parse(PATH.read_text())
        literals = {node.value for node in ast.walk(tree) if isinstance(node, ast.Constant)
                    and isinstance(node.value, str)}
        self.assertFalse(any(value.startswith(("write", "pad ")) for value in literals
                             if value not in {"writes"}))
        self.assertIn("read32", literals)


if __name__ == "__main__":
    unittest.main(verbosity=2)
