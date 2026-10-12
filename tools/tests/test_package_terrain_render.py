import struct
import unittest

from tools.package_terrain_render import (clip_height, decode_vertices, export,
                                         plane_height, polygon_distance,
                                         strip_triangles, surface_triangle)


class TerrainRenderTests(unittest.TestCase):
    def fixture(self):
        # Independently specified coordinates cross signed16 height wrap.
        packed = [(-32768, -32768, 32760, 0),
                  (-32704, -32768, -32760, 1),
                  (-32768, -32704, 32760, 0)]
        expected = [(-512, -768, -177.053466796875),
                    (-511, -768, -177.051513671875),
                    (-512, -767, -177.053466796875)]
        root = bytearray(192)
        struct.pack_into(">I", root, 0, len(root))
        struct.pack_into(">3f", root, 16, -512, -768, -177.053466796875)
        struct.pack_into(">3f", root, 32, -511, -767, -177.051513671875)
        struct.pack_into(">4f", root, 48, 0, -16384, 89682, -24)
        struct.pack_into(">hhI", root, 64, -8, -12, 3)
        positions = b"".join(struct.pack(">4h", *vertex) for vertex in packed)
        return root, positions, expected

    def test_signed_height_wrap_and_tile_offsets(self):
        root, positions, expected = self.fixture()
        vertices, _, bounds = decode_vertices(root, positions)
        self.assertEqual(vertices, expected)
        self.assertEqual(bounds["decoded_minimum"], bounds["minimum"])
        self.assertEqual(bounds["decoded_maximum"], bounds["maximum"])

    def test_authored_bounds_are_independent_validation(self):
        root, positions, _ = self.fixture()
        struct.pack_into(">f", root, 16, -513)
        with self.assertRaisesRegex(ValueError, "authored bounds"):
            decode_vertices(root, positions)

    def test_incorrect_offset_rejected_by_authored_bounds(self):
        root, positions, _ = self.fixture()
        struct.pack_into(">f", root, 48, 1)
        with self.assertRaisesRegex(ValueError, "authored bounds"):
            decode_vertices(root, positions)

    def test_source_tile_delta_preserves_authored_transform(self):
        # Exact header and six endpoint samples from resident128 terrain
        # 8129a257 / positions812a040f. Full-source SHA256 prefixes are
        # 26ede242 and 80f7bdc2; the complete9400-vertex proof is retained
        # separately. Only the test's root byte extent is synthesized.
        source_header = bytes.fromhex(
            "0000086000000000000000000000000043800000c400120041135e003f800000"
            "43c27400c3dd6e0041914dc03f80000047400000c19000004726bc003f800000"
            "0004fff800000003")
        root = bytearray(192)
        root[:len(source_header)] = source_header
        struct.pack_into(">I", root, 0, len(root))
        positions = bytes.fromhex(
            "80008702a82f0000 a13a8e549fed0000 96548000776b0000 "
            "9f0a915b97250000 86b58edd80000000 93c881109e7b0001")
        expected = [(256.0, -484.25, 10.4661865234375),
                    (388.90625, -454.96875, 10.2081298828125),
                    (345.3125, -512.28125, 16.9422607421875),
                    (380.15625, -442.859375, 9.9337158203125),
                    (282.828125, -452.828125, 9.21044921875),
                    (335.125, -508.03125, 18.1629638671875)]
        vertices, _, bounds = decode_vertices(root, positions)
        self.assertEqual(vertices, expected)
        self.assertEqual(bounds["tile"], [4, -8])
        self.assertEqual(bounds["tile_offset_delta"], [0.0, -18.0])
        self.assertEqual(bounds["decoded_minimum"], bounds["minimum"])
        self.assertEqual(bounds["decoded_maximum"], bounds["maximum"])

    def test_unsupported_carry_rejected(self):
        root, positions, _ = self.fixture()
        positions = bytearray(positions)
        struct.pack_into(">h", positions, 6, 2)
        with self.assertRaisesRegex(ValueError, "height carry"):
            decode_vertices(root, positions)

    def test_strip_restart_and_degenerate_parity(self):
        indices = struct.pack(">10H", 0, 1, 2, 2, 3, 4, 65535, 4, 5, 6)
        self.assertEqual(list(strip_triangles(indices, 7)),
                         [(4, (0, 1, 2)), (10, (3, 2, 4)), (18, (4, 5, 6))])

    def test_index_escape_rejected(self):
        with self.assertRaisesRegex(ValueError, "outside vertex"):
            list(strip_triangles(struct.pack(">3H", 0, 1, 9), 3))

    def test_triangle_plane_and_edge_margin(self):
        points = [(0, 0, 1), (6, 0, 1), (0, 6, 1)]
        surface = surface_triangle(points)
        self.assertEqual(surface["center"], [2, 2, 1])
        self.assertAlmostEqual(surface["xy_edge_clearance"], 2 ** 0.5)
        self.assertEqual(plane_height(points, [2, 2]), 1)
        self.assertIsNone(plane_height(points, [5, 5]))

    def test_height_band_clip_distance(self):
        wall = [(4, 0, 0), (4, 6, 0), (4, 6, 4)]
        clipped = clip_height(clip_height(wall, 1, True), 3, False)
        self.assertTrue(all(1 <= point[2] <= 3 for point in clipped))
        self.assertAlmostEqual(polygon_distance([2, 3], clipped), 2)

    def scene_fixture(self, other_vertices, other_indices):
        floor = [(-32768, -32768, 32760, 0),
                 (-32384, -32768, 32760, 0),
                 (-32768, -32384, 32760, 0)]
        packed = floor + other_vertices
        positions = b"".join(struct.pack(">4h", *vertex) for vertex in packed)
        root = bytearray(192)
        struct.pack_into(">I", root, 0, len(root))
        struct.pack_into(">4f", root, 48, 0, -16384, 89682, -24)
        struct.pack_into(">hhI", root, 64, -8, -12, 3)
        # Bounds here are independently specified from the fixture's simple
        # quantized heights and XY coordinates, not decode_vertices output.
        heights = [(-177.053466796875 + (z + carry * 65536 - 32760) / 8192)
                   for _, _, z, carry in packed]
        struct.pack_into(">3f", root, 16, -512, -768, min(heights))
        struct.pack_into(">3f", root, 32, -506, -762, max(heights))
        indices = struct.pack(f">{4 + len(other_indices)}H", 0, 1, 2, 65535, *other_indices)
        return root, positions, indices

    def test_ceiling_and_upper_bridge_do_not_elevate_floor_candidate(self):
        # Reversed ceiling at +1m, upward bridge at +0.5m.
        other = [(-32768, -32768, -24584, 1),
                 (-32384, -32768, -24584, 1),
                 (-32768, -32384, -24584, 1),
                 (-32768, -32768, -28680, 1),
                 (-32384, -32768, -28680, 1),
                 (-32768, -32384, -28680, 1)]
        root, positions, indices = self.scene_fixture(other, [3, 5, 4, 65535, 6, 7, 8])
        result = export(root, positions, indices, [-510, -766], limit=1)
        candidate = result["candidates"][0]
        self.assertAlmostEqual(candidate["candidate_xyz"][2], -176.953466796875)
        self.assertEqual(len(candidate["overlapping_render_surfaces"]), 3)
        self.assertEqual(len(candidate["reconciled_upward_render_surfaces"]), 1)
        self.assertTrue(candidate["standing_band_obstruction_within_0_5m"])

    def test_steep_overlap_within_height_tolerance_does_not_elevate_floor(self):
        # At the query XY this steep triangle is only +0.0625m higher.
        other = [(-32768, -32768, 25080, 0),
                 (-32512, -32768, 25080, 0),
                 (-32768, -32512, -24072, 1)]
        root, positions, indices = self.scene_fixture(other, [3, 4, 5])
        candidate = export(root, positions, indices, [-510, -766], limit=1)["candidates"][0]
        self.assertEqual(len(candidate["overlapping_render_surfaces"]), 2)
        self.assertEqual(len(candidate["reconciled_upward_render_surfaces"]), 1)
        self.assertAlmostEqual(candidate["candidate_xyz"][2], -176.953466796875)

    def test_nearby_upward_detail_level_can_reconcile_with_explicit_tolerance(self):
        other = [(-32768, -32768, -32320, 1),
                 (-32384, -32768, -32320, 1),
                 (-32768, -32384, -32320, 1)]
        root, positions, indices = self.scene_fixture(other, [3, 4, 5])
        candidate = export(root, positions, indices, [-510, -766], limit=1)["candidates"][0]
        self.assertEqual(len(candidate["reconciled_upward_render_surfaces"]), 2)
        self.assertAlmostEqual(candidate["candidate_xyz"][2], -176.897802734375)


if __name__ == "__main__":
    unittest.main()
