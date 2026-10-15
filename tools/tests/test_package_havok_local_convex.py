import gzip
import hashlib
import json
from pathlib import Path
import struct
import unittest
from unittest.mock import patch

from tools.package_havok_convex import packfile
from tools.package_havok_local_convex import authored_endpoint_matches, export, local_convex_shapes


REPO = Path(__file__).resolve().parents[2]
FIXTURE = REPO / "testdata/research/ps3/analysis/20261009-local-convex-odd-count/retained-byte-fixture.json"
PLANAR_FIXTURE = REPO / "testdata/research/ps3/analysis/20261012-local-convex-planar-records/retained-byte-fixture.json"
BOARDING_FIXTURE = REPO / "testdata/research/ps3/analysis/20261012-scourge-winter-boarding-support"
ENDPOINT_FIXTURE = REPO / "testdata/research/ps3/analysis/20261014-local-convex-float32-endpoints"


class LocalConvexEndpointPrecisionTests(unittest.TestCase):
    def adjacent(self, value, steps):
        bits, = struct.unpack(">I", struct.pack(">f", value))
        return struct.unpack(">f", struct.pack(">I", bits + steps))[0]

    def test_two_ulps_are_allowed_at_distinct_magnitudes_and_signs(self):
        for value in (15.692132949829102, 1024.0, -15.692132949829102, -1024.0):
            for steps in (-2, 2):
                with self.subTest(value=value, steps=steps):
                    self.assertTrue(authored_endpoint_matches(self.adjacent(value, steps), value))

    def test_three_ulps_are_rejected_including_at_binade_boundaries(self):
        for value in (15.692132949829102, 16.0, 1024.0, -16.0):
            for steps in (-3, 3):
                with self.subTest(value=value, steps=steps):
                    self.assertFalse(authored_endpoint_matches(self.adjacent(value, steps), value))

    def test_existing_small_value_tolerance_is_preserved(self):
        self.assertTrue(authored_endpoint_matches(0.0000005, 0.0))
        self.assertFalse(authored_endpoint_matches(0.000002, 0.0))

    def test_nonfinite_or_nonserialized_values_cannot_use_ulp_allowance(self):
        for value in (float("nan"), float("inf"), -float("inf"), 1e100):
            with self.subTest(value=value):
                self.assertFalse(authored_endpoint_matches(value, 16.0))
        self.assertFalse(authored_endpoint_matches(16.0 + 0.0000015, 16.0))

    def test_retained_juncture_stream_closes_with_exact_two_ulp_endpoint(self):
        fixture = json.loads((ENDPOINT_FIXTURE / "fixture.json").read_text())
        packed = (ENDPOINT_FIXTURE / "8100a2cd.bin.gz").read_bytes()
        self.assertEqual(hashlib.sha256(packed).hexdigest(), fixture["gzip_sha256"])
        blob = gzip.decompress(packed)
        self.assertEqual(hashlib.sha256(blob).hexdigest(), fixture["source_sha256"])
        self.assertEqual(len(blob), fixture["source_bytes"])
        shapes, proof = local_convex_shapes(blob)
        self.assertEqual(proof["primitive_count"], 18)
        self.assertEqual(len(shapes) + len(proof["excluded_planar_records"]), 18)
        self.assertEqual(proof["authored_maximum"][1], 15.692132949829102)
        self.assertEqual(proof["decoded_maximum"][1], 15.692134857177734)
        self.assertGreater(abs(proof["decoded_maximum"][1] - proof["authored_maximum"][1]), 1e-6)
        for record in shapes + proof["excluded_planar_records"]:
            for point in record["vertices"]:
                for axis in range(3):
                    self.assertLessEqual(record["owning_leaf"]["domain"][0][axis] - 1e-5, point[axis])
                    self.assertLessEqual(point[axis], record["owning_leaf"]["domain"][1][axis] + 1e-5)


class LocalConvexPaddingTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.fixture = json.loads(FIXTURE.read_text())
        cls.cases = {case["tag"]: case for case in cls.fixture["cases"]}

    def resource(self, tag="80d2ecbf"):
        return bytearray.fromhex(self.cases[tag]["resource_hex"])

    def test_retained_odd_count_resources_match_all_bounds_and_records(self):
        hull_count = odd_count = 0
        self.assertEqual(self.fixture["provenance"]["verification"]["issues"], [])
        for tag, case in self.cases.items():
            with self.subTest(tag=tag):
                blob = bytes.fromhex(case["resource_hex"])
                self.assertEqual(hashlib.sha256(blob).hexdigest(), case["resource_sha256"])
                self.assertEqual(len(blob), case["resource_bytes"])
                shapes, bounds = local_convex_shapes(blob)
                self.assertEqual(len(shapes), case["primitive_count"])
                for actual, expected in zip(bounds["decoded_minimum"] + bounds["decoded_maximum"],
                                            case["serialized_minimum"] + case["serialized_maximum"]):
                    self.assertAlmostEqual(actual, expected, delta=1e-6)
                for shape, record in zip(shapes, case["records"]):
                    self.assertEqual(shape["source_record_hex"], record["record_hex"])
                    self.assertEqual(shape["vertex_count"], record["vertex_count"])
                    self.assertEqual(len(shape["vertices"]), record["vertex_count"])
                    self.assertEqual(len(bytes.fromhex(shape["source_vertex_hex"])),
                                     record["vertex_count"] * 4)
                    self.assertEqual(shape["source_padding_hex"], record["padding_hex"])
                    if record["vertex_count"] % 2:
                        odd_count += 1
                        self.assertEqual(record["padding_hex"], "00000000")
                    hull_count += 1
        self.assertEqual(hull_count, 68)
        self.assertEqual(odd_count, 17)

    def test_each_byte_of_odd_padding_must_be_zero(self):
        case = self.cases["80d2ecbf"]
        record = case["records"][3]
        for byte in range(4):
            with self.subTest(byte=byte):
                blob = self.resource()
                data, fixups, _ = packfile(blob)
                padding = (data["start"] + fixups[0xBC]
                           + record["first_storage_word"] * 8
                           + record["vertex_count"] * 4)
                blob[padding + byte] = 1
                with self.assertRaisesRegex(ValueError, "vertex padding"):
                    local_convex_shapes(blob)

    def test_next_record_cannot_reuse_odd_padding_as_a_vertex(self):
        blob = self.resource()
        data, fixups, _ = packfile(blob)
        # Primitive 3 has 35 vertices at storage word 83. Primitive 4 starts
        # at 101, after 18 words, rather than at 100 inside zero padding.
        struct.pack_into(">H", blob, data["start"] + fixups[0xA4] + 4 * 4 + 2, 100)
        with self.assertRaisesRegex(ValueError, "primitive record"):
            local_convex_shapes(blob)

    def test_terminal_odd_padding_is_checked(self):
        blob = self.resource("80d2ec5b")
        data, fixups, _ = packfile(blob)
        record = self.cases["80d2ec5b"]["records"][-1]
        padding = (data["start"] + fixups[0xBC]
                   + record["first_storage_word"] * 8 + record["vertex_count"] * 4)
        struct.pack_into(">I", blob, padding, 0xFFFFFFFF)
        with self.assertRaisesRegex(ValueError, "vertex padding"):
            local_convex_shapes(blob)

    def test_storage_extent_must_include_padding_and_be_fully_consumed(self):
        for change in (-1, 1):
            with self.subTest(change=change):
                blob = self.resource()
                data, _, _ = packfile(blob)
                field = data["start"] + 0xC0
                count, = struct.unpack_from(">I", blob, field)
                struct.pack_into(">I", blob, field, count + change)
                with self.assertRaises(ValueError):
                    local_convex_shapes(blob)

    def test_bounds_kind_and_profile_guards_remain_strict(self):
        for corruption in ("bounds", "kind", "profile", "sections"):
            with self.subTest(corruption=corruption):
                blob = self.resource()
                data, fixups, _ = packfile(blob)
                origin = data["start"]
                if corruption == "bounds":
                    struct.pack_into(">f", blob, origin + 0x60, float("nan"))
                elif corruption == "kind":
                    blob[origin + fixups[0xA4] + 1] = 0x10
                elif corruption == "profile":
                    blob[origin + 0x1D] = 0
                else:
                    struct.pack_into(">I", blob, origin + 0x90, 2)
                with self.assertRaises(ValueError):
                    local_convex_shapes(blob)

    def test_finite_vertices_must_reproduce_authored_bound_endpoints(self):
        blob = self.resource()
        data, fixups, _ = packfile(blob)
        vertices = data["start"] + fixups[0xBC]
        storage_words, = struct.unpack_from(">I", blob, data["start"] + 0xC0)
        # Zero vertices and padding are finite and in bounds, but cannot
        # establish the authored maximum on any axis.
        blob[vertices:vertices + storage_words * 8] = bytes(storage_words * 8)
        with self.assertRaisesRegex(ValueError, "authored endpoints"):
            local_convex_shapes(blob)

    def test_existing_even_count_resource_is_unchanged(self):
        path = REPO / "testdata/research/ps3/analysis/20261009-dust-source-connection/west-connection-collision-face.json"
        fixture = json.loads(path.read_text())
        source = next(span for span in fixture["raw_source_spans"]
                      if span["tag"] == "80d2ece6" and span["offset"] == 0)
        blob = bytes.fromhex(source["raw_hex"])
        self.assertEqual(hashlib.sha256(blob).hexdigest(), source["resource_sha256"])
        shapes, _ = local_convex_shapes(blob)
        self.assertEqual(len(shapes), 22)
        self.assertTrue(all(shape["vertex_count"] % 2 == 0 for shape in shapes))
        self.assertTrue(all(shape["source_padding_hex"] == "" for shape in shapes))


class LocalConvexPlanarRecordTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        fixture = json.loads(PLANAR_FIXTURE.read_text())
        cls.cases = {case["tag"]: case for case in fixture["cases"]}

    def resource(self):
        return bytearray.fromhex(self.cases["8129e388"]["resource_hex"])

    def test_retained_stream_preserves_planar_records_without_support_faces(self):
        case = self.cases["8129e388"]
        blob = bytes(self.resource())
        self.assertEqual(hashlib.sha256(blob).hexdigest(), case["resource_sha256"])
        self.assertEqual(len(blob), case["resource_bytes"])
        shapes, bounds = local_convex_shapes(blob)
        self.assertEqual(bounds["primitive_count"], case["primitive_count"])
        self.assertEqual(len(shapes), case["convex_primitive_count"])
        self.assertEqual(bounds["decoded_minimum"], case["serialized_minimum"])
        self.assertEqual(bounds["decoded_maximum"], case["serialized_maximum"])
        planar = bounds["excluded_planar_records"]
        self.assertEqual([record["index"] for record in planar],
                         case["excluded_three_vertex_indices"])
        by_index = {record["index"]: record for record in shapes + planar}
        self.assertEqual(sorted(by_index), list(range(case["primitive_count"])))
        for expected in case["records"]:
            record = by_index[expected["index"]]
            self.assertEqual(record["source_record_hex"], expected["record_hex"])
            self.assertEqual(record["vertex_count"], expected["vertex_count"])
            self.assertEqual(len(record["vertices"]), expected["vertex_count"])
        for record in planar:
            self.assertFalse(record["support_face_qualified"])
            self.assertEqual(record["source_padding_hex"], "00000000")

        # Exercise the exporter boundary: excluded records must never reach
        # the existing hull-face routine, irrespective of triangle winding.
        with patch("tools.package_havok_local_convex.top_faces", return_value=[]) as faces:
            result = export(blob, [0, 0, 0], [0, 0, 0, 1], [1, 1, 1])
        self.assertEqual(faces.call_count, case["convex_primitive_count"])
        self.assertTrue(all(len(call.args[0]["vertices"]) >= 4
                            for call in faces.call_args_list))
        self.assertEqual(result["bounds_validation"]["excluded_planar_records"], planar)

    def test_three_vertex_padding_and_non_degeneracy_remain_required(self):
        for corruption in ("padding", "degenerate", "two_vertices"):
            with self.subTest(corruption=corruption):
                blob = self.resource()
                data, fixups, _ = packfile(blob)
                origin = data["start"]
                record = self.cases["8129e388"]["records"][7]
                vertex = origin + fixups[0xBC] + record["first_storage_word"] * 8
                if corruption == "padding":
                    blob[vertex + 12] = 1
                    reason = "vertex padding"
                elif corruption == "degenerate":
                    blob[vertex + 4:vertex + 12] = bytes(blob[vertex:vertex + 4]) * 2
                    reason = "degenerate three-vertex"
                else:
                    struct.pack_into(">H", blob, origin + fixups[0xA4] + 7 * 4, 0x0211)
                    reason = "primitive record"
                with self.assertRaisesRegex(ValueError, reason):
                    local_convex_shapes(blob)

    def test_actual_other_compressed_profiles_still_refuse(self):
        for tag in ("8129e38b", "8129f9f0", "8129fa28"):
            with self.subTest(tag=tag):
                case = self.cases[tag]
                blob = bytes.fromhex(case["resource_hex"])
                self.assertEqual(hashlib.sha256(blob).hexdigest(), case["resource_sha256"])
                with self.assertRaisesRegex(ValueError, case["expected_refusal"]):
                    local_convex_shapes(blob)


