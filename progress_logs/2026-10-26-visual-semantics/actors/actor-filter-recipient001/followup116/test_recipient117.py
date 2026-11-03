"""Focused output, identity and race controls for the single Council observer."""
from pathlib import Path
import sys
import tempfile
import types
import unittest
from unittest.mock import patch

import read_recipient117 as subject


class Memory:
    def __init__(self):
        self.memory = {}
        self.calls = 0

    def put(self, address, *values):
        for index, value in enumerate(values):
            self.memory[address + 4 * index] = value

    def read_many(self, requests):
        self.calls += 1
        if any(operation != "read32" for operation, _ in requests):
            raise AssertionError("unexpected operation")
        return [self.memory[address] for _, address in requests]


class Council(subject.Reader):
    """Resource indirection is explicit so output tests do not assume a heap scan."""
    def __init__(self, memory):
        super().__init__(memory)
        self.resources = {1: 0x61000000, 2: 0x61001000, 3: 0x61002000,
                          4: 0x61003000, 5: 0x61004000, 6: 0x61005000,
                          0x8108E2C0: 0x31000000, 0x80006000: 0x62000000,
                          0x90000001: 0x63000000}

    def resource(self, handle):
        if handle not in self.resources:
            raise RuntimeError("unmapped test resource")
        return self.resources[handle]


def fixture():
    memory = Memory()
    for address, word in subject.SOURCE_WORDS.items():
        memory.put(address, word)
    memory.put(0x01A1DEC0, 0x00010000)
    memory.put(0x01917100, 0x1000, 0, 0x40)
    memory.put(0x01918170, 0x30000000)
    memory.put(0x30000004, 1)
    memory.put(0x30000008, 64, 0, subject.KEY)
    for index, handle in ((37, 1), (61, 3), (57, 5)):
        memory.put(0x30000510 + 28 * index, handle, 0, 0)
    for address, sensor_handle, header, sensor, map_word in (
        (0x61000000, 2, [0x8108E2BD, 0xA64, 0x80800904],
         [subject.KEY, 0x02000025, 0x808005D9, 0x80800868], 4),
        (0x61002000, 4, [0x8108E2AE, 0x2E4, 0x8080069E],
         [subject.KEY, 0x2100003D, subject.ABSENT, 0x80800750], subject.ABSENT),
        (0x61004000, 6, [0x8108E2C0, 0x9E4, 0x80800740],
         [subject.KEY, 0x18000039, 0x8080048A, 0x8080065C], 4),
    ):
        memory.put(address, *header)
        memory.put(address + 0x104, sensor_handle)
        sensor_address = address + 0x1000
        memory.put(sensor_address, *sensor)
        memory.put(sensor_address + 0x14, 0)
        memory.put(sensor_address + 0x40, 0)
        memory.put(sensor_address + 0x3C, map_word)
    memory.put(0x61000108, 7)
    memory.put(0x61000174, 0x70000001)
    memory.put(0x6100014C, 0)
    memory.put(0x01A1E168, 0x64000000, 0x28E0)
    memory.put(0x640028E0 + 0x2C, 0x70000001, 0x50000001)
    memory.put(0x01A1D9E8, 0x65000000, 0xC0)
    memory.put(0x650000C0 + 0xC, 0x50000001)
    memory.put(0x01A21138, 2)
    memory.put(0x61002110, 1)
    memory.put(0x61002120, 0x8080091D)
    memory.put(0x61002130, 0)
    memory.put(0x61002134, *subject.ACTOR)
    memory.put(0x61004110, 0, 0, subject.KEY, 0x2100003D, subject.ABSENT)
    memory.put(0x310009E4 + 0x24, *subject.HOLDER)
    memory.put(0x310009E4 + 0x44, 0x8108E350)
    memory.put(0x01A20FC0, 0x66000000)
    memory.put(0x01A21050, 0x32000000, 0, 0x62000000)
    memory.put(0x01A21060, 1)
    memory.put(0x01A21068, 0x100, 4, 7)
    memory.put(0x01A21080, 0x40000003)
    memory.put(0x32000000, 0x62000000)
    memory.put(0x32000008, 0x32000100)
    memory.put(0x32000010, 8)
    memory.put(0x32000108, 0x32000200)
    memory.put(0x32000200, 1)
    memory.put(0x62000000, subject.KEY, 0)
    memory.put(0x62000100, 0)
    memory.put(0x66008004, 64, 0)
    memory.put(0x66008188 + 4 * 57, 0x90000001)
    memory.put(0x63000104, subject.ABSENT, 0x50000001)
    return memory, Council(memory)


