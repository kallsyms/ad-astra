#!/usr/bin/env python3
"""Inspect one recovered PS3 HK2012 local convex vertex-stream profile.

This deliberately accepts only the single-section 0x11 record profile found in
Will Current72 shape80ce0a94 and retained Dust assets. Odd vertex counts have
one zero BE32 padding word before the next eight-byte storage unit. It recovers
hull vertices and supporting faces. It does not model the runtime convex
margin, select active layers, or certify a player landing. Three-vertex records
in that same stream are retained separately; their face orientation and runtime
margin remain unqualified. Triangle sections and mixed compressed meshes stay
unsupported.
"""
import argparse
import hashlib
import json
import math
from pathlib import Path
import struct

try:
    from .package_havok_convex import packfile, top_faces
except ImportError:
    from package_havok_convex import packfile, top_faces


def decode_vertex_stream(raw, minimum, maximum):
    if not raw or len(raw) % 4:
        raise ValueError("unsupported local convex vertex extent")
    vertices = []
    for offset in range(0, len(raw), 4):
        value, = struct.unpack_from(">I", raw, offset)
        packed = (value & 0x7FF, (value >> 11) & 0x7FF, value >> 22)
        denominators = (0x7FF, 0x7FF, 0x3FF)
        vertices.append([minimum[axis] + packed[axis] / denominators[axis]
                         * (maximum[axis] - minimum[axis]) for axis in range(3)])
    return vertices


def local_convex_shapes(blob):
    data, fixups, classes = packfile(blob)
    if classes != [{"offset": 0, "name": "hkpBvCompressedMeshShape"}]:
        raise ValueError("unsupported local convex container")
    origin = data["start"]

    def word(offset):
        if offset < 0 or offset + 4 > data["local"]:
            raise ValueError("local convex field outside serialized data")
        return struct.unpack_from(">I", blob, origin + offset)[0]

    def extent(field, stride):
        count = word(field + 4)
        target = fixups.get(field)
        if not count or target is None or target + count * stride > data["local"]:
            raise ValueError("unsupported local convex array extent")
        return target, count

    if blob[origin + 0x1C:origin + 0x20] != bytes.fromhex("06010100"):
        raise ValueError("unsupported local convex record profile")
    minimum = struct.unpack_from(">3f", blob, origin + 0x60)
    maximum = struct.unpack_from(">3f", blob, origin + 0x70)
    if (not all(math.isfinite(value) for value in minimum + maximum)
            or any(minimum[axis] >= maximum[axis] for axis in range(3))):
        raise ValueError("nonfinite or unordered local convex bounds")
    section, section_count = extent(0x8C, 96)
    primitives, primitive_count = extent(0x98, 4)
    records, record_count = extent(0xA4, 2)
    vertices, vertex_words = extent(0xBC, 8)
    if (section_count != 1 or word(0xB4) != 0
            or record_count != primitive_count * 2
            or word(section + 72) != 0 or word(section + 76) != 0
            or word(section + 80) != primitive_count
            or blob[origin + section + 88] != 0
            or blob[origin + section + 89] != record_count):
        raise ValueError("unsupported section or primitive pairing")

    shapes, decoded, planar_records = [], [], []
    consumed_words = 0
    for index in range(primitive_count):
        record_offset = records + index * 4
        info, first_word = struct.unpack_from(">2H", blob, origin + record_offset)
        count, kind = info >> 8, info & 0xFF
        stored_words = (count + 1) // 2
        proxy = blob[origin + primitives + index * 4:
                     origin + primitives + index * 4 + 4]
        if (kind != 0x11 or count < 3 or count > 128
                or first_word != consumed_words
                or first_word + stored_words > vertex_words
                or proxy[1] != proxy[2] or proxy[2] != proxy[3]):
            raise ValueError("unsupported local convex primitive record")
        vertex_offset = vertices + first_word * 8
        raw = blob[origin + vertex_offset:origin + vertex_offset + count * 4]
        padding = blob[origin + vertex_offset + count * 4:
                       origin + vertex_offset + stored_words * 8]
        if padding not in (b"", bytes(4)):
            raise ValueError("unsupported local convex vertex padding")
        points = decode_vertex_stream(raw, minimum, maximum)
        decoded.extend(points)
        consumed_words += stored_words
        record = dict(index=index, record_offset=origin + record_offset,
                      source_record_hex=blob[origin + record_offset:
                                             origin + record_offset + 4].hex(),
                      source_proxy_hex=proxy.hex(), vertex_count=count,
                      vertex_offset=origin + vertex_offset,
                      source_vertex_hex=raw.hex(),
                      source_padding_hex=padding.hex(), vertices=points)
        if count == 3:
            first_edge = [points[1][axis] - points[0][axis] for axis in range(3)]
            second_edge = [points[2][axis] - points[0][axis] for axis in range(3)]
            normal = (first_edge[1] * second_edge[2] - first_edge[2] * second_edge[1],
                      first_edge[2] * second_edge[0] - first_edge[0] * second_edge[2],
                      first_edge[0] * second_edge[1] - first_edge[1] * second_edge[0])
            if math.hypot(*normal) < 1e-7:
                raise ValueError("degenerate three-vertex local convex record")
            # Three points have no enclosed hull interior to orient a support
            # face. Preserve them and validate their storage/bounds, but do not
            # feed them to top_faces or infer collision sidedness/margin.
            planar_records.append(dict(record, support_face_qualified=False))
        else:
            shapes.append(record)
    if consumed_words != vertex_words:
        raise ValueError("local convex stream is not fully consumed")
    actual_minimum = [min(point[axis] for point in decoded) for axis in range(3)]
    actual_maximum = [max(point[axis] for point in decoded) for axis in range(3)]
    if any(abs(actual - expected) > 0.000001 for actual, expected in
           zip(actual_minimum + actual_maximum, minimum + maximum)):
        raise ValueError("local convex vertices disagree with authored endpoints")
    return shapes, dict(authored_minimum=minimum, authored_maximum=maximum,
                        decoded_minimum=actual_minimum, decoded_maximum=actual_maximum,
                        data_section_offset=origin, section_offset=origin + section,
                        primitive_count=primitive_count,
                        convex_primitive_count=len(shapes),
                        excluded_planar_records=planar_records)


