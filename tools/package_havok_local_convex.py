#!/usr/bin/env python3
"""Inspect one recovered PS3 HK2012 local convex vertex-stream profile.

This accepts the 0x11 record profile found in Will Current72 shape80ce0a94,
retained Dust assets, and Scourge boarding shapes. The native consumer uses
each convex primitive's BVH leaf AABB, not the whole asset bounds. Odd vertex counts have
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


# Native0003cf40 and00da4918 constants, retained with the consumer fixture.
NODE_DOMAIN_SCALE = struct.unpack(">f", bytes.fromhex("3b90fdbc"))[0]
VERTEX_DOMAIN_SCALE = struct.unpack(">3f", bytes.fromhex("3a0010023a0010023a802008"))


def float32(value):
    return struct.unpack(">f", struct.pack(">f", value))[0]


def authored_endpoint_matches(actual, expected):
    """Retain the original small-value tolerance or two exact float32 ULPs.

    The native domain/vertex arithmetic rounds to float32. Retained Juncture
    shape8100a2cd closes every leaf and stream guard, but its decoded Y maximum
    differs from the serialized endpoint by two ULPs. Count adjacent float32
    values rather than widening one absolute epsilon across all magnitudes.
    """
    if not math.isfinite(actual) or not math.isfinite(expected):
        return False
    if abs(actual - expected) <= 0.000001:
        return True
    try:
        if float32(actual) != actual or float32(expected) != expected:
            return False
        actual_bits = struct.unpack(">I", struct.pack(">f", actual))[0]
        expected_bits = struct.unpack(">I", struct.pack(">f", expected))[0]
    except OverflowError:
        return False

    def ordered(bits):
        # IEEE sign-magnitude words become monotonic across negative values.
        return (~bits & 0xFFFFFFFF) if bits & 0x80000000 else bits ^ 0x80000000

    return abs(ordered(actual_bits) - ordered(expected_bits)) <= 2


def child_domain(parent, node):
    scale = [float32(float32(parent[1][axis] - parent[0][axis]) * NODE_DOMAIN_SCALE)
             for axis in range(3)]
    minimum = [float32(parent[0][axis] + scale[axis] * (node[axis] >> 4) ** 2)
               for axis in range(3)]
    maximum = [float32(parent[1][axis] - scale[axis] * (node[axis] & 15) ** 2)
               for axis in range(3)]
    if any(left > right for left, right in zip(minimum, maximum)):
        raise ValueError("local convex node produced inverted bounds")
    return minimum, maximum


def leaf_domains(nodes, domain, primitive_count):
    """Reconstruct all Axis4 leaf domains from the owning section's root."""
    if len(nodes) != primitive_count * 2 - 1:
        raise ValueError("local convex node tree has incomplete coverage")
    leaves, visited = {}, set()

    def visit(index, current_domain, path):
        if index >= len(nodes) or index in visited:
            raise ValueError("local convex node traversal escaped or repeated")
        visited.add(index)
        node = nodes[index]
        if not node[3] & 1:
            primitive = node[3] >> 1
            if primitive >= primitive_count or primitive in leaves:
                raise ValueError("local convex node tree has duplicate or outside primitive")
            leaves[primitive] = dict(index=index, domain=current_domain, path=path)
            return index + 1
        right = index + (node[3] & 254)
        if not index + 1 < right < len(nodes):
            raise ValueError("local convex node tree has invalid child skip")
        end = visit(index + 1, child_domain(current_domain, nodes[index + 1]), path + [index + 1])
        if end != right:
            raise ValueError("local convex left subtree does not end at right child")
        return visit(right, child_domain(current_domain, nodes[right]), path + [right])

    if visit(0, domain, [0]) != len(nodes) or leaves.keys() != set(range(primitive_count)):
        raise ValueError("local convex node tree does not cover all primitive leaves")
    return leaves


