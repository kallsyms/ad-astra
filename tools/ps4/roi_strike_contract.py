#!/usr/bin/env python3
"""Export build-56578 strike candidates, placed entities and authored AI routes.

Consumes the native sensor export and extracted installation tags. It does not
select population counts, random encounter variants or mission progression.
"""

import argparse
import gzip
import hashlib
import json
import math
from pathlib import Path
import struct

if __package__:
    from .activity_index import array
else:
    from activity_index import array


def u32(blob, offset):
    return struct.unpack_from("<I", blob, offset)[0]


def rows(blob, offset, kind, stride):
    if struct.unpack_from("<Qq", blob, offset) == (0, 0):
        return ()
    return array(blob, offset, kind, stride)


def pointer(blob, field):
    delta = struct.unpack_from("<q", blob, field)[0]
    if delta == 0:
        return None
    target = field + delta
    if target < 4 or target >= len(blob):
        raise ValueError(f"relative pointer outside resource at {field:#x}")
    return target


def reference(blob, field):
    key, packed = struct.unpack_from("<II", blob, field)
    if packed & 0xFF00:
        raise ValueError("reserved sensor-reference bits are nonzero")
    return f"{key:08x}:{packed & 0xFF}:{packed >> 16}"


def placement(blob, offset):
    if u32(blob, offset + 16) != 0x80800906:
        raise ValueError("unsupported placed entity type")
    rotation = struct.unpack_from("<4f", blob, offset + 32)
    position = struct.unpack_from("<3f", blob, offset + 48)
    if not all(math.isfinite(value) for value in (*rotation, *position)):
        raise ValueError("nonfinite placement transform")
    arguments, seen = [], set()
    field = offset + 136
    while (node := pointer(blob, field)) is not None:
        if node in seen:
            raise ValueError("cyclic placement arguments")
        seen.add(node)
        schema = u32(blob, node - 4)
        ordinal = u32(blob, node + 8)
        if arguments and ordinal <= arguments[-1]["component_index"]:
            raise ValueError("unordered placement component arguments")
        argument = dict(offset=node, schema=f"{schema:08x}", component_index=ordinal)
        if schema == 0x80801333:
            argument["identity_hashes"] = [f"{u32(blob, node + field):08x}"
                                           for field in (24, 28, 32, 36, 40)]
        elif schema == 0x808003DE:
            argument["spawn_table"] = f"{u32(blob, node + 12):08x}"
        elif schema == 0x808028FA:
            target = pointer(blob, node + 16)
            if target is None:
                raise ValueError("device binding has no group name")
            argument["device_group"] = blob[target:blob.index(0, target)].decode("ascii")
        else:
            argument["unresolved"] = True
        arguments.append(argument)
        field = node
    return dict(offset=offset, template=f"{u32(blob, offset):08x}",
                rotation=rotation, position=position, arguments=arguments)


def squad_candidates(blob):
    result = []
    for member in rows(blob, 0x20, 0x808014D6, 56):
        tiers = []
        for field in (member + 8, member + 24, member + 40):
            candidates = []
            for entry in rows(blob, field, 0x80801348, 16):
                target = pointer(blob, entry)
                if target is None or u32(blob, target - 4) != 0x80800406:
                    raise ValueError("candidate has no typed placement")
                candidates.append(dict(name_hash=f"{u32(blob, entry + 8):08x}",
                                       placement=placement(blob, target)))
            tiers.append(candidates)
        result.append(dict(name_hash=f"{u32(blob, member):08x}", tiers=tiers))
    if len(result) > 8:
        raise ValueError("squad category count exceeds authority capacity")
    return result


