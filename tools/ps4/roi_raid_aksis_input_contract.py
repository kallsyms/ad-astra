#!/usr/bin/env python3
"""Preserve Aksis chest, weakspot and native interaction boundaries.

Inputs remain private. The output contains typed metadata, hashes, source
identities and bounded disassembly; it does not create gameplay observations.
Run with Capstone and the exact build-56578 executable.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from dynamic_type import decode as dynamic_type
from orbis_ownership_contract import Image
from roi_strike_collectible_layout import legacy_fields, native_fields_for_schema, native_type_index
from roi_strike_contract import Tags, pointer, rows, u32, write_json


def merged_tags(directories):
    tags = Tags(directories[0])
    for directory in directories[1:]:
        for tag, value in Tags(directory).paths.items():
            if tag in tags.paths and tags.paths[tag][0].read_bytes() != value[0].read_bytes():
                raise ValueError(f"conflicting source revisions for {tag:08x}")
            tags.paths[tag] = value
    return tags


def export(image_path, legacy_path, directories, network_fields):
    image = Image(image_path)
    types = native_type_index(image.blob)
    tags = merged_tags(directories)

    def get(tag, kind=None):
        value = tags.get(tag, kind)
        if value is None:
            raise ValueError(f"missing source dependency {tag:08x}")
        return value

    def component(tag, schema):
        blob = get(tag, 0x80800861)
        root = pointer(blob, 24)
        if root is None or u32(blob, root - 4) != schema:
            raise ValueError(f"component definition changed for {tag:08x}")
        return blob, root

    def entity(tag):
        blob = get(tag, 0x80800734)
        return [f"{u32(blob, at):08x}" for at in rows(blob, 32, 0x80800715, 12)]

    def pattern(tag):
        blob = get(tag, 0x80800576)

        def decode_action(action):
            schema = u32(blob, action - 4)
            entry = dict(offset=action, schema=f"{schema:08x}")
            if schema == 0x80802388:
                entry["attached_entity"] = f"{u32(blob, action + 8):08x}"
            elif schema == 0x80802065:
                entry["prefab_entity"] = f"{u32(blob, action + 8):08x}"
            elif schema in (0x80802761, 0x80802906):
                entry["identifier"] = f"{u32(blob, action):08x}"
            elif schema == 0x8080286A:
                entry["context_actions"] = decode_actions(action + 16)
            return entry

        def decode_actions(field):
            result = []
            for at in rows(blob, field, 0x808007D2, 16):
                action = pointer(blob, at + 8)
                if action is None:
                    raise ValueError("pattern action is absent")
                result.append(decode_action(action))
            return result

        result = decode_actions(8)
        return result

    components = {}
    for tag, schema in ((0x8179E424, 0x80802B8F), (0x8179E8AF, 0x80802B8F),
                        (0x8179E78E, 0x80802B43), (0x8179E448, 0x80AAC4E7),
                        (0x8179E498, 0x80AAC4E7), (0x8179E39C, 0x808028B6)):
        blob, root = component(tag, schema)
        row = dict(schema=f"{schema:08x}", root=root,
                   runtime=f"{u32(blob, root + 16):08x}")
        if schema == 0x80802B8F:
            target = pointer(blob, root + 0x68)
            if target is None or u32(blob, target - 4) != 0x808026DA:
                raise ValueError("weakspot binding lost its typed pattern")
            row.update(binding_key=f"{u32(blob, root + 0x60):08x}",
                       context_key=f"{u32(blob, root + 0x64):08x}",
                       pattern=f"{u32(blob, target + 8):08x}")
        elif schema == 0x80802B43:
            row.update(cooldown=struct.unpack_from("<f", blob, root + 0x280)[0],
                       count_limit=struct.unpack_from("<i", blob, root + 0x284)[0],
                       accepted_use_pattern=f"{u32(blob, root + 0x2D0):08x}")
        elif schema == 0x808028B6:
            row["pattern"] = f"{u32(blob, root + 0x68):08x}"
        else:
            row["base_vitality"] = struct.unpack_from("<f", blob, root + 0x1C0)[0]
        components[f"{tag:08x}"] = row
    if components["8179e448"]["base_vitality"] != 1000 or components["8179e498"]["base_vitality"] != 105000:
        raise ValueError("installed chest or boss vitality changed")

    # Qualify the damage field names against the actual script-defined class.
    damage = dynamic_type(get(0x80AAC4E7, 0x80800000))
    vitality = [row for row in damage["members"] if row["name"] == "base_vitality"]
    if len(vitality) != 1 or vitality[0]["ordinal_or_offset"] != 0x1C0:
        raise ValueError("dynamic vitality field is not source-qualified")

    descriptor, table, native = native_fields_for_schema(image.blob, 0x80802698, types)
    old_descriptor, old = legacy_fields(legacy_path, 0x1102D90, 0x27D4C36B)
    if [(v["kind"], v["extra"]) for v in native] != [(v["kind"], v["extra"]) for v in old]:
        raise ValueError("complete effect-identifier typed order changed")
    ordinal = [v["index"] for v in old if v["offset"] == 0x198]
    if len(ordinal) != 1 or native[ordinal[0]]["offset"] != 0x28C:
        raise ValueError("effect identifier no longer joins legacy consumer offset")
    effects = {}
    for tag in (0x8179E399, 0x8179E39B, 0x8179E3BD, 0x8179E78D, 0x8179E5DE, 0x8179EB96):
        blob, root = component(tag, 0x80802698)
        effects[f"{tag:08x}"] = f"{u32(blob, root + 0x28C):08x}"

    contact, root = component(0x8179E597, 0x80800610)
    action = 10096
    if u32(contact, action - 4) != 0x808028A6 or contact[action + 28] != 26:
        raise ValueError("weakspot hard-ping contact action changed")
    if struct.unpack_from("<Qq", contact, action + 0x1C0) != (0, 0):
        raise ValueError("weakspot hard-ping target payload is no longer empty")

    classes = {}
    for schema, target, got, registry, method_table, count in (
            (0x80802AB9, 0x28F87C0, 0x19B2E30, 0x19D7B60, 0x19A47B0, 6),
            (0x8080211F, 0x28F8800, 0x19B2E40, 0x19D4120, 0x19A4840, 8)):
        guid = types[schema]["guid"]
        if image.relative[got] != target or image.relative[registry] != target or u32(image.read(registry + 8, 4), 0) != int(guid, 16):
            raise ValueError("native interaction GUID registration changed")
        methods = []
        for index in range(count):
            at = method_table + index * 24
            name, signature = struct.unpack("<II", image.read(at + 16, 8))
            methods.append(dict(table_rva=f"{at:08x}", name_hash=f"{name:08x}", signature=signature,
                                function_rva=f"{image.relative[at]:08x}"))
        classes[f"{schema:08x}"] = dict(type=types[schema], runtime_class_rva=f"{target:08x}",
            got_rva=f"{got:08x}", class_registration_rva=f"{registry:08x}", methods=methods)

    interactable, interactable_root = component(0x8179E78E, 0x80802B43)
    properties = []
    for offset, tag, property_ordinal, function in (
            (0x2D8, 0x80AB07BC, 4, 0x3EC830), (0x2F0, 0x80AB07BD, 5, 0x3EC8B0)):
        field = interactable_root + offset
        if pointer(interactable, field) != interactable_root or u32(interactable, field + 8) != tag:
            raise ValueError("interactable post-use property reference changed")
        adapter = get(tag, 0x8080058A)
        if u32(adapter, 8) != 0x8080053B or u32(adapter, 12) != 0x80800539:
            raise ValueError("interactable property interface changed")
        methods = [(u32(adapter, at), u32(adapter, at + 4))
                   for at in rows(adapter, 16, 0x808005C0, 24)]
        if methods != [(0x8080211F, property_ordinal)] or image.relative[0x19A4840 + property_ordinal * 24] != function:
            raise ValueError("interactable property getter changed")
        properties.append(dict(source_offset=offset, adapter=f"{tag:08x}",
            identifier=f"{u32(interactable, field + 16):08x}", interface="80800539",
            implementation="8080211f", method_ordinal=property_ordinal, function=f"{function:08x}"))

    code = {}
    for start, length in ((0xBF8878, 0x21B), (0x3EC510, 0x320), (0x3EC980, 0x210), (0x3EBBF0, 0x130),
                          (0x1258D0, 0x270), (0x125E10, 0x130), (0x3E1740, 0x70),
                          (0x111680, 0x15), (0x3E1AB0, 0x1E0), (0x103FB30, 0x10),
                          (0x3E15A0, 0x26), (0x3EC830, 0x80), (0x3EC8B0, 0xD0),
                          (0x30CC10, 0x230), (0x314140, 0xB0), (0x3141F0, 0x210)):
        blob = image.read(start, length)
        code[f"{start:08x}"] = dict(length=length, sha256=hashlib.sha256(blob).hexdigest(),
            instructions=[dict(rva=f"{row.address:08x}", operation=row.mnemonic, operands=row.op_str)
                          for row in image.decoder.disasm(blob, start)])
    if image.relative[0x19318B0] != 0x269CA00 or image.relative[0x191A610] != 0x269CA00 or types[0x808005F2]["guid"] != "f30429f2":
        raise ValueError("native player-reference filter registration changed")
    player_filter_descriptor, player_filter_table, player_filter_fields = native_fields_for_schema(image.blob, 0x808005F2, types)
    network_bytes = network_fields.read_bytes()
    network_rows = {row["tag"]: row for row in json.loads(network_bytes)}
    filter_schemas, pending = {}, [0x808005F2]
    while pending:
        tag = pending.pop()
        if f"{tag:08x}" in filter_schemas:
            continue
        row = network_rows[tag]
        if any(not field["present"] for field in row["fields"]):
            raise ValueError("native player-reference filter has an absent wire field")
        filter_schemas[f"{tag:08x}"] = row
        pending.extend(field["child_tag"] for field in row["fields"] if field["kind"] & 255 == 1)
    rebind = get(0x8179E9A0, 0x80800576)
    if rebind[136:139] != bytes(3) or image.relative[0x19B2CD8] != 0x28F7A00 or image.relative[0x1936528] != 0x103FB30:
        raise ValueError("native accepted-use rebind source/handler changed")
    priming_entity = entity(0x8179E318)
    if "8179e399" not in priming_entity or effects["8179e399"] != "1470a6cb":
        raise ValueError("normal-mode holder lost its actual priming effect")
    plate, plate_root = component(0x8179E42A, 0x80802B43)
    criterion, = rows(plate, plate_root + 0x140, 0x808003AE, 16)
    target = pointer(plate, criterion + 8)
    if (u32(plate, criterion) != 0 or u32(plate, target - 4) != 0x8080233A
            or u32(plate, target) != 0x1470A6CB):
        raise ValueError("boost plate lost its independent positive priming criterion")
    return dict(version=5, build="56578.17.04.12.1251.evil", native_image_sha256=image.sha256,
        legacy_image_sha256=hashlib.sha256(legacy_path.read_bytes()).hexdigest(),
        address_space="ELF virtual offsets, no emulator load base",
        entities={f"{tag:08x}": entity(tag) for tag in (0x8179E3E9, 0x8179E423, 0x8179E331, 0x8179E6FD, 0x8179E508, 0x8179E319, 0x8179E54A, 0x8179EB2E, 0x8179E318, 0x8179E3C5)},
        normal_mode_priming=dict(holder="3b251237:24:54", filter="3b251237:33:200",
            entity="8179e318", effect="8179e399", identifier=effects["8179e399"],
            boost_plate_entity="8179e3c5", boost_plate_component="8179e42a",
            boost_plate_criterion="1470a6cb", back_criterion_alternatives=["124ad08d", "1470a6cb"],
            limits="The installed effect is consumed by both back and boost-plate criteria. Selecting the three empowered target lives for holder54 remains reconstructed policy; no original script assignment is claimed."),
        components=components, patterns={f"{tag:08x}": pattern(tag) for tag in (0x8179E4F5, 0x8179E9A0, 0x8179EA44, 0x8179E472)},
        damage_metadata=dict(sha256=damage["source_sha256"], class_name=damage["class_name"], base_vitality=vitality[0]),
        effect_identifier=dict(legacy_descriptor=old_descriptor, native_descriptor=descriptor, native_field_table=table,
            same_complete_typed_order=True, legacy=old, native=native, ordinal=ordinal[0], values=effects),
        accepted_use_context=dict(pattern="8179e9a0", rebind_schema="8080286a", action_offset=136,
            selectors=list(rebind[136:139]), handler="003e1ab0", handler_vtable="01936520",
            target_source="original context actor08", context_source="original context actor08",
            original_context_constructor="003e1740", input_target_append="00111680",
            attached_entity="8179eb2e", attached_effect="8179eb96", identifier=effects["8179eb96"],
            limit="Owner-context attachment is not a personal BAP accepted-use or stun receipt."),
        post_use_properties=dict(properties=properties, dispatcher="0030cc10",
            property_dispatch="00314140", property_consumer="003141f0",
            semantics=["Method4 returns remaining uses, with zero when the source count limit is nonpositive.",
                       "Method5 returns normalized cooldown, with zero for the source's zero cooldown.",
                       "Post-use notification does not expose raw runtime accepted-use count through these properties."],
            limit="Local property notifications are not an attributed BAP accepted-use producer."),
        hard_ping=dict(component="8179e597", root=root, action_offset=action, schema="808028a6", kind=26,
            target_payload_count=0, target_payload_count_offset=0x1C0, context_resource=f"{u32(contact, action + 0x238):08x}",
            consumer_proof="progress_logs/ps4-port/roi-raid-contact-consumer.json"),
        runtime_classes=classes, code=code, source_hashes=tags.sources,
        player_reference_filter=dict(schema="808005f2", guid="f30429f2", runtime_class_rva="0269ca00",
            class_registration_rva="019318b0", got_rva="0191a610", initializer_rva="001258d0",
            callback_rva="00125e10", native_descriptor=player_filter_descriptor, native_field_table=player_filter_table,
            fields=player_filter_fields, source_reference_offset=0x14, operation_offset=0x10,
            semantics="Resolves one allocated player controller then its unit; unresolved references add nothing. Operation0 includes the exact entity; operation1 removes it."),
        native_filter_schemas=filter_schemas, network_fields_sha256=hashlib.sha256(network_bytes).hexdigest(),
        limits=["Chest damageable identity/vitality qualify an F4 current-lifetime observer; no live gameplay has been claimed.",
                "Weakspot accepted activation invokes the authored pattern; the separate named-incident contract qualifies its1932 player producer, not this artifact's later owner marker.",
                "The hard-ping name does not establish a C12 incident: its actual contact target-payload list is empty.",
                "Effect identifiers are source fields, not evidence that a player owns empowerment or has made a stun."])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", required=True, type=Path)
    parser.add_argument("--legacy-elf", required=True, type=Path)
    parser.add_argument("--network-fields", required=True, type=Path)
    parser.add_argument("--tags", required=True, action="append", type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    write_json(args.output, export(args.native_image, args.legacy_elf, args.tags, args.network_fields))
    print("Aksis chest, weakspot source and bounded native consumer trace exported; no gameplay input generated")


if __name__ == "__main__":
    main()