def decode_vertex_stream(raw, minimum, maximum):
    if not raw or len(raw) % 4:
        raise ValueError("unsupported local convex vertex extent")
    scale = [float32(float32(maximum[axis] - minimum[axis]) * VERTEX_DOMAIN_SCALE[axis])
             for axis in range(3)]
    vertices = []
    for offset in range(0, len(raw), 4):
        value, = struct.unpack_from(">I", raw, offset)
        packed = (value & 0x7FF, (value >> 11) & 0x7FF, value >> 22)
        point = [float32(minimum[axis] + packed[axis] * scale[axis]) for axis in range(3)]
        if any(point[axis] < minimum[axis] - 1e-5 or point[axis] > maximum[axis] + 1e-5
               for axis in range(3)):
            raise ValueError("local convex vertex escaped owning leaf domain")
        vertices.append(point)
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
    if word(0xB4) != 0 or record_count != primitive_count * 2:
        raise ValueError("unsupported section or primitive pairing")

    section_proof, record_domains = [], {}
    consumed_primitives = 0
    for index in range(section_count):
        offset = section + index * 96
        shared_info = word(offset + 76)
        primitive_info = word(offset + 80)
        first_record = shared_info >> 8
        first_primitive = primitive_info >> 8
        count = primitive_info & 0xFF
        packed_count = blob[origin + offset + 88]
        paired_record_count = blob[origin + offset + 89]
        if (word(offset + 72) != 0 or shared_info & 0xFF != 0
                or packed_count != 0 or count == 0
                or first_primitive != consumed_primitives
                or first_record != first_primitive * 2
                or paired_record_count != count * 2
                or first_primitive + count > primitive_count
                or first_record + paired_record_count > record_count):
            raise ValueError("unsupported section or primitive pairing")
        # Native000200c8 adds page*0x80000 to the global convex vertex pointer.
        # The retained0x11 fixtures all use page0; other pages stay unsupported.
        if blob[origin + offset + 92] != 0:
            raise ValueError("unsupported local convex vertex page")
        domain = [list(struct.unpack_from(">3f", blob, origin + offset + field))
                  for field in (16, 32)]
        if (not all(math.isfinite(value) for point in domain for value in point)
                or any(left > right for left, right in zip(*domain))
                or any(domain[0][axis] < minimum[axis] - 1e-5
                       or domain[1][axis] > maximum[axis] + 1e-5 for axis in range(3))):
            raise ValueError("local convex section domain outside authored bounds")
        nodes_start, node_count = extent(offset, 4)
        nodes = [blob[origin + nodes_start + node * 4:origin + nodes_start + (node + 1) * 4]
                 for node in range(node_count)]
        leaves = leaf_domains(nodes, domain, count)
        for local_primitive in range(count):
            primitive_index = first_primitive + local_primitive
            proxy_offset = origin + primitives + primitive_index * 4
            proxy = blob[proxy_offset:proxy_offset + 4]
            if (proxy[1] != proxy[2] or proxy[2] != proxy[3]
                    or proxy[0] & 1 or proxy[0] >= paired_record_count
                    or proxy[1] != leaves[local_primitive]["index"]):
                raise ValueError("local convex proxy does not identify its record and owning leaf")
            record_index = first_record // 2 + proxy[0] // 2
            if record_index in record_domains:
                raise ValueError("local convex paired record reused")
            record_domains[record_index] = dict(section_index=index, primitive_index=primitive_index,
                                                proxy_offset=proxy_offset, proxy_hex=proxy.hex(),
                                                **leaves[local_primitive])
        section_proof.append(dict(index=index, offset=origin + offset,
                                  source_hex=blob[origin + offset:origin + offset + 96].hex(),
                                  primitive_first=first_primitive, primitive_count=count,
                                  record_first=first_record, record_count=paired_record_count,
                                  domain=domain, node_offset=origin + nodes_start, node_count=node_count))
        consumed_primitives += count
    if (consumed_primitives != primitive_count
            or record_domains.keys() != set(range(primitive_count))):
        raise ValueError("local convex sections do not cover all primitive records")

    shapes, decoded, planar_records = [], [], []
    consumed_words = 0
    for index in range(primitive_count):
        record_offset = records + index * 4
        info, first_word = struct.unpack_from(">2H", blob, origin + record_offset)
        count, kind = info >> 8, info & 0xFF
        stored_words = (count + 1) // 2
        owning = record_domains[index]
        if (kind != 0x11 or count < 3 or count > 128
                or first_word != consumed_words
                or first_word + stored_words > vertex_words):
            raise ValueError("unsupported local convex primitive record")
        vertex_offset = vertices + first_word * 8
        raw = blob[origin + vertex_offset:origin + vertex_offset + count * 4]
        padding = blob[origin + vertex_offset + count * 4:
                       origin + vertex_offset + stored_words * 8]
        if padding not in (b"", bytes(4)):
            raise ValueError("unsupported local convex vertex padding")
        points = decode_vertex_stream(raw, *owning["domain"])
        decoded.extend(points)
        consumed_words += stored_words
        record = dict(index=index, record_offset=origin + record_offset,
                      source_record_hex=blob[origin + record_offset:
                                             origin + record_offset + 4].hex(),
                      source_proxy_hex=owning["proxy_hex"], vertex_count=count,
                      owning_leaf=owning,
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
    if any(not authored_endpoint_matches(actual, expected) for actual, expected in
           zip(actual_minimum + actual_maximum, minimum + maximum)):
        raise ValueError("local convex vertices disagree with authored endpoints")
    return shapes, dict(authored_minimum=minimum, authored_maximum=maximum,
                        decoded_minimum=actual_minimum, decoded_maximum=actual_maximum,
                        data_section_offset=origin, section_offset=origin + section,
                        sections=section_proof,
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
                profile="PS3 hk_2012.2.0-r1 partitioned 0x11 local convex stream",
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