class LocalConvexSectionTests(unittest.TestCase):
    def resource(self, tag="81004c2b"):
        proof = json.loads((BOARDING_FIXTURE / "source-proof.json").read_text())
        source = next(row for row in proof["source_rows"] if row["tag"] == tag)
        packed = (BOARDING_FIXTURE / source["path"]).read_bytes()
        self.assertEqual(hashlib.sha256(packed).hexdigest(), source["gzip_sha256"])
        blob = gzip.decompress(packed)
        self.assertEqual(hashlib.sha256(blob).hexdigest(), source["sha256"])
        self.assertEqual(len(blob), source["bytes"])
        return bytearray(blob)

    def test_source_two_section_leaf_domains_cover_every_record(self):
        for tag, hull_count, planar_count, partitions in (
                ("81004c2b", 139, 2, [(0, 107), (107, 34)]),
                ("8100a11a", 145, 0, [(0, 45), (45, 100)])):
            with self.subTest(tag=tag):
                blob = self.resource(tag)
                data, fixups, _ = packfile(blob)
                first = data["start"] + fixups[0x8C]
                metadata = []
                for index in range(2):
                    value, = struct.unpack_from(">I", blob, first + index * 96 + 80)
                    metadata.append((value >> 8, value & 0xFF))
                self.assertEqual(metadata, partitions)
                shapes, proof = local_convex_shapes(blob)
                self.assertEqual(len(shapes), hull_count)
                self.assertEqual(len(proof["excluded_planar_records"]), planar_count)
                records = shapes + proof["excluded_planar_records"]
                self.assertEqual(sorted(row["index"] for row in records), list(range(sum(n for _, n in partitions))))
                for row in records:
                    leaf = row["owning_leaf"]
                    self.assertEqual(leaf["index"], bytes.fromhex(row["source_proxy_hex"])[1])
                    for point in row["vertices"]:
                        self.assertTrue(all(leaf["domain"][0][axis] - 1e-5 <= point[axis]
                                            <= leaf["domain"][1][axis] + 1e-5 for axis in range(3)))
                for actual, expected in zip(proof["decoded_minimum"] + proof["decoded_maximum"],
                                            list(proof["authored_minimum"]) + list(proof["authored_maximum"])):
                    self.assertAlmostEqual(actual, expected, delta=1e-6)

    def test_sections_cannot_overlap_or_skip_primitives(self):
        for first in (106, 108):
            with self.subTest(first=first):
                blob = self.resource()
                data, fixups, _ = packfile(blob)
                second = data["start"] + fixups[0x8C] + 96
                struct.pack_into(">I", blob, second + 80, (first << 8) | 34)
                with self.assertRaisesRegex(ValueError, "section or primitive pairing"):
                    local_convex_shapes(blob)

    def test_sections_must_cover_the_entire_stream(self):
        blob = self.resource()
        data, fixups, _ = packfile(blob)
        second = data["start"] + fixups[0x8C] + 96
        struct.pack_into(">I", blob, second + 80, (107 << 8) | 33)
        blob[second + 89] = 66
        with self.assertRaisesRegex(ValueError, "node tree has incomplete coverage"):
            local_convex_shapes(blob)

    def test_paired_record_ranges_and_zero_packed_vertices_remain_required(self):
        for field, value, width in ((76, 213 << 8, 4), (89, 67, 1), (88, 1, 1)):
            with self.subTest(field=field):
                blob = self.resource()
                data, fixups, _ = packfile(blob)
                offset = data["start"] + fixups[0x8C] + 96 + field
                if width == 4:
                    struct.pack_into(">I", blob, offset, value)
                else:
                    blob[offset] = value
                with self.assertRaisesRegex(ValueError, "section or primitive pairing"):
                    local_convex_shapes(blob)

    def test_record_order_is_not_primitive_order_or_global_domain(self):
        shapes, _ = local_convex_shapes(self.resource())
        first = next(row for row in shapes if row["index"] == 0)
        self.assertEqual(first["owning_leaf"]["primitive_index"], 70)
        self.assertEqual(first["owning_leaf"]["path"], [0, 1, 2, 3, 4, 5, 6])
        self.assertEqual(first["source_proxy_hex"], "00060606")
        self.assertGreater(min(point[0] for point in first["vertices"]), 1.0)
        self.assertLess(max(point[1] for point in first["vertices"]), 0.0)

    def test_unqualified_vertex_pages_remain_refused(self):
        blob = self.resource()
        data, fixups, _ = packfile(blob)
        blob[data["start"] + fixups[0x8C] + 92] = 1
        with self.assertRaisesRegex(ValueError, "vertex page"):
            local_convex_shapes(blob)

    def test_proxy_must_match_its_unique_record_and_primitive_leaf(self):
        for corruption in ("odd_record", "reused_record", "wrong_leaf"):
            with self.subTest(corruption=corruption):
                blob = self.resource()
                data, fixups, _ = packfile(blob)
                first = data["start"] + fixups[0x98]
                if corruption == "odd_record":
                    blob[first] |= 1
                elif corruption == "reused_record":
                    blob[first + 4] = blob[first]
                else:
                    blob[first + 1:first + 4] = blob[first + 5:first + 8]
                with self.assertRaisesRegex(ValueError, "proxy|record reused"):
                    local_convex_shapes(blob)

    def test_tree_cannot_skip_or_repeat_primitive_leaves(self):
        for corruption in ("bad_skip", "duplicate_leaf"):
            with self.subTest(corruption=corruption):
                blob = self.resource()
                data, fixups, _ = packfile(blob)
                nodes = data["start"] + fixups[fixups[0x8C]]
                if corruption == "bad_skip":
                    blob[nodes + 3] = 1
                else:
                    # Source node144 is primitive0's leaf; primitive1 uses118.
                    blob[nodes + 118 * 4 + 3] = 0
                with self.assertRaisesRegex(ValueError, "node tree"):
                    local_convex_shapes(blob)


if __name__ == "__main__":
    unittest.main()
