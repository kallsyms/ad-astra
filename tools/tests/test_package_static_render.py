import struct
import unittest
from unittest.mock import patch

from tools.package_static_render import decode_positions, export, triangle_indices, validate_bounds


class StaticRenderTests(unittest.TestCase):
    def test_quantizer_rotation_translation_and_stride(self):
        matrix = [0, 1, 0, 0, -1, 0, 0, 0, 0, 0, 1, 0, 10, 20, 30, 1]
        for stride in (8, 12):
            raw = struct.pack(">3h", 32767, 0, -32767) + bytes(stride - 6)
            vertices, packed = decode_positions(raw, stride, [2, 3, 4], [1, 2, 3], matrix)
            self.assertEqual(packed, [(32767, 0, -32767)])
            self.assertEqual(vertices, [(8, 23, 29)])

    def test_projective_and_nonfinite_transforms_rejected(self):
        matrix = [1, 0, 0, 1, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1]
        raw = bytes(8)
        with self.assertRaisesRegex(ValueError, "projective"):
            decode_positions(raw, 8, [1, 1, 1], [0, 0, 0], matrix)
        matrix[3] = 0
        matrix[0] = float("nan")
        with self.assertRaisesRegex(ValueError, "nonfinite"):
            decode_positions(raw, 8, [1, 1, 1], [0, 0, 0], matrix)

    def test_triangle_list_and_index_escape(self):
        raw = struct.pack(">6H", 0, 1, 2, 2, 1, 3)
        self.assertEqual(list(triangle_indices(raw, 4)), [(0, (0, 1, 2)), (6, (2, 1, 3))])
        with self.assertRaisesRegex(ValueError, "outside vertex"):
            list(triangle_indices(raw, 3))

    def test_conservative_xy_bounds_require_independent_z_endpoints(self):
        vertices = [(0, 0, 1), (2, 2, 3)]
        bounds = validate_bounds(vertices, [-1, -1, 1], [3, 3, 3])
        self.assertEqual(bounds["decoded_minimum"], [0, 0, 1])
        with self.assertRaisesRegex(ValueError, "Z endpoints"):
            validate_bounds(vertices, [-1, -1, 0], [3, 3, 3])
        with self.assertRaisesRegex(ValueError, "escape"):
            validate_bounds(vertices, [0, 0, 1], [1, 3, 3])

    def test_nonfinite_and_unordered_authored_bounds_rejected(self):
        vertices = [(0, 0, 1), (2, 2, 3)]
        for minimum, maximum in [([float("nan"), 0, 1], [2, 2, 3]),
                                 ([0, 0, 1], [2, 2, float("inf")]),
                                 ([3, 0, 1], [2, 2, 3])]:
            with self.assertRaisesRegex(ValueError, "authored bounds"):
                validate_bounds(vertices, minimum, maximum)

    def test_height_scope_and_ceiling_obstruction_keep_selected_floor(self):
        triangles = [dict(mesh_index=0, index_resource="00000001", index_offset=0,
                          vertices=[(0, 0, 1), (6, 0, 1), (0, 6, 1)]),
                     dict(mesh_index=1, index_resource="00000002", index_offset=0,
                          vertices=[(0, 0, 6), (6, 0, 6), (0, 6, 6)]),
                     dict(mesh_index=2, index_resource="00000003", index_offset=0,
                          vertices=[(0, 0, 2), (0, 6, 2), (6, 0, 2)])]
        with patch("tools.package_static_render.model_triangles", return_value=(triangles, {})):
            result = export({}, 0, [2, 2], z_range=[0, 3])
        self.assertEqual(len(result["candidates"]), 1)
        candidate = result["candidates"][0]
        self.assertEqual(candidate["candidate_xyz"], [2, 2, 1.1])
        self.assertTrue(candidate["standing_band_obstruction_within_0_5m"])

    def test_nonfinite_and_reversed_height_scope_rejected(self):
        for scope in ([2, 1], [0, float("nan")], [float("inf"), float("inf")]):
            with self.assertRaisesRegex(ValueError, "height scope"):
                export({}, 0, [0, 0], z_range=scope)


if __name__ == "__main__":
    unittest.main()
