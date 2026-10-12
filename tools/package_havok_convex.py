#!/usr/bin/env python3
"""Inspect PS3 Havok 2012 convex hulls without loading the game.

The supported profile is the installed 32-bit, big-endian hk_2012.2.0-r1
packfile. It exports serialized convex vertices and conservative top-face
candidates. Native collision filters, body transforms, animation, compressed
meshes and currently loaded map layers remain separate evidence. A supported
surface can move and therefore fail an unchanged player stationarity guard.
"""
import argparse
import hashlib
import itertools
import json
import math
from pathlib import Path
import struct


ABSENT = 0xFFFFFFFF


def words(blob, offset, count):
    if offset < 0 or offset + count * 4 > len(blob):
        raise ValueError("Havok word extent outside file")
    return struct.unpack_from(f">{count}I", blob, offset)


def floats(blob, offset, count):
    words(blob, offset, count)
    values = struct.unpack_from(f">{count}f", blob, offset)
    if not all(math.isfinite(value) for value in values):
        raise ValueError("nonfinite Havok geometry")
    return values


def packfile(blob):
    if words(blob, 0, 2) != (0x57E0E057, 0x10C0C010):
        raise ValueError("not a Havok packfile")
    if words(blob, 12, 1)[0] != 9 or blob[16:20] != bytes((4, 0, 1, 1)):
        raise ValueError("unsupported Havok version or serialization layout")
    if blob[40:55] != b"hk_2012.2.0-r1\0":
        raise ValueError("unsupported Havok SDK revision")
    count = words(blob, 20, 1)[0]
    if count != 3:
        raise ValueError("unsupported Havok section count")
    sections = []
    for offset in range(64, 64 + count * 48, 48):
        name = blob[offset:offset + 19].split(b"\0", 1)[0].decode("ascii")
        start, local, global_, virtual, exports, imports, end = words(blob, offset + 20, 7)
        if not 0 <= local <= global_ <= virtual <= exports <= imports <= end:
            raise ValueError("unordered Havok section extents")
        if start + end > len(blob):
            raise ValueError("Havok section outside file")
        sections.append(dict(name=name, start=start, local=local, global_=global_,
                             virtual=virtual, exports=exports, end=end))
    if [section["name"] for section in sections] != ["__classnames__", "__types__", "__data__"]:
        raise ValueError("unsupported Havok section order")
    data = sections[2]
    fixups = {}
    for offset in range(data["start"] + data["local"], data["start"] + data["global_"], 8):
        source, target = words(blob, offset, 2)
        if source == ABSENT:
            continue
        if source + 4 > data["local"] or target >= data["local"] or source in fixups:
            raise ValueError("invalid or duplicate Havok local fixup")
        fixups[source] = target
    classes = []
    for offset in range(data["start"] + data["virtual"], data["start"] + data["exports"] - 11, 12):
        source, section_index, name_offset = words(blob, offset, 3)
        if source == ABSENT:
            continue
        if source >= data["local"] or section_index != 0:
            raise ValueError("unsupported Havok virtual fixup")
        names = sections[section_index]
        start = names["start"] + name_offset
        stop = blob.find(b"\0", start, names["start"] + names["local"])
        if stop < start:
            raise ValueError("Havok class name outside section")
        classes.append(dict(offset=source, name=blob[start:stop].decode("ascii")))
    return data, fixups, classes


def convex_shapes(blob):
    data, fixups, classes = packfile(blob)
    result = []
    for row in classes:
        if row["name"] != "hkpConvexVerticesShape":
            continue
        offset = row["offset"]
        base = data["start"] + offset
        radius, = floats(blob, base + 0x10, 1)
        half_extents = floats(blob, base + 0x20, 3)
        center = floats(blob, base + 0x30, 3)
        blocks, _, count = words(blob, base + 0x44, 3)
        if count < 3 or count > 128 or blocks != (count + 3) // 4:
            raise ValueError("unsupported convex vertex count")
        vertex_start = fixups.get(offset + 0x40)
        if vertex_start is None or vertex_start + blocks * 48 > data["local"]:
            raise ValueError("convex vertices outside serialized data")
        vertices = []
        for block in range(blocks):
            # Havok FourVectors stores X/Y/Z as three transposed float4s.
            values = floats(blob, data["start"] + vertex_start + block * 48, 12)
            vertices.extend(zip(values[:4], values[4:8], values[8:12]))
        vertices = vertices[:count]
        minimum = [min(vertex[axis] for vertex in vertices) for axis in range(3)]
        maximum = [max(vertex[axis] for vertex in vertices) for axis in range(3)]
        if radius < 0 or radius > 1 or any(extent < 0 for extent in half_extents):
            raise ValueError("unsupported convex radius or bounds")
        if any(abs(minimum[axis] - (center[axis] - half_extents[axis])) > 0.001
               or abs(maximum[axis] - (center[axis] + half_extents[axis])) > 0.001
               for axis in range(3)):
            raise ValueError("convex vertices disagree with serialized AABB")
        result.append(dict(offset=offset, convex_radius=radius, minimum=minimum,
                           maximum=maximum, vertices=vertices))
    return result, classes