def ai_routes(blob, root):
    selectors = [f"{u32(blob, at):08x}"
                 for at in rows(blob, root + 104, 0x80800070, 4)]
    policies = []
    for index, row in enumerate(rows(blob, root + 120, 0x8080050B, 40)):
        selector = u32(blob, row + 12)
        if selector >= len(selectors):
            raise ValueError("AI policy selector outside authored table")
        areas = [reference(blob, at + 28)
                 for at in rows(blob, row + 16, 0x8080057D, 36)]
        policies.append(dict(row=index, selector=selector,
                             name_hash=selectors[selector], firing_area_sets=areas))
    return dict(selectors=selectors, policies=policies)


def firing_areas(blob, root):
    bindings = {}
    for row in rows(blob, root + 48, 0x808003E0, 24):
        key = reference(blob, row + 8)
        _, family, index = key.split(":")
        bindings[int(family), int(index)] = key
    areas = []
    for row in rows(blob, root + 64, 0x8080148C, 128):
        index = u32(blob, row + 8)
        key = bindings.get((41, index))
        if key is None:
            raise ValueError("firing area has no scoped resource binding")
        low = struct.unpack_from("<3f", blob, row + 16)
        high = struct.unpack_from("<3f", blob, row + 32)
        if not all(math.isfinite(value) for value in (*low, *high)) or any(
                a > b for a, b in zip(low, high)):
            raise ValueError("invalid firing-area bounds")
        areas.append(dict(key=key, minimum=low, maximum=high))
    sets = []
    for row in rows(blob, root + 80, 0x80801330, 32):
        index = u32(blob, row + 8)
        key = bindings.get((42, index))
        if key is None:
            raise ValueError("firing-area set has no scoped resource binding")
        members = []
        for member in rows(blob, row + 16, 0x8080138C, 8):
            component, ordinal = u32(blob, member), u32(blob, member + 4)
            value = dict(component_ordinal=component, area_ordinal=ordinal)
            if component == 0:
                if ordinal >= len(areas):
                    raise ValueError("firing-area ordinal outside local component")
                value["area"] = areas[ordinal]["key"]
            else:
                value["unresolved"] = True
            members.append(value)
        sets.append(dict(key=key, members=members))
    return dict(areas=areas, sets=sets,
                limits="Authored AI geometry; these bounds do not establish supported player floor.")


class Tags:
    def __init__(self, directory):
        self.paths = {}
        self.missing = set()
        self.sources = {}
        for path in directory.glob("????????_ref-????????_*.bin"):
            tag, kind = int(path.name[:8], 16), int(path.name[13:21], 16)
            if tag in self.paths:
                raise ValueError(f"ambiguous installation tag {tag:08x}")
            self.paths[tag] = path, kind

    def get(self, tag, kind=None):
        if tag not in self.paths:
            self.missing.add(tag)
            return None
        path, actual_kind = self.paths[tag]
        if kind is not None and actual_kind != kind:
            raise ValueError(f"unexpected type for {tag:08x}: {actual_kind:08x}")
        blob = path.read_bytes()
        if struct.unpack_from("<Q", blob)[0] != len(blob):
            raise ValueError(f"native resource size mismatch: {tag:08x}")
        self.sources[f"{tag:08x}"] = dict(class_id=f"{actual_kind:08x}",
                                          sha256=hashlib.sha256(blob).hexdigest())
        return blob


