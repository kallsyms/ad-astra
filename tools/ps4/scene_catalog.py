#!/usr/bin/env python3
"""Export build 56578 placed sensor bindings without inferring activation.

Consumes raw tag_meta d1_roi/ps4 extracts. Missing or unsupported dependencies
prevent a runtime export; declared slot names alone never make a roster.
"""

import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import re
import struct
import sys

if __package__:
    from .activity_index import array
else:
    from activity_index import array

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from json_artifact import write_json
from package_sensor_catalog import fnv1, scene_roster


ABSENT = 0xFFFFFFFF
OBJECT_CLASS = 0x8080076E
CONFIG_CLASS = 0x80800861
INDIRECT_CLASS = 0x808003F6
SCENE_ENTRY_CLASS = 0x808008F0


def u32(blob, offset):
    return struct.unpack_from("<I", blob, offset)[0]


def rows(blob, field, kind, stride):
    if struct.unpack_from("<Q", blob)[0] != len(blob):
        raise ValueError("native resource size mismatch")
    if struct.unpack_from("<Qq", blob, field) == (0, 0):
        return ()
    return array(blob, field, kind, stride)


def name_at(blob, field):
    delta = struct.unpack_from("<q", blob, field)[0]
    if delta == 0:
        return ""
    start = field + delta
    if start < 0 or start >= len(blob):
        raise ValueError("name pointer outside native resource")
    end = blob.find(b"\0", start, min(start + 4096, len(blob)))
    if end < 0:
        raise ValueError("unterminated native authored name")
    return blob[start:end].decode("ascii")


def load_tags(directories):
    tags = {}
    for directory in directories:
        for path in sorted(directory.glob("*.bin")):
            match = re.match(r"([0-9a-f]{8})_ref-([0-9a-f]{8})_", path.name, re.I)
            if not match:
                continue
            tag, kind = (int(v, 16) for v in match.groups())
            blob = path.read_bytes()
            if tag in tags and tags[tag][:2] != (kind, blob):
                raise ValueError(f"conflicting revisions of tag {tag:08x}")
            tags[tag] = kind, blob, path.name
    return tags


def parse_scenario(blob):
    states = []
    for group in rows(blob, 0x48, 0x8080060C, 24):
        bubble = u32(blob, group)
        for index, offset in enumerate(rows(blob, group + 8, 0x808006A8, 60)):
            if index > 7 or u32(blob, offset + 48) != bubble:
                raise ValueError("invalid scenario state ownership or slice index")
            states.append(dict(bubble_hash=f"{bubble:08x}", state_index=index,
                               public=bool(blob[offset + 12]),
                               state_hash=f"{u32(blob, offset + 4):08x}",
                               entry_tag=f"{u32(blob, offset + 52):08x}"))
    return dict(name=name_at(blob, 0x30), scenario_hash=f"{u32(blob, 0x38):08x}", states=states)


def parse_object(blob):
    key = f"{u32(blob, 12):08x}"
    slots = []
    for index, offset in enumerate(rows(blob, 24, 0x808007D3, 16)):
        family = u32(blob, offset)
        if family > 126 or u32(blob, offset + 4):
            raise ValueError("invalid native slot family")
        name = name_at(blob, offset + 8)
        slots.append(dict(key=key, variant=family, index=index, name=name, name_fnv1=fnv1(name)))
    phases = {}
    for slot in slots:
        if slot["variant"] == 60 and slot["name"]:
            phases.setdefault(slot["name_fnv1"], []).append(slot["name"])
    placements = []
    for offset in rows(blob, 48, 0x808005E9, 40):
        phase_hash = f"{u32(blob, offset + 4):08x}"
        placements.append(dict(map_bubble=struct.unpack_from("<i", blob, offset)[0],
                               phase_hash=phase_hash, phase_names=sorted(set(phases.get(phase_hash, []))),
                               entity_placement_tag=f"{u32(blob, offset + 16):08x}",
                               placed_tags=[f"{u32(blob, p):08x}" for p in
                                            rows(blob, offset + 24, 0x80804222, 4)]))
    return dict(key=key, slots=slots, placements=placements)


