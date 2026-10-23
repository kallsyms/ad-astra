"""Offline perspective probes of source triangles; never a gameplay position writer.

Run with uv run --with numpy --with pillow --with scipy python camera_probe.py.
Scene NPZ: triangles (N,3,3), source_ids (N,). Its JSON sidecar documents sources.
Camera: eye XYZ, yaw/pitch/roll degrees, vertical_fov_degrees, width, height,
near and far. World is Z-up; yaw 0 faces +X, yaw 90 faces +Y, pitch up is positive.
Pixel coordinates are integer centers, top-left (0,0), excluding timestamp strips.
"""
import argparse
import hashlib
import json
from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw


def read_json(path):
    return json.loads(Path(path).read_text())


def write_json(path, value):
    Path(path).write_text(json.dumps(value, indent=2, allow_nan=False) + "\n")


def camera_matrices(camera):
    eye = np.asarray(camera["eye"], dtype=float)
    yaw, pitch, roll = np.radians([camera.get(k, 0) for k in ("yaw", "pitch", "roll")])
    width, height = camera["width"], camera["height"]
    fov = camera["vertical_fov_degrees"]
    near, far = camera.get("near", 0.1), camera.get("far", 500)
    values = [*eye, yaw, pitch, roll, width, height, fov, near, far]
    if (eye.shape != (3,) or not np.isfinite(values).all()
            or not 2 <= width <= 4096 or not 2 <= height <= 4096
            or int(width) != width or int(height) != height
            or not 5 < fov < 170 or not 0 < near < far):
        raise ValueError("invalid camera dimensions, clipping planes, pose or field of view")
    forward = np.array([np.cos(pitch)*np.cos(yaw), np.cos(pitch)*np.sin(yaw), np.sin(pitch)])
    right = np.array([np.sin(yaw), -np.cos(yaw), 0])
    up = np.cross(right, forward)
    rotated_right = np.cos(roll)*right + np.sin(roll)*up
    rotated_up = -np.sin(roll)*right + np.cos(roll)*up
    rotation = np.stack([rotated_right, -rotated_up, forward])
    focal = height / (2*np.tan(np.radians(fov)/2))
    intrinsic = np.array([[focal, 0, (width-1)/2],
                          [0, focal, (height-1)/2], [0, 0, 1]])
    transform = np.eye(4)
    transform[:3, :3] = rotation
    transform[:3, 3] = -rotation @ eye
    return intrinsic, transform


def project(points, camera):
    intrinsic, transform = camera_matrices(camera)
    local = np.asarray(points) @ transform[:3, :3].T + transform[:3, 3]
    homogeneous = local @ intrinsic.T
    with np.errstate(divide="ignore", invalid="ignore"):
        pixels = homogeneous[..., :2] / homogeneous[..., 2:3]
    return pixels, local[..., 2]


def clip_depth(polygon, plane, keep_greater):
    result = []
    for left, right in zip(polygon, np.roll(polygon, -1, axis=0)):
        inside_left = left[2] >= plane if keep_greater else left[2] <= plane
        inside_right = right[2] >= plane if keep_greater else right[2] <= plane
        if inside_left:
            result.append(left)
        if inside_left != inside_right:
            fraction = (plane-left[2])/(right[2]-left[2])
            result.append(left + fraction*(right-left))
    return np.asarray(result)


