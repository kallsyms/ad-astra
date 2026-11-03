"""Source-byte and bounded decoder/caller controls, not a live fixture claim."""

from contextlib import ExitStack
import copy
import json
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch


HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[3] / "tools"))
import call_placement006 as caller
import read_placement006 as reader
import sample_placement006 as sampler

SOURCE = json.loads((HERE / "source007.json").read_text())


class Image:
    """Synthetic links/addresses around unmodified retained package bytes."""

    def __init__(self, definition="80cb92a7"):
        self.words = {}
        self.resource = 0x63000000
        self.bodies, self.definitions = {}, {}
        rows = SOURCE["definitions"][definition]["regions"]
        self.words[self.resource + 0x338] = 0x102
        for index, row in enumerate(rows):
            handle = 0x102 + index
            body, installed = 0x62000000 + index * 0x100, 0x74000000 + index * 0x100
            package_handle = 0x102001 + index
            self.bodies[handle] = body
            self.definitions[package_handle] = installed
            self.words.update({body + 4: package_handle, body + 8: 0,
                               body + 0x24: handle, body + 0x28: handle + 1 if index + 1 < len(rows) else 0xFFFFFFFF,
                               body + 0x90: 0, body + 0x0C: 0xFFFFFFFF, body + 0x10: 0})
            raw = bytes.fromhex(row["raw_hex"])
            for offset in range(0, len(raw), 4):
                self.words[installed + offset] = int.from_bytes(raw[offset:offset + 4], "big")

    def read(self, operation, address):
        if operation != "read32":
            raise AssertionError(operation)
        return self.words[address]

    def read_many(self, requests):
        return [self.read(operation, address) for operation, address in requests]

    def contexts(self):
        stack = ExitStack()
        stack.enter_context(patch.object(reader.COMMON, "resolve_handle", side_effect=lambda client, handle: self.bodies[handle]))
        stack.enter_context(patch.object(reader.INSTALLED, "resource", side_effect=lambda read, handle: dict(resolved=self.definitions[handle])))
        return stack


class PlacementControls(unittest.TestCase):
    def regions(self, image):
        with image.contexts():
            return reader.regions(image, image.resource, SOURCE["definitions"]["80cb92a7"], reader.INSTALLED.Read(image))

    def test_actual_instruction_offsets_match_observer_roles(self):
        words = {}
        for span in SOURCE["native_spans"]:
            raw, start = bytes.fromhex(span["raw_hex"]), int(span["start"], 16)
            words.update({start + i: int.from_bytes(raw[i:i + 4], "big") for i in range(0, len(raw), 4)})
        self.assertEqual(words[0x1640C8], 0x90830024)  # stw r4,+24(r3): full region handle.
        self.assertEqual(words[0x163FD8], 0x80840028)  # lwz r4,+28(r4): next region.
        self.assertEqual(words[0x164224], 0x90790090)  # stw r3,+90(r25): cache mask.

    def test_actual_retained_F1_authority_bytes_and_component_role(self):
        retained = json.loads((HERE / "retained-f1-input012.json").read_text())
        self.assertEqual(reader.COMMON.authority(bytes.fromhex(retained["authority_raw_hex"])), retained["authority"])
        self.assertEqual(int(retained["definition"], 16), reader.CONFIGS[24])
        self.assertEqual(retained["entry"]["auth_schema"], "8080071e")
        self.assertEqual(retained["authority"]["PlacementSource"], caller.NULL)

    def test_retained_region_records_above_runtime_arena_decode(self):
        rows = self.regions(Image())
        self.assertEqual(len(rows), 4)
        self.assertGreater(rows[0]["definition"], 0x68000000)
        self.assertEqual([row["raw_hex"] for row in rows],
                         [row["raw_hex"] for row in SOURCE["definitions"]["80cb92a7"]["regions"]])

    def test_full_registered_generation_failure_propagates(self):
        image = Image()
        image.words[0x62000024] ^= 0x10000
        with self.assertRaisesRegex(RuntimeError, "full generation"):
            self.regions(image)

    def test_foreign_installed_definition_refused(self):
        image = Image()
        image.words[0x74000000] ^= 1
        with self.assertRaisesRegex(RuntimeError, "exact authored donor"):
            self.regions(image)

    def test_cycle_is_bounded(self):
        image = Image()
        image.words[0x62000028] = 0x102
        with self.assertRaisesRegex(RuntimeError, "cycle"):
            self.regions(image)

    def test_missing_native_word_is_not_zero_filled(self):
        image = Image()
        del image.words[0x74000000]
        with self.assertRaises(KeyError):
            self.regions(image)

    def seed_sample(self):
        rows = copy.deepcopy(SOURCE["definitions"]["80cb92a7"]["regions"])
        for row in rows:
            row["cache_mask"] = 1
        return dict(region_lists={"27": rows})

    def test_fixed_seed_pair_requires_actual_different_clusters(self):
        sample = self.seed_sample()
        self.assertTrue(caller.seed_ready(sample))
        rows = sample["region_lists"]["27"]
        rows[1], rows[2] = rows[2], rows[1]
        self.assertFalse(caller.seed_ready(sample))

    def test_foreign_region_flags_prevent_seed_block(self):
        sample = self.seed_sample()
        sample["region_lists"]["27"][0]["flags_hex"] = "00000001"
        self.assertFalse(caller.seed_ready(sample))

    def test_first_owned_position_and_uninitialized_origin_are_distinct(self):
        sample = self.seed_sample()
        sample["member_positions"] = dict(member_count=1, unresolved=[],
            targets=[dict(owner=123, actor_handle="12348001", position=[0, 0, 0])])
        retired = dict(member_positions=dict(member_count=0))
        early = caller.first_placement(sample, retired, 27, 0)
        self.assertFalse(early["spatially_initialized_in_known_region"])
        sample["member_positions"]["targets"][0]["position"] = sample["region_lists"]["27"][0]["position"]
        first = caller.first_placement(sample, retired, 27, 0)
        self.assertTrue(first["spatially_initialized_in_known_region"])
        self.assertTrue(first["expected_neighborhood_observed"])

    def test_known_wrong_cluster_is_a_preserved_negative(self):
        sample = self.seed_sample()
        sample["member_positions"] = dict(member_count=1, unresolved=[],
            targets=[dict(owner=123, position=sample["region_lists"]["27"][2]["position"])])
        first = caller.first_placement(sample, dict(member_positions=dict(member_count=0)), 27, 0)
        self.assertTrue(first["spatially_initialized_in_known_region"])
        self.assertFalse(first["expected_neighborhood_observed"])

    def test_restoration_emits_null_and_new_generation(self):
        captured = dict(Generation=1, PlacementSource=dict(caller.NULL), SpawnSeed=47,
                        DesiredMemberCounts=[5, 0], ObjectiveAttachment=4, Unknown68=6)
        restored = caller.expected_native(captured, 13)
        self.assertEqual(restored["Generation"], 8)
        self.assertEqual(restored["PlacementSource"], caller.NULL)
        self.assertEqual(restored["SpawnSeed"], 47)
        self.assertEqual(restored["DesiredMemberCounts"], [5, 0])

    def test_sampler_propagates_owner_failure(self):
        with tempfile.TemporaryDirectory() as name:
            output = Path(name) / "sample.jsonl"
            with patch.object(reader, "sample", side_effect=RuntimeError("F1 full generation changed")):
                with self.assertRaisesRegex(RuntimeError, "full generation"):
                    sampler.sample_loop(None, {}, output, 1, {})
            self.assertEqual(json.loads(output.read_text())["status"], "refused")


if __name__ == "__main__":
    unittest.main()
