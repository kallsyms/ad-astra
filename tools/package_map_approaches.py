#!/usr/bin/env python3
"""Extract map-object anchors and nearby approach candidates for guarded trials.

No emulator connection or memory writes. Object origin Z is not necessarily a
walkable floor. The output is a candidate survey, not an accepted mission route.
"""
import argparse
import hashlib
import json
import math
from pathlib import Path

from package_collectibles import placements
from package_sensor_catalog import load_tags


def approaches(position, distance, lift):
    if len(position) != 3 or not all(math.isfinite(v) for v in position):
        raise ValueError("anchor must have three finite coordinates")
    x, y, z = position
    return [dict(position=[x + dx, y + dy, z + lift], heading=math.atan2(-dy, -dx))
            for dx, dy in [(distance, 0), (0, distance), (-distance, 0), (0, -distance)]]


def validate_offsets(distance, lift):
    if not math.isfinite(distance) or distance <= 0 or not math.isfinite(lift) or lift < 0:
        raise ValueError("distance must be positive and lift nonnegative, both finite")


def candidates(tags, template, distance=2.0, lift=0.5):
    validate_offsets(distance, lift)
    result = []
    for tag, (cls, blob, _) in sorted(tags.items()):
        if cls != 0x808009a2:
            continue
        for index, value in enumerate(placements(blob, 4)):
            if int(value["template"], 16) != template:
                continue
            result.append(dict(table=f"{tag:08x}", placement_index=index,
                               source_sha256=hashlib.sha256(blob).hexdigest(),
                               anchor=value, approaches=approaches(value["position"], distance, lift),
                               floor_verified=False, scene_membership_verified=False))
    return result


def sensor_candidates(graph, sensor, distance=2.0, lift=0.5):
    """Resolve a scoped controller to placements or its decoded volume sources.

    Bounds are an outer envelope, not collision geometry. For volume contacts
    emit XY points outside that envelope and preserve its vertical interval;
    do not invent a floor height from the volume's minimum Z. Nonidentity
    transforms remain explicit until their coordinate convention is recovered.
    """
    validate_offsets(distance, lift)
    controllers = [c for c in graph["controllers"]
                   if f"{c['key']}:{c['variant']}:{c['index']}" == sensor]
    if not controllers:
        raise ValueError(f"sensor not in graph: {sensor}")
    result = []
    for controller in controllers:
        source = graph["definitions"].get(controller["config_tag"], {})
        common = dict(sensor=sensor, name=controller["name"], scopes=controller["scopes"],
                      phase_hash=controller["phase_hash"], source=controller["config_tag"],
                      source_sha256=source.get("sha256"), floor_verified=False)
        for index, value in enumerate(controller.get("placements", [])):
            result.append(dict(common, placement_index=index, anchor=value,
                               approaches=approaches(value["position"], distance, lift)))
        refs = controller.get("source_resources", [])
        if controller.get("source_resource"):
            refs = refs + [controller["source_resource"]]
        for ref in refs:
            found = False
            for definition in graph["definitions"].values():
                for volume in definition.get("volumes", []):
                    if volume["key"] != ref:
                        continue
                    found = True
                    row = dict(common, volume=volume, geometry_source=definition["tag"],
                               geometry_sha256=definition["sha256"])
                    identity = dict(quaternion=[0, 0, 0, 1], position=[0, 0, 0], scale=1)
                    if volume["transform"] != identity:
                        row["unresolved"] = "nonidentity_volume_transform"
                    else:
                        low, high = volume["minimum"], volume["maximum"]
                        x, y = (low[0] + high[0]) / 2, (low[1] + high[1]) / 2
                        row["approaches_xy"] = [
                            dict(position_xy=[low[0] - distance, y], heading=0),
                            dict(position_xy=[high[0] + distance, y], heading=math.pi),
                            dict(position_xy=[x, low[1] - distance], heading=math.pi / 2),
                            dict(position_xy=[x, high[1] + distance], heading=-math.pi / 2),
                        ]
                        row["z_interval"] = [low[2], high[2]]
                        row["z_requires_floor_evidence"] = True
                    result.append(row)
            if not found:
                result.append(dict(common, resource=ref, unresolved="source_geometry_not_decoded"))
    if not result:
        raise ValueError(f"sensor has no decoded placement or volume source: {sensor}")
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tags", type=Path, action="append", default=[])
    parser.add_argument("--template", type=lambda value: int(value, 16))
    parser.add_argument("--graph", type=Path)
    parser.add_argument("--sensor", help="Scoped registry:family:index from the encounter graph")
    parser.add_argument("--distance", type=float, default=2)
    parser.add_argument("--lift", type=float, default=0.5)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.graph:
        if not args.sensor or args.tags or args.template is not None:
            parser.error("graph mode requires --sensor and excludes --tags/--template")
        rows = sensor_candidates(json.loads(args.graph.read_text()), args.sensor, args.distance, args.lift)
    elif not args.tags or args.template is None or args.sensor:
        parser.error("template mode requires --tags and --template; sensor mode requires --graph")
    tags = {}
    for directory in args.tags:
        for tag, entry in load_tags(directory).items():
            if tag in tags and tags[tag][:2] != entry[:2]:
                raise ValueError(f"conflicting source revision {tag:08x}")
            tags[tag] = entry
    if not args.graph:
        rows = candidates(tags, args.template, args.distance, args.lift)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(dict(format_version=1,
        scope="Static candidate coordinates; verify loaded scene, floor, ownership and posture before gameplay claims.",
        placements=rows), indent=2) + "\n")
    print(f"{len(rows)} anchors; "
          f"{sum(len(row.get('approaches', row.get('approaches_xy', []))) for row in rows)} approach candidates")


if __name__ == "__main__":
    main()
