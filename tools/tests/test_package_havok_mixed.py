import gzip
import hashlib
import json
import math
from pathlib import Path
import struct
import unittest

from tools.package_havok_convex import packfile
from tools.package_havok_mixed import decode


REPO = Path(__file__).resolve().parents[2]
FIXTURE_ROOT = REPO / "testdata/research/ps3/analysis/20261014-havok-mixed-empty-unused-codec"
BOARDING_ROOT = REPO / "testdata/research/ps3/analysis/20261012-scourge-winter-mixed-boarding-support"


class MixedHavokTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.fixture = json.loads((FIXTURE_ROOT / "fixture.json").read_text())
        cls.cases = {case["tag"]: case for case in cls.fixture["cases"]}

    def resource(self, tag="8128eb02"):
        case = self.cases[tag]
        packed = (FIXTURE_ROOT / case["fixture"]).read_bytes()
        self.assertEqual(hashlib.sha256(packed).hexdigest(), case["gzip_sha256"])
        blob = gzip.decompress(packed)
        self.assertEqual(hashlib.sha256(blob).hexdigest(), case["source_sha256"])
        self.assertEqual(len(blob), case["source_bytes"])
        return bytearray(blob)

    def decode_mutation(self, blob):
        # Repinning deliberately changed test data reaches semantic guards;
        # ordinary callers must supply an independently verified source pin.
        return decode(blob, expected_sha256=hashlib.sha256(blob).hexdigest())

    def test_verified_resources_match_cached_decode_and_independent_headers(self):
        self.assertEqual(self.fixture["verification"]["issues"], [])
        for filename in ("verification", "package_view"):
            pin = self.fixture[filename]
            self.assertEqual(hashlib.sha256((FIXTURE_ROOT / pin["path"]).read_bytes()).hexdigest(),
                             pin["sha256"])
        for tag, case in self.cases.items():
            with self.subTest(tag=tag):
                blob = self.resource(tag)
                result = decode(blob, expected_sha256=case["source_sha256"],
                                expected_counts=case["array_counts"])
                encoded = json.dumps(result, sort_keys=True, separators=(",", ":"),
                                     allow_nan=False).encode()
                self.assertEqual(hashlib.sha256(encoded).hexdigest(),
                                 case["decoded_canonical_sha256"])
                self.assertEqual(result["authored_bounds"], case["authored_bounds"])
                self.assertLess(max(result["endpoint_errors"]), 1e-4)
                for kind, count in case["primitive_kinds"].items():
                    self.assertEqual(sum(row["kind"] == int(kind)
                                         for row in result["primitives"]), count)
                self.assertTrue(all(math.isfinite(value) for row in result["primitives"]
                                    for point in row["vertices"] for value in point))

    def test_original_boarding_output_is_unchanged(self):
        blob = gzip.decompress((BOARDING_ROOT / "81004c34.bin.gz").read_bytes())
        expected = json.loads(gzip.decompress(
            (BOARDING_ROOT / "81004c34-decoded.json.gz").read_bytes()))
        result = decode(blob, expected_sha256="4c09ce01545912dea27d251743215d9c8264a61e315a06be4b631874c52e5ee3",
                        expected_counts=(7, 397, 256, 381, 256, 81))
        self.assertEqual(json.loads(json.dumps(result)), expected)

    def test_source_pin_and_expected_counts_are_required_to_match(self):
        blob = self.resource()
        with self.assertRaisesRegex(ValueError, "SHA256"):
            decode(blob, expected_sha256="0" * 64)
        with self.assertRaisesRegex(ValueError, "array counts"):
            decode(blob, expected_sha256=self.cases["8128eb02"]["source_sha256"],
                   expected_counts=(1, 18, 36, 1, 223, 1))

    def test_genuine_empty_packed_array_has_no_pointer_capacity_or_fixup(self):
        blob = self.resource()
        data, fixups, _ = packfile(blob)
        self.assertNotIn(0xB0, fixups)
        pointer, count, capacity = struct.unpack_from(">3I", blob, data["start"] + 0xB0)
        self.assertEqual((pointer, count, capacity & 0x3FFFFFFF), (0, 0, 0))
        self.assertEqual(len(self.decode_mutation(blob)["primitives"]), 18)
        for field in (0xB0, 0xB8):
            with self.subTest(field=field):
                changed = bytearray(blob)
                struct.pack_into(">I", changed, data["start"] + field, 1)
                with self.assertRaisesRegex(ValueError, "malformed empty"):
                    self.decode_mutation(changed)

    def test_nonempty_array_without_fixup_is_not_treated_as_empty(self):
        blob = self.resource()
        data, _, _ = packfile(blob)
        struct.pack_into(">I", blob, data["start"] + 0xB4, 1)
        with self.assertRaisesRegex(ValueError, "missing its fixup"):
            self.decode_mutation(blob)

    def test_unused_nonfinite_codecs_do_not_change_any_decoded_vertex(self):
        original = self.resource()
        data, fixups, _ = packfile(original)
        section = data["start"] + fixups[0x8C]
        self.assertEqual(original[section + 88], 0)
        expected = self.decode_mutation(original)["primitives"]
        for value in (float("nan"), float("inf"), -float("inf")):
            with self.subTest(value=value):
                blob = bytearray(original)
                struct.pack_into(">6f", blob, section + 48, *([value] * 6))
                self.assertEqual(self.decode_mutation(blob)["primitives"], expected)

    def test_used_nonfinite_codec_is_rejected(self):
        original = self.resource("8129ae31")
        data, fixups, _ = packfile(original)
        section = data["start"] + fixups[0x8C]
        self.assertGreater(original[section + 88], 0)
        for field in (48, 60):
            for value in (float("nan"), float("inf"), -float("inf")):
                with self.subTest(field=field, value=value):
                    blob = bytearray(original)
                    struct.pack_into(">f", blob, section + field, value)
                    with self.assertRaisesRegex(ValueError, "nonfinite used packed"):
                        self.decode_mutation(blob)

    def test_unused_codec_does_not_exempt_section_domain_or_authored_bounds(self):
        original = self.resource()
        data, fixups, _ = packfile(original)
        for offset in (0x60, fixups[0x8C] + 16):
            with self.subTest(offset=offset):
                blob = bytearray(original)
                struct.pack_into(">f", blob, data["start"] + offset, float("nan"))
                with self.assertRaisesRegex(ValueError, "nonfinite"):
                    self.decode_mutation(blob)

    def test_convex_proxy_must_identify_its_owning_leaf(self):
        blob = self.resource()
        data, fixups, _ = packfile(blob)
        proxy = data["start"] + fixups[0x98]
        blob[proxy + 1:proxy + 4] = bytes([255] * 3)
        with self.assertRaisesRegex(ValueError, "owning leaf"):
            self.decode_mutation(blob)

    def test_convex_side_records_cannot_be_owned_by_two_primitives(self):
        blob = self.resource()
        data, fixups, _ = packfile(blob)
        proxy = data["start"] + fixups[0x98]
        blob[proxy + 4] = blob[proxy]
        with self.assertRaisesRegex(ValueError, "multiple owners"):
            self.decode_mutation(blob)

    def test_triangle_shared_index_cannot_escape_storage(self):
        blob = self.resource("8129ae31")
        result = self.decode_mutation(blob)
        binding = next(binding for row in result["primitives"] if row["kind"] in (1, 2)
                       for binding in row["bindings"] if "side_index" in binding)
        data, fixups, _ = packfile(blob)
        shared_count, = struct.unpack_from(">I", blob, data["start"] + 0xC0)
        side = data["start"] + fixups[0xA4] + binding["side_index"] * 2
        struct.pack_into(">H", blob, side, shared_count)
        with self.assertRaisesRegex(ValueError, "global index outside storage"):
            self.decode_mutation(blob)

    def test_odd_convex_padding_remains_zero(self):
        blob = self.resource()
        result = self.decode_mutation(blob)
        row = next(row for row in result["primitives"]
                   if row["kind"] == 3 and len(row["vertices"]) % 2)
        data, fixups, _ = packfile(blob)
        padding = (data["start"] + fixups[0xBC] + row["first_word"] * 8
                   + len(row["vertices"]) * 4)
        blob[padding] = 1
        with self.assertRaisesRegex(ValueError, "vertex padding"):
            self.decode_mutation(blob)

    def test_section_partition_and_tree_coverage_remain_strict(self):
        original = self.resource()
        data, fixups, _ = packfile(original)
        section = data["start"] + fixups[0x8C]
        changed = bytearray(original)
        struct.pack_into(">I", changed, section + 72, 1)
        with self.assertRaisesRegex(ValueError, "partition"):
            self.decode_mutation(changed)
        changed = bytearray(original)
        count, = struct.unpack_from(">I", changed, section + 4)
        struct.pack_into(">I", changed, section + 4, count - 1)
        with self.assertRaisesRegex(ValueError, "incomplete coverage"):
            self.decode_mutation(changed)

    def test_endpoints_and_profile_are_not_relaxed(self):
        original = self.resource()
        data, _, _ = packfile(original)
        changed = bytearray(original)
        maximum, = struct.unpack_from(">f", changed, data["start"] + 0x78)
        struct.pack_into(">f", changed, data["start"] + 0x78, maximum + 1)
        with self.assertRaisesRegex(ValueError, "authored endpoints"):
            self.decode_mutation(changed)
        changed = bytearray(original)
        changed[data["start"] + 28:data["start"] + 32] = bytes.fromhex("06000000")
        with self.assertRaisesRegex(ValueError, "unsupported mixed mesh profile"):
            self.decode_mutation(changed)


if __name__ == "__main__":
    unittest.main()