class OutputTests(unittest.TestCase):
    def test_actor_reference_has_actual_linked_target(self):
        _, reader = fixture()
        result = subject.observe(reader, subject.ACTOR)
        self.assertTrue(result["target_member"])
        self.assertEqual(result["recipients"][0]["target_entity"], result["actor"]["entity"])
        self.assertLess(reader.values, 8192)

    def test_null_reference_empty_list_is_a_distinct_output(self):
        memory, reader = fixture()
        memory.put(0x61002134, *subject.NULL)
        memory.put(0x66008188 + 4 * 57, subject.ABSENT)
        result = subject.observe(reader, subject.NULL)
        self.assertFalse(result["target_member"])
        self.assertEqual(result["recipients"], [])

    def test_null_cache_does_not_predict_output(self):
        memory, reader = fixture()
        memory.put(0x61002134, *subject.NULL)
        result = subject.observe(reader, subject.NULL)
        self.assertTrue(result["target_member"], "pending old recipient remains an observation, never a predicted removal")

    def test_foreign_recipient_is_not_selected_actor(self):
        memory, reader = fixture()
        memory.put(0x63000108, 0x50000002)
        self.assertFalse(subject.observe(reader, subject.ACTOR)["target_member"])

    def test_foreign_actor_full_generation_refuses(self):
        memory, reader = fixture()
        memory.put(0x640028E0 + 0x2C, 0x71000001, 0x50000001)
        with self.assertRaisesRegex(RuntimeError, "full allocation"):
            subject.observe(reader, subject.ACTOR)

    def test_foreign_bound_entity_full_generation_refuses(self):
        memory, reader = fixture()
        memory.put(0x650000C0 + 0xC, 0x51000001)
        with self.assertRaisesRegex(RuntimeError, "entity full generation"):
            subject.observe(reader, subject.ACTOR)

    def test_pending_authority_refuses(self):
        memory, reader = fixture()
        memory.put(0x61003040, 0x100)
        with self.assertRaisesRegex(RuntimeError, "dispatch is pending"):
            subject.observe(reader, subject.ACTOR)

    def test_wrong_installed_definition_refuses(self):
        memory, reader = fixture()
        memory.put(0x61004000, 0x8108E2C1, 0x9E4, 0x80800740)
        with self.assertRaisesRegex(RuntimeError, "installed Council"):
            subject.observe(reader, subject.ACTOR)

    def test_cycle_refuses(self):
        memory, reader = fixture()
        memory.put(0x63000104, 0x90000001, 0x50000001)
        with self.assertRaisesRegex(RuntimeError, "cycle"):
            subject.observe(reader, subject.ACTOR)

    def test_changed_link_on_final_recheck_refuses(self):
        memory, reader = fixture()
        original = memory.read_many
        reads = 0
        def changing(requests):
            nonlocal reads
            if ("read32", 0x63000104) in requests:
                reads += 1
                if reads == 2:
                    memory.put(0x63000104, 0x90000002)
            return original(requests)
        memory.read_many = changing
        with self.assertRaisesRegex(RuntimeError, "linked recipient changed"):
            subject.observe(reader, subject.ACTOR)

    def test_group_generation_must_resolve_exact_current_row(self):
        memory, reader = fixture()
        memory.put(0x62000100, 1)
        with self.assertRaisesRegex(RuntimeError, "unmapped test resource"):
            subject.observe(reader, subject.ACTOR)

    def test_foreign_group_and_oversize_pool_refuse(self):
        for address, value, message in ((0x62000000, 123, "absent or ambiguous"),
                                        (0x01A21060, 257, "bounded qualification")):
            with self.subTest(address=address):
                memory, reader = fixture()
                memory.put(address, value)
                with self.assertRaisesRegex(RuntimeError, message):
                    subject.observe(reader, subject.ACTOR)

    def test_absolute_budget_refuses_before_another_read(self):
        memory = Memory()
        now = [0]
        reader = subject.Reader(memory, clock=lambda: now[0])
        now[0] = 5
        with self.assertRaisesRegex(RuntimeError, "budget"):
            reader.u(0x10000)
        self.assertEqual(memory.calls, 0)

    def test_opaque_hex_cli_values_have_explicit_prefixes(self):
        self.assertEqual(subject.integer("0x2000000021f35ec8"), 0x2000000021F35EC8)
        self.assertEqual(subject.integer("0x51d22aa9"), subject.KEY)

    def test_real_main_wrong_process_never_opens_pine_and_keeps_refusal(self):
        def no_pine(*_):
            raise AssertionError("wrong lifetime reached PINE")
        imports = {
            "rpcs3_assist_probe": types.SimpleNamespace(player_snapshot=no_pine,
                                                         process_identity=lambda: (2, 3)),
            "rpcs3_transition_state": types.SimpleNamespace(verify_peer=no_pine),
            "rpcs3ctl": types.SimpleNamespace(PineClient=no_pine),
            "read_lair_player_reference": types.SimpleNamespace(read_player_candidates=no_pine),
        }
        with tempfile.TemporaryDirectory() as temporary:
            output = Path(temporary) / "refusal.json"
            argv = ["--pid", "1", "--start-ticks", "3", "--guardian", "0x70000001",
                    "--character", "0x2000000021f35ec8", "--current-index", "32",
                    "--current-hash", "0x811c9dc5", "--phase", "actor", "--output", str(output)]
            with patch.dict(sys.modules, imports):
                self.assertEqual(subject.main(argv), 1)
            self.assertIn("owned process changed before PINE", output.read_text())


if __name__ == "__main__":
    unittest.main()