def dot(left, right):
    return sum(a * b for a, b in zip(left, right))


def subtract(left, right):
    return tuple(a - b for a, b in zip(left, right))


def cross(left, right):
    return (left[1] * right[2] - left[2] * right[1],
            left[2] * right[0] - left[0] * right[2],
            left[0] * right[1] - left[1] * right[0])


def hull_xy(points):
    points = sorted(set(points))

    def turn(a, b, c):
        return ((b[0] - a[0]) * (c[1] - a[1])
                - (b[1] - a[1]) * (c[0] - a[0]))

    lower, upper = [], []
    for sequence, output in ((points, lower), (reversed(points), upper)):
        for point in sequence:
            while len(output) > 1 and turn(output[-2], output[-1], point) <= 1e-7:
                output.pop()
            output.append(point)
    return lower[:-1] + upper[:-1]


def top_faces(shape, minimum_normal_z=0.95):
    """Recover supporting hull faces; no AABB is substituted for a surface."""
    vertices = shape["vertices"]
    faces = {}
    for indices in itertools.combinations(range(len(vertices)), 3):
        a, b, c = [vertices[index] for index in indices]
        normal = cross(subtract(b, a), subtract(c, a))
        length = math.sqrt(dot(normal, normal))
        if length < 1e-7:
            continue
        normal = tuple(value / length for value in normal)
        constant = dot(normal, a)
        distances = [dot(normal, point) - constant for point in vertices]
        if max(distances) <= 1e-4:
            pass
        elif min(distances) >= -1e-4:
            normal = tuple(-value for value in normal)
            constant = -constant
            distances = [-value for value in distances]
        else:
            continue
        if normal[2] < minimum_normal_z:
            continue
        coplanar = tuple(index for index, distance in enumerate(distances)
                         if abs(distance) < 1e-4)
        if coplanar in faces:
            continue
        polygon = hull_xy([(vertices[index][0], vertices[index][1]) for index in coplanar])
        if len(polygon) < 3:
            continue
        x = sum(point[0] for point in polygon) / len(polygon)
        y = sum(point[1] for point in polygon) / len(polygon)
        clearance = min(((b[0] - a[0]) * (y - a[1]) - (b[1] - a[1]) * (x - a[0]))
                        / math.hypot(b[0] - a[0], b[1] - a[1])
                        for a, b in zip(polygon, polygon[1:] + polygon[:1]))
        z = (constant - normal[0] * x - normal[1] * y) / normal[2]
        faces[coplanar] = dict(shape_offset=shape["offset"], normal=normal,
                               plane_constant=constant, polygon_xy=polygon,
                               center_xyz=[x, y, z], xy_edge_clearance=clearance,
                               convex_radius=shape["convex_radius"])
    return list(faces.values())


def export(blob, minimum_clearance=0.5):
    shapes, classes = convex_shapes(blob)
    faces = [face for shape in shapes for face in top_faces(shape)
             if face["xy_edge_clearance"] >= minimum_clearance]
    return dict(format_version=1, sha256=hashlib.sha256(blob).hexdigest(),
                profile="32-bit big-endian hk_2012.2.0-r1",
                scope="Local convex collision geometry only; body transforms, animation, filters, loaded layers and player safety are unverified. Moving support is not a stationary landing reference.",
                unhandled_class_names=sorted({row["name"] for row in classes
                                             if row["name"] != "hkpConvexVerticesShape"}),
                convex_shape_count=len(shapes),
                top_faces=sorted(faces, key=lambda face: -face["xy_edge_clearance"]))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("resource", type=Path)
    parser.add_argument("--minimum-clearance", type=float, default=0.5)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if not math.isfinite(args.minimum_clearance) or args.minimum_clearance < 0:
        parser.error("minimum clearance must be a finite nonnegative distance")
    result = export(args.resource.read_bytes(), args.minimum_clearance)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(convex_shapes=result["convex_shape_count"],
                          top_faces=len(result["top_faces"]))))


if __name__ == "__main__":
    main()
