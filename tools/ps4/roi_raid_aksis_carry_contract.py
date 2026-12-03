#!/usr/bin/env python3
"""Export authored Aksis cannon/charge creation and attached-effect provenance.

These are autonomous native source chains, not observations of BAP possession,
matching weapon damage, charged hits, projectile impacts or consumption.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from dynamic_type import decode as dynamic_type
from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_strike_collectible_layout import legacy_fields, native_fields_for_schema, native_type_index
from roi_strike_contract import pointer, rows, u32, write_json


def export(image_path, legacy_path, directories, network_fields, *, clock_control=False):
    image = Image(image_path)
    types = native_type_index(image.blob)
    tags = merged_tags(directories)
    sources = {}

    def resource(tag, schema):
        blob = tags.get(tag, schema)
        if blob is None:
            raise ValueError(f"missing source dependency {tag:08x}/{schema:08x}")
        sources[f"{tag:08x}"] = dict(schema=f"{schema:08x}", size=len(blob),
                                    sha256=hashlib.sha256(blob).hexdigest())
        return blob

    def component(tag, schema):
        blob = resource(tag, 0x80800861)
        root = pointer(blob, 24)
        if root is None or u32(blob, root - 4) != schema:
            raise ValueError(f"component definition differs for {tag:08x}")
        return blob, root

    def entity(tag):
        blob = resource(tag, 0x80800734)
        return [u32(blob, at) for at in rows(blob, 32, 0x80800715, 12)]

    layouts = {}
    for schema, old_descriptor, old_guid, expected in (
            (0x80802580, 0x1206350, 0xFAE72798, ((0x2D4, 0x490), (0x2E4, 0x4B0))),
            (0x80802894, 0x10FE698, 0x1CA4A9BD, ((8, 16),)),
            (0x80802698, 0x1102D90, 0x27D4C36B, ((0x198, 0x28C),))):
        old_definition, old = legacy_fields(legacy_path, old_descriptor, old_guid)
        definition, table, native = native_fields_for_schema(image.blob, schema, types)
        if [(row["kind"], row["extra"]) for row in old] != [(row["kind"], row["extra"]) for row in native]:
            raise ValueError(f"complete typed field order differs for {schema:08x}")
        joins = []
        for before, after in expected:
            matches = [row["index"] for row in old if row["offset"] == before]
            if len(matches) != 1 or native[matches[0]]["offset"] != after:
                raise ValueError(f"source field join differs for {schema:08x}")
            joins.append(dict(ordinal=matches[0], legacy_offset=before, native_offset=after))
        layouts[f"{schema:08x}"] = dict(legacy_definition=old_definition,
            native_definition=definition, native_table=table, legacy=old, native=native, joins=joins)

    damage_metadata = dynamic_type(resource(0x80AAC4E7, 0x80800000))
    damage_sections = [row for row in damage_metadata["members"] if row["name"] == "damage_sections"]
    if len(damage_sections) != 1 or damage_sections[0]["ordinal_or_offset"] != 0x1C8:
        raise ValueError("native damage-section field changed")

    def spawn_responses(tag, expected_entity):
        blob, root = component(tag, 0x80AAC4E7)
        matches = []
        for section in rows(blob, root + 0x1C8, 0x808029BC, 208):
            for response in rows(blob, section + 96, 0x808029B6, 184):
                for wrapper in rows(blob, response + 160, 0x8080270F, 8):
                    action = pointer(blob, wrapper)
                    if action is None or u32(blob, action - 4) != 0x80802894:
                        continue
                    if u32(blob, action + 16) == expected_entity:
                        matches.append(dict(section_hash=f"{u32(blob, section + 24):08x}",
                            section_offset=section, response_offset=response,
                            response_index=u32(blob, response + 176), action_offset=action,
                            spawned_entity=f"{expected_entity:08x}"))
        if len(matches) != 1:
            raise ValueError("native drop lacks its unique source response")
        return matches[0]

    def effects(tag):
        result = []
        for child in entity(tag):
            blob = tags.get(child, 0x80800861)
            if blob is None:
                continue
            root = pointer(blob, 24)
            if root is not None and u32(blob, root - 4) == 0x80802698:
                component(child, 0x80802698)
                if u32(blob, root + 0x220) != 0x8080255D or u32(blob, root + 0x280) != 0x80AACE4B:
                    raise ValueError("effect lost its typed identifier interface view")
                result.append(dict(component=f"{child:08x}", identifier=f"{u32(blob, root + 0x28C):08x}"))
        return result

    cannons = {}
    for element, captain, damage, drop, carry in (
            ("arc", 0x8179E41D, 0x8179E473, 0x8179E54B, 0x8179E5E0),
            ("solar", 0x8179E41E, 0x8179E474, 0x8179E54C, 0x8179E5E2),
            ("void", 0x8179E41F, 0x8179E477, 0x8179E54D, 0x8179E5E4)):
        if damage not in entity(captain) or carry not in entity(drop):
            raise ValueError("source cannon lost its captain/drop component linkage")
        blob, root = component(carry, 0x80802580)
        carried, released = u32(blob, root + 0x490), u32(blob, root + 0x4B0)
        if carried != 0x817A9BA7 or released != 0x8179E804:
            raise ValueError("source cannon carry/release children changed")
        cannons[element] = dict(captain=f"{captain:08x}", damage_component=f"{damage:08x}",
            drop=spawn_responses(damage, drop), carry_component=f"{carry:08x}",
            carried_entity=f"{carried:08x}", released_entity=f"{released:08x}", effects=effects(carried))

    for servitor in (0x8179E420, 0x8179E421, 0x8179E422):
        if 0x8179E486 not in entity(servitor):
            raise ValueError("source Servitor damage component changed")
    if 0x817EC384 not in entity(0x8179E54E):
        raise ValueError("source charge lost its actual carry component")
    blob, root = component(0x817EC384, 0x80802580)
    carried, released = u32(blob, root + 0x490), u32(blob, root + 0x4B0)
    if carried != 0x817EC390 or released != 0xFFFFFFFF:
        raise ValueError("source charge carry children changed")
    charge = dict(servitors=["8179e420", "8179e421", "8179e422"], damage_component="8179e486",
        drop=spawn_responses(0x8179E486, 0x8179E54E), carry_component="817ec384",
        carried_entity=f"{carried:08x}", released_entity=None, effects=effects(carried))

    # The autonomous world charge has a different contact definition from the
    # held child's empty contact payloads. Preserve that distinction without
    # turning entity creation into a BAP impact or consumption observation.
    contact, contact_root = component(0x817EC387, 0x80800610)
    action = 4432
    if u32(contact, action - 4) != 0x808028A6 or contact[action + 28] != 26:
        raise ValueError("world charge contact action changed")
    payloads = list(rows(contact, action + 0x1C0, 0x8080238E, 88))
    if len(payloads) != 1:
        raise ValueError("world charge contact payload count changed")
    payload = pointer(contact, payloads[0] + 80)
    if payload is None or u32(contact, payload - 4) != 0x80803207 or u32(contact, payload + 8) != 0x817EC392:
        raise ValueError("world charge contact lost its typed entity reference")
    if (image.relative[0x19B4548] != 0x290F6C0 or image.relative[0x19E2500] != 0x290F6C0 or
            u32(image.read(0x19E2508, 4), 0) != int(types[0x80803207]["guid"], 16)):
        raise ValueError("native contact entity payload registration changed")
    contact_entity_effects = effects(0x817EC392)
    if contact_entity_effects != [dict(component="817ec3a0", identifier="19bb19ee")]:
        raise ValueError("world charge contact-created effect changed")
    contact_layouts = {}
    for schema in (0x8080238E, 0x80803207):
        definition, table, fields = native_fields_for_schema(image.blob, schema, types)
        contact_layouts[f"{schema:08x}"] = dict(type=types[schema], definition=definition,
                                               field_table=table, fields=fields)
    charge["world_contact"] = dict(component="817ec387", root=contact_root, action_offset=action,
        action_schema="808028a6", kind=26, flags=u32(contact, action + 0x60),
        source_component_indices=[index for index, tag in enumerate(entity(0x8179E54E)) if tag == 0x817EC387],
        payload_count=1, payload_offset=payloads[0], payload_pointer_offset=80,
        payload_schema="80803207", payload_data_offset=payload, entity_reference_offset=8,
        referenced_entity="817ec392", entity_components=[f"{tag:08x}" for tag in entity(0x817EC392)],
        effects=contact_entity_effects, layouts=contact_layouts,
        native_payload_class_registry="019e2500", native_payload_class_got="019b4548",
        native_payload_class="0290f6c0", native_payload_dispatch="00518ceb",
        native_entity_creation="00519130",
        limit="Contact-created entity linkage only; eligible throw/impact timing, source allocation and BAP consumption remain unqualified.")
    adapter = resource(0x80AACE4B, 0x8080058A)
    if u32(adapter, 8) != 0x8080212A or u32(adapter, 12) != 0x808027DC:
        raise ValueError("native attached-effect interface differs")
    methods = [(u32(adapter, at), u32(adapter, at + 4))
               for at in rows(adapter, 16, 0x808005C0, 24)]
    if methods != [(0x8080255D, index) for index in range(5, 13)]:
        raise ValueError("native attached-effect implementation methods differ")
    implementation_table = 0x19A9FF0
    match_method = implementation_table + methods[1][1] * 24
    if image.relative[match_method] != 0x5CEB40 or u32(image.read(match_method + 16, 4), 0) != 0x4D95EBC0:
        raise ValueError("native identifier match method changed")
    if (image.relative[0x19B38B0] != 0x29032A0 or image.relative[0x19D6C10] != 0x29032A0 or
            u32(image.read(0x19D6C18, 4), 0) != int(types[0x8080255D]["guid"], 16)):
        raise ValueError("native effect implementation class registration changed")
    schema_bytes = network_fields.read_bytes()
    schema_rows = {row["tag"]: row for row in json.loads(schema_bytes)}
    effect_schema = schema_rows[0x80800623]
    fields = effect_schema["fields"]
    if (len(fields) != 2 or any(not field["present"] for field in fields) or
            [(field["kind"], field["raw_bits_or_count_offset"], field["raw_parameter0"])
             for field in fields] != [(3, 2, 1), (9, 32, 0)]):
        raise ValueError("native attached-effect predicate wire fields changed")
    code = {}
    for start, length in ((0x4083D0, 0x290), (0x353F60, 0x70), (0x5CEB40, 0x60), (0xBFAA61, 0x2B),
                          (0x518CEB, 0x9C), (0x519130, 0x580)):
        blob = image.read(start, length)
        code[f"{start:08x}"] = dict(length=length, sha256=hashlib.sha256(blob).hexdigest(),
            instructions=[dict(rva=f"{row.address:08x}", operation=row.mnemonic, operands=row.op_str)
                          for row in image.decoder.disasm(blob, start)])
    charge["world_contact"]["code"] = {key: code.pop(key) for key in ("00518ceb", "00519130")}
    result = dict(version=3, native_image_sha256=image.sha256,
        legacy_image_sha256=hashlib.sha256(legacy_path.read_bytes()).hexdigest(),
        sources=sources, layouts=layouts, damage_sections_metadata=damage_sections[0],
        cannons=cannons, charge=charge,
        attached_effect_predicate=dict(adapter="80aace4b", interface="808027dc",
            implementation="8080255d", methods=methods, matched_interface_method=1,
            implementation_method=6, implementation_table=f"{implementation_table:08x}",
            match_function="005ceb40", definition_view_offset=0x210,
            identifier_offset_in_view=0x7C, identifier_offset_in_component_definition=0x28C,
            meaning="attached component identifier equality; no separate active Boolean check",
            wire_schema=effect_schema, wire_source_sha256=hashlib.sha256(schema_bytes).hexdigest(), code=code),
        limits=("Source autonomous creation/carry-child/effect linkage only. Generic cannon effects "
                "are shared across all three elements. No BAP pickup, per-player possession, charged "
                "matching damage, impact or consumption producer is established."))
    if not clock_control:
        return result

    binding, binding_root = component(0x817EC38F, 0x80802B8F)
    accepted = pointer(binding, binding_root + 0x68)
    if (struct.unpack_from("<II", binding, binding_root + 0x60) != (0x69FDDACF, 0x1124697D)
            or accepted is None or u32(binding, accepted - 4) != 0x808026DA
            or u32(binding, accepted + 8) != 0x817EC397):
        raise ValueError("charge pickup binding lost its authored local pattern")
    pattern = resource(0x817EC397, 0x80800576)
    entry, = rows(pattern, 8, 0x808007D2, 16)
    action = pointer(pattern, entry + 8)
    if (u32(pattern, action - 4) != 0x8080287B or u32(pattern, action) != 0xB5BF3043
            or list(pattern[action + 0x50:action + 0x53]) != [0, 1, 13]):
        raise ValueError("charge pickup local clock action changed")
    countdown, countdown_root = component(0x817EC38B, 0x80802C02)
    if (u32(countdown, countdown_root + 0x60) != 0xB5BF3043
            or struct.unpack_from("<f", countdown, countdown_root + 0x64)[0] != 20
            or u32(countdown, countdown_root + 0xE8) != 0x8165E3D0
            or u32(countdown, countdown_root + 0xF0) != 0x8080267B):
        raise ValueError("charge countdown receiver source changed")
    timer_adapter = resource(0x8165E3D0, 0x8080058A)
    receiver_methods = [(u32(timer_adapter, at), u32(timer_adapter, at + 4))
                        for at in rows(timer_adapter, 16, 0x808005C0, 24)]
    if receiver_methods != [(0x80802A8A, 4)]:
        raise ValueError("charge countdown local event adapter changed")
    for schema, registry, got, target in (
            (0x8080287B, 0x19CF3B0, 0x19B2D70, 0x28F7E40),
            (0x8080267B, 0x19D6B60, 0x19B2E70, 0x28F8A00),
            (0x80802A8A, 0x19D2D30, 0x19B2E78, 0x28F8A20)):
        if (image.relative[registry] != target or image.relative[got] != target
                or u32(image.read(registry + 8, 4), 0) != int(types[schema]["guid"], 16)):
            raise ValueError("native local clock class registration changed")
    if image.relative[0x1936348] != 0x103F990 or image.relative[0x19A4AA0 + 4 * 24] != 0x3F0230:
        raise ValueError("native local clock factory or receiver method changed")
    local_code = {}
    for start, length in ((0x3E16A2, 0x2B), (0x103F990, 0x10), (0x3E41F0, 0x140),
                          (0xBF8B8E, 0x20), (0x3F0230, 0x210), (0x10B370, 5),
                          (0x3F0450, 0xB0), (0x3F0500, 0x40)):
        blob = image.read(start, length)
        local_code[f"{start:08x}"] = dict(length=length, sha256=hashlib.sha256(blob).hexdigest(),
            instructions=[dict(rva=f"{row.address:08x}", operation=row.mnemonic, operands=row.op_str)
                          for row in image.decoder.disasm(blob, start)])
    actual = {int(row["rva"], 16): (row["operation"], row["operands"])
              for block in local_code.values() for row in block["instructions"]}
    for at, expected in {
            0x103F996: ("jmp", "0x3e41f0"),
            0x3E4281: ("call", "0x327f40"),
            0x3E42ED: ("mov", "byte ptr [r15 + 0xd], al"),
            0x3E42F4: ("call", "0x3283d0"),
            0x3F02CA: ("cmp", "esi, dword ptr [r8 + rdi + 0x60]"),
            0x3F0306: ("call", "0x10b370"),
            0x10B370: ("mov", "byte ptr [rdi + 4], sil"),
    }.items():
        if actual.get(at) != expected:
            raise ValueError(f"native clock-control consumer changed at {at:08x}")
    result.update(version=4, local_clock_control=dict(
        binding_component="817ec38f", pattern="817ec397", action_schema="8080287b",
        action_offset=action, identifier="b5bf3043", optional_float=False,
        optional_state=True, state_byte=13, factory_vtable="01936340", executor="003e41f0",
        local_event_schema="8080267b", receiver_component="817ec38b", countdown_definition="80802c02",
        source_duration=20.0, source_initial_state=u32(countdown, countdown_root + 0x68),
        receiver_adapter="8165e3d0", runtime="80802a8a", receiver_method=4,
        receiver_table="019a4aa0", receiver="003f0230", state_store="0010b370",
        code=local_code,
        limits="This accepted-pickup pattern changes an identifier-matched local countdown. State13 remains numeric. No BAP possession, player attribution, throw or impact receipt is established."))
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", required=True, type=Path)
    parser.add_argument("--legacy-elf", required=True, type=Path)
    parser.add_argument("--tags", required=True, action="append", type=Path)
    parser.add_argument("--network-fields", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--clock-control", action="store_true")
    args = parser.parse_args()
    write_json(args.output, export(args.native_image, args.legacy_elf, args.tags, args.network_fields,
                                   clock_control=args.clock_control))


if __name__ == "__main__":
    main()
