#!/usr/bin/env python3
"""Join PS3 destination maps to authored placement tables and player spawns.

This is the destination map graph, separate from scenario sensor resource lists.
Map membership does not establish that every resource layer is active, and spawn
coordinates do not prove currently loaded collision or a safe memory relocation.
"""
import argparse
import hashlib
import json
from pathlib import Path

from client_error_catalog import decode_bank
import package_sensor_catalog as package
from package_encounter_graph import spawn_points
from package_placement import placements


def export(tags, destination, selected=(), scenario=None):
    sources, missing = {}, set()

    def resource(tag, expected_class=None):
        if tag not in tags:
            missing.add(f"{tag:08x}")
            return None
        cls, blob, filename = tags[tag]
        if expected_class is not None and cls != expected_class:
            raise ValueError(f"unexpected class {cls:08x} for {tag:08x}")
        if package.word(blob, 0) != len(blob):
            raise ValueError(f"size mismatch for {tag:08x}")
        sources[f"{tag:08x}"] = dict(class_id=f"{cls:08x}", filename=filename,
                                    sha256=hashlib.sha256(blob).hexdigest())
        return blob

    result = dict(format_version=1, destination_tag=f"{destination:08x}", maps=[],
                  scope="Authored resource membership; layer activation and live collision are not inferred.",
                  sources=sources)
    display_names = {}
    if scenario is not None:
        scenario_blob = resource(scenario)
        result["display_name_scope"] = dict(scenario_tag=f"{scenario:08x}")
        if scenario_blob is not None:
            package.parse_scenario(scenario_blob)
            bank_tag = package.word(scenario_blob, 0x24)
            bank = resource(bank_tag, 0x8080035a)
            result["display_name_scope"]["string_bank"] = f"{bank_tag:08x}"
            if bank is not None:
                english_tag = package.word(bank, 12)
                english = resource(english_tag)
                result["display_name_scope"]["english_resource"] = f"{english_tag:08x}"
                if english is not None:
                    display_names = decode_bank(bank, english)
    root = resource(destination)
    if root is None:
        return result, sorted(missing)
    rows = package.array(root, 12, 0x8080410a, 4)
    if any(index < 0 or index >= len(rows) for index in selected):
        raise ValueError("requested map outside destination")
    names_tag = package.word(root, 4)
    names = resource(names_tag, 0x80800636)
    name_rows = [] if names is None else package.array(names, 12, 0x808006db, 24)
    for index, offset in enumerate(rows):
        if selected and index not in selected:
            continue
        tag = package.word(root, offset)
        if tag == package.ABSENT:
            continue
        map_row = dict(map_bubble=index, world_slice=index * 8,
                       map_tag=f"{tag:08x}", name_table=f"{names_tag:08x}",
                       bubble_hashes=sorted({f"{package.word(names, row + 8):08x}"
                                             for row in name_rows
                                             if package.word(names, row + 16) == index}),
                       resources=[])
        result["maps"].append(map_row)
        if scenario is not None:
            # Hashes are local to a string bank: the Commons hash also names
            # Tower Plaza in another bank. Never merge destination dictionaries.
            map_row["display_names"] = [dict(bubble_hash=key, text=display_names.get(int(key, 16)))
                                        for key in map_row["bubble_hashes"]]
        bubble = resource(tag)
        if bubble is None:
            continue
        for resource_index, ref in enumerate(package.array(bubble, 4, 0x80800767, 4)):
            container_tag = package.word(bubble, ref)
            container = resource(container_tag, 0x80800343)
            if container is None:
                continue
            group = dict(resource_index=resource_index, tag=f"{container_tag:08x}",
                         unknown_04=f"{package.word(container, 4):08x}",
                         unknown_08=f"{package.word(container, 8):08x}",
                         unknown_0c=f"{package.word(container, 12):08x}",
                         unknown_10=f"{package.word(container, 16):08x}", tables=[])
            map_row["resources"].append(group)
            for table_offset in package.array(container, 20, 0x80804109, 4):
                table_tag = package.word(container, table_offset)
                table = resource(table_tag, 0x808009a2)
                if table is None:
                    continue
                table_row = dict(tag=f"{table_tag:08x}", player_spawn_bindings=[])
                group["tables"].append(table_row)
                for placement in placements(table, 4):
                    for argument in placement["arguments"]:
                        if argument.get("kind") != "player_spawn_table":
                            continue
                        spawn_tag = int(argument["resource"], 16)
                        spawn = resource(spawn_tag, 0x80800701)
                        binding = dict(placement_offset=placement["offset"],
                                       template=placement["template"],
                                       component_index=argument["component_index"],
                                       argument_offset=argument["offset"],
                                       spawn_table=argument["resource"],
                                       placement_rotation=placement["rotation"],
                                       placement_position=placement["position"])
                        if spawn is not None:
                            binding["spawn_points"] = spawn_points(spawn)
                        table_row["player_spawn_bindings"].append(binding)
    return result, sorted(missing)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--destination", type=lambda value: int(value, 16), required=True)
    parser.add_argument("--map", type=int, action="append", default=[], dest="maps")
    parser.add_argument("--scenario", type=lambda value: int(value, 16),
                        help="Resolve map names in this scenario's localized string bank")
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--missing", type=Path, required=True)
    args = parser.parse_args()
    tags = {}
    for directory in args.tags:
        for tag, entry in package.load_tags(directory).items():
            if tag in tags and tags[tag][:2] != entry[:2]:
                raise ValueError(f"conflicting source revision {tag:08x}")
            tags[tag] = entry
    result, missing = export(tags, args.destination, args.maps, args.scenario)
    for path, value in ((args.output, result), (args.missing, missing)):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(json.dumps(value, indent=2) + "\n")
    print(json.dumps(dict(maps=len(result["maps"]), sources=len(result["sources"]),
                          missing=len(missing))))


if __name__ == "__main__":
    main()