def export(source, tags, registries):
    controllers, squads, entity_tags, geometry = [], {}, set(), {}
    for obj in source["objects"]:
        if obj["key"] not in registries:
            continue
        slots = {slot["index"]: slot for slot in obj["slots"]}
        for group in obj["placements"]:
            for placed in group["placed_tags"]:
                config = int(placed, 16)
                blob = tags.get(config)
                if blob is None:
                    continue
                kind = tags.paths[config][1]
                if kind == 0x808003F6:
                    config = u32(blob, 12)
                    blob = tags.get(config, 0x80800861)
                    if blob is None:
                        continue
                elif kind != 0x80800861:
                    raise ValueError(f"unsupported placed tag class {kind:08x}")
                root = pointer(blob, 24)
                if root is not None and u32(blob, root - 4) == 0x80800633:
                    geometry[f"{config:08x}"] = firing_areas(blob, root)
            for binding in group["bindings"]:
                config = int(binding["config_tag"], 16)
                blob = tags.get(config, 0x80800861)
                if blob is None:
                    continue
                root = binding["descriptor_offset"]
                row = dict(object=obj["tag"], name=slots[binding["index"]]["name"],
                           phase_hash=group["phase_hash"], **binding)
                if binding["component_class"] == "808007bc":
                    definition = u32(blob, root + 104)
                    row["squad_definition"] = f"{definition:08x}"
                    data = tags.get(definition, 0x808012D9)
                    if data is not None:
                        candidates = squad_candidates(data)
                        row["candidate_placements"] = candidates
                        members = [dict(name_hash=member["name_hash"], alternatives=[
                            [candidate["placement"]["template"] for candidate in tier]
                            for tier in member["tiers"]]) for member in candidates]
                        squads[(obj["tag"], binding["index"])] = dict(
                            key=binding["key"], index=binding["index"],
                            name=row["name"], members=members)
                        entity_tags.update(int(entity, 16) for member in members
                                           for tier in member["alternatives"] for entity in tier)
                elif binding["component_class"] == "80800560":
                    row["ai"] = ai_routes(blob, root)
                elif binding["component_class"] == "8080092e":
                    row["placements"] = [placement(blob, at)
                                         for at in rows(blob, root + 104, 0x80800406, 144)]
                    entity_tags.update(int(value["template"], 16) for value in row["placements"])
                elif binding["component_class"] == "80800510":
                    row["attached_entity"] = f"{u32(blob, root + 104):08x}"
                    entity_tags.add(u32(blob, root + 104))
                controllers.append(row)
    entities = {}
    for tag in sorted(entity_tags - {0xFFFFFFFF}):
        blob = tags.get(tag, 0x80800734)
        if blob is None:
            continue
        entities[f"{tag:08x}"] = dict(components=[f"{u32(blob, at):08x}"
                                                  for at in rows(blob, 32, 0x80800715, 12)])
    scenes = []
    for scene in source["scenario"]["scenes"]:
        selected = []
        for object_tag in scene["objects"]:
            selected.extend(row for (owner, _), row in squads.items() if owner == object_tag)
        scenes.append(dict(map_bubble=scene["map_bubble"], state_index=scene["state_index"],
                           state_hash=scene["state_hash"], squads=selected))
    return dict(format_version=1, game=source["game"],
                scope="Authored candidates, entities and AI routes; no population or mission policy.",
                controllers=controllers, entities=entities, firing_areas=geometry,
                source_hashes=tags.sources), dict(
                    format_version=1, scenes=scenes)


def read_json(path):
    opener = gzip.open if path.suffix == ".gz" else open
    with opener(path, "rt") as handle:
        return json.load(handle)


def write_json(path, value):
    encoded = (json.dumps(value, indent=2) + "\n").encode()
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_bytes(gzip.compress(encoded, mtime=0) if path.suffix == ".gz" else encoded)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--tags", type=Path, required=True)
    parser.add_argument("--registry", action="append", required=True)
    parser.add_argument("--missing", action="store_true")
    parser.add_argument("--output", type=Path)
    parser.add_argument("--candidates", type=Path)
    args = parser.parse_args()
    if not args.missing and (args.output is None or args.candidates is None):
        parser.error("provide both output paths, or use --missing")
    tags = Tags(args.tags)
    source, candidates = export(read_json(args.source), tags, set(args.registry))
    if args.missing:
        for tag in sorted(tags.missing):
            print(f"{tag:08x}")
        return
    if tags.missing:
        parser.error("unextracted typed dependencies; use --missing")
    write_json(args.output, source)
    write_json(args.candidates, candidates)
    print(f"{len(source['controllers'])} controllers, {len(source['entities'])} entity definitions")


if __name__ == "__main__":
    main()
