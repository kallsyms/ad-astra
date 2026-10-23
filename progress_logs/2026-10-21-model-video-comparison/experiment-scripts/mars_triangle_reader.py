# Private Mars floor investigation. Exact profile06000000 is separately pinned;
# all serialized array coverage, quantizer and six-endpoint checks remain.
# Support selection will retain only actual3-index primitives, never quad
# combinations. This file makes no emulator writes and changes no production tool.
"""Bounded offline PS3 static triangle survey, without native collision claims.

Section field order is independently described by Smithbox's HKX2 Autogen
hkcdStaticMeshTreeBaseSection and soulstruct-havok hk2014 type. Packed/shared
quantizers are independently described by Smithbox's hknpCollisionMeshBuilder.
Only the actual PS3 32-bit section layout, exact array extents, full section
coverage and decoded authored bounds can qualify this fixture-specific reader.
It does not change any checked-in decoder or native physics guard.
"""
from pathlib import Path
import hashlib
import json
import math
import struct
import sys

sys.path.insert(0, "tools")
import package_sensor_catalog as package
from package_havok_convex import packfile
from package_terrain_render import surface_triangle, plane_height, polygon_distance, clip_height

ROOT = Path(__file__).resolve().parent


def decode(blob):
    data, fixups, classes = packfile(blob)
    if classes != [{"offset": 0, "name": "hkpBvCompressedMeshShape"}]:
        raise ValueError("unexpected shape class")
    origin = data["start"]
    if blob[origin + 0x1c:origin + 0x20] != bytes.fromhex("06000000"):
        raise ValueError("unsupported pinned Mars static-mesh profile")

    def array(field, stride):
        count = package.word(blob, origin + field + 4)
        target = fixups.get(field)
        if not count:
            return [], None
        if target is None or target + count * stride > data["local"]:
            raise ValueError("array outside serialized extent")
        return [origin + target + index * stride for index in range(count)], target

    minimum = list(struct.unpack_from(">3f", blob, origin + 0x60))
    maximum = list(struct.unpack_from(">3f", blob, origin + 0x70))
    if not all(math.isfinite(x) for x in minimum + maximum):
        raise ValueError("nonfinite domain")
    if any(a >= b for a, b in zip(minimum, maximum)):
        raise ValueError("unordered domain")
    sections, _ = array(0x8c, 96)
    primitives, _ = array(0x98, 4)
    shared_indices, _ = array(0xa4, 2)
    packed_words, _ = array(0xb0, 4)
    shared_words, _ = array(0xbc, 8)
    shared = []
    for offset in shared_words:
        value, = struct.unpack_from(">Q", blob, offset)
        values = (value & 0x1fffff, (value >> 21) & 0x1fffff, value >> 42)
        shared.append([minimum[k] + values[k] / (0x3fffff if k == 2 else 0x1fffff)
                       * (maximum[k] - minimum[k]) for k in range(3)])
    triangles, vertices, section_proof = [], [], []
    used_primitives, used_packed, used_shared_indices = set(), set(), set()
    for section_index, offset in enumerate(sections):
        codec = list(struct.unpack_from(">6f", blob, offset + 48))
        if not all(math.isfinite(x) for x in codec) or any(x <= 0 for x in codec[3:]):
            raise ValueError("invalid section quantizer")
        first_packed, shared_info, primitive_info = struct.unpack_from(">3I", blob, offset + 72)
        packed_count, shared_count = blob[offset + 88:offset + 90]
        first_shared = shared_info >> 8
        first_primitive, primitive_count = primitive_info >> 8, primitive_info & 255
        if shared_info & 255 != packed_count:
            raise ValueError("section packed/shared boundary mismatch")
        if (first_packed + packed_count > len(packed_words)
                or first_shared + shared_count > len(shared_indices)
                or first_primitive + primitive_count > len(primitives)):
            raise ValueError("section source range outside arrays")
        local = []
        for index in range(first_packed, first_packed + packed_count):
            if index in used_packed:
                raise ValueError("overlapping packed range")
            used_packed.add(index)
            value = package.word(blob, packed_words[index])
            values = (value & 0x7ff, (value >> 11) & 0x7ff, value >> 22)
            local.append([codec[k] + values[k] * codec[k + 3] for k in range(3)])
        for index in range(first_shared, first_shared + shared_count):
            if index in used_shared_indices:
                raise ValueError("overlapping shared-index range")
            used_shared_indices.add(index)
            source, = struct.unpack_from(">H", blob, shared_indices[index])
            if source >= len(shared):
                raise ValueError("shared vertex index outside array")
            local.append(shared[source])
        vertices.extend(local)
        for index in range(first_primitive, first_primitive + primitive_count):
            if index in used_primitives:
                raise ValueError("overlapping primitive range")
            used_primitives.add(index)
            indices = list(blob[primitives[index]:primitives[index] + 4])
            if max(indices) >= len(local):
                raise ValueError("primitive index outside section vertices")
            triples = [indices[:3]]
            if indices[2] != indices[3]:
                triples.append([indices[0], indices[2], indices[3]])
            for ids in triples:
                if len(set(ids)) != 3:
                    raise ValueError("unexpected degenerate primitive")
                triangles.append(dict(section=section_index, primitive=index,
                                      primitive_offset=primitives[index], indices=ids,
                                      points=[local[i] for i in ids]))
        section_proof.append(dict(offset=offset, raw_hex=blob[offset:offset + 96].hex(),
                                  packed_first=first_packed, packed_count=packed_count,
                                  shared_first=first_shared, shared_count=shared_count,
                                  primitive_first=first_primitive, primitive_count=primitive_count))
    if (used_primitives != set(range(len(primitives)))
            or used_packed != set(range(len(packed_words)))
            or used_shared_indices != set(range(len(shared_indices)))):
        raise ValueError("sections do not completely cover source arrays")
    actual_min = [min(v[k] for v in vertices) for k in range(3)]
    actual_max = [max(v[k] for v in vertices) for k in range(3)]
    errors = [abs(a - b) for a, b in zip(actual_min + actual_max, minimum + maximum)]
    if max(errors) > .0001:
        raise ValueError(f"decoded vertices disagree with six authored endpoints: {errors}")
    return dict(sha256=hashlib.sha256(blob).hexdigest(), bounds=[minimum, maximum],
                decoded_bounds=[actual_min, actual_max], endpoint_errors=errors,
                sections=section_proof, primitive_count=len(primitives),
                triangle_count=len(triangles), packed_count=len(packed_words),
                shared_count=len(shared_words), triangles=triangles)