def descriptors(blob, tag, declared):
    """Accept complete native descriptor keys, excluding relocation records.

    Native component headers use 64-bit pointers. Family/index remain one
    32-bit word, with family in bits 0..7 and slot index in bits 16..31.
    """
    result = []
    for offset in range(0, len(blob) - 95, 8):
        if (u32(blob, offset) != tag or u32(blob, offset + 4) != 0
                or struct.unpack_from("<Q", blob, offset + 8)[0] not in (104, 112)):
            continue
        component = u32(blob, offset + 16)
        packed = u32(blob, offset + 68)
        identity = (f"{u32(blob, offset + 64):08x}", packed & 0xFF, packed >> 16)
        sense, auth = struct.unpack_from("<II", blob, offset + 84)
        if (identity not in declared or packed & 0xFF00 or component >> 16 != 0x8080
                or any(value != ABSENT and value >> 16 != 0x8080 for value in (sense, auth))):
            continue
        row = dict(key=identity[0], variant=identity[1], index=identity[2],
                   config_tag=f"{tag:08x}", descriptor_offset=offset,
                   component_class=f"{component:08x}",
                   map_bubble=struct.unpack_from("<i", blob, offset + 72)[0],
                   sense_schema=None if sense == ABSENT else f"{sense:08x}",
                   auth_schema=None if auth == ABSENT else f"{auth:08x}")
        if identity[1] == 4 and component == 0x8080092E:
            row["object_token"] = f"{u32(blob, offset + 80):08x}"
        result.append(row)
        # A combatant's following authored squad reference can construct an
        # otherwise unplaced squad. Require the declared F1 identity itself.
        if identity[1] == 2 and offset + 112 <= len(blob):
            key, packed = struct.unpack_from("<II", blob, offset + 104)
            squad = (f"{key:08x}", packed & 0xFF, packed >> 16)
            if squad in declared and squad[1] == 1 and not packed & 0xFF00:
                result.append(dict(key=squad[0], variant=1, index=squad[2],
                                   config_tag=f"{tag:08x}", descriptor_offset=offset + 104,
                                   source="combatant_squad_reference", component_class=None,
                                   map_bubble=row["map_bubble"],
                                   sense_schema="80800357", auth_schema="8080071e"))
    return result


def build_catalog(tags, selected):
    objects = []
    missing = set()
    sources = {}

    def source(tag):
        kind, blob, filename = tags[tag]
        sources[f"{tag:08x}"] = dict(class_id=f"{kind:08x}", filename=filename,
                                    sha256=hashlib.sha256(blob).hexdigest())

    for tag in sorted(selected):
        if tag not in tags:
            missing.add(f"{tag:08x}")
            continue
        kind, blob, _ = tags[tag]
        if kind != OBJECT_CLASS:
            raise ValueError(f"resource {tag:08x} is not an object table")
        obj = parse_object(blob)
        obj.update(tag=f"{tag:08x}", sha256=hashlib.sha256(blob).hexdigest())
        objects.append(obj)
        source(tag)
    declared = {(slot["key"], slot["variant"], slot["index"]) for obj in objects for slot in obj["slots"]}
    descriptor_cache = {}
    for obj in objects:
        own_slots = {(slot["key"], slot["variant"], slot["index"]) for slot in obj["slots"]}
        for placement in obj["placements"]:
            placement["bindings"] = []
            for value in placement["placed_tags"]:
                placed = int(value, 16)
                if placed not in tags:
                    missing.add(value)
                    continue
                source(placed)
                kind, blob, _ = tags[placed]
                if kind == INDIRECT_CLASS:
                    if blob == bytes(88):
                        placement.setdefault("empty_tags", []).append(value)
                        continue
                    if len(blob) != 88 or struct.unpack_from("<Q", blob)[0] != 88:
                        placement.setdefault("unsupported_tags", []).append(value)
                        continue
                    target = u32(blob, 12)
                elif kind == CONFIG_CLASS:
                    target = placed
                else:
                    placement.setdefault("unsupported_tags", []).append(value)
                    continue
                if target == ABSENT:
                    continue
                if target not in tags:
                    missing.add(f"{target:08x}")
                    continue
                if tags[target][0] != CONFIG_CLASS:
                    placement.setdefault("unsupported_tags", []).append(f"{target:08x}")
                    continue
                source(target)
                if target not in descriptor_cache:
                    descriptor_cache[target] = descriptors(tags[target][1], target, declared)
                placement["bindings"].extend(dict(placed_tag=value, **row) for row in descriptor_cache[target]
                                             if (row["key"], row["variant"], row["index"]) in own_slots)
            entity = int(placement["entity_placement_tag"], 16)
            if entity != ABSENT:
                placement["entity_placements_decoded"] = False
                if entity in tags:
                    source(entity)
    all_descriptors = [row for tag in sorted(descriptor_cache) for row in descriptor_cache[tag]]
    return dict(format_version=2, game="Destiny Orbis 01.33 build 56578",
                scope="Declared slots and placed bindings; runtime activation is separate.",
                objects=objects, descriptors=all_descriptors, sources=sources, missing_tags=sorted(missing),
                summary=dict(objects=len(objects), declared_slots=sum(len(obj["slots"]) for obj in objects),
                             descriptors=len(all_descriptors),
                             families=dict(sorted(Counter(slot["variant"] for obj in objects for slot in obj["slots"]).items()))))


