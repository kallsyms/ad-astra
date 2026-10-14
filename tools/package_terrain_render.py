#!/usr/bin/env python3
"""Inspect the bounded PS3 80801b2e terrain render profile.

This decodes render vertices and restarted triangle strips, not collision.
The observed profile has an eight-byte signed-short vertex and terrain mode3.
Decoded bounds must independently reproduce the authored bounds. Native
collision, other scene objects, animation and loaded Current remain unproved.
Tile coordinates and authored XY offsets can differ; that unnamed delta is
retained as metadata, while all six bounds still validate the transform.
"""
import argparse
import hashlib
import json
import math
from pathlib import Path
import struct


def decode_vertices(root, positions):
    if len(root) < 192 or struct.unpack_from(">I", root)[0] != len(root):
        raise ValueError("terrain resource length mismatch")
    if not positions or len(positions) % 8:
        raise ValueError("terrain position extent is not an eight-byte vertex array")
    minimum = struct.unpack_from(">3f", root, 16)
    maximum = struct.unpack_from(">3f", root, 32)
    offsets = struct.unpack_from(">4f", root, 48)
    tile_x, tile_y, mode = struct.unpack_from(">hhI", root, 64)
    if mode != 3 or not all(math.isfinite(value) for value in minimum + maximum + offsets):
        raise ValueError("unsupported terrain mode or nonfinite transform")
    tile_offsets = (tile_x * 4096 + 32768, tile_y * 4096 + 32768)
    # Trenchway's declared mode3 resource 8129a257 has Y offset -18 while
    # tile (4, -8) predicts zero. Its complete vertex buffer reproduces all
    # authored endpoints using the offsets above. Do not replace this source
    # transform with the tile-derived value or assign a purpose to the delta.
    tile_offset_delta = [actual - expected for actual, expected in
                         zip(offsets[:2], tile_offsets)]
    packed = list(struct.iter_unpack(">4h", positions))
    if any(vertex[3] not in (0, 1) for vertex in packed):
        raise ValueError("unsupported terrain height carry")
    vertices = [((x + offsets[0]) / 64,
                 (y + offsets[1]) / 64,
                 (z + carry * 65536 + offsets[2]) / 8192 + offsets[3] * 8)
                for x, y, z, carry in packed]
    decoded_minimum = tuple(min(vertex[axis] for vertex in vertices) for axis in range(3))
    decoded_maximum = tuple(max(vertex[axis] for vertex in vertices) for axis in range(3))
    if any(abs(actual - expected) > 0.0001
           for actual, expected in zip(decoded_minimum + decoded_maximum,
                                       minimum + maximum)):
        raise ValueError("decoded terrain vertices disagree with authored bounds")
    return vertices, packed, dict(minimum=minimum, maximum=maximum,
                                 decoded_minimum=decoded_minimum,
                                 decoded_maximum=decoded_maximum,
                                 offsets=offsets, tile=[tile_x, tile_y], mode=mode,
                                 tile_offsets=tile_offsets,
                                 tile_offset_delta=tile_offset_delta)


def strip_triangles(indices, vertex_count):
    if len(indices) % 2:
        raise ValueError("terrain index extent is not a big-endian uint16 array")
    window = []
    parity = 0
    for offset, (index,) in enumerate(struct.iter_unpack(">H", indices)):
        if index == 0xFFFF:
            window.clear()
            parity = 0
            continue
        if index >= vertex_count:
            raise ValueError("terrain index outside vertex array")
        window.append(index)
        if len(window) < 3:
            continue
        window = window[-3:]
        triangle = (window[0], window[1], window[2]) if parity % 2 == 0 else (
            window[1], window[0], window[2])
        parity += 1
        # Degenerates still consume strip parity.
        if len(set(triangle)) == 3:
            yield offset * 2, triangle


def turn(a, b, point):
    return ((b[0] - a[0]) * (point[1] - a[1])
            - (b[1] - a[1]) * (point[0] - a[0]))


