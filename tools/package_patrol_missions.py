#!/usr/bin/env python3
"""Export selected retail Patrol missions and beacons from registered packages.

Catalogs are full package_sensor_catalog.py outputs. All runtime identities and
positions come from the packages. Selection and globally placed scan map scopes
below are server policy, checked against the historical destination guides and
the authored object locations. Coordinates are not safe player landing poses.
"""
import argparse
import json
from pathlib import Path

from json_artifact import write_json
import package_sensor_catalog as package
from package_collectibles import placements
from package_patrol_terminals import export as export_terminals


SELECTIONS = {
    "patrol": [
        ("patrol_kill_enemy", "Cosmodrome Cordon", None),
        ("patrol_scan_ship", "Verbal Space Program", 7),
        ("patrol_scan_nm", "History of Flight", 6),
    ],
    "moon-patrol": [
        ("patrol_kill_enemy", "Surface Sanction", None),
        ("patrol_scan_nm_1", "The Accelerator", 1),
        ("patrol_scan_weap", "Will it Blow?", 1),
    ],
    "venus-patrol": [
        ("patrol_kill_enemy", "Gonna Need More Bullets", None),
        ("patrol_scan_ship", "Backup Power", 20),
        ("patrol_scan_shader", "Kilowatt Hours", 20),
    ],
    "mars-patrol": [
        ("patrol_kill_enemy", "Don't Stop Until They Drop", None),
        ("patrol_scan_weap", "Caballistic", 18),
        ("patrol_scan_crypt", "I Don't Get It", 18),
    ],
}


def export(catalog, tags, selected):
    slots, bindings = {}, {}
    for obj in catalog["objects"]:
        for slot in obj["slots"]:
            key = slot["key"], slot["name"], slot["variant"]
            if key in slots and slots[key] != slot:
                raise ValueError(f"conflicting authored slot: {key}")
            slots[key] = slot
        for placement in obj["placements"]:
            for binding in placement["bindings"]:
                if binding["variant"] != 4:
                    continue
                name = obj["slots"][binding["index"]]["name"]
                if not name.startswith("patrol_scan_"):
                    continue
                key = binding["key"], binding["variant"], binding["index"]
                if key in bindings and bindings[key]["config_tag"] != binding["config_tag"]:
                    raise ValueError(f"conflicting binding: {key}")
                bindings[key] = binding

    def slot(registry, name, family):
        result = slots[registry, name, family]
        return dict(key=result["key"], variant=family, index=result["index"], name=name)

    controllers = [s for s in slots.values() if s["name"].endswith("controller._meta_objective")]
    if len(controllers) != 1:
        raise ValueError("expected one Patrol meta objective")
    controller = controllers[0]
    registry = controller["key"]
    missions = []
    for name, title, map_bubble in selected:
        mission = dict(name=name, title=title, objective=slot(registry, name + "._player_objective", 32))
        if map_bubble is not None:
            obj = slot(registry, name + "._placement._object", 4)
            binding = bindings[registry, 4, obj["index"]]
            if binding["component_class"] != "8080092e" or binding["map_bubble"] not in (-1, map_bubble):
                raise ValueError("scan object class or map scope mismatch")
            blob = tags[int(binding["config_tag"], 16)][1]
            root = binding["descriptor_offset"]
            candidates = placements(blob, root + 0x44)
            if len(candidates) != 1 or candidates[0]["template"] != "80aa9f7e":
                raise ValueError("expected the common retail Ghost scan template")
            mission["scan"] = dict(
                object=obj, filter=slot(registry, name + "._placement._object_filter", 33),
                nav_point=slot(registry, name + "._nav_point", 44),
                nav_exclusion=slot(registry, name + "._nav_excl", 58),
                target=slot(registry, name + "._object", 61),
                token=f"{package.word(blob, root + 0x34):08x}",
                position=candidates[0]["position"], map_bubble=map_bubble,
                config_tag=binding["config_tag"], template=candidates[0]["template"],
            )
        missions.append(mission)
    terminals = {}
    for terminal in export_terminals(catalog, tags)["terminals"]:
        key = terminal["key"], terminal["index"]
        if key in terminals and terminals[key] != terminal:
            raise ValueError(f"conflicting terminal: {key}")
        terminals[key] = terminal
    return dict(meta=slot(registry, controller["name"], 32),
                terminals=list(terminals.values()), missions=missions)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--catalog-dir", type=Path, required=True)
    parser.add_argument("--tags", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    tags = package.load_tags(args.tags)
    destinations = {name: export(json.loads((args.catalog_dir / (name + "-audit.json")).read_text()), tags, missions)
                    for name, missions in SELECTIONS.items()}
    write_json(args.output, dict(format_version=1, destinations=destinations), indent=2)


if __name__ == "__main__":
    main()