def transform_points(points, translation, rotation, scale):
    if (not all(math.isfinite(value) for value in translation + rotation + scale)
            or any(value <= 0 for value in scale)
            or abs(sum(value * value for value in rotation) - 1) > 0.00001):
        raise ValueError("unsupported local convex world transform")
    x, y, z, w = rotation
    matrix = ((1 - 2 * (y * y + z * z), 2 * (x * y - z * w), 2 * (x * z + y * w)),
              (2 * (x * y + z * w), 1 - 2 * (x * x + z * z), 2 * (y * z - x * w)),
              (2 * (x * z - y * w), 2 * (y * z + x * w), 1 - 2 * (x * x + y * y)))
    return [[translation[axis] + sum(matrix[axis][column] * scale[column]
                                    * point[column] for column in range(3))
             for axis in range(3)] for point in points]


def export(blob, translation, rotation, scale, minimum_clearance=0.5):
    shapes, bounds = local_convex_shapes(blob)
    faces = []
    for shape in shapes:
        points = transform_points(shape["vertices"], translation, rotation, scale)
        # The stream's runtime convex margin is unresolved. Zero here means
        # no margin correction is applied to the recovered vertex face.
        for face in top_faces(dict(offset=shape["index"], vertices=points, convex_radius=0)):
            if face["xy_edge_clearance"] >= minimum_clearance:
                face.pop("convex_radius")
                faces.append(dict(**face, world_vertices=points, source=shape))
    return dict(format_version=1,
                profile="PS3 hk_2012.2.0-r1 single-section 0x11 local convex stream",
                sha256=hashlib.sha256(blob).hexdigest(), bounds_validation=bounds,
                translation=translation, rotation=rotation, scale=scale,
                runtime_convex_margin=None, player_root_origin=None,
                scope="Recovered hull faces only; collision margin, active layers, clearance above the face and guarded native settling are separate evidence.",
                top_faces=faces)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("resource", type=Path)
    parser.add_argument("--translation", type=float, nargs=3, default=[0, 0, 0])
    parser.add_argument("--rotation", type=float, nargs=4, default=[0, 0, 0, 1])
    parser.add_argument("--scale", type=float, nargs=3, default=[1, 1, 1])
    parser.add_argument("--minimum-clearance", type=float, default=0.5)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if not math.isfinite(args.minimum_clearance) or args.minimum_clearance < 0:
        parser.error("minimum clearance must be finite and nonnegative")
    result = export(args.resource.read_bytes(), args.translation, args.rotation,
                    args.scale, args.minimum_clearance)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(primitives=result["bounds_validation"]["primitive_count"],
                          top_faces=len(result["top_faces"]))))


if __name__ == "__main__":
    main()
