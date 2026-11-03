"""Native-qualified component/path windows, independent of the decoder.

The fixture retains exact bytes at their original offsets. Unused bytes are
zero-filled; these reconstructed inputs are explicitly not original resources.
Expected Name/Level/Light paths and c_text_widget UID come from separate native
getter, loader and registration windows cited by the source receipt.
"""

import json
from pathlib import Path
import struct
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from inspect_cui_program import ProgramError, inspect_program


FIXTURE = Path(__file__).parent / "fixtures" / "cui_contact_program_windows.json"


def fixture_bytes(tag):
    records = json.loads(FIXTURE.read_text())["fixtures"]
    record = next(row for row in records if row["tag"] == tag)
    blob = bytearray(record["declared_length"])
    for window in record["windows"]:
        raw = bytes.fromhex(window["hex"])
        start = window["offset"]
        blob[start:start + len(raw)] = raw
    return blob


def pairs(path):
    return [(pair["code"], pair["argument"]) for pair in path["pairs"]]


class CUIProgramTests(unittest.TestCase):
    def test_shared_prefix_name_in_two_independent_programs(self):
        # The native contact data Name getter is ordinal 4. The two resources
        # use different shared-prefix offsets and component allocations.
        for tag, index, component, prefix in [
            ("80aa2e40", 4, 79, 1320),
            ("80aa202d", 6, 29, 816),
        ]:
            with self.subTest(tag=tag):
                result = inspect_program(fixture_bytes(tag))
                binding = result["bindings"][index]
                self.assertEqual(binding["source_component"], component)
                self.assertEqual(binding["destination_component"], 13)
                self.assertEqual(binding["source_path"]["prefix_offset"], prefix)
                self.assertEqual(pairs(binding["source_path"]),
                                 [(0x800, 0), (9, 0), (0, 0), (4, 0)])
                self.assertEqual(pairs(binding["destination_path"]), [(0x406, 0)])
                self.assertEqual(binding["destination_path"]["pairs"][0]["scope_index"], 2)
                self.assertEqual(binding["destination_path"]["pairs"][0]["property_index"], 6)

    def test_component_allocation_and_independent_text_destination(self):
        root = inspect_program(fixture_bytes("80aa2e40"))
        contact = root["widgets"][6]
        self.assertEqual(contact["class_uid"], "fae11f289bc18ba9")
        self.assertEqual(contact["instance_name_hash"], "7a206a2c")
        self.assertEqual(1 + sum(row["count"] for row in root["children"]) + 6, 79)
        self.assertEqual(root["children"][0],
                         {"offset": 208, "tag": "80aaf728", "start": 0, "count": 26})
        child = inspect_program(fixture_bytes("80aaf728"))
        # This exact UID is registered by the c_text_widget initializer and
        # factory, independently of either compiled program's binding rows.
        self.assertEqual(child["widgets"][12]["class_uid"], "000000000ce30d0b")

    def test_distinct_light_and_level_paths(self):
        result = inspect_program(fixture_bytes("80aa2e40"))
        light, level = result["bindings"][5:7]
        self.assertEqual((light["destination_component"], level["destination_component"]),
                         (14, 16))
        self.assertEqual(pairs(light["source_path"]),
                         [(0x800, 0), (9, 0), (0, 0), (9, 0)])
        self.assertEqual(pairs(level["source_path"]),
                         [(0x800, 0), (9, 0), (0, 0), (7, 0)])
        self.assertEqual(pairs(light["destination_path"]), [(0x205, 0)])
        self.assertEqual(pairs(level["destination_path"]), [(0x205, 0)])

    def test_variant_tail_is_retained_without_pointer_traversal(self):
        blob = fixture_bytes("80aa2e40")
        result = inspect_program(blob)
        self.assertEqual(result["bindings"][31]["raw_variant_tail"], "0100000000000000")
        blob[7056 + 0x18:7056 + 0x20] = b"\xff" * 8
        changed = inspect_program(blob)
        self.assertEqual(changed["bindings"][31]["raw_variant_tail"], "ffffffffffffffff")
        self.assertEqual(changed["bindings"][31]["source_path"],
                         result["bindings"][31]["source_path"])

    def test_bad_program_length_and_header(self):
        for blob in [b"\0" * 20, fixture_bytes("80aa2e40")[:-1]]:
            with self.subTest(length=len(blob)), self.assertRaises(ProgramError):
                inspect_program(blob)

    def test_array_headers_and_body_bounds_are_checked(self):
        for offset, word in [
            (208 - 20, 0),             # allocation tag
            (208 - 16, 13),            # duplicate count
            (208 - 12, 0x80802C6D),    # children schema confused with widgets
            (8, 0x7FFFFFFF),           # forward out of resource
            (8, 0x80000000),           # backward out of resource
            (4, 0xFFFFFFFF),           # count cannot fit declared length
        ]:
            with self.subTest(offset=offset, word=word):
                blob = fixture_bytes("80aa2e40")
                struct.pack_into(">I", blob, offset, word)
                with self.assertRaises(ProgramError):
                    inspect_program(blob)

    def test_prefix_reference_must_name_declared_descriptor(self):
        blob = fixture_bytes("80aa2e40")
        field = 6192 + 4
        struct.pack_into(">i", blob, field, 1324 - field)
        with self.assertRaisesRegex(ProgramError, "declared prefix"):
            inspect_program(blob)

    def test_prefix_array_schema_is_checked(self):
        blob = fixture_bytes("80aa2e40")
        count, relative = struct.unpack_from(">Ii", blob, 1320)
        self.assertGreater(count, 0)
        start = 1320 + 4 + relative + 16
        struct.pack_into(">I", blob, start - 12, 0x8080313A)
        with self.assertRaisesRegex(ProgramError, "schema"):
            inspect_program(blob)

    def test_empty_array_does_not_dereference_header(self):
        result = inspect_program(fixture_bytes("80aaf728"))
        self.assertEqual(result["children"], [])
        self.assertIsNone(result["array_data_offsets"]["children"])
        blob = fixture_bytes("80aaf728")
        struct.pack_into(">i", blob, 8, 4)
        with self.assertRaisesRegex(ProgramError, "empty array"):
            inspect_program(blob)

    def test_signed_back_reference_and_opaque_negative_code(self):
        blob = fixture_bytes("80aa2e40")
        self.assertLess(struct.unpack_from(">i", blob, 6192 + 4)[0], 0)
        struct.pack_into(">hh", blob, 6192 + 8, -1, -2)
        pair = inspect_program(blob)["bindings"][4]["source_path"]["pairs"][-1]
        self.assertEqual((pair["code"], pair["argument"]), (-1, -2))
        self.assertIsNone(pair["scope_index"])
        self.assertIsNone(pair["property_index"])


if __name__ == "__main__":
    unittest.main()
