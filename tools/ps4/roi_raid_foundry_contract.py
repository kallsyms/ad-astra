#!/usr/bin/env python3
"""Export the Foundry's native event/expression operands without naming effects.

Offsets are the build56578 GUID/typed-field joins recorded beside the result.
The PS3 event and expression tools are comparison sources, not Orbis execution
proof. In particular a volume count never supplies an individual carrier.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from roi_strike_contract import Tags, pointer, rows, u32
from roi_strike_collectible_layout import legacy_fields, native_fields_for_schema, native_type_index
from dynamic_type import decode as dynamic_type


# GUIDs and descriptor VAs come from the independently exported PS3 type
# registry. Field offsets in that image are never reused as Orbis offsets.
LAYOUTS = {
    "80800757": (0x5EBB243A, 0x01118A70),
    "808008f6": (0xBA8E271C, 0x0113DB90),
    "80800610": (0xF0CAF4C6, 0x011523A0),
    "80800883": (0xBEC8BEEF, 0x0113F258),
    "8080054e": (0x7418385E, 0x011215E0),
    "808029bc": (0x90E7E196, 0x011D2F40),
    "808029b6": (0x52E047ED, 0x01113DE0),
}


def damage_profiles(tags, component_tags=(0x8179EED9, 0x80AAA3A4)):
    metadata = dynamic_type(tags.get(0x80AAC4E7, 0x80800000))
    fields = {member["name"]: member for member in metadata["members"]}
    expected = {"base_vitality": (0x1C0, 9), "damage_sections": (0x1C8, 23), "shield_sections": (0x2D8, 23)}
    if any((fields[name]["ordinal_or_offset"], fields[name]["kind"]) != value for name, value in expected.items()):
        raise ValueError("native named damage fields changed")

    def bits(blob, at, words):
        return [word * 32 + bit for word in range(words) for bit in range(32)
                if u32(blob, at + word * 4) & (1 << bit)]

    profiles = {}
    for tag in component_tags:
        blob = tags.get(tag, 0x80800861)
        root = pointer(blob, 24)
        if u32(blob, root - 4) != 0x80AAC4E7:
            raise ValueError("holder damage definition class changed")
        sections = []
        for section in rows(blob, root + 0x1C8, 0x808029BC, 208):
            rules = []
            for rule in rows(blob, section + 192, 0x80802B6A, 84):
                flags = list(blob[rule + 72:rule + 76])
                if any(value not in (0, 1) for value in flags):
                    raise ValueError("invalid native damage-rule ignore flag")
                rules.append(dict(offset=rule, include_categories=bits(blob, rule, 1),
                    exclude_categories=bits(blob, rule + 4, 1), include_properties=bits(blob, rule + 8, 8),
                    exclude_properties=bits(blob, rule + 40, 8), ignore_flags=flags,
                    scale=struct.unpack_from("<f", blob, rule + 80)[0]))
            sections.append(dict(offset=section, name_hash=f"{u32(blob, section + 24):08x}",
                kind=blob[section + 160], default_scale=struct.unpack_from("<f", blob, section + 188)[0],
                rules=rules))
        profiles[f"{tag:08x}"] = dict(root=root, base_vitality=struct.unpack_from("<f", blob, root + 0x1C0)[0],
            sections=sections, shield_sections=[dict(priority=struct.unpack_from("<h", blob, at)[0],
                section_index=struct.unpack_from("<H", blob, at + 2)[0])
                for at in rows(blob, root + 0x2D8, 0x80802130, 4)])
    return dict(metadata=metadata, profiles=profiles,
        interpretation="The existing native damage rule semantics use the first matching rule, otherwise default scale; higher shield priority is processed first. Their general PS3 consumer is qualified, while live Orbis effect application remains to be observed.",
        limits="Category4 remains numeric here. A shield rule accepting category4 does not independently prove a SIVA charge pickup, projectile or impact.")


def endpoint(blob, at):
    packed = u32(blob, at + 32)
    return dict(scope=f"{u32(blob, at):08x}", resource=f"{u32(blob, at + 8):08x}",
                view_offset=struct.unpack_from("<Q", blob, at + 16)[0],
                schema=f"{u32(blob, at + 24):08x}", component_index=packed >> 16,
                flags=packed & 0xFFFF)


def export(tags):
    result = dict(format_version=1, build="56578.17.04.12.1251.evil",
                  entities={}, components={}, monitors=[])
    for tag in (0x8179EE9D, 0x8179EEA1):
        blob = tags.get(tag, 0x80800734)
        bindings = [dict(input=endpoint(blob, at), output=endpoint(blob, at + 40),
                         output_index=struct.unpack_from("<i", blob, at + 80)[0])
                    for at in rows(blob, 48, 0x8080054E, 88)]
        result["entities"][f"{tag:08x}"] = dict(bindings=bindings)
    for tag in (0x8179EEE3, 0x8179EEE7, 0x8179EEE5):
        blob = tags.get(tag, 0x80800861)
        root = pointer(blob, 24)
        schema = u32(blob, root - 4)
        value = dict(definition=f"{schema:08x}", root=root)
        if schema == 0x80800610:
            for namespace, field in (("triggers", 0x110), ("sustained", 0x120), ("one_shots", 0x130)):
                events = []
                for index, entry in enumerate(rows(blob, root + field, 0x80800629, 8)):
                    at = pointer(blob, entry)
                    kind = u32(blob, at - 4)
                    event = dict(index=index, offset=at, schema=f"{kind:08x}",
                                 name_hash=f"{u32(blob, at):08x}", dispatch_kind=blob[at + 28],
                                 delay_seconds=struct.unpack_from("<2f", blob, at + 12),
                                 duration_seconds=struct.unpack_from("<2f", blob, at + 20))
                    if namespace == "triggers":
                        event["children"] = [dict(namespace=blob[p], index=struct.unpack_from("<H", blob, p + 2)[0])
                                             for p in rows(blob, at + 32, 0x8080052C, 4)]
                        if kind == 0x80800757:
                            event.update(range=struct.unpack_from("<2f", blob, at + 64),
                                         input_index=u32(blob, at + 72))
                    elif namespace == "one_shots":
                        # Preserve this operand without promoting its resource
                        # class or dispatch number to a gameplay action name.
                        event["operand_20"] = f"{u32(blob, at + 32):08x}"
                    events.append(event)
                value[namespace] = events
            value["inputs"] = [dict(index=index, resource=f"{u32(blob, at):08x}",
                                    view_offset=struct.unpack_from("<Q", blob, at + 8)[0],
                                    schema=f"{u32(blob, at + 16):08x}",
                                    name_hash=f"{u32(blob, at + 32):08x}")
                               for index, at in enumerate(rows(blob, root + 0x150, 0x80800927, 40))]
        elif schema == 0x808008F6:
            channels = []
            for index, at in enumerate(rows(blob, root + 0xB8, 0x80800883, 112)):
                code = bytes(blob[p] for p in rows(blob, at + 8, 0x80800009, 1))
                constants = [struct.unpack_from("<4f", blob, p)
                             for p in rows(blob, at + 24, 0x80800090, 16)]
                channels.append(dict(index=index, name_hash=f"{u32(blob, at):08x}", bytecode=code.hex(),
                                     constants=constants, unknown_48=struct.unpack_from("<h", blob, at + 72)[0],
                                     unknown_4a=struct.unpack_from("<h", blob, at + 74)[0]))
            value["channels"] = channels
            for name, field in (("writable_names", 0xD8), ("native_input_names", 0xF8)):
                value[name] = [dict(scope=f"{u32(blob, at):08x}", name_hash=f"{u32(blob, at + 4):08x}",
                                    channel=u32(blob, at + 8)) for at in rows(blob, root + field, 0x8080087B, 12)]
        else:
            raise ValueError("unexpected Foundry component class")
        result["components"][f"{tag:08x}"] = value
    for tag in (0x8179EE79, 0x8179EE7A, 0x8179EE7B):
        blob = tags.get(tag, 0x80800861)
        root = pointer(blob, 24)
        if u32(blob, root - 4) != 0x80800733 or u32(blob, root + 16) != 0x808007CC:
            raise ValueError("unexpected object monitor definition/runtime")
        registry, packed = struct.unpack_from("<II", blob, root + 104)
        result["monitors"].append(dict(config=f"{tag:08x}", root=root,
                                       sensor_operand_68=f"{registry:08x}:{packed & 255}:{packed >> 16}"))
    result["source_hashes"] = tags.sources
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("tags", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--legacy-elf", type=Path, required=True)
    args = parser.parse_args()
    tags = Tags(args.tags)
    result = export(tags)
    image = args.native_image.read_bytes()
    native_index = native_type_index(image)
    result["native_executable_sha256"] = hashlib.sha256(image).hexdigest()
    with args.legacy_elf.open("rb") as handle:
        result["legacy_executable_sha256"] = hashlib.file_digest(handle, "sha256").hexdigest()
    layouts = {}
    for schema, (guid, legacy_va) in LAYOUTS.items():
        native_descriptor, table, native = native_fields_for_schema(image, int(schema, 16), native_index)
        legacy_descriptor, legacy = legacy_fields(args.legacy_elf, legacy_va, guid)
        same_order = [(row["kind"], row["extra"]) for row in native] == [(row["kind"], row["extra"]) for row in legacy]
        if not same_order:
            raise ValueError(f"native and legacy fixup field orders differ for {schema}")
        layouts[schema] = dict(guid=f"{guid:08x}", native_descriptor=native_descriptor,
                               native_guid=native_index[int(schema, 16)]["guid"],
                               native_field_table=table, legacy_descriptor=legacy_descriptor,
                               same_typed_field_order=same_order, native=native, legacy=legacy)
    result["layouts"] = layouts
    result["holder_damage"] = damage_profiles(tags)
    result["native_leaf_types"] = {f"{schema:08x}": native_index[schema] for schema in (0x80802B6A, 0x80802130)}
    # The legacy GUID is absent. roi_raid_monitor_contract.py independently
    # resolves the changed native GUID through its source ordinal and proves
    # this reference's count/identifier consumer; no old GUID is substituted.
    result["unmatched_legacy_type_guids"] = {"80800733": "b85be051"}
    if tags.missing:
        raise ValueError("missing Foundry source tags")
    args.output.write_text(json.dumps(result, indent=2, allow_nan=False) + "\n")


if __name__ == "__main__":
    main()
