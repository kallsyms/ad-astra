import json
from pathlib import Path
import tempfile
import unittest

import numpy as np
from camera_probe import fit_camera, pick, project, rasterize, render


def camera():
    return dict(eye=[0, 0, 0], yaw=0, pitch=0, roll=0,
                vertical_fov_degrees=90, width=200, height=200, near=0.1, far=20)


class CameraBehaviorTests(unittest.TestCase):
    def test_known_view_axes_and_front_back_depth(self):
        pixels, depths = project([[2, 0, 0], [2, -1, 0], [2, 0, 1], [-2, 0, 0]], camera())
        np.testing.assert_allclose(pixels, [[99.5, 99.5], [149.5, 99.5], [99.5, 49.5], [99.5, 99.5]])
        np.testing.assert_allclose(depths, [2, 2, 2, -2])

    def test_occlusion_is_nearest_surface_independent_of_submission_order(self):
        triangles = np.array([[[4, -2, -2], [4, 2, -2], [4, 0, 2]],
                              [[2, -1, -1], [2, 1, -1], [2, 0, 1]]], dtype=float)
        for order in ([0, 1], [1, 0]):
            _, depth, ids = rasterize(triangles[order], np.array([40, 20])[order], camera())
            self.assertAlmostEqual(depth[100, 100], 2)
            self.assertEqual(ids[100, 100], 20)
            self.assertEqual(ids[0, 0], -1)

    def test_triangle_crossing_near_plane_is_clipped_not_dropped(self):
        triangles = np.array([[[0.05, -1, -1], [2, 1, -1], [2, 0, 1]]])
        _, depth, ids = rasterize(triangles, np.array([7]), camera())
        self.assertGreater(np.count_nonzero(ids == 7), 100)
        self.assertTrue(np.all(depth[np.isfinite(depth)] >= 0.1))
        _, _, behind = rasterize(-triangles, np.array([7]), camera())
        self.assertTrue(np.all(behind == -1))

    def test_pick_has_surface_provenance_and_round_trips_pixel(self):
        with tempfile.TemporaryDirectory() as directory:
            scene = Path(directory)/"scene.npz"
            np.savez_compressed(scene, triangles=[[[2, -2, -2], [2, 2, -2], [2, 0, 2]]], source_ids=[7])
            scene.with_suffix(".json").write_text(json.dumps({"sources":{"7":{"asset":"test-fixture"}}}))
            output = Path(directory)/"view"
            render(scene, camera(), output)
            hit = pick(output, 100, 100)
            self.assertEqual(hit["source"]["asset"], "test-fixture")
            np.testing.assert_allclose(hit["world_point"], [2, -0.01, -0.01], atol=1e-6)
            self.assertFalse(pick(output, 0, 0)["hit"])

    def test_fit_recovers_known_pose_and_predicts_unused_landmarks(self):
        # Independent pinhole oracle for a camera at the origin facing +X,
        # with focal length 100 and principal point (99.5,99.5).
        def landmark(point):
            x, y, z = point
            return dict(world=point, pixel=[99.5-100*y/x, 99.5-100*z/x])
        points = [[4, -1, -1], [4, 1, 1], [5, 1, -1], [6, -1, 1], [7, 2, 0], [8, -2, 1], [6, 1, 2], [9, 0, -2]]
        initial = dict(camera(), eye=[0.2, -0.15, 0.1], yaw=2, pitch=-2, roll=1)
        result = fit_camera(dict(initial_camera=initial, landmarks=[landmark(p) for p in points],
                                 held_out_landmarks=[landmark([10, 2, 2]), landmark([3, -0.5, 0.5])]))
        self.assertTrue(result["converged"])
        np.testing.assert_allclose(result["camera"]["eye"], [0, 0, 0], atol=1e-5)
        self.assertLess(max(x["error_pixels"] for x in result["held_out"]), 1e-5)
        self.assertIn("candidate", result["registration_status"])

    def test_planar_fit_and_invalid_camera_do_not_claim_registration(self):
        landmarks = [dict(world=[4, y, z], pixel=[99.5-25*y, 99.5-25*z])
                     for y, z in [(-1,-1), (-1,1), (0,0), (0,1), (1,-1), (1,1)]]
        with self.assertRaisesRegex(ValueError, "ambiguous"):
            fit_camera(dict(initial_camera=camera(), landmarks=landmarks))
        with self.assertRaisesRegex(ValueError, "invalid camera"):
            project([[1, 2, 3]], dict(camera(), vertical_fov_degrees=0))


if __name__ == "__main__":
    unittest.main()
