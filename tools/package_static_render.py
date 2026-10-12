#!/usr/bin/env python3
"""Inspect the constrained PS3 static model render path used by Asylum.

80801ac6 descriptor -> 808008b4 instance row -> 80801ab5 model meshes.
Vertices use BE signed16 XYZ/32767 and mesh scale/shift, then the full instance
matrix. This is render geometry in the model-instance frame, not collision.
Join the owning placement transform and loaded Current separately.
"""
import argparse
import hashlib
import json
import math
from pathlib import Path
import struct

try:
    from . import package_sensor_catalog as package
    from .package_terrain_render import clip_height, polygon_distance, surface_triangle
except ImportError:
    import package_sensor_catalog as package
    from package_terrain_render import clip_height, polygon_distance, surface_triangle


def decode_positions(raw, stride, scale, shift, matrix):
    if stride not in (8, 12) or not raw or len(raw) % stride:
        raise ValueError("unsupported static position stride or extent")
    if not all(math.isfinite(value) for value in list(scale) + list(shift) + list(matrix)):
        raise ValueError("nonfinite static model transform")
    if any(abs(matrix[index] - expected) > 0.0001
           for index, expected in [(3, 0), (7, 0), (11, 0), (15, 1)]):
        raise ValueError("unsupported static projective transform")
    packed = [struct.unpack_from(">3h", raw, offset)
              for offset in range(0, len(raw), stride)]
    local = [[value / 32767 * scale[axis] + shift[axis]
              for axis, value in enumerate(vertex)] for vertex in packed]
    vertices = [tuple(matrix[12 + axis]
                      + sum(point[column] * matrix[column * 4 + axis]
                            for column in range(3))
                      for axis in range(3)) for point in local]
    return vertices, packed


def triangle_indices(raw, vertex_count):
    if not raw or len(raw) % 6:
        raise ValueError("unsupported static uint16 triangle-list extent")
    for offset in range(0, len(raw), 6):
        indices = struct.unpack_from(">3H", raw, offset)
        if any(index >= vertex_count for index in indices):
            raise ValueError("static index outside vertex array")
        if len(set(indices)) == 3:
            yield offset, indices


def validate_bounds(vertices, minimum, maximum):
    if (len(minimum) != 3 or len(maximum) != 3
            or not all(math.isfinite(value) for value in list(minimum) + list(maximum))
            or any(minimum[axis] > maximum[axis] for axis in range(3))):
        raise ValueError("nonfinite or unordered static authored bounds")
    if not vertices or not all(math.isfinite(value) for point in vertices for value in point):
        raise ValueError("empty or nonfinite static vertices")
    actual_minimum = [min(point[axis] for point in vertices) for axis in range(3)]
    actual_maximum = [max(point[axis] for point in vertices) for axis in range(3)]
    if any(actual_minimum[axis] < minimum[axis] - 0.002
           or actual_maximum[axis] > maximum[axis] + 0.002 for axis in range(3)):
        raise ValueError("static vertices escape authored bounds")
    # XY bounds can conservatively enclose the rotated object. Z endpoints
    # independently constrain the quantizer and instance height for this profile.
    if abs(actual_minimum[2] - minimum[2]) > 0.002 or abs(actual_maximum[2] - maximum[2]) > 0.002:
        raise ValueError("static decoded Z endpoints disagree with authored bounds")
    return dict(authored_minimum=minimum, authored_maximum=maximum,
                decoded_minimum=actual_minimum, decoded_maximum=actual_maximum)


def model_triangles(tags, descriptor, instance_index=0):
    sources = {}

    def resource(tag, expected=None):
        if tag not in tags:
            raise ValueError(f"missing static model resource {tag:08x}")
        reference, blob, filename = tags[tag]
        if expected is not None and reference != expected:
            raise ValueError(f"unexpected static class for {tag:08x}")
        sources[f"{tag:08x}"] = dict(reference=f"{reference:08x}", filename=filename,
                                    sha256=hashlib.sha256(blob).hexdigest())
        return blob

    description = resource(descriptor, 0x80801AC6)
    if len(description) != 32:
        raise ValueError("unsupported static descriptor extent")
    root_tag, row_index = struct.unpack_from(">2I", description, 4)
    root = resource(root_tag, 0x808008B4)
    if package.word(root, 0) != len(root):
        raise ValueError("static root size mismatch")
    rows = package.array(root, 4, 0x808004BA, 96)
    if row_index >= len(rows):
        raise ValueError("static descriptor row outside root")
    row = rows[row_index]
    matrices = package.array(root, row + 4, 0x80800175, 64)
    mesh_refs = package.array(root, row + 20, 0x808043A5, 4)
    if len(matrices) != len(mesh_refs) or not 0 <= instance_index < len(matrices):
        raise ValueError("unsupported static instance/mesh pairing")
    matrix_offset = matrices[instance_index]
    matrix = struct.unpack_from(">16f", root, matrix_offset)
    mesh_tag = package.word(root, mesh_refs[instance_index])
    mesh = resource(mesh_tag, 0x80801AB5)
    if package.word(mesh, 0) != len(mesh):
        raise ValueError("static mesh size mismatch")
    all_vertices, triangles = [], []
    for mesh_index, mesh_row in enumerate(package.array(mesh, 8, 0x80801BBF, 144)):
        scale = struct.unpack_from(">3f", mesh, mesh_row)
        shift = struct.unpack_from(">3f", mesh, mesh_row + 16)
        position_header_tag = package.word(mesh, mesh_row + 48)
        index_header_tag = package.word(mesh, mesh_row + 64)
        position_header = resource(position_header_tag)
        index_header = resource(index_header_tag)
        if len(position_header) != 12 or position_header[8:] != bytes.fromhex("beefcafe"):
            raise ValueError("unsupported static position header")
        if (len(index_header) != 12 or index_header[:4] != bytes.fromhex("01000000")
                or index_header[8:] != bytes.fromhex("deadcafe")):
            raise ValueError("unsupported static index header")
        position_tag = tags[position_header_tag][0]
        index_tag = tags[index_header_tag][0]
        positions = resource(position_tag)
        indices = resource(index_tag)
        stride = package.word(position_header, 4)
        if package.word(position_header, 0) != len(positions) or package.word(index_header, 4) != len(indices):
            raise ValueError("static buffer/header size mismatch")
        vertices, packed = decode_positions(positions, stride, scale, shift, matrix)
        all_vertices.extend(vertices)
        for offset, ids in triangle_indices(indices, len(vertices)):
            triangles.append(dict(mesh_index=mesh_index, mesh_row_offset=mesh_row,
                                  vertex_resource=f"{position_tag:08x}",
                                  index_resource=f"{index_tag:08x}", index_offset=offset,
                                  source_index_hex=indices[offset:offset + 6].hex(),
                                  indices=ids, vertices=[vertices[index] for index in ids],
                                  packed_vertices=[packed[index] for index in ids],
                                  source_vertex_hex=[positions[index * stride:(index + 1) * stride].hex()
                                                     for index in ids],
                                  vertex_stride=stride, scale=scale, shift=shift))
    if not all_vertices:
        raise ValueError("static model has no vertices")
    bounds = validate_bounds(all_vertices, struct.unpack_from(">3f", root, row + 48),
                             struct.unpack_from(">3f", root, row + 64))
    return triangles, dict(descriptor=f"{descriptor:08x}", model=f"{root_tag:08x}",
                           model_row_index=row_index, model_row_offset=row,
                           instance_index=instance_index, instance_matrix_offset=matrix_offset,
                           instance_matrix=matrix, mesh=f"{mesh_tag:08x}",
                           bounds_validation=bounds, sources=sources)