def surface_triangle(points):
    a, b, c = points
    u = [b[axis] - a[axis] for axis in range(3)]
    v = [c[axis] - a[axis] for axis in range(3)]
    normal = [u[1] * v[2] - u[2] * v[1],
              u[2] * v[0] - u[0] * v[2],
              u[0] * v[1] - u[1] * v[0]]
    length = math.sqrt(sum(value * value for value in normal))
    if length < 1e-7 or abs(turn(a, b, c)) < 1e-7:
        return None
    center = [sum(point[axis] for point in points) / 3 for axis in range(3)]
    clearance = min(abs(turn(left, right, center))
                    / math.hypot(right[0] - left[0], right[1] - left[1])
                    for left, right in zip(points, points[1:] + points[:1]))
    return dict(center=center, normal=[value / length for value in normal],
                xy_edge_clearance=clearance)


def plane_height(points, xy):
    area = turn(*points)
    if abs(area) < 1e-7:
        return None
    weights = [turn(points[1], points[2], xy) / area,
               turn(points[2], points[0], xy) / area,
               turn(points[0], points[1], xy) / area]
    if min(weights) < -1e-7:
        return None
    return sum(weight * point[2] for weight, point in zip(weights, points))


def clip_height(polygon, height, above):
    result = []
    for left, right in zip(polygon, polygon[1:] + polygon[:1]):
        left_inside = left[2] >= height if above else left[2] <= height
        right_inside = right[2] >= height if above else right[2] <= height
        if left_inside:
            result.append(left)
        if left_inside != right_inside:
            fraction = (height - left[2]) / (right[2] - left[2])
            result.append(tuple(left[axis] + fraction * (right[axis] - left[axis])
                                for axis in range(3)))
    return result


def polygon_distance(xy, polygon):
    signs = [turn(left, right, xy)
             for left, right in zip(polygon, polygon[1:] + polygon[:1])]
    if len(polygon) >= 3 and (max(signs) <= 1e-7 or min(signs) >= -1e-7):
        return 0
    distances = []
    for left, right in zip(polygon, polygon[1:] + polygon[:1]):
        dx, dy = right[0] - left[0], right[1] - left[1]
        length_squared = dx * dx + dy * dy
        fraction = 0 if length_squared == 0 else max(0, min(1,
            ((xy[0] - left[0]) * dx + (xy[1] - left[1]) * dy) / length_squared))
        distances.append(math.hypot(xy[0] - left[0] - fraction * dx,
                                    xy[1] - left[1] - fraction * dy))
    return min(distances)


