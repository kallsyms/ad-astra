#!/usr/bin/env python3
"""Preserve Siege Engine carry/rig entities and qualified component metadata.

The map names only the hard-mode parts as explicit F4 placements. Their ordinary
use is reconstructed separately. Source fields and accepted-use patterns here
do not supply a player observation or a repair/socket completion report.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from roi_strike_collectible_layout import legacy_fields, native_fields_for_schema, native_type_index
from roi_strike_contract import Tags, pointer, read_json, rows, u32, write_json
from roi_raid_foundry_contract import endpoint


ENTITIES = (
    0x8179F62F, 0x8179F655, 0x8179F657, 0x8179F659, 0x8179F61D,
    0x8179F74C, 0x8179F750, 0x8179F753, 0x8179F74D, 0x817A8D01,
    0x8179FCEF, 0x817C345D,
    0x8179F704, 0x8179F705, 0x8179F706,
)
LAYOUTS = {
    "80802be9": (0x3710E814, 0x011089F8),
    "80800610": (0xF0CAF4C6, 0x011523A0),
    "80802818": (0x0FBE1C48, 0x010F9EE0),
    "80802580": (0xFAE72798, 0x01206350),
    "80802719": (0x32F146C6, 0x010CE2F0),
    "80802089": (0xDB7A868A, 0x0114A020),
    "8080209b": (0x70B6343B, 0x010D9CA0),
    "80802c02": (0x915C97CD, 0x0112D2A0),
    "80802698": (0x27D4C36B, 0x01102D90),
    "808028b6": (0xB173FB8E, 0x0113A1C8),
    "80802683": (0x145B5AC2, 0x010FB668),
    "808007dd": (0xEB02D0C6, 0x0114FAB8),
    "8080261b": (0xA16D79C4, 0x01133C30),
    "808027b5": (0xB5BA4E2B, 0x0117F208),
    "808003bb": (0xBBF6CE98, 0x0113E3D8),
    "80802b43": (0xABEEB34A, 0x011382F8),
    "8080211f": (0x84F30712, 0x01128410),
    "80800576": (0x1B91899A, 0x010FDE58),
    "80802761": (0x335567F8, 0x011073B0),
    "808007d2": (0xEC08CB9C, 0x011501B8),
}


def export(source, tags):
    result = dict(version=3, registry="89ee93a7", map_bubble=23,
                  scope="Siege physical carry assets, carried/released children, rig and skiff. Ordinary use of hard-named assets is reconstructed; socket producer unresolved.",
                  controllers=[], entities={}, components={})
    for controller in source["controllers"]:
        if controller.get("key") == "89ee93a7" and (
                controller["variant"] == 4 and controller["index"] in (0, 34, 35, 36) or
                "carry_object" in controller["name"] or "repair_time" in controller["name"]):
            result["controllers"].append(controller)
    for tag in ENTITIES:
        blob = tags.get(tag, 0x80800734)
        if blob is None:
            continue
        components = [u32(blob, at) for at in rows(blob, 32, 0x80800715, 12)]
        bindings = [dict(input=endpoint(blob, at), output=endpoint(blob, at + 40),
                         output_index=u32(blob, at + 80)) for at in rows(blob, 48, 0x8080054E, 88)]
        result["entities"][f"{tag:08x}"] = dict(components=[f"{c:08x}" for c in components], bindings=bindings)
        for component in components:
            key = f"{component:08x}"
            if key in result["components"]:
                continue
            data = tags.get(component, 0x80800861)
            if data is None:
                continue
            root, runtime = pointer(data, 24), pointer(data, 16)
            row = dict(definition=f"{u32(data, root - 4):08x}", root=root,
                       runtime_schema=f"{u32(data, runtime - 4):08x}", runtime_offset=runtime)
            if row["definition"] == "80802be9":
                # Exact complete typed metadata join below qualifies these
                # offsets; no gameplay meaning is assigned to their values.
                row["unnamed_hash_64"] = f"{u32(data, root + 100):08x}"
                row["unnamed_hash_68"] = f"{u32(data, root + 104):08x}"
            result["components"][key] = row
    result["source_hashes"] = tags.sources
    return result


def joined_offset(layouts, schema, legacy_offset):
    layout = layouts[schema]
    matches = [field["index"] for field in layout["legacy"] if field["offset"] == legacy_offset]
    if len(matches) != 1:
        raise ValueError("consumer offset has no unique complete metadata join")
    return layout["native"][matches[0]]["offset"]


def carry_contract(tags, layouts):
    result = dict(parts=[], exhaustion={}, timer={})
    child_offset = joined_offset(layouts, "80802580", 0x2D4)
    release_offset = joined_offset(layouts, "80802580", 0x2E4)
    effect_offset = joined_offset(layouts, "80802698", 0x198)
    for name, component, modifier in (
            ("a", 0x8179F6D8, 0x8179F908),
            ("b", 0x8179F6D1, 0x8179F8FE),
            ("c", 0x8179F6C8, 0x8179F8F0)):
        data = tags.get(component, 0x80800861)
        effect = tags.get(modifier, 0x80800861)
        root, effect_root = pointer(data, 24), pointer(effect, 24)
        result["parts"].append(dict(part=name, carry_component=f"{component:08x}",
            carried_entity=f"{u32(data, root + child_offset):08x}",
            released_entity=f"{u32(data, root + release_offset):08x}",
            modifier_component=f"{modifier:08x}",
            player_effect_identifier=f"{u32(effect, effect_root + effect_offset):08x}"))
    data = tags.get(0x8179F8F4, 0x80800861)
    root = pointer(data, 24)
    code_pointer = joined_offset(layouts, "80802698", 0x1F8)
    constants_pointer = joined_offset(layouts, "80802698", 0x200)
    code = bytes(data[at] for at in rows(data, root + code_pointer - 8, 0x80800009, 1))
    constants = [list(struct.unpack_from("<4f", data, at))
                 for at in rows(data, root + constants_pointer - 8, 0x80800090, 16)]
    if code != bytes.fromhex("34003e00") or constants != [[10.0] * 4]:
        raise ValueError("installed release lifetime expression changed")
    result["exhaustion"] = dict(modifier_component="8179f8f4",
        player_effect_identifier=f"{u32(data, root + effect_offset):08x}",
        duration_qualified=True, duration_seconds=10.0,
        qualification="Legacy lifetime consumer and complete native metadata joins; native elapsed timing not observed.",
        lifetime_consumer=dict(interface="808027b5", initialize="004a2510", tick="004a2628", expiry="004a2414",
            reference="captures/ps3/analysis/20261007-encounter-workflow/crota-relic-damage-contract.json#shield_depletion.lifetime",
            independent_legacy_component="8108e670", independent_legacy_component_root=0x154,
            independent_legacy_component_sha256="7997c597ea1a8eb27798cecb05ac76edc0917243ee29ba064f4777c22186dd2a",
            legacy_lifetime_offset=0x1A8, native_lifetime_offset=joined_offset(layouts, "80802698", 0x1A8),
            legacy_expression_offset=0x1E8, native_expression_offset=joined_offset(layouts, "80802698", 0x1E8)),
        embedded_expression=dict(bytecode=code.hex(), constants=constants,
            native_code_header_offset=code_pointer - 8,
            native_constants_header_offset=constants_pointer - 8,
            consumer_meaning_qualified=True))
    data = tags.get(0x8179F8F1, 0x80800861)
    root = pointer(data, 24)
    # Identifier/duration/rate are one registered 12-byte descriptor field;
    # its internal scalars have no pointer-width change.
    start = joined_offset(layouts, "80802c02", 0x30)
    expiry = joined_offset(layouts, "80802c02", 0x40)
    duration = struct.unpack_from("<f", data, root + start + 4)[0]
    rate = data[root + start + 8]
    if duration != 10.0 or rate != 5:
        raise ValueError("installed carry timer changed")
    result["timer"] = dict(component="8179f8f1", identifier=f"{u32(data, root + start):08x}",
        duration_seconds=duration, rate=rate, native_duration_offset=start + 4,
        native_rate_offset=start + 8, expiry_pattern=f"{u32(data, root + expiry):08x}")
    return result


def socket_contract(tags, layouts):
    """Retain actual matching use patterns without inventing a wire producer."""
    event = tags.get(0x8179F6A6, 0x80800861)
    event_root = pointer(event, 24)
    one_shots = list(rows(event, event_root + 0x130, 0x80800629, 8))
    use_pattern_offset = joined_offset(layouts, "80802b43", 0x1B8)
    if use_pattern_offset != 0x2D0:
        raise ValueError("accepted-use pattern field changed")
    sockets = []
    for index, (part, entity, component, pattern, carry_component) in enumerate((
            ("a", 0x8179F704, 0x8179F7F6, 0x8179F9CA, 0x8179F6DC),
            ("b", 0x8179F705, 0x8179F7F9, 0x8179F9CD, 0x8179F6D4),
            ("c", 0x8179F706, 0x8179F7FA, 0x8179F9CE, 0x8179F6CD))):
        action = pointer(event, one_shots[index])
        if (u32(event, action - 4), event[action + 28], u32(event, action + 32)) != (
                0x808003BB, 10, entity):
            raise ValueError("rig child creation action changed")
        definition = tags.get(component, 0x80800861)
        root = pointer(definition, 24)
        if (u32(definition, root - 4), u32(definition, root + 16),
                u32(definition, root + use_pattern_offset)) != (0x80802B43, 0x8080211F, pattern):
            raise ValueError("socket accepted-use binding changed")
        blob = tags.get(pattern, 0x80800576)
        actions = []
        for entry in rows(blob, 8, 0x808007D2, 16):
            payload = pointer(blob, entry + 8)
            if payload is None or u32(blob, payload - 4) != 0x80802761:
                raise ValueError("socket use is no longer two typed named actions")
            actions.append(dict(context=f"{u32(blob, entry):08x}",
                                schema="80802761", identifier=f"{u32(blob, payload):08x}"))
        label = tags.get(carry_component, 0x80800861)
        label_root = pointer(label, 24)
        matching_identifier = u32(label, label_root + 0x64)
        if len(actions) != 2 or int(actions[0]["identifier"], 16) != matching_identifier or actions[1]["identifier"] != "52c95207":
            raise ValueError("socket named actions no longer match their distinct part")
        sockets.append(dict(part=part, entity=f"{entity:08x}",
            component=f"{component:08x}", definition="80802b43", runtime="8080211f",
            created_by=dict(component="8179f6a6", namespace="one_shots", index=index,
                            action_schema="808003bb", dispatch_kind=10, entity_offset=32),
            accepted_use_pattern=f"{pattern:08x}", native_pattern_offset=use_pattern_offset,
            cooldown_seconds=struct.unpack_from("<f", definition, root + 0x280)[0],
            count_limit=struct.unpack_from("<i", definition, root + 0x284)[0],
            part_property_component=f"{carry_component:08x}",
            matching_part_identifier=f"{matching_identifier:08x}", actions=actions))
    return dict(sockets=sockets,
        consumer_reference="progress_logs/ps4-port/roi-raid-aksis-input.json.gz#runtime_classes/8080211f",
        accepted_use_consumer="003ec510", count_increment_instruction="003ec6bb",
        replica_consumer="003ec980",
        limits="Distinct source identifiers qualify the authored part/use-pattern match. Named actions are local messages; no owner-bound BAP accepted-use report, installed-socket observation or gameplay is inferred.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--tags", action="append", type=Path, required=True)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--legacy-elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    tags = Tags(args.tags[0])
    for directory in args.tags[1:]:
        for tag, entry in Tags(directory).paths.items():
            if tag in tags.paths:
                old, kind = tags.paths[tag]
                if kind != entry[1] or old.read_bytes() != entry[0].read_bytes():
                    raise ValueError("conflicting installed tag revisions")
            else:
                tags.paths[tag] = entry
    result = export(read_json(args.source), tags)
    image = args.native_image.read_bytes()
    types = native_type_index(image)
    result["native_type_index"] = dict(count=len(types), entries_file_offset="012b1130",
                                       stride=16, source_schema_encoding="80800000 | (u16 bank << 13) | u16 ordinal")
    result["native_image_sha256"] = hashlib.sha256(image).hexdigest()
    with args.legacy_elf.open("rb") as handle:
        result["legacy_image_sha256"] = hashlib.file_digest(handle, "sha256").hexdigest()
    result["layouts"] = {}
    for schema, (guid, va) in LAYOUTS.items():
        native_descriptor, table, native = native_fields_for_schema(image, int(schema, 16), types)
        legacy_descriptor, legacy = legacy_fields(args.legacy_elf, va, guid)
        same = [(f["kind"], f["extra"]) for f in native] == [(f["kind"], f["extra"]) for f in legacy]
        if not same:
            raise ValueError("Siege component typed field order changed")
        result["layouts"][schema] = dict(legacy_guid=f"{guid:08x}", native_guid=types[int(schema, 16)]["guid"],
                                         same_typed_field_order=same,
                                         native_descriptor=native_descriptor, native_field_table=table,
                                         legacy_descriptor=legacy_descriptor, native=native, legacy=legacy)
    result["carry"] = carry_contract(tags, result["layouts"])
    result["repair_interactions"] = socket_contract(tags, result["layouts"])
    result["source_hashes"] = tags.sources
    if tags.missing:
        raise ValueError("Siege source component dependencies missing")
    write_json(args.output, result)
    print(f"{len(result['entities'])} entities, {len(result['components'])} components; no gameplay producer inferred")


if __name__ == "__main__":
    main()
