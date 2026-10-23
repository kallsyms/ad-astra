"""Prepare the bounded Iron Line camera experiment from existing package exports."""
from pathlib import Path
import hashlib
import json
import struct
import sys

import numpy as np
from scipy.spatial import ConvexHull, QhullError

ROOT = Path(__file__).resolve().parent
REPO = ROOT.parents[2]
SOURCE = REPO/".d1/research/20261021-model-video/geometry-source"
sys.path[:0] = [str(REPO/"tools"), str(SOURCE)]
import package_sensor_catalog as package
from package_havok_convex import packfile, convex_shapes
from package_havok_local_convex import local_convex_shapes, transform_points
import mars_triangle_reader


def hull_triangles(points):
    points = np.asarray(points)
    try:
        faces = ConvexHull(points).simplices
    except QhullError:
        centered = points-points.mean(axis=0)
        _, singular, basis = np.linalg.svd(centered, full_matrices=False)
        if len(singular) < 3 or singular[1] < 1e-9 or singular[2] > 1e-7:
            raise ValueError("unsupported convex rank")
        order = ConvexHull(centered @ basis[:2].T).vertices
        faces = [[order[0], order[i], order[i+1]] for i in range(1, len(order)-1)]
    return points[faces].tolist()


def decode(raw):
    try:
        hulls, bounds = local_convex_shapes(raw)
        triangles = [triangle for hull in hulls for triangle in hull_triangles(hull["vertices"])]
        triangles.extend(record["vertices"] for record in bounds.get("excluded_planar_records", []))
        return triangles, "local convex vertices; visualization hull triangulation"
    except ValueError:
        try:
            result = mars_triangle_reader.decode(raw)
            return [t["points"] for t in result["triangles"]], "bounded Mars compressed triangle/quad profile"
        except (ValueError, AssertionError):
            hulls, _ = convex_shapes(raw)
            if not hulls:
                raise ValueError("no supported convex records")
            return [t for h in hulls for t in hull_triangles(h["vertices"])], "convex vertices; visualization hull triangulation"


def main():
    tags = {}
    for directory in (SOURCE/"travel-source/tags", SOURCE/"map20/tags-private-extractor", ROOT/"tags"):
        tags.update(package.load_tags(directory))
    binding = next(b for b in json.loads((SOURCE/"travel-source/map-physics-joins.json").read_text())["bindings"] if b["map"] == 9)
    assert binding["placement"]["position"] == [0, 0, 0]
    assert binding["placement"]["rotation"] == [0, 0, 0, 1]
    compound = tags[int(binding["compound"], 16)][1]
    data, fixups, classes = packfile(compound)
    assert classes == [{"offset": 0, "name": "hkpStaticCompoundShape"}]
    origin = data["start"]
    start, count = origin+fixups[32], package.word(compound, origin+36)
    assert start+count*64 == origin+fixups[64]
    imports = {}
    cursor = origin+data["exports"]
    while cursor+4 < len(compound):
        relative = package.word(compound, cursor)
        if relative == 0xffffffff:
            cursor += 4
            continue
        end = compound.index(b"\0", cursor+4)
        name = compound[cursor+4:end].decode()
        assert name[0] in ("i", "t") and name[1:].isdigit()
        imports[origin+relative] = name
        cursor += 4+((end-cursor-4+1+3)//4)*4
    decoded, refused, missing, sources = {}, {}, set(), {}
    triangles, source_ids = [], []
    minimum = np.array([-40, -190, 40]); maximum = np.array([150, -20, 125])
    for index in range(count):
        offset = start+index*64
        imported = imports.get(offset+48)
        if not imported or not imported.startswith("i"):
            continue
        tag = binding["instance_shapes"][int(imported[1:])]["shape"]
        if int(tag, 16) not in tags:
            missing.add(tag)
            continue
        if tag in refused:
            continue
        if tag not in decoded:
            raw = tags[int(tag, 16)][1]
            try:
                geometry, profile = decode(raw)
                decoded[tag] = dict(triangles=geometry, profile=profile,
                                    sha256=hashlib.sha256(raw).hexdigest())
            except (ValueError, AssertionError) as error:
                refused[tag] = str(error)
                continue
        pose = list(struct.unpack_from(">12f", compound, offset))
        local = np.asarray(decoded[tag]["triangles"])
        if not local.size:
            continue
        world = np.asarray(transform_points(local.reshape(-1, 3), pose[:3], pose[4:8], pose[8:11])).reshape(-1, 3, 3)
        # Keep every triangle whose AABB intersects the crop, including crossing faces.
        keep = np.all(world.max(axis=1) >= minimum, axis=1) & np.all(world.min(axis=1) <= maximum, axis=1)
        world = world[keep]
        if len(world):
            triangles.append(world)
            source_ids.append(np.full(len(world), index, dtype=np.int32))
            sources[str(index)] = dict(asset=tag, compound_instance=index, transform=pose,
                                      profile=decoded[tag]["profile"], asset_sha256=decoded[tag]["sha256"])
    output = ROOT/"assets"
    output.mkdir(exist_ok=True)
    triangles = np.concatenate(triangles)
    np.savez_compressed(output/"room.npz", triangles=triangles.astype(np.float32), source_ids=np.concatenate(source_ids))
    metadata = dict(map=9, source_compound=binding["compound"], source_compound_sha256=hashlib.sha256(compound).hexdigest(),
                    declared_instances=count, decoded_assets=len(decoded), missing_assets=sorted(missing), refused_assets=refused,
                    declared_shape_assets=len(binding["instance_shapes"]), crop_minimum=minimum.tolist(), crop_maximum=maximum.tolist(),
                    triangle_count=len(triangles), sources=sources,
                    limits="Partial static physics surfaces; float32 visualization, not complete render scenery. Dynamic doors/actors, textures, activation and missing/unsupported assets absent. Instance IDs are not mission controller IDs.")
    (output/"room.json").write_text(json.dumps(metadata, indent=2)+"\n")
    print(json.dumps({k:v for k,v in metadata.items() if k not in ["sources", "missing_assets", "refused_assets"]}))
    print("Missing", len(missing), "refused", len(refused))


if __name__ == "__main__":
    main()
