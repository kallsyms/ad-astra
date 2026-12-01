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
from roi_strike_collectible_layout import legacy_fields, native_fields


# GUIDs and descriptor VAs come from the independently exported PS3 type
# registry. Field offsets in that image are never reused as Orbis offsets.
LAYOUTS = {
    "80800757": (0x5EBB243A, 0x01118A70),
    "808008f6": (0xBA8E271C, 0x0113DB90),
    "80800610": (0xF0CAF4C6, 0x011523A0),
    "80800883": (0xBEC8BEEF, 0x0113F258),
    "8080054e": (0x7418385E, 0x011215E0),
}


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
    result["native_executable_sha256"] = hashlib.sha256(image).hexdigest()
    with args.legacy_elf.open("rb") as handle:
        result["legacy_executable_sha256"] = hashlib.file_digest(handle, "sha256").hexdigest()
    layouts = {}
    for schema, (guid, legacy_va) in LAYOUTS.items():
        native_descriptor, table, native = native_fields(image, guid)
        legacy_descriptor, legacy = legacy_fields(args.legacy_elf, legacy_va, guid)
        same_order = [(row["kind"], row["extra"]) for row in native] == [(row["kind"], row["extra"]) for row in legacy]
        layouts[schema] = dict(guid=f"{guid:08x}", native_descriptor=native_descriptor,
                               native_field_table=table, legacy_descriptor=legacy_descriptor,
                               same_typed_field_order=same_order, native=native, legacy=legacy)
    result["layouts"] = layouts
    # The installed monitor descriptor has this schema, but its old GUID has
    # no match in this executable. Its +68 operand is retained without naming
    # it a native target until the new producer/consumer is independently joined.
    result["unmatched_legacy_type_guids"] = {"80800733": "b85be051"}
    if tags.missing:
        raise ValueError("missing Foundry source tags")
    args.output.write_text(json.dumps(result, indent=2, allow_nan=False) + "\n")


if __name__ == "__main__":
    main()