def scenario_scenes(tags, scenario, states, missing):
    scenes = []
    for state in scenario["states"]:
        if states and state["state_hash"] not in states:
            continue
        entry_tag = int(state["entry_tag"], 16)
        if entry_tag not in tags:
            missing.add(state["entry_tag"])
            continue
        kind, entry, _ = tags[entry_tag]
        if kind != SCENE_ENTRY_CLASS or struct.unpack_from("<Q", entry)[0] != len(entry):
            raise ValueError("invalid native scenario scene entry")
        if name_at(entry, 8) != scenario["name"] or f"{u32(entry, 16):08x}" != scenario["scenario_hash"]:
            raise ValueError("scene entry belongs to a different scenario")
        resource = u32(entry, 28)
        if resource not in tags:
            missing.add(f"{resource:08x}")
            continue
        blob = tags[resource][1]
        groups = [[f"{u32(blob, at):08x}" for at in rows(blob, 8 + group * 16, 0x808040D3, 4)]
                  for group in range(3)]
        objects = list(dict.fromkeys(tag for group in groups for tag in group))
        scenes.append(dict(**state, map_bubble=u32(entry, 24), resource_list=f"{resource:08x}",
                           object_groups=groups, objects=objects))
    return scenes


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--scenario", type=lambda value: int(value, 16), required=True)
    parser.add_argument("--state", action="append", default=[])
    parser.add_argument("--missing", action="store_true", help="print the next required tag closure")
    parser.add_argument("--output", type=Path)
    parser.add_argument("--runtime-output", type=Path)
    args = parser.parse_args()
    if not args.missing and args.output is None:
        parser.error("supply --output or --missing")
    tags = load_tags(args.tags)
    if args.scenario not in tags:
        if args.missing:
            print(f"{args.scenario:08x}")
            return
        parser.error("scenario not extracted")
    raw = tags[args.scenario][1]
    scenario = parse_scenario(raw)
    states = {f"{int(value, 16):08x}" for value in args.state}
    if states - {row["state_hash"] for row in scenario["states"]}:
        parser.error("requested state absent from scenario")
    missing = set()
    scenes = scenario_scenes(tags, scenario, states, missing)
    selected = {int(tag, 16) for scene in scenes for tag in scene["objects"]}
    result = build_catalog(tags, selected)
    missing.update(result["missing_tags"])
    if args.missing:
        for tag in sorted(missing):
            print(tag)
        return
    result["missing_tags"] = sorted(missing)
    if args.runtime_output and missing:
        raise ValueError("cannot export runtime roster with missing tags: " + ", ".join(sorted(missing)))
    if not missing:
        for scene in scenes:
            scene["sensors"] = scene_roster(result, scene["objects"], scene["map_bubble"], scene["object_groups"])
    result["scenario"] = dict(tag=f"{args.scenario:08x}", name=scenario["name"], scenes=scenes)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    write_json(args.output, result, indent=2)
    if args.runtime_output:
        fields = ("state_hash", "state_index", "public", "entry_tag", "map_bubble", "sensors")
        compact = dict(format_version=1, game=result["game"],
                       scenario=dict(tag=f"{args.scenario:08x}", name=scenario["name"],
                                     scenes=[{key: scene[key] for key in fields} for scene in scenes]),
                       provenance=dict(scenario_sha256=hashlib.sha256(raw).hexdigest(),
                                       primary_checksum=f"{u32(raw, 12):08x}", world_checksum=f"{u32(raw, 16):08x}",
                                       source_hashes={tag: value["sha256"] for tag, value in result["sources"].items()}))
        args.runtime_output.parent.mkdir(parents=True, exist_ok=True)
        write_json(args.runtime_output, compact, indent=2)
    print(json.dumps(dict(summary=result["summary"], missing_tags=result["missing_tags"])))


if __name__ == "__main__":
    main()