def rasterize(triangles, source_ids, camera):
    """Double-sided flat shading, near/far clipping and perspective-correct depth."""
    intrinsic, transform = camera_matrices(camera)
    triangles = np.asarray(triangles, dtype=float)
    source_ids = np.asarray(source_ids)
    if (triangles.ndim != 3 or triangles.shape[1:] != (3, 3)
            or source_ids.shape != (len(triangles),) or not np.isfinite(triangles).all()
            or not np.issubdtype(source_ids.dtype, np.integer) or np.any(source_ids < 0)):
        raise ValueError("invalid triangles or source IDs")
    width, height = int(camera["width"]), int(camera["height"])
    depth = np.full((height, width), np.inf, dtype=np.float32)
    identities = np.full((height, width), -1, dtype=np.int32)
    color = np.full((height, width, 3), [20, 27, 34], dtype=np.uint8)
    local = triangles @ transform[:3, :3].T + transform[:3, 3]
    near, far = camera.get("near", 0.1), camera.get("far", 500)
    z = local[:, :, 2]
    retained = (z.max(axis=1) >= near) & (z.min(axis=1) <= far)
    for coordinate, focal, center, extent in [(0, intrinsic[0, 0], intrinsic[0, 2], width-1),
                                               (1, intrinsic[1, 1], intrinsic[1, 2], height-1)]:
        retained &= np.any(local[:, :, coordinate]*focal + center*z >= 0, axis=1)
        retained &= np.any((extent-center)*z - local[:, :, coordinate]*focal >= 0, axis=1)
    candidate = np.where(retained)[0]
    normals = np.cross(triangles[:, 1]-triangles[:, 0], triangles[:, 2]-triangles[:, 0])
    lengths = np.linalg.norm(normals, axis=1)
    normals /= np.maximum(lengths[:, None], 1e-12)
    light = np.array([0.3, -0.5, 0.8]); light /= np.linalg.norm(light)
    shades = 0.3 + 0.7*np.abs(normals @ light)
    for index in candidate:
        polygon = clip_depth(local[index], near, True)
        if len(polygon) < 3:
            continue
        polygon = clip_depth(polygon, far, False)
        if len(polygon) < 3:
            continue
        for k in range(1, len(polygon)-1):
            triangle = polygon[[0, k, k+1]]
            homogeneous = triangle @ intrinsic.T
            screen = homogeneous[:, :2]/homogeneous[:, 2:3]
            minimum = np.maximum(np.ceil(screen.min(axis=0)), [0, 0]).astype(int)
            maximum = np.minimum(np.floor(screen.max(axis=0)), [width-1, height-1]).astype(int)
            if np.any(minimum > maximum):
                continue
            (ax, ay), (bx, by), (cx, cy) = screen
            denominator = (by-cy)*(ax-cx) + (cx-bx)*(ay-cy)
            if abs(denominator) < 1e-10:
                continue
            x0, y0 = minimum; x1, y1 = maximum
            yy, xx = np.mgrid[y0:y1+1, x0:x1+1]
            wa = ((by-cy)*(xx-cx) + (cx-bx)*(yy-cy))/denominator
            wb = ((cy-ay)*(xx-cx) + (ax-cx)*(yy-cy))/denominator
            wc = 1-wa-wb
            inside = (wa >= -1e-8) & (wb >= -1e-8) & (wc >= -1e-8)
            reciprocal = wa/triangle[0, 2] + wb/triangle[1, 2] + wc/triangle[2, 2]
            z = np.full_like(reciprocal, np.inf)
            np.divide(1, reciprocal, out=z, where=inside & (reciprocal > 0))
            region = depth[y0:y1+1, x0:x1+1]
            replace = inside & (z < region)
            region[replace] = z[replace]
            identities[y0:y1+1, x0:x1+1][replace] = source_ids[index]
            color[y0:y1+1, x0:x1+1][replace] = np.array([170, 193, 204])*shades[index]
    return color, depth, identities


def render(scene_path, camera, output, features=None):
    with np.load(scene_path, allow_pickle=False) as scene:
        color, depth, identities = rasterize(scene["triangles"], scene["source_ids"], camera)
    output = Path(output)
    output.parent.mkdir(parents=True, exist_ok=True)
    Image.fromarray(color).save(output.with_suffix(".png"))
    np.savez_compressed(output.with_suffix(".npz"), depth=depth, source_ids=identities)
    intrinsic, transform = camera_matrices(camera)
    metadata = read_json(Path(scene_path).with_suffix(".json"))
    receipt = dict(camera=camera, intrinsic=intrinsic.tolist(), world_to_camera=transform.tolist(),
                   scene_sha256=hashlib.sha256(Path(scene_path).read_bytes()).hexdigest(),
                   scene_metadata=metadata, registration_status="unverified proposed camera",
                   covered_pixel_fraction=float(np.isfinite(depth).mean()), feature_projections=[])
    if features:
        overlay = Image.fromarray(color)
        draw = ImageDraw.Draw(overlay)
        for feature in features:
            if not feature.get("position"):
                continue
            pixels, distances = project([feature["position"]], camera)
            x, y = pixels[0]; z = distances[0]
            if (z < camera.get("near", 0.1) or z > camera.get("far", 500)
                    or not 0 <= x <= camera["width"]-1 or not 0 <= y <= camera["height"]-1):
                continue
            occluded = bool(z > depth[int(round(y)), int(round(x))] + 0.3)
            label = feature["id"] + (" (behind surface)" if occluded else "")
            draw.ellipse((x-3, y-3, x+3, y+3), fill="orange")
            draw.text((x+4, y), label, fill="orange")
            receipt["feature_projections"].append(dict(id=feature["id"], pixel=[float(x), float(y)],
                                                       camera_depth=float(z), behind_decoded_surface=occluded))
        overlay.save(output.with_name(output.name+"-labels").with_suffix(".png"))
    write_json(output.with_suffix(".json"), receipt)
    return dict(image=str(output.with_suffix(".png")), receipt=str(output.with_suffix(".json")),
                covered_pixel_fraction=receipt["covered_pixel_fraction"])


