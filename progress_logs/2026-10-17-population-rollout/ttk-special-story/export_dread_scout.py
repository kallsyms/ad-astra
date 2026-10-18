"""Export the exact private Hull resources used by Dread Patrol scouting.

Run against the already verified registered PS3 1.24 extraction, with current
repo tools on PYTHONPATH. No package extraction or serving catalog filter runs.
"""

import argparse
import hashlib
import json
from pathlib import Path

import package_encounter_graph as encounter
import package_placement
import package_sensor_catalog as package
import public_world_catalog


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    tags = {}
    for directory in args.tags:
        for tag, value in package.load_tags(directory).items():
            if tag in tags and tags[tag][:2] != value[:2]:
                raise ValueError(f"conflicting source {tag:08x}")
            tags[tag] = value
    scenario_tag = 0x812700E8
    scenario = package.parse_scenario(tags[scenario_tag][1])
    states = []
    for state in scenario["states"]:
        scene = package.scene_objects(tags, int(state["entry_tag"], 16))
        if scene["map_bubble"] == 1:
            states.append((state, scene))
    assert len(states) == 1
    state, scene = states[0]
    catalog = package.build_catalog(tags, {int(value, 16) for value in scene["objects"]})
    roster = package.scene_roster(catalog, scene["objects"], 1, scene["object_groups"])
    selected = {(1, 32), (3, 33), (1, 59), (3, 60)}
    controllers = []
    candidates = []
    source_tags = {scenario_tag, int(state["entry_tag"], 16), int(scene["resource_list"], 16)}
    for obj in catalog["objects"]:
        if obj["tag"] not in scene["object_groups"][2]:
            continue
        source_tags.add(int(obj["tag"], 16))
        for placement in obj["placements"]:
            if placement["map_bubble"] not in (-1, 1):
                continue
            for binding in placement["bindings"]:
                if binding["key"] != "4e8d6ed0" or (binding["variant"], binding["index"]) not in selected:
                    continue
                sensor = next(value for value in roster if value["key"] == binding["key"] and
                              value["variant"] == binding["variant"] and value["index"] == binding["index"])
                assert sensor["resource_groups"] == [2]
                config_tag = int(binding["config_tag"], 16)
                raw = tags[config_tag][1]
                offset = binding["descriptor_offset"]
                source_tags.add(config_tag)
                controller = dict(binding, name=sensor["name"], object=obj["tag"], resource_groups=[2],
                                  descriptor_hex=raw[offset:offset + 80].hex())
                if binding["variant"] == 1:
                    definition_tag = package.word(raw, offset + 0x44)
                    definition = tags[definition_tag][1]
                    source_tags.add(definition_tag)
                    controller["definition_tag"] = f"{definition_tag:08x}"
                    controller["candidate_placements"] = package_placement.squad_candidates(definition)
                    candidates.append(dict(key=sensor["key"], index=sensor["index"], name=sensor["name"],
                                           definition_tag=f"{definition_tag:08x}",
                                           definition_sha256=hashlib.sha256(definition).hexdigest(),
                                           members=public_world_catalog.squad_members(definition)))
                else:
                    controller["ai"] = encounter.parse_ai_policies(raw, offset)
                    assert len(controller["ai"]["policies"]) == 1
                controllers.append(controller)
    assert len(controllers) == 4 and len(candidates) == 2
    fixture = dict(format_version=1, scenario=f"{scenario_tag:08x}", map_bubble=1,
                   state_index=state["state_index"], state_hash=state["state_hash"],
                   entry_tag=state["entry_tag"], resource_list=scene["resource_list"],
                   private_objects=scene["object_groups"][2], controllers=controllers,
                   candidates=candidates, source=[dict(tag=f"{tag:08x}", size=len(tags[tag][1]),
                       sha256=hashlib.sha256(tags[tag][1]).hexdigest()) for tag in sorted(source_tags)],
                   limits=["One actor per category and beacon0 activation are reconstructed finite policy.",
                           "The source Hive area623 also retains an unresolved external area member; native routing remains authoritative.",
                           "Firing areas are AI geometry, not player landing positions."])
    args.output.write_text(json.dumps(fixture, indent=2) + "\n")


if __name__ == "__main__":
    main()
