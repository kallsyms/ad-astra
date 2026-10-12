import math
from pathlib import Path
import struct
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from package_havok_convex import convex_shapes, packfile, top_faces


def box_vertices():
    return [(x, y, z) for x in (-2.0, 2.0) for y in (-3.0, 3.0) for z in (-1.0, 1.0)]


def serialized_box():
    """Independent single-shape example of the 32-bit Havok FourVectors layout."""
    data_start = 320
    data_size = 208
    blob = bytearray(data_start + data_size + 20)
    struct.pack_into(">4I", blob, 0, 0x57E0E057, 0x10C0C010, 3, 9)
    blob[16:20] = bytes((4, 0, 1, 1))
    struct.pack_into(">I", blob, 20, 3)
    blob[40:55] = b"hk_2012.2.0-r1\0"
    for offset, name, extents in (
            (64, b"__classnames__", (208, 112, 112, 112, 112, 112, 112)),
            (112, b"__types__", (320, 0, 0, 0, 0, 0, 0)),
            (160, b"__data__", (320, 208, 216, 216, 228, 228, 228))):
        blob[offset:offset + len(name)] = name
        struct.pack_into(">7I", blob, offset + 20, *extents)
    name = b"hkpConvexVerticesShape\0"
    blob[208:208 + len(name)] = name
    struct.pack_into(">f", blob, data_start + 0x10, 0.05)
    struct.pack_into(">3f", blob, data_start + 0x20, 2, 3, 1)
    struct.pack_into(">3I", blob, data_start + 0x44, 2, 0x80000002, 8)
    vertices = box_vertices()
    for block in range(2):
        four = vertices[block * 4:block * 4 + 4]
        transposed = [point[axis] for axis in range(3) for point in four]
        struct.pack_into(">12f", blob, data_start + 112 + block * 48, *transposed)
    struct.pack_into(">2I", blob, data_start + 208, 0x40, 112)
    struct.pack_into(">3I", blob, data_start + 216, 0, 0, 0)
    return blob


class HavokConvexTests(unittest.TestCase):
    def test_transposed_vertices_match_serialized_bounds(self):
        shape, = convex_shapes(serialized_box())[0]
        self.assertEqual(shape["vertices"], box_vertices())
        self.assertEqual(shape["minimum"], [-2, -3, -1])
        self.assertEqual(shape["maximum"], [2, 3, 1])

    def test_vertex_pointer_cannot_escape_data_into_fixups(self):
        blob = serialized_box()
        struct.pack_into(">I", blob, 320 + 208 + 4, 200)
        with self.assertRaisesRegex(ValueError, "vertices outside"):
            convex_shapes(blob)

    def test_wrong_layout_and_revision_are_rejected(self):
        for offset, value in ((17, 1), (40, ord("x"))):
            blob = serialized_box()
            blob[offset] = value
            with self.assertRaises(ValueError):
                packfile(blob)

    def test_corrupted_aabb_does_not_turn_into_geometry(self):
        blob = serialized_box()
        struct.pack_into(">f", blob, 320 + 0x20, 10)
        with self.assertRaisesRegex(ValueError, "disagree"):
            convex_shapes(blob)

    def test_box_support_has_known_height_and_edge_clearance(self):
        shape = dict(vertices=box_vertices(), offset=0, convex_radius=0.05)
        face, = top_faces(shape)
        self.assertEqual(face["center_xyz"], [0, 0, 1])
        self.assertEqual(face["xy_edge_clearance"], 2)
        self.assertEqual(face["normal"], (0, 0, 1))
        self.assertEqual(len(face["polygon_xy"]), 4)

    def test_support_follows_slope_instead_of_aabb_top(self):
        # A 0.1 rise per X unit: the center rests at Z1, below the AABB top1.2.
        vertices = [(x, y, z + 0.1 * x) for x, y, z in box_vertices()]
        face, = top_faces(dict(vertices=vertices, offset=7, convex_radius=0))
        self.assertAlmostEqual(face["center_xyz"][2], 1)
        self.assertAlmostEqual(face["normal"][2], 1 / math.sqrt(1.01))
        self.assertEqual(face["shape_offset"], 7)

    def test_steep_face_is_not_reported_as_walkable_candidate(self):
        vertices = [(x, y, z + x) for x, y, z in box_vertices()]
        self.assertEqual(top_faces(dict(vertices=vertices, offset=0, convex_radius=0)), [])


if __name__ == "__main__":
    unittest.main()
