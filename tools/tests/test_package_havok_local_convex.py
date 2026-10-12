import hashlib
import json
from pathlib import Path
import struct
import unittest
from unittest.mock import patch

from tools.package_havok_convex import packfile
from tools.package_havok_local_convex import export, local_convex_shapes


REPO = Path(__file__).resolve().parents[2]
FIXTURE = REPO / "captures/ps3/analysis/20261009-local-convex-odd-count/retained-byte-fixture.json"
PLANAR_FIXTURE = REPO / "captures/ps3/analysis/20261012-local-convex-planar-records/retained-byte-fixture.json"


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
                self.assertEqual(bounds["decoded_minimum"], case["serialized_minimum"])
                self.assertEqual(bounds["decoded_maximum"], case["serialized_maximum"])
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
        path = REPO / "captures/ps3/analysis/20261009-dust-source-connection/west-connection-collision-face.json"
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


if __name__ == "__main__":
    unittest.main()