def footprint_support(triangles, xy, radius, reference_height,
                      maximum_height_delta=0.4, minimum_normal_z=0.9):
    """Prove square coverage across adjoining source triangles.

    Internal triangle seams are not floor edges. A vertical sweep checks the
    complete clipped polygon union between every vertex and edge intersection.
    This is finite geometry only; active collision and native standing are not
    inferred. The caller separately checks obstacles and remaining layers.
    """
    values = [*xy, radius, reference_height, maximum_height_delta, minimum_normal_z]
    if (len(xy) != 2 or not all(math.isfinite(v) for v in values)
            or radius <= 0 or maximum_height_delta < 0
            or not 0 < minimum_normal_z <= 1):
        raise ValueError("invalid footprint support query")
    bounds = [xy[0] - radius, xy[0] + radius, xy[1] - radius, xy[1] + radius]

    def clip(polygon, axis, bound, above):
        result = []
        for left, right in zip(polygon, polygon[1:] + polygon[:1]):
            a, b = left[axis] - bound, right[axis] - bound
            inside_a = a >= 0 if above else a <= 0
            inside_b = b >= 0 if above else b <= 0
            if inside_a:
                result.append(left)
            if inside_a != inside_b:
                fraction = a / (a - b)
                result.append([left[i] + fraction * (right[i] - left[i]) for i in range(3)])
        return result

    polygons, support_indices = [], []
    for index, points in enumerate(triangles):
        if len(points) != 3 or not all(math.isfinite(v) for p in points for v in p):
            raise ValueError("invalid footprint source triangle")
        face = surface_triangle(points)
        if face is None or face["normal"][2] < minimum_normal_z:
            continue
        polygon = [list(p) for p in points]
        for axis, low, high in [(0, bounds[0], bounds[1]), (1, bounds[2], bounds[3])]:
            polygon = clip(polygon, axis, low, True)
            if not polygon:
                break
            polygon = clip(polygon, axis, high, False)
            if not polygon:
                break
        if (len(polygon) < 3
                or any(abs(p[2] - reference_height) > maximum_height_delta for p in polygon)):
            continue
        polygons.append(polygon)
        support_indices.append(index)

    edges = [(a, b) for polygon in polygons
             for a, b in zip(polygon, polygon[1:] + polygon[:1])]
    critical = {bounds[0], bounds[1]}
    for a, b in edges:
        critical.update([a[0], b[0]])
    for index, (a, b) in enumerate(edges):
        dx, dy = b[0] - a[0], b[1] - a[1]
        for c, d in edges[index + 1:]:
            ex, ey = d[0] - c[0], d[1] - c[1]
            denominator = dx * ey - dy * ex
            if abs(denominator) < 1e-12:
                continue
            fraction = ((c[0] - a[0]) * ey - (c[1] - a[1]) * ex) / denominator
            other = ((c[0] - a[0]) * dy - (c[1] - a[1]) * dx) / denominator
            if 0 <= fraction <= 1 and 0 <= other <= 1:
                critical.add(a[0] + fraction * dx)

    def covered_at(x):
        intervals = []
        for polygon in polygons:
            crossings = []
            for a, b in zip(polygon, polygon[1:] + polygon[:1]):
                if min(a[0], b[0]) < x < max(a[0], b[0]):
                    crossings.append(a[1] + (x - a[0]) * (b[1] - a[1]) / (b[0] - a[0]))
            if crossings:
                intervals.append((min(crossings), max(crossings)))
        reached = bounds[2]
        for low, high in sorted(intervals):
            if low > reached + 1e-7:
                return False
            reached = max(reached, high)
        return reached >= bounds[3] - 1e-7

    intervals = []
    ordered = sorted(critical)
    for left, right in zip(ordered, ordered[1:]):
        if right - left <= 1e-10:
            continue
        covered = covered_at((left + right) / 2)
        intervals.append(dict(minimum_x=left, maximum_x=right, covered=covered))
    return dict(supported=bool(polygons) and all(v["covered"] for v in intervals),
                footprint_bounds=bounds, reference_height=reference_height,
                radius=radius, support_triangle_indices=support_indices,
                clipped_polygons=polygons, sweep_intervals=intervals,
                scope="Source polygon coverage only; no native collision or layer qualification.")


