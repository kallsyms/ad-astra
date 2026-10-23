"""Independent raw-tree invariants for the bounded version-89 music verifier."""

from pathlib import Path
import copy
import struct
import sys
import tempfile
import unittest
import xml.etree.ElementTree as ET

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from wwise_music_semantics import (
    bank_objects, controller_choice_joins, read_tree, verify_xml_tree, xml_bank_roots,
)


# Original PS3 bank 80d00ac7, offsets 4637..4744. These are metadata records,
# not audio or game code. Expected paths below were read by explicit indices.
WARBASE_TREE = bytes.fromhex(
    "000000000001000400320064"
    "000000000005000100320064"
    "2f056c5d0006000100320064"
    "419c2c760007000100320064"
    "4c66e1f70008000100320064"
    "b29c8bf8006af39200320064"
    "2ca33bdb2534fad100320064"
    "2ca33bdb0e45ae7100320064"
    "2ca33bdb161acc4000320064"
)


class WwiseMusicSemanticsTests(unittest.TestCase):
    def test_shared_switch_does_not_attribute_an_unrelated_bank_to_intro(self):
        # Independent Fist source joins recorded in story-av-pass/fist-of-crota/
        # cross-bank-join-repro.json. Both controllers use the same Switch;
        # their directly referenced audio descriptors own different banks.
        bonzo_hash = "fb6f08b4d463a36a7b8c8101ff60dfa24007ddff4b11a8ec905e799340bb82ac"
        intro_hash = "2c0764a849f3c453313e5077603cfeb393af0b109d79b79e88563e8baaa68356"
        source = {"controllers": [], "descriptors": [
            {"resource": "80cc0602", "bank_tag": "80cc0604", "bank": {"sha256": bonzo_hash}},
            {"resource": "81656e0f", "bank_tag": "81656e11", "bank": {"sha256": intro_hash}},
        ]}
        for key, name, descriptor in [
            ("da7309d3:5:4", "seq_music_intro", "81656e0f"),
            ("da7309d3:5:5", "seq_music_bonzo", "80cc0602"),
        ]:
            source["controllers"].append({
                "key": key, "name": name,
                "components": [{"events": {"one_shots": [
                    {"audio_descriptor": {"resource": descriptor}},
                ]}}],
                "parameter_tables": [{"parameters": [{
                    "index": 0, "name_hash": "a26a34dd", "choices": [{
                        "mask_bit": 1, "value_hash": "4c66e1f7",
                        "predicate_reference": {"key": "811c9dc5", "packed": "ff00ffff"},
                    }],
                }]}],
            })
        trees = [{"object_id": "1e3dadee",
                  "game_syncs": [{"group": "a26a34dd", "type": 0}],
                  "paths": [{"keys": ["4c66e1f7"], "audio_node_id": "206a0d6d"}]}]
        joins, candidates = controller_choice_joins(source, trees, bonzo_hash)
        self.assertEqual([row["controller"] for row in joins], ["da7309d3:5:5"])
        self.assertEqual([row["controller"] for row in candidates], ["da7309d3:5:4"])
        self.assertEqual(candidates[0]["paths"], joins[0]["paths"])
        self.assertEqual(candidates[0]["source_bank_evidence"]["other_direct_banks"][0]["bank_tag"],
                         "81656e11")

        # Missing provenance is unknown, not a qualified producer or silence.
        missing = copy.deepcopy(source)
        missing["descriptors"] = []
        joins, candidates = controller_choice_joins(missing, trees, bonzo_hash)
        self.assertEqual(joins, [])
        self.assertEqual(len(candidates), 2)
        self.assertEqual(candidates[1]["source_bank_evidence"]["unresolved_descriptors"], ["80cc0602"])

        # Matching a tag while its payload differs cannot establish ownership.
        wrong_payload = copy.deepcopy(source)
        wrong_payload["descriptors"][0]["bank"]["sha256"] = intro_hash
        joins, candidates = controller_choice_joins(wrong_payload, trees, bonzo_hash)
        self.assertEqual(joins, [])
        self.assertEqual(len(candidates), 2)

    def test_original_be_tree_has_four_index_addressed_paths(self):
        tree = read_tree(WARBASE_TREE, ">", 0, len(WARBASE_TREE), 2)
        self.assertEqual(tree["paths"], [
            {"keys": ["00000000", "b29c8bf8"], "audio_node_id": "006af392", "leaf_index": 5},
            {"keys": ["2f056c5d", "2ca33bdb"], "audio_node_id": "2534fad1", "leaf_index": 6},
            {"keys": ["419c2c76", "2ca33bdb"], "audio_node_id": "0e45ae71", "leaf_index": 7},
            {"keys": ["4c66e1f7", "2ca33bdb"], "audio_node_id": "161acc40", "leaf_index": 8},
        ])
        self.assertEqual(len(tree["nodes"]), 9)
        self.assertEqual(tree["nodes"][3]["child_index"], 7)
        self.assertEqual(tree["nodes"][3]["child_count"], 1)

    def test_equivalent_little_endian_tree_preserves_union_halfwords(self):
        # A child payload is two u16 fields, whereas a leaf payload is one u32.
        little = bytearray()
        for index in range(9):
            key, payload, weight, probability = struct.unpack_from(">IIHH", WARBASE_TREE, index * 12)
            if index < 5:
                first, count = struct.unpack_from(">HH", WARBASE_TREE, index * 12 + 4)
                little.extend(struct.pack("<IHHHH", key, first, count, weight, probability))
            else:
                little.extend(struct.pack("<IIHH", key, payload, weight, probability))
        self.assertEqual(read_tree(bytes(little), "<", 0, 108, 2)["paths"],
                         read_tree(WARBASE_TREE, ">", 0, 108, 2)["paths"])

    def test_declared_leaf_keeps_small_valid_audio_id(self):
        # This ID would look like index7/count1 if it were a branch. Depth owns
        # the union interpretation, so a real ID with those bits is preserved.
        leaf = struct.pack(">IIHH", 0, 458753, 50, 100)
        self.assertEqual(read_tree(leaf, ">", 0, 12, 0)["paths"][0]["audio_node_id"], "00070001")

    def test_invalid_child_spans_cycles_and_unreachable_records_fail(self):
        for payload, depth in [
            (struct.pack(">IHHHH", 0, 1, 1, 50, 100), 1),
            (struct.pack(">IHHHH", 0, 0, 1, 50, 100), 1),
            (struct.pack(">IIHH", 0, 10, 50, 100) * 2, 0),
        ]:
            with self.assertRaises(ValueError):
                read_tree(payload, ">", 0, len(payload), depth)

    def test_old_false_leaf_xml_is_rejected(self):
        tree = read_tree(WARBASE_TREE, ">", 0, 108, 2)
        old_xml = ET.fromstring("""<object name="AkDecisionTree">
          <object name="Node"><field name="key" offset="0" value="0"/>
            <field name="audioNodeId" value="65540"/>
            <field name="uWeight" value="50"/><field name="uProbability" value="100"/>
          </object></object>""")
        with self.assertRaisesRegex(ValueError, "node count"):
            verify_xml_tree(tree, old_xml)

    def test_raw_bank_ranges_and_endianness_are_independent_of_xml(self):
        for order in (">", "<"):
            header = b"BKHD" + struct.pack(order + "II", 4, 89)
            object_data = bytes([12]) + struct.pack(order + "II", 4, 0x12345678)
            hirc = b"HIRC" + struct.pack(order + "II", 4 + len(object_data), 1) + object_data
            parsed_order, version, objects = bank_objects(header + hirc)
            self.assertEqual((parsed_order, version), (order, 89))
            self.assertEqual(objects, {0x12345678: {"type": 12, "offset": 24, "end": 33}})
            with self.assertRaises(ValueError):
                bank_objects(header + hirc[:-1])

    def test_wwiser_multi_bank_dump_preserves_each_root(self):
        with tempfile.TemporaryDirectory() as directory:
            xml = Path(directory) / "banks.xml"
            xml.write_text('<root filename="first.bnk"/>\n<root filename="second.bnk"/>\n')
            self.assertEqual([root.get("filename") for root in xml_bank_roots(xml)],
                             ["first.bnk", "second.bnk"])


if __name__ == "__main__":
    unittest.main()
