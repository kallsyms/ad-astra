#!/usr/bin/env python3
"""Export Foundry station anchors, unmanaged entities and world-device source.

This keeps the F4 spark anchor, real world model/device and actual unmanaged
interactable distinct. Numeric action IDs are not pickup/deposit receipts.
"""

import argparse
import hashlib
from pathlib import Path
import struct

from dynamic_type import decode as dynamic_type
from device_controllers import device_placements
from item_visuals import BUILD_56578_IMAGES
from roi_raid_aksis_input_contract import merged_tags
from roi_raid_foundry_contract import endpoint
from roi_raid_vosik_contract import events, expressions
from roi_strike_collectible_layout import native_fields_for_schema, native_type_index
from roi_strike_contract import pointer, placement, read_json, rows, u32, write_json


ENTITIES = (0x8179EE9D, 0x8179EE7F, 0x8179EE80, 0x817E83B1)


def export(source, tags, image):
    image_hash = hashlib.sha256(image).hexdigest()
    if image_hash not in BUILD_56578_IMAGES:
        raise ValueError("unsupported Foundry native executable")
    types = native_type_index(image)
    result = dict(version=2, build=56578, map_bubble=21, registry="9248431d",
                  source_image_sha256=image_hash, entities={}, components={}, layouts={},
                  scenario_placements=[], world_placements=[], device_controllers=[])
    result["native_instance_binding"] = dict(
        controller_definition_offset=104, placement_offset=128, runtime_record_offset=160,
        constructor_rvas=["0032dda1", "0032dda8"], resolver_rvas=["001202ac", "00322918"],
        consumer_proof="progress_logs/ps4-port/roi-raid-vosik-device-targets.json.gz")

    def resource(tag, schema=None):
        return tags.get(tag, schema)

    for tag in ENTITIES:
        blob = resource(tag, 0x80800734)
        if blob is None:
            continue
        components = [u32(blob, at) for at in rows(blob, 32, 0x80800715, 12)]
        result["entities"][f"{tag:08x}"] = dict(
            components=[f"{component:08x}" for component in components],
            bindings=[dict(input=endpoint(blob, at), output=endpoint(blob, at + 40), output_index=u32(blob, at + 80))
                      for at in rows(blob, 48, 0x8080054E, 88)])
        for component in components:
            key = f"{component:08x}"
            if key in result["components"]:
                continue
            data = resource(component, 0x80800861)
            if data is None:
                continue
            root, runtime = pointer(data, 24), pointer(data, 16)
            schema = u32(data, root - 4)
            value = dict(definition=f"{schema:08x}", definition_offset=root,
                         runtime=f"{u32(data, runtime - 4):08x}")
            if schema == 0x80800610:
                value.update(events(data, root))
            elif schema == 0x808008F6:
                value.update(expressions(data, root))
            elif schema == 0x80802B43:
                pattern = u32(data, root + 0x2D0)
                value.update(cooldown=struct.unpack_from("<f", data, root + 0x280)[0],
                             use_limit=struct.unpack_from("<i", data, root + 0x284)[0],
                             accepted_use_pattern=f"{pattern:08x}")
                pattern_data = resource(pattern, 0x80800576)
                if pattern_data is not None:
                    actions = []
                    for at in rows(pattern_data, 8, 0x808007D2, 16):
                        action = pointer(pattern_data, at + 8)
                        kind = u32(pattern_data, action - 4)
                        if kind not in (0x80802906, 0x80802761):
                            raise ValueError("station accepted-use action tree changed")
                        actions.append(dict(offset=action, schema=f"{kind:08x}",
                                            numeric_identifier=f"{u32(pattern_data, action):08x}"))
                    value["accepted_use_actions"] = actions
            elif schema == 0x808025E3:
                # Complete native typed order is retained below. These are
                # numeric selector words, not an inferred endpoint polarity.
                value["selector_words"] = {f"{offset:03x}": f"{u32(data, root + offset):08x}"
                                           for offset in (0x484, 0x488, 0x48C)}
            result["components"][key] = value

    scenario = resource(0x8179EE7E, 0x808009A2)
    if scenario is not None:
        result["scenario_placements"] = [placement(scenario, at)
            for at in rows(scenario, 8, 0x80800406, 144)
            if u32(scenario, at) in (0x8179EE7F, 0x8179EE80)]
        if len(result["scenario_placements"]) != 6:
            raise ValueError("Foundry unmanaged station placements changed")

    world = resource(0x817E8398)
    visited = set()
    if world is not None:
        for at in rows(world, 8, 0x80800767, 4):
            container = resource(u32(world, at), 0x80800343)
            if container is None:
                continue
            for ref in rows(container, 24, 0x80804109, 4):
                tag = u32(container, ref)
                if tag in visited:
                    continue
                visited.add(tag)
                table = resource(tag, 0x808009A2)
                if table is None:
                    continue
                for row in rows(table, 8, 0x80800406, 144):
                    if u32(table, row) == 0x817E83B1:
                        result["world_placements"].append(dict(table=f"{tag:08x}", **placement(table, row)))

    scoped_objects = [row for row in source["controllers"]
                      if row.get("key") == "9248431d" and row.get("variant") == 4]
    targets = device_placements(dict(controllers=scoped_objects), tags, (0x817E8398,))
    for controller in source["controllers"]:
        if controller.get("key") != "9248431d" or controller.get("variant") != 22:
            continue
        data = resource(int(controller["config_tag"], 16), 0x80800861)
        if data is None:
            continue
        root = pointer(data, 24)
        if u32(data, root - 4) != 0x8080297B:
            raise ValueError("Foundry device controller class changed")
        name = pointer(data, root + 96)
        end = data.find(b"\0", name, min(name + 512, len(data)))
        if end < 0 or data[name:end].decode("ascii") != controller["name"]:
            raise ValueError("Foundry device controller source name changed")
        if (u32(data, root + 64), u32(data, root + 68), struct.unpack_from("<i", data, root + 72)[0]) != (
                0x9248431D, (controller["index"] << 16) | 22, 21):
            raise ValueError("Foundry device native registry/slot/map binding changed")
        identity = f"{struct.unpack_from('<Q', data, root + 104)[0]:016x}"
        matches = [row for row in targets if row["identity"] == identity]
        if len(matches) > 1 or controller["index"] in (69, 70, 71) and len(matches) != 1:
            raise ValueError("Foundry device target identity lacks one exact source placement")
        result["device_controllers"].append(dict(controller, definition_offset=root, name_offset=name,
                                                  placement_identity=identity, target_placements=matches))

    for schema in (0x80800610, 0x808008F6, 0x808025E3, 0x80802B43, 0x8080297B, 0x80802906, 0x80802761):
        descriptor, table, fields = native_fields_for_schema(image, schema, types)
        result["layouts"][f"{schema:08x}"] = dict(type=types[schema], descriptor=descriptor,
                                                field_table=table, fields=fields)
    result["anchor_network_metadata"] = {}
    for tag in (0x80AADB7F, 0x80AADB7E):
        data = resource(tag, 0x80800000)
        if data is not None:
            result["anchor_network_metadata"][f"{tag:08x}"] = dynamic_type(data)
    result["sources"] = tags.sources
    result["missing_tags"] = [f"{tag:08x}" for tag in sorted(tags.missing)]
    if not tags.missing:
        if result["entities"]["8179ee9d"]["components"] != ["80aadb7d", "8179eee3"]:
            raise ValueError("Foundry F4 anchor component closure changed")
        for tag, schema in (("8179ee99", "80802b43"), ("817e83fd", "808025e3")):
            if result["components"].get(tag, {}).get("definition") != schema:
                raise ValueError("Foundry actual interactable/device component changed")
        if len(result["world_placements"]) != 3 or len(result["device_controllers"]) != 4:
            raise ValueError("Foundry world instances or scoped device controller count changed")
    result["limits"] = ("F4 station[0..2] are separate network/event anchors, not the complete world device. "
        "The unmanaged station interactable has unlimited uses and two numeric named actions. "
        "Neither those local actions nor proximity alone identifies a BAP deposit. "
        "The three F22 station targets are joined by the actual native instance identity, not name or proximity. "
        "The door target is unresolved in this map closure. Charge counter semantics and endpoint polarity remain unqualified; "
        "F4 index and logical station index are not equated. No progression or ownership is granted.")
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--output", type=Path)
    parser.add_argument("--missing", action="store_true")
    args = parser.parse_args()
    result = export(read_json(args.source), merged_tags(args.tags), args.native_image.read_bytes())
    if args.missing:
        print("\n".join(result["missing_tags"]))
    elif result["missing_tags"] or args.output is None:
        parser.error("extract the missing closure with --missing, then supply --output")
    else:
        write_json(args.output, result)
        print(f"{len(result['entities'])} entities, {len(result['components'])} components; no deposit credit")


if __name__ == "__main__":
    main()