def export(root, positions, indices, near, radius=15, minimum_clearance=1, limit=5,
           lod_height_tolerance=0.1):
    if radius <= 0 or minimum_clearance < 0 or limit < 1 or lod_height_tolerance < 0:
        raise ValueError("invalid terrain survey limits")
    if not all(math.isfinite(value)
               for value in list(near) + [radius, minimum_clearance, lod_height_tolerance]):
        raise ValueError("nonfinite terrain survey limits")
    vertices, packed, bounds = decode_vertices(root, positions)
    triangles = [(offset, ids, [vertices[index] for index in ids])
                 for offset, ids in strip_triangles(indices, len(vertices))]
    candidates = []
    for offset, ids, points in triangles:
        surface = surface_triangle(points)
        if surface is None or surface["normal"][2] < 0.95:
            continue
        distance = math.hypot(surface["center"][0] - near[0],
                              surface["center"][1] - near[1])
        if distance > radius or surface["xy_edge_clearance"] < minimum_clearance:
            continue
        candidates.append(dict(index_end_offset=offset, indices=ids, vertices=points,
                               packed_vertices=[packed[index] for index in ids],
                               distance_to_query=distance, **surface))
    candidates.sort(key=lambda candidate: candidate["distance_to_query"])
    candidates = candidates[:limit]
    for candidate in candidates:
        xy = candidate["center"][:2]
        heights = []
        for offset, ids, points in triangles:
            height = plane_height(points, xy)
            if height is not None:
                surface = surface_triangle(points)
                heights.append(dict(z=height, normal=surface["normal"],
                                    index_end_offset=offset, indices=ids))
        anchor_z = candidate["center"][2]
        # Keep the selected level. A ceiling, upper bridge or steep overlap
        # cannot promote this candidate to a different surface. Detail-level
        # reconciliation is limited to nearby, upward supporting triangles.
        nearby_supports = [height for height in heights
                           if height["normal"][2] >= 0.95
                           and abs(height["z"] - anchor_z) <= lod_height_tolerance + 1e-7]
        highest = max(height["z"] for height in nearby_supports)
        candidate["overlapping_render_surfaces"] = sorted(heights, key=lambda height: height["z"])
        candidate["anchor_render_z"] = anchor_z
        candidate["lod_height_tolerance"] = lod_height_tolerance
        candidate["reconciled_upward_render_surfaces"] = nearby_supports
        candidate["candidate_xyz"] = xy + [highest + 0.1]
        nearby = []
        for offset, ids, points in triangles:
            polygon = clip_height(points, highest + 0.2, True)
            if len(polygon) < 2:
                continue
            polygon = clip_height(polygon, highest + 2.2, False)
            if len(polygon) >= 2:
                nearby.append(dict(xy_distance=polygon_distance(xy, polygon),
                                   index_end_offset=offset, indices=ids))
        nearby.sort(key=lambda obstacle: obstacle["xy_distance"])
        candidate["nearest_terrain_in_z_plus_0_2_to_2_2"] = nearby[:3]
        candidate["standing_band_obstruction_within_0_5m"] = bool(
            nearby and nearby[0]["xy_distance"] <= 0.5)
    return dict(format_version=1, profile="PS3 80801b2e mode3 render terrain",
                scope="Render support only. Collision, activation, animation, other scene objects and loaded Current are unverified; overlapping render surfaces may include multiple detail levels.",
                sha256={"root": hashlib.sha256(root).hexdigest(),
                        "positions": hashlib.sha256(positions).hexdigest(),
                        "indices": hashlib.sha256(indices).hexdigest()},
                vertex_count=len(vertices), triangle_count=len(triangles),
                bounds_validation=bounds, query_xy=near, candidates=candidates)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("root", type=Path)
    parser.add_argument("positions", type=Path)
    parser.add_argument("indices", type=Path)
    parser.add_argument("--near", type=float, nargs=2, required=True, metavar=("X", "Y"))
    parser.add_argument("--radius", type=float, default=15)
    parser.add_argument("--minimum-clearance", type=float, default=1)
    parser.add_argument("--limit", type=int, default=5)
    parser.add_argument("--lod-height-tolerance", type=float, default=0.1,
                        help="Reconcile only upward support within this height of the selected triangle")
    parser.add_argument("--output", type=Path)
    args = parser.parse_args()
    try:
        result = export(args.root.read_bytes(), args.positions.read_bytes(),
                        args.indices.read_bytes(), args.near, args.radius,
                        args.minimum_clearance, args.limit, args.lod_height_tolerance)
    except ValueError as error:
        parser.error(str(error))
    rendered = json.dumps(result, indent=2) + "\n"
    if args.output:
        args.output.write_text(rendered)
    else:
        print(rendered, end="")


if __name__ == "__main__":
    main()
