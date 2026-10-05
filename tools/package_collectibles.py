#!/usr/bin/env python3
"""Export collectible controller candidates from registered D1 package tags.

The input catalog is package_sensor_catalog.py's full offline catalog. This
exports authored locations, not safe player landing poses or retail timers.
Tags must come from the registered manifest package view, not mixed revisions.
"""

import argparse
import hashlib
import json
import math
from pathlib import Path
import struct

import package_sensor_catalog as package


ENTITY_CLASS = 0x80800734
PLACEMENT_CLASS = 0x80800406
COLLECTIBLE_COMPONENT = 0x808034A1
DISCOVERABLE_COMPONENT = 0x808034AD
OBJECT_SPAWNER_COMPONENT = "8080092e"


def placements(blob, field):
    result = []
    for offset in package.array(blob, field, PLACEMENT_CLASS, 128):
        if package.word(blob, offset + 8) != 0x80800906:
            raise ValueError("unsupported placement resource reference")
        rotation = struct.unpack_from(">4f", blob, offset + 16)
        position = struct.unpack_from(">3f", blob, offset + 32)
        if not all(math.isfinite(value) for value in (*rotation, *position)):
            raise ValueError("non-finite placement transform")
        result.append(dict(template=f"{package.word(blob, offset):08x}",
                           position=list(position)))
    return result


def component_root(blob):
    if package.word(blob, 0) != len(blob):
        raise ValueError("component definition size mismatch")
    relative = struct.unpack_from(">i", blob, 12)[0]
    offset = 12 + relative
    return package.word(blob, offset - 4), offset


def collectible_template(tags, tag, required=True):
    cls, blob, _ = tags[int(tag, 16)]
    if cls != ENTITY_CLASS:
        raise ValueError(f"{tag}: expected entity definition")
    matches = []
    for offset in package.array(blob, 16, 0x80800715, 12):
        component = package.word(blob, offset)
        cls, definition, _ = tags[component]
        if cls != package.CONFIG_CLASS:
            raise ValueError("entity component has unsupported class")
        component_class, root = component_root(definition)
        if component_class not in (COLLECTIBLE_COMPONENT, DISCOVERABLE_COMPONENT):
            continue
        # 808034a1 extends the 808033f2 interactable. +194 matches the
        # independent Spinmetal C12 target token de9cb611. Other targets are
        # retained without assigning their reward semantics here.
        discoverable = component_class == DISCOVERABLE_COMPONENT
        base = 0x8080343D if discoverable else 0x808033F2
        if package.word(definition, root + 8) != base:
            raise ValueError("unsupported collectible component base")
        target_offset = 0x188 if discoverable else 0x194
        item = dict(component=f"{component:08x}",
                    target=f"{package.word(definition, root + target_offset):08x}",
                    sha256=hashlib.sha256(definition).hexdigest())
        if discoverable:
            item["discovery_flag"] = f"{package.word(definition, root + 0x18c):08x}"
        matches.append(item)
    if not matches and not required:
        return None
    if len(matches) != 1:
        raise ValueError(f"{tag}: expected one collectible component, found {len(matches)}")
    return matches[0]


def export(catalog, tags):
    controllers, templates, discoveries = [], {}, []
    for obj in catalog["objects"]:
        scopes = [dict(map_bubble=scene["map_bubble"], state_index=scene["state_index"])
                  for scene in catalog["scenario"]["scenes"] if obj["tag"] in scene["objects"]]
        names = {(slot["variant"], slot["index"]): slot["name"] for slot in obj["slots"]}
        for placement in obj["placements"]:
            placement_scopes = [scope for scope in scopes
                                if placement["map_bubble"] in (-1, scope["map_bubble"])]
            entity_tag = placement["entity_placement_tag"]
            if entity_tag != "ffffffff":
                cls, blob, _ = tags[int(entity_tag, 16)]
                if cls != 0x808009A2:
                    raise ValueError("unsupported static entity table")
                for candidate in placements(blob, 4):
                    definition = collectible_template(tags, candidate["template"], required=False)
                    if definition is None or definition.get("discovery_flag", "811c9dc5") == "811c9dc5":
                        continue
                    templates[candidate["template"]] = definition
                    discoveries.append(dict(**candidate, scopes=placement_scopes,
                                            object=obj["tag"], placement_table=entity_tag,
                                            placement_sha256=hashlib.sha256(blob).hexdigest()))
            for binding in placement["bindings"]:
                name = names[(binding["variant"], binding["index"])]
                # Authored legacy names: thorium=Spinmetal, coils=Helium.
                # Selection is offline only; the server consumes exact scoped
                # identifiers and verified component targets from this export.
                if not name.startswith(("thorium_", "coils_", "bloom_", "iron_", "chest_")):
                    continue
                if binding["variant"] != 4 or binding["component_class"] != OBJECT_SPAWNER_COMPONENT:
                    raise ValueError(f"unexpected collectible controller: {name}")
                _, blob, _ = tags[int(binding["config_tag"], 16)]
                candidates = placements(blob, binding["descriptor_offset"] + 0x44)
                for candidate in candidates:
                    tag = candidate["template"]
                    if tag not in templates:
                        templates[tag] = collectible_template(tags, tag)
                controllers.append(dict(scopes=placement_scopes,
                                        key=binding["key"], index=binding["index"],
                                        name=name, config=binding["config_tag"],
                                        config_sha256=hashlib.sha256(blob).hexdigest(),
                                        candidates=candidates))
    return dict(format_version=1, scenario=catalog["scenario"]["tag"],
                controllers=controllers, discoveries=discoveries, templates=templates)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--catalog", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    tags = {}
    for directory in args.tags:
        for tag, value in package.load_tags(directory).items():
            if tag in tags and tags[tag][:2] != value[:2]:
                raise ValueError(f"conflicting tag revision {tag:08x}")
            tags[tag] = value
    result = export(json.loads(args.catalog.read_text()), tags)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(f"{len(result['controllers'])} controllers; {len(result['templates'])} collectible templates")


if __name__ == "__main__":
    main()