def pick(render_path, x, y):
    receipt = read_json(Path(render_path).with_suffix(".json"))
    camera = receipt["camera"]
    if not 0 <= x < camera["width"] or not 0 <= y < camera["height"]:
        raise ValueError("pixel outside image")
    with np.load(Path(render_path).with_suffix(".npz"), allow_pickle=False) as data:
        z = float(data["depth"][y, x]); identity = int(data["source_ids"][y, x])
    if not np.isfinite(z):
        return dict(hit=False, reason="no decoded surface at this pixel; missing geometry is not empty space")
    intrinsic, transform = camera_matrices(camera)
    local = np.linalg.solve(intrinsic, [x, y, 1])*z
    point = transform[:3, :3].T @ (local-transform[:3, 3])
    return dict(hit=True, world_point=point.tolist(), source_id=identity,
                source=receipt["scene_metadata"]["sources"][str(identity)],
                limits="Point on decoded static surface under proposed camera; not registered to video or a mission controller.")


def fit_camera(specification):
    """Refine supplied landmark correspondences; do not invent correspondences."""
    from scipy.optimize import least_squares
    initial = specification["initial_camera"]
    points = np.asarray([x["world"] for x in specification["landmarks"]], dtype=float)
    pixels = np.asarray([x["pixel"] for x in specification["landmarks"]], dtype=float)
    if (len(points) < 6 or points.shape != (len(points), 3)
            or pixels.shape != (len(points), 2) or not np.isfinite(points).all()
            or not np.isfinite(pixels).all()):
        raise ValueError("at least six finite 3D/2D correspondences required")
    if np.linalg.matrix_rank(points-points.mean(axis=0)) < 3:
        raise ValueError("planar/collinear landmark fit is ambiguous; supply landmarks at different depths")
    if np.linalg.matrix_rank(pixels-pixels.mean(axis=0)) < 2:
        raise ValueError("image landmarks do not constrain a two-dimensional view")
    fit_fov = specification.get("fit_field_of_view", False)
    seed = [*initial["eye"], initial.get("yaw", 0), initial.get("pitch", 0), initial.get("roll", 0)]
    if fit_fov:
        seed.append(initial["vertical_fov_degrees"])

    def candidate(values):
        result = dict(initial, eye=values[:3].tolist(), yaw=float(values[3]),
                      pitch=float(values[4]), roll=float(values[5]))
        if fit_fov:
            result["vertical_fov_degrees"] = float(values[6])
        return result

    def residual(values):
        projected, depths = project(points, candidate(values))
        if not np.isfinite(projected).all():
            return np.full(len(points)*3, 1e6)
        return np.concatenate([(projected-pixels).ravel(), np.maximum(0.1-depths, 0)*1000])

    lower = [-np.inf]*6 + ([6] if fit_fov else [])
    upper = [np.inf]*6 + ([169] if fit_fov else [])
    result = least_squares(residual, seed, bounds=(lower, upper), loss="soft_l1", max_nfev=1000)
    camera = candidate(result.x)
    projected, depths = project(points, camera)
    errors = np.linalg.norm(projected-pixels, axis=1)
    held_out = []
    for landmark in specification.get("held_out_landmarks", []):
        projected, z = project([landmark["world"]], camera)
        held_out.append(dict(id=landmark.get("id"), error_pixels=float(np.linalg.norm(projected[0]-landmark["pixel"])),
                             in_front=bool(z[0] > camera.get("near", 0.1))))
    return dict(camera=camera, converged=bool(result.success), fit_errors_pixels=errors.tolist(),
                all_fit_points_in_front=bool(np.all(depths > camera.get("near", 0.1))),
                held_out=held_out, registration_status="candidate; correspondence identity and held-out agreement require review",
                limits="Low training error does not validate landmark identities, field of view, scene completeness or a safe player pose.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    actions = parser.add_subparsers(dest="action", required=True)
    renderer = actions.add_parser("render")
    renderer.add_argument("--scene", type=Path, required=True)
    renderer.add_argument("--camera", type=Path, required=True)
    renderer.add_argument("--output", type=Path, required=True)
    renderer.add_argument("--features", type=Path)
    picker = actions.add_parser("pick")
    picker.add_argument("--render", type=Path, required=True)
    picker.add_argument("--pixel", type=int, nargs=2, required=True)
    fitter = actions.add_parser("fit")
    fitter.add_argument("--landmarks", type=Path, required=True)
    fitter.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.action == "render":
        result = render(args.scene, read_json(args.camera), args.output,
                        read_json(args.features) if args.features else None)
    elif args.action == "pick":
        result = pick(args.render, *args.pixel)
    else:
        result = fit_camera(read_json(args.landmarks))
        write_json(args.output, result)
    print(json.dumps(result, allow_nan=False))


if __name__ == "__main__":
    main()
