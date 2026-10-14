"""Whole source footprint coverage is independent of triangle subdivision."""
import unittest

from tools.package_terrain_render import footprint_support, surface_triangle


def square(left, bottom, right, top, height=0):
    a, b, c, d = [(left, bottom, height), (right, bottom, height),
                  (right, top, height), (left, top, height)]
    return [[a, b, c], [a, c, d]]


class FootprintSupportTest(unittest.TestCase):
    def test_dense_ground_covers_footprint_across_internal_seams(self):
        triangles = []
        for x in range(-4, 4):
            for y in range(-4, 4):
                triangles.extend(square(x / 4, y / 4, (x + 1) / 4, (y + 1) / 4))
        self.assertTrue(all(surface_triangle(t)["xy_edge_clearance"] < .8 for t in triangles))
        proof = footprint_support(triangles, [0, 0], .8, 0)
        self.assertTrue(proof["supported"])
        self.assertGreater(len(proof["support_triangle_indices"]), 1)

    def test_hole_in_continuous_ground_refuses(self):
        triangles = square(-1, -1, -.1, 1) + square(.1, -1, 1, 1)
        self.assertFalse(footprint_support(triangles, [0, 0], .8, 0)["supported"])

    def test_edges_crossing_inside_sweep_interval_do_not_hide_hole(self):
        triangles = [[(-1, -1, 0), (1, -1, 0), (-1, 1, 0)],
                     [(.2, -.2, 0), (1, -1, 0), (1, 1, 0)]]
        self.assertFalse(footprint_support(triangles, [0, 0], .8, 0)["supported"])

    def test_footprint_beyond_outer_ground_edge_refuses(self):
        self.assertFalse(footprint_support(square(-.7, -1, 1, 1), [0, 0], .8, 0)["supported"])

    def test_roof_does_not_fill_missing_ground(self):
        triangles = square(-1, -1, -.1, 1) + square(.1, -1, 1, 1)
        triangles += square(-1, -1, 1, 1, height=20)
        self.assertFalse(footprint_support(triangles, [0, 0], .8, 0)["supported"])

    def test_seam_on_constant_x_is_covered(self):
        triangles = square(-1, -1, 0, 1) + square(0, -1, 1, 1)
        self.assertTrue(footprint_support(triangles, [0, 0], .8, 0)["supported"])


if __name__ == "__main__":
    unittest.main()