def main():
    tags = package.load_tags(ROOT / "tags")
    selection = json.loads((ROOT / "triangle-bounds-selection.json").read_text())
    decoded, statuses = {}, []
    for row in selection:
        if not row["overlap"]:
            continue
        tag = row["packfile"]
        try:
            result = decode(tags[int(tag, 16)][1])
            decoded[tag] = result
            statuses.append(dict(tag=tag, **{k: result[k] for k in
                                           ("primitive_count", "triangle_count", "endpoint_errors")}))
        except ValueError as error:
            statuses.append(dict(tag=tag, refused=str(error)))
    candidates = []
    all_triangles = [(tag, tri) for tag, result in decoded.items() for tri in result["triangles"]]
    for tag, triangle in all_triangles:
        points = triangle["points"]
        surface = surface_triangle(points)
        if surface is None or surface["normal"][2] < .95:
            continue
        x, y, z = surface["center"]
        distance = math.hypot(x + 480, y + 105)
        if distance > 20 or not -15 < z < 8 or surface["xy_edge_clearance"] < .5:
            continue
        obstructions = []
        for other_tag, other in all_triangles:
            polygon = clip_height(other["points"], z + .2, True)
            if len(polygon) < 2:
                continue
            polygon = clip_height(polygon, z + 2.2, False)
            if len(polygon) >= 2:
                distance_xy = polygon_distance([x, y], polygon)
                if distance_xy < 3:
                    obstructions.append(dict(tag=other_tag, section=other["section"],
                                             primitive=other["primitive"], xy_distance=distance_xy))
        obstructions.sort(key=lambda r: r["xy_distance"])
        candidates.append(dict(tag=tag, source=triangle, **surface,
                               distance_to_query=distance, nearest_triangle_geometry=obstructions[:5]))
    candidates.sort(key=lambda r: r["distance_to_query"])
    matches = []
    for point in [[-463.3877868652344, -119.07535552978516], [-480, -105]]:
        heights = []
        for tag, tri in all_triangles:
            height = plane_height(tri["points"], point)
            if height is not None:
                surface = surface_triangle(tri["points"])
                heights.append(dict(tag=tag, section=tri["section"], primitive=tri["primitive"],
                                    height=height, normal=surface["normal"]))
        matches.append(dict(point=point, surfaces=sorted(heights, key=lambda r:r["height"])))
    (ROOT / "decoded-triangle-survey.json").write_text(json.dumps(dict(
        required_current=80, scope="Fixture-specific offline supporting geometry only; active layers, runtime margins, other objects and loaded collision remain unverified.",
        statuses=statuses, point_matches=matches, candidate_centers=candidates[:30],
        decoded=decoded), indent=2) + "\n")
    print(json.dumps(dict(statuses=statuses, point_matches=matches,
                         candidates=[{k:row[k] for k in ("tag","center","normal","xy_edge_clearance","nearest_triangle_geometry")}
                                     for row in candidates[:8]]), indent=2))


if __name__ == "__main__":
    main()