def export(tags, descriptor, near, radius=15, minimum_clearance=0.5, limit=5,
           instance_index=0, z_range=None):
    if (radius <= 0 or minimum_clearance < 0 or limit < 1
            or not all(math.isfinite(value) for value in list(near) + [radius, minimum_clearance])):
        raise ValueError("invalid static render survey limits")
    if z_range is not None and (len(z_range) != 2 or z_range[0] > z_range[1]
                               or not all(math.isfinite(value) for value in z_range)):
        raise ValueError("invalid static render height scope")
    triangles, provenance = model_triangles(tags, descriptor, instance_index)
    candidates = []
    for triangle in triangles:
        surface = surface_triangle(triangle["vertices"])
        if surface is None or surface["normal"][2] < 0.95:
            continue
        if z_range is not None and not z_range[0] <= surface["center"][2] <= z_range[1]:
            continue
        distance = math.hypot(surface["center"][0] - near[0], surface["center"][1] - near[1])
        if distance > radius or surface["xy_edge_clearance"] < minimum_clearance:
            continue
        candidates.append(dict(**triangle, **surface, distance_to_query=distance))
    candidates.sort(key=lambda candidate: candidate["distance_to_query"])
    candidates = candidates[:limit]
    for candidate in candidates:
        xy, floor = candidate["center"][:2], candidate["center"][2]
        candidate["candidate_xyz"] = xy + [floor + 0.1]
        obstacles = []
        for triangle in triangles:
            polygon = clip_height(triangle["vertices"], floor + 0.2, True)
            if len(polygon) < 2:
                continue
            polygon = clip_height(polygon, floor + 2.2, False)
            if len(polygon) >= 2:
                obstacles.append(dict(xy_distance=polygon_distance(xy, polygon),
                                      mesh_index=triangle["mesh_index"],
                                      index_resource=triangle["index_resource"],
                                      index_offset=triangle["index_offset"]))
        obstacles.sort(key=lambda obstacle: obstacle["xy_distance"])
        candidate["nearest_model_geometry_in_standing_band"] = obstacles[:3]
        candidate["standing_band_obstruction_within_0_5m"] = bool(
            obstacles and obstacles[0]["xy_distance"] <= 0.5)
    return dict(format_version=1, profile="PS3 80801ac6/808008b4/80801ab5 static render model",
                scope="Model-instance render frame only. Owning placement transform, collision, other scene objects, activation, animation and required loaded Current need independent qualification.",
                query_xy=near, query_z_range=z_range,
                triangle_count=len(triangles), candidates=candidates, **provenance)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--descriptor", type=lambda value: int(value, 16), required=True)
    parser.add_argument("--instance", type=int, default=0)
    parser.add_argument("--near", type=float, nargs=2, required=True, metavar=("X", "Y"))
    parser.add_argument("--radius", type=float, default=15)
    parser.add_argument("--z-range", type=float, nargs=2, metavar=("MIN", "MAX"),
                        help="Restrict selected surfaces to the independently qualified height range")
    parser.add_argument("--minimum-clearance", type=float, default=0.5)
    parser.add_argument("--limit", type=int, default=5)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    tags = {}
    try:
        for directory in args.tags:
            for tag, entry in package.load_tags(directory).items():
                if tag in tags and tags[tag][:2] != entry[:2]:
                    raise ValueError(f"conflicting static source revision {tag:08x}")
                tags[tag] = entry
        result = export(tags, args.descriptor, args.near, args.radius,
                        args.minimum_clearance, args.limit, args.instance, args.z_range)
    except ValueError as error:
        parser.error(str(error))
    args.output.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
