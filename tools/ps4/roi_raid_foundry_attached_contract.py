#!/usr/bin/env python3
"""Preserve beacon-related attached-effect candidates without granting Voltage.

This follows the real component resource, tagged conditional/action arrays and
attached entity/effect identities. Optional consumer passes qualify the exact
four-stack callback and cleanup without manufacturing a personal report.
"""

import argparse
import copy
import hashlib
import json
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from dynamic_type import decode as dynamic_type
from roi_raid_aksis_input_contract import merged_tags
from roi_strike_collectible_layout import native_fields_for_schema, native_type_index
from roi_strike_contract import pointer, rows, u32, write_json


def export(args, *, image=None, tags=None):
    image = Image(args.native_image) if image is None else image
    types = native_type_index(image.blob)
    tags = merged_tags(args.tags) if tags is None else tags
    sources = {}

    def resource(tag, schema):
        data = tags.get(tag, schema)
        if data is None:
            raise ValueError(f"missing Foundry attached-effect dependency {tag:08x}")
        sources[f"{tag:08x}"] = dict(schema=f"{schema:08x}", size=len(data),
                                     sha256=hashlib.sha256(data).hexdigest())
        return data

    def component(tag, schema):
        data = resource(tag, 0x80800861)
        root = pointer(data, 24)
        if root is None or u32(data, root - 4) != schema:
            raise ValueError("Foundry attached-effect component definition changed")
        return data, root

    def entity_components(tag):
        data = resource(tag, 0x80800734)
        return [u32(data, at) for at in rows(data, 32, 0x80800715, 12)]

    if 0x8179EEEA not in entity_components(0x8179EEA1):
        raise ValueError("beacon no longer owns the pattern component")
    data, root = component(0x8179EEEA, 0x8080244B)
    _, _, fields = native_fields_for_schema(image.blob, 0x8080244B, types)
    if fields[5]["offset"] != 0x68 or fields[5]["kind"] != 4 or u32(data, root + 0x68) != 0x8179EF1F:
        raise ValueError("native beacon pattern resource field changed")
    pattern = resource(0x8179EF1F, 0x80800576)
    layouts = {}

    def layout(schema):
        if f"{schema:08x}" not in layouts:
            try:
                definition, table, fields = native_fields_for_schema(image.blob, schema, types)
            except ValueError as error:
                if schema in (0x80802A17, 0x80802698, 0x8080286A, 0x808024CF, 0x80802388):
                    raise
                layouts[f"{schema:08x}"] = dict(type=types[schema], field_decode_error=str(error))
                return
            layouts[f"{schema:08x}"] = dict(type=types[schema], definition=definition,
                                            table=table, fields=fields)

    def actions(header):
        return [action(pointer(pattern, at + 8)) for at in rows(pattern, header, 0x808007D2, 16)]

    attachments = []

    def action(at):
        if at is None:
            raise ValueError("Foundry pattern action is absent")
        schema = u32(pattern, at - 4)
        layout(schema)
        result = dict(offset=at, schema=f"{schema:08x}")
        expected = {
            0x8080286A: [(24, 3)],
            0x80802A17: [(32, 3), (56, 3), (88, 3)],
            0x808024CF: [(0, 3), (40, 3), (64, 3), (88, 3)],
            0x80802388: [(0, 1), (8, 4)],
        }
        if schema in expected:
            actual = [(row["offset"], row["kind"]) for row in layouts[f"{schema:08x}"]["fields"]]
            if actual != expected[schema]:
                raise ValueError("native tagged attachment pattern field order changed")
        if schema == 0x8080286A:
            result["selectors"] = list(pattern[at:at + 4])
            result["actions"] = actions(at + 16)
        elif schema == 0x80802A17:
            # The complete native field table places the pointer words at
            # +32/+56/+88; each source array starts at its count, eight earlier.
            conditions = []
            for row in rows(pattern, at + 24, 0x808003AE, 16):
                target = pointer(pattern, row + 8)
                if target is None:
                    raise ValueError("Foundry conditional criterion is absent")
                kind = u32(pattern, target - 4)
                layout(kind)
                conditions.append(dict(offset=target, schema=f"{kind:08x}",
                                       first_word=f"{u32(pattern, target):08x}"))
            result["numeric_conditions"] = conditions
            result["branch_48"], result["branch_80"] = actions(at + 48), actions(at + 80)
        elif schema == 0x808024CF:
            result["numeric_parameter"] = u32(pattern, at)
            result["actions"] = actions(at + 32)
        elif schema == 0x80802388:
            target = u32(pattern, at + 8)
            result["attached_entity"] = f"{target:08x}"
            attachments.append(dict(offset=at, entity=f"{target:08x}"))
        else:
            result["numeric_prefix"] = [f"{u32(pattern, field):08x}" for field in range(at, at + 24, 4)]
        return result

    tree = actions(8)
    if attachments != [dict(offset=0x858, entity="8179ef6d"),
                       dict(offset=0xB98, entity="8179ef6e"),
                       dict(offset=0xC78, entity="8179ef6d")]:
        raise ValueError("beacon's conditional attachment tree changed")
    effects = {}
    for entity, effect, identifier in ((0x8179EF6D, 0x8179F009, 0xD158CCD5),
                                       (0x8179EF6E, 0x8179F00B, 0x34CBEBFD)):
        components = entity_components(entity)
        if effect not in components:
            raise ValueError("Foundry child no longer owns the effect component")
        data, root = component(effect, 0x80802698)
        layout(0x80802698)
        if u32(data, root + 0x220) != 0x8080255D or u32(data, root + 0x280) != 0x80AACE4B or u32(data, root + 0x28C) != identifier:
            raise ValueError("Foundry candidate lost the qualified attached-effect identifier interface")
        effects[f"{entity:08x}"] = dict(component=f"{effect:08x}", identifier=f"{identifier:08x}",
            interface_schema="8080255d", adapter="80aace4b", identifier_offset=0x28C,
            numeric_word_294=u32(data, root + 0x294), components=[f"{tag:08x}" for tag in components])
    result = dict(version=1, native_image_sha256=image.sha256, sources=sources, layouts=layouts,
        beacon="8179eea1", component="8179eeea", pattern="8179ef1f", resource_field_ordinal=5,
        resource_field_offset=0x68, tree=tree, attachments=attachments, effects=effects,
        limits="Installed source attachment candidates only. Conditional tests, numeric fields, effect lifetime/stack count and recipient attribution remain unqualified. An attached-ID match alone proves neither active Voltage nor a new beacon pickup. No production allowlist or personal credit is added.")
    if not args.runtime and not args.conditions and not args.station and not args.punishment:
        return result

    def method_table(address, expected):
        found = []
        for index, target in enumerate(expected):
            at = address + index * 24
            if image.relative[at] != target:
                raise ValueError("native controller method table changed")
            name, signature = struct.unpack("<II", image.read(at + 16, 8))
            found.append(dict(index=index, function=f"{target:08x}", name_hash=f"{name:08x}", signature=signature))
        return found

    def registration(schema, at, got, target):
        if image.relative[at] != target or image.relative[got] != target or u32(image.read(at + 8, 4), 0) != int(types[schema]["guid"], 16):
            raise ValueError("native controller class registration changed")
        return dict(type=types[schema], registry=f"{at:08x}", got=f"{got:08x}", target=f"{target:08x}")

    code = {}
    for start, size in ((0xBF89CE, 0x220), (0x3F0E40, 0x50), (0x3F0E90, 0xE0),
                        (0x3F0F70, 0xC0), (0x3F0B10, 0x2D0),
                        (0x356238, 0x2A), (0x122F50, 0x100), (0x122D60, 0xB0),
                        (0x2D74E0, 0x20), (0x2D7500, 0xE0)):
        data = image.read(start, size)
        code[f"{start:08x}"] = dict(length=size, sha256=hashlib.sha256(data).hexdigest(),
            instructions=[dict(rva=f"{row.address:08x}", operation=row.mnemonic, operands=row.op_str)
                          for row in image.decoder.disasm(data, start)])
    actual = {int(row["rva"], 16): (row["operation"], row["operands"])
              for block in code.values() for row in block["instructions"]}
    for at, wanted in {
            0xBF8BB8: ("mov", "edx, dword ptr [rdx]"),
            0xBF8BC0: ("lea", "rdx, [rip + 0xdabf99]"),
            0x3F0EDE: ("inc", "r12d"),
            0x122FB4: ("cmp", "eax, -1"),
            0x122FB7: ("setne", "byte ptr [r14 + 0x214]"),
            0x122D76: ("mov", "eax, dword ptr [rbx + 0x1b4]"),
            0x122D92: ("mov", "dword ptr [rbx + 0x210], eax"),
    }.items():
        if actual.get(at) != wanted:
            raise ValueError(f"native target/holder consumer changed at {at:08x}")
    targets = method_table(0x19A4B60, (0x3F0800, 0x33CC80, 0x3F0830, 0x33CC80,
                                       0x3F0B10, 0x3F0DE0, 0x3F0E40, 0x3F0F70))
    holder = method_table(0x1917530, (0x122670, 0x116AD0, 0x122750, 0x122C80,
                                      0x122D60, 0x122DB0, 0x122F50))
    if any(row["name_hash"] == "12d35ead" for row in targets) or holder[6]["name_hash"] != "12d35ead":
        raise ValueError("native personal-sense boundary changed")
    config, config_root = component(0x8179E29D, 0x80800740)
    if struct.unpack_from("<II", config, config_root + 0x40) != (0x3B251237, 54 << 16 | 24):
        raise ValueError("native holder's own binding reference changed")
    data, root = component(0x8179F010, 0x80802C02)
    if u32(data, root + 0x60) != 0x80798C69 or struct.unpack_from("<f", data, root + 0x64)[0] != 15 or u32(data, root + 0x78) != 0x8179F0BE:
        raise ValueError("attached child's countdown source changed")
    result.update(version=2, native_code=code,
        retained_targets=dict(registration=registration(0x80802A9E, 0x19CBBA0, 0x19B2E80, 0x28F8AC0),
            table="019a4b60", methods=targets, entries=64, runtime_offset=0x30,
            limit="Actual native add/remove target methods and pattern updater, not an attributed BAP producer. This exact method table has no GetSense12d35ead entry."),
        holder_query_exclusion=dict(registration=registration(0x80800510, 0x1929F30, 0x191A700, 0x269D0A0),
            table="01917530", methods=holder, sense_schema="8080048a", getter="00122f50",
            source_config="8179e29d", own_binding_reference="3b251237:24:54",
            meaning="Sense+4 tests the source controller registry/index binding through2d74e0/2d7500. Sense+0 copies authority Unknown04 through runtime1b4 to210. Neither field counts filtered target players."),
        child_countdown=dict(component="8179f010", definition="80802c02", name_hash="80798c69",
            source_float_64=15.0, source_word_68=u32(data, root + 0x68), expiry_pattern="8179f0be",
            limits="Source countdown parameters only; activation time, observed expiry and recipient ownership are not supplied."))
    if not args.conditions and not args.station and not args.punishment:
        return result

    def symbol_hash(value):
        hashed = 2166136261
        for byte in value.encode("ascii"):
            hashed = (hashed * 16777619 & 0xFFFFFFFF) ^ byte
        return hashed

    symbols = {name: f"{symbol_hash(name):08x}" for name in (
        "fragment_stacks", "buff_fragment", "start_regen", "charge_buff", "charge_buff_flag")}
    if symbols != dict(fragment_stacks="7b55ddcb", buff_fragment="34cbebfd", start_regen="d158ccd5",
                       charge_buff="22ea417b", charge_buff_flag="e2fbb5ec"):
        raise ValueError("source symbol hash join changed")

    conditions = []
    for at in (0x98, 0x2E8, 0x8D0):
        group = []
        for row in rows(pattern, at + 24, 0x808003AE, 16):
            target = pointer(pattern, row + 8)
            schema = u32(pattern, target - 4)
            value = dict(schema=f"{schema:08x}", offset=target, flags=u32(pattern, row))
            if schema == 0x8080292C:
                text = pointer(pattern, target)
                value["diagnostic_expression"] = pattern[text:pattern.index(0, text)].decode("ascii")
            else:
                value["identifier"] = f"{u32(pattern, target):08x}"
            group.append(value)
        conditions.append(dict(action_offset=at, predicates=group))
    if conditions[0]["predicates"][0]["diagnostic_expression"] != "beacon_used == 0" or conditions[1]["predicates"][2]["diagnostic_expression"] != "fragment_stacks < 4":
        raise ValueError("beacon diagnostic criterion changed")

    data, root = component(0x8179F00D, 0x808027BC)
    if u32(data, root + 0x70) != symbol_hash("fragment_stacks"):
        raise ValueError("fragment modifier variable changed")
    row, = rows(data, root + 0x88, 0x808025D2, 24)
    if struct.unpack_from("<ii", data, row) != (4, 4) or u32(data, row + 16) != 0x8179F0BD:
        raise ValueError("native charged-effect threshold callback changed")
    charged_pattern = resource(0x8179F0BD, 0x80800576)
    if u32(charged_pattern, 0xF4) != 0x80802388 or u32(charged_pattern, 0x100) != 0x8179F18A or u32(charged_pattern, 0x108) != 0x80802906 or u32(charged_pattern, 0x10C) != 0x34CBEBFD:
        raise ValueError("charge-buff attachment and prior-fragment cleanup changed")
    if 0x8179F1E3 not in entity_components(0x8179F18A) or 0x8179F010 not in entity_components(0x8179F18A):
        raise ValueError("charged entity lost its effect or countdown")
    data, root = component(0x8179F1E3, 0x80802698)
    if u32(data, root + 0x28C) != 0x22EA417B or u32(data, root + 0x288) & 2:
        raise ValueError("charged effect identifier or cleanup flags changed")
    bytecode = bytes(data[at] for at in rows(data, root + 0x318, 0x80800009, 1))
    constants = [list(struct.unpack_from("<4f", data, at)) for at in rows(data, root + 0x328, 0x80800090, 16)]
    if bytecode != bytes.fromhex("34003e00") or constants != [[999.0] * 4]:
        raise ValueError("charged modifier lifetime expression changed")
    expiry = resource(0x8179F0BE, 0x80800576)
    if u32(expiry, 0xE4) != 0x80802388 or u32(expiry, 0xF0) != 0x8179F18D:
        raise ValueError("countdown expiry no longer attaches the authored flag")
    if 0x8179F1F4 not in entity_components(0x8179F18D):
        raise ValueError("countdown flag lost its identifier component")
    data, root = component(0x8179F1F4, 0x80802698)
    if u32(data, root + 0x28C) != 0xE2FBB5EC:
        raise ValueError("countdown flag identifier changed")
    adapter = resource(0x80AACB9D, 0x8080058A)
    if struct.unpack_from("<II", adapter, 64) != (0x8080255D, 13):
        raise ValueError("native effect cleanup receiver adapter changed")
    predicate_table, cleanup_table = 0x1936B30, 0x19364D0
    if image.relative[predicate_table + 8] != 0x1040260 or image.relative[cleanup_table + 8] != 0x103FAE0:
        raise ValueError("native predicate/action factory vtable changed")
    for start, size in ((0x3F2A87, 0x24), (0x1040260, 0x20), (0x3F2330, 0x200),
                        (0x3E15C6, 0x29), (0x103FAE0, 0x10), (0x3E1DE0, 0x130),
                        (0x5CE7B0, 0x200), (0xBF898E, 0x24), (0x3E74C0, 0x300),
                        (0x117770, 0x100)):
        data = image.read(start, size)
        code[f"{start:08x}"] = dict(length=size, sha256=hashlib.sha256(data).hexdigest(),
            instructions=[dict(rva=f"{item.address:08x}", operation=item.mnemonic, operands=item.op_str)
                          for item in image.decoder.disasm(data, start)])
    actual = {int(item["rva"], 16): (item["operation"], item["operands"])
              for block in code.values() for item in block["instructions"]}
    for at, expected in {
            0x3E7671: ("cmp", "ecx, dword ptr [r12 + r14]"),
            0x3E7675: ("jl", "0x3e7730"),
            0x3E767B: ("cmp", "ecx, dword ptr [r14 + r12 + 4]"),
            0x3E7680: ("jg", "0x3e7730"),
            0x3E770C: ("call", "0x1116b0"),
            0x3F24CA: ("call", "0x353f60"),
            0x5CE930: ("cmp", "dword ptr [r12 + r15 + 0x7c], eax"),
            0x5CE97F: ("call", "0x330370"),
            0x11780E: ("call", "qword ptr [rax + 8]"),
            0x117815: ("cmp", "cl, 1"),
            0x11781A: ("xor", "al, 1"),
    }.items():
        if actual.get(at) != expected:
            raise ValueError(f"native attached-effect consumer changed at {at:08x}")
    result.update(version=3, symbols=symbols, source_conditions=conditions,
        charged_creation=dict(component="8179f00d", variable="7b55ddcb", range=[4, 4],
            range_entry_offset=row, pattern="8179f0bd", attach_action_offset=0xF8,
            entity="8179f18a", effect="8179f1e3", identifier="22ea417b", removes="34cbebfd",
            native_integer_setter="003e74c0", inclusive_range_checks=["003e7671", "003e767b"],
            pattern_dispatch="003e770c", countdown="8179f010", lifetime_bytecode=bytecode.hex(),
            lifetime_constants=constants),
        expiry_flag=dict(pattern="8179f0be", entity="8179f18d", effect="8179f1f4", identifier="e2fbb5ec"),
        identifier_predicate=dict(registration=registration(0x8080233A, 0x19E00E0, 0x19B2F30, 0x28F9080),
            factory_vtable=f"{predicate_table:08x}", wrapper="01040260", callback="003f2330",
            match_dispatch="00353f60", meaning="True when the target has an attached identifier-matching component; attachment is not a separate active-state test."),
        identifier_cleanup=dict(registration=registration(0x80802906, 0x19E1790, 0x19B2CE0, 0x28F7A20),
            factory_vtable=f"{cleanup_table:08x}", wrapper="0103fae0", callback="003e1de0",
            event_schema="8080299f", receiver_adapter="80aacb9d", receiver_method=13,
            receiver="005ce7b0", identifier_compare="005ce930", group_remove_call="005ce97f",
            meaning="Creates an identifier-addressed local event for each actual target. Matching receiver removes its attached group when definition flag bit1 is clear. This event is not itself a BAP incident."),
        limits="The inclusive four-stack callback, charged-effect attachment and identifier cleanup are source-qualified. The countdown expiry attaches a distinct flag, not the charged effect. Recipient ownership, native personal contact reports, station eligibility/attribution and expiry punishment are not granted by this artifact.")
    if not args.station and not args.punishment:
        return result

    data, root = component(0x8179EE99, 0x80802B43)
    if 0x8179EE99 not in entity_components(0x8179EE80):
        raise ValueError("station entity no longer owns the actual interactable")
    if struct.unpack_from("<fi", data, root + 0x280) != (0.0, -1):
        raise ValueError("station cooldown/use count changed")
    criterion, = rows(data, root + 0x140, 0x808003AE, 16)
    target = pointer(data, criterion + 8)
    if (data[root + 0x138] != 0 or u32(data, criterion) != 0
            or u32(data, target - 4) != 0x8080233A or u32(data, target) != 0x22EA417B):
        raise ValueError("station's positive charge-buff eligibility criterion changed")
    if target != 0x744 or u32(data, root + 0x2D0) != 0x8179EEEF:
        raise ValueError("station criterion or accepted-use resource changed")
    accepted = resource(0x8179EEEF, 0x80800576)
    accepted_actions = []
    for entry in rows(accepted, 8, 0x808007D2, 16):
        action = pointer(accepted, entry + 8)
        accepted_actions.append(dict(offset=action, schema=f"{u32(accepted, action - 4):08x}",
                                     identifier=f"{u32(accepted, action):08x}"))
    if [(entry["schema"], entry["identifier"]) for entry in accepted_actions] != [
            ("80802906", "22ea417b"), ("80802761", "06fbb745")]:
        raise ValueError("station accepted-use cleanup/incident sequence changed")
    parent_methods = method_table(0x199BEE0, (
        0x3C5030, 0x1F70, 0x3C52B0, 0x3C52B0, 0x3C5190, 0x11CA510,
        0x3C5130, 0x3C5330, 0x33CC80, 0x3C5550, 0x3C6370, 0x3C6430,
        0x3C6460, 0x3C65A0, 0x3C6670, 0x3C6060, 0x3C67B0, 0x33CC80, 0x3C6820))
    for start, size in ((0xBF664D, 0x210), (0x3C5550, 0x530), (0x3EC510, 0x310)):
        data = image.read(start, size)
        code[f"{start:08x}"] = dict(length=size, sha256=hashlib.sha256(data).hexdigest(),
            instructions=[dict(rva=f"{item.address:08x}", operation=item.mnemonic, operands=item.op_str)
                          for item in image.decoder.disasm(data, start)])
    actual = {int(item["rva"], 16): (item["operation"], item["operands"])
              for block in code.values() for item in block["instructions"]}
    for at, expected in {
            0x3C570E: ("test", "al, 0x10"),
            0x3C5710: ("jne", "0x3c572e"),
            0x3C5712: ("lea", "rdi, [r13 + r14 + 0x130]"),
            0x3C571A: ("mov", "edx, dword ptr [r15 + 0x2c]"),
            0x3C571E: ("mov", "esi, r12d"),
            0x3C5721: ("call", "0x117770"),
            0x3C5728: ("je", "0x3c57e6"),
            0x3EC6B6: ("call", "0x1116b0"),
            0x3EC6BB: ("inc", "dword ptr [r12 + 0x2f8]"),
    }.items():
        if actual.get(at) != expected:
            raise ValueError(f"native station eligibility consumer changed at {at:08x}")
    result.update(version=4,
        station=dict(entity="8179ee80", component="8179ee99", definition="80802b43",
            runtime="8080211f", parent_registration=registration(0x80802BB9, 0x19CD720, 0x19B1EC0, 0x28E9640),
            parent_method_table="0199bee0", parent_methods=parent_methods,
            criterion_group_offset=0x130, criterion_array_offset=0x140,
            criterion_file_offset=target, criterion_schema="8080233a", identifier="22ea417b",
            criterion_inverted=False, eligibility="003c5550", criterion_dispatch="003c5721",
            criterion_bypass_input_flag=0x10, accepted_pattern="8179eeef", actions=accepted_actions,
            actual_activation="003ec510", pattern_dispatch="003ec6b6"),
        limits="The actual station's native eligibility method checks the candidate player's positive charge_buff identifier; generic input flag0x10 skips this criterion. Ordinary UI caller flags are not qualified here. Actual activation itself only checks authority/cooldown/count. The accepted pattern cleans charge_buff then emits a named action; its BAP transport, player attribution and distinct station occupancy require separate evidence. No personal beacon/deposit or expiry-death credit is added.")
    if not args.punishment:
        return result

    flag, flag_root = component(0x8179F1F4, 0x80802698)
    flag_code = bytes(flag[at] for at in rows(flag, flag_root + 0x318, 0x80800009, 1))
    flag_constants = [list(struct.unpack_from("<4f", flag, at))
                      for at in rows(flag, flag_root + 0x328, 0x80800090, 16)]
    if flag_code != bytes.fromhex("34003e00") or flag_constants != [[-1.0] * 4]:
        raise ValueError("expiry flag lifetime expression changed")
    holder, holder_root = component(0x8179EE73, 0x80800740)
    if (struct.unpack_from("<III", holder, holder_root + 0x40) !=
            (0x9248431D, 77 << 16 | 24, 21)
            or u32(holder, holder_root + 0x68) != 0x8179EE96):
        raise ValueError("authored charge-detonation holder binding changed")
    if 0x8179EEDF not in entity_components(0x8179EE96):
        raise ValueError("charge-detonation group lost its event component")
    damage_event, _ = component(0x8179EEDF, 0x80800610)
    damage_action = 0xF20
    if (u32(damage_event, damage_action - 4) != 0x80802402
            or damage_event[damage_action + 28] != 24
            or u32(damage_event, damage_action + 40) != 0x8179EEED):
        raise ValueError("charge-detonation authored damage action changed")
    impulse, impulse_root = component(0x8179EEED, 0x80AACBA2)
    impulse_metadata = dynamic_type(resource(0x80AACBA2, 0x80800000))
    named_fields = {field["name"]: field for field in impulse_metadata["members"]}
    for name, offset, schema in (("description", 120, "80802c13"),
                                 ("damage_type", 184, "80804f9b")):
        field = named_fields[name]
        if (field["ordinal_or_offset"], field["schema"]) != (offset, schema):
            raise ValueError("native damage-impulse named field changed")
    description_prefix = list(struct.unpack_from("<2f", impulse, impulse_root + 120))
    if description_prefix != [400000.0, 400000.0] or u32(impulse, impulse_root + 184) != 2:
        raise ValueError("authored charge-detonation damage resource changed")
    for start, size in ((0x515F50, 0x100), (0x516160, 0x310), (0x3E1AB0, 0x1E0)):
        data = image.read(start, size)
        code[f"{start:08x}"] = dict(length=size, sha256=hashlib.sha256(data).hexdigest(),
            instructions=[dict(rva=f"{item.address:08x}", operation=item.mnemonic, operands=item.op_str)
                          for item in image.decoder.disasm(data, start)])
    actual = {int(item["rva"], 16): (item["operation"], item["operands"])
              for block in code.values() for item in block["instructions"]}
    for at, expected in {
            0x515FBC: ("mov", "edi, 0x18"),
            0x515FC4: ("call", "0x2fb9c0"),
            0x5161A7: ("mov", "r12d, dword ptr [r13 + 0x2c]"),
            0x51620C: ("mov", "eax, dword ptr [r15 + 0x28]"),
            0x516420: ("call", "0x4ffd80"),
            0x516430: ("mov", "edi, r12d"),
            0x516436: ("call", "0x4f3420"),
    }.items():
        if actual.get(at) != expected:
            raise ValueError(f"native charge-detonation consumer changed at {at:08x}")
    result.update(version=5,
        expiry_lifetime=dict(component="8179f1f4", bytecode=flag_code.hex(), constants=flag_constants,
            definition_flags=u32(flag, flag_root + 0x288),
            limits="Constant-minus-one lifetime parameter; attachment matching alone supplies no fresh pickup or active-state fact."),
        authored_punishment=dict(holder="9248431d:24:77", map=21, config="8179ee73",
            entity="8179ee96", event="8179eedf", action_offset=damage_action,
            action_schema="80802402", dispatch_kind=24, damage_resource="8179eeed",
            damage_metadata=impulse_metadata, damage_type=2,
            description_prefix=description_prefix, handler="00516160",
            build_damage="00516420", apply_damage="00516436",
            limits="Actual authored native damage dependency. Numeric description prefix is retained without naming an independently unqualified amount field. Source F33:88 assignment and holder activation are not recovered."),
        limits="Four-stack charge creation and separate expiry flag are source-qualified. A reconstructed IncludeEffect(expiry flag) plus the real charge-detonation holder may restore native punishment, but the original filter assignment is not recovered. Candidate player/body provenance, ordinary UI criterion flags, station attribution and live expiry behavior remain separate acceptance boundaries. No server death, beacon ownership or deposit credit is manufactured.")
    return result


def validate(args):
    """Exercise actual supplied resources and reject independent source changes."""
    args = copy.copy(args)
    args.station = True
    image = Image(args.native_image)
    tags = merged_tags(args.tags)
    baseline = export(args, image=image, tags=tags)

    def definition(tag):
        return pointer(tags.get(tag, 0x80800861), 24)

    modifier = tags.get(0x8179F00D, 0x80800861)
    threshold, = rows(modifier, definition(0x8179F00D) + 0x88, 0x808025D2, 24)
    charged = tags.get(0x8179F1E3, 0x80800861)
    constant, = rows(charged, definition(0x8179F1E3) + 0x328, 0x80800090, 16)
    station = tags.get(0x8179EE99, 0x80800861)
    criterion, = rows(station, definition(0x8179EE99) + 0x140, 0x808003AE, 16)
    cases = [
        ("lower threshold is not four", 0x8179F00D, threshold, 3),
        ("upper threshold is not four", 0x8179F00D, threshold + 4, 5),
        ("charged state uses expiry identifier", 0x8179F1E3,
         definition(0x8179F1E3) + 0x28C, 0xE2FBB5EC),
        ("charged lifetime changes", 0x8179F1E3, constant, 0x3F800000),
        ("countdown points to charged creation", 0x8179F010,
         definition(0x8179F010) + 0x78, 0x8179F0BD),
        ("expiry flag becomes charged state", 0x8179F1F4,
         definition(0x8179F1F4) + 0x28C, 0x22EA417B),
        ("station criterion is inverted", 0x8179EE99, criterion, 1),
        ("station criterion accepts fragment", 0x8179EE99, 0x744, 0x34CBEBFD),
    ]
    if args.punishment:
        flag = tags.get(0x8179F1F4, 0x80800861)
        constant, = rows(flag, definition(0x8179F1F4) + 0x328, 0x80800090, 16)
        cases.extend((
            ("expiry lifetime becomes charged lifetime", 0x8179F1F4, constant, 0x4479C000),
            ("punishment holder selects another entity", 0x8179EE73,
             definition(0x8179EE73) + 0x68, 0x8179F18D),
            ("authored damage resource changes type", 0x8179EEED,
             definition(0x8179EEED) + 184, 0),
        ))

    class ChangedTags:
        def __init__(self, tag, offset, value):
            self.tag, self.offset, self.value = tag, offset, value

        def get(self, tag, schema=None):
            data = tags.get(tag, schema)
            if tag != self.tag:
                return data
            changed = bytearray(data)
            struct.pack_into("<I", changed, self.offset, self.value)
            return bytes(changed)

    rejected = []
    for name, tag, offset, value in cases:
        try:
            export(args, image=image, tags=ChangedTags(tag, offset, value))
        except ValueError as error:
            rejected.append(dict(case=name, tag=f"{tag:08x}", offset=offset, error=str(error)))
        else:
            raise ValueError(f"source mutation was accepted: {name}")
    return dict(version=1, native_image_sha256=image.sha256, baseline_version=baseline["version"],
                sources=baseline["sources"], rejected_mutations=rejected,
                limits="Actual supplied-source mutation controls; no native gameplay, personal ownership or completion claim.")


def interaction_query_callers(image):
    """Separate selected-input queries from permissive helper queries."""
    types = native_type_index(image.blob)
    expected = ((0x80802AC3, "3fd3a9fc", 0x19D1B60, 0x19B1F48, 0x28E9EA0),
                (0x808025C8, "9119d86f", 0x19D9870, 0x19B33B8, 0x28FDD20))
    classes = {}
    for schema, guid, registry, got, target in expected:
        if types[schema]["guid"] != guid or image.relative[registry] != target or image.relative[got] != target or (
                struct.unpack_from("<I", image.read(registry + 8, 4))[0] != int(guid, 16)):
            raise ValueError("native interaction query class registration changed")
        classes[f"{schema:08x}"] = dict(type=types[schema], registry=f"{registry:08x}",
                                      got=f"{got:08x}", target=f"{target:08x}")
    if image.relative[0x19A7848] != 0x6B3AA0 or image.relative[0x199BFB8] != 0x3C5550:
        raise ValueError("native interaction update/eligibility method changed")
    interface_signature = image.read(0x15E3450, 8)
    base_signature = image.read(0x199BFC8, 8)
    if interface_signature != struct.pack("<II", 0xB19FF145, 0x60008) or base_signature != struct.pack("<II", 0xB19FF145, 8) or types[0x8080211F]["parent"] != "80802bb9":
        raise ValueError("station inherited query method identity/signature changed")
    spans = ((0xBF98F8, 14), (0xBF9AE2, 32), (0x6B3BA2, 15),
             (0x6B4B58, 70), (0xBF06D0, 0x58), (0x3C5579, 6),
             (0x3C5708, 38), (0x3BE9DB, 65), (0x696DF9, 40))
    code = {}
    for address, length in spans:
        blob = image.read(address, length)
        code[f"{address:08x}"] = dict(length=length, sha256=hashlib.sha256(blob).hexdigest(),
            instructions=[dict(rva=f"{row.address:08x}", operation=row.mnemonic, operands=row.op_str)
                          for row in image.decoder.disasm(blob, address)])
    actual = {int(row["rva"], 16): (row["operation"], row["operands"])
              for span in code.values() for row in span["instructions"]}
    selected = {0xBF98F8: ("lea", "rax, [rip + 0xdb9ab9]"),
        0xBF9AE2: ("mov", "eax, dword ptr [rbx]"),
        0xBF9AEA: ("lea", "rax, [rip + 0xdadcdf]"),
        0x6B3BAC: ("call", "0x6b4140"),
        0x6B4B7D: ("xor", "edx, edx"), 0x6B4B94: ("call", "0xbf06d0"),
        0xBF0719: ("movzx", "edx, dl"), 0xBF071C: ("call", "r14"),
        0x3C5579: ("mov", "dword ptr [rbp - 0x94], edx"),
        0x3C5708: ("mov", "eax, dword ptr [rbp - 0x94]"),
        0x3C570E: ("test", "al, 0x10"), 0x3C5721: ("call", "0x117770"),
        0x3BE9FC: ("mov", "edx, 0x3f"), 0x3BEA12: ("call", "0x3c5550"),
        0x696E0D: ("mov", "edx, 0x3f"), 0x696E15: ("call", "0xbf06d0")}
    if any(actual.get(address) != instruction for address, instruction in selected.items()):
        raise ValueError("native interaction query flags/dispatch changed")
    return dict(classes=classes, code=code, update="006b3aa0", selector="006b4140",
        selection_call="006b4b94", selection_flags=0, interface_dispatch="00bf06d0",
        base_eligibility="003c5550", criterion_bypass_bit=16,
        method_identity=dict(hash="b19ff145", interface_descriptor="015e3450", interface_signature=0x60008,
            base_method="0199bfb8", base_signature=8, station_runtime="8080211f", inherited_parent="80802bb9"),
        permissive_helpers=[dict(call="003bea12", flags=63), dict(call="00696e15", flags=63)],
        semantics="The registered25c8 update reaches a selected-interaction query with flags0. The interface dispatcher retains the low byte; base eligibility therefore executes its source criterion. Separate helpers deliberately pass0x3f.",
        limits="The selected-input class has not yet been independently joined to a retained owned Guardian component inventory/ordinary held-use acceptance. No native station use/deposit or Aksis stun is claimed.")


def guardian_interaction_binding(inventory_path, tags):
    inventory_bytes = inventory_path.read_bytes()
    if hashlib.sha256(inventory_bytes).hexdigest() != "acb0a6fc34202faee90f48d997b4d265e8142ee976a61b920678e6bc96e0cb21":
        raise ValueError("unsupported retained owner-qualified Guardian component inventory")
    inventory = json.loads(inventory_bytes)
    matched = [row for row in inventory if int(row["definition"], 0) == 0x80B1A06F]
    if len(inventory) != 98 or len(matched) != 1 or int(matched[0]["view"], 0) != 0x358 or int(matched[0]["schema"], 0) != 0x8080249F:
        raise ValueError("retained Guardian source definition/view/schema changed")
    blob = tags.get(0x80B1A06F, 0x80800861)
    if blob is None:
        raise ValueError("retained Guardian interaction source is absent")
    root = pointer(blob, 24)
    if root != 0x358 or u32(blob, root - 4) != 0x8080249F or u32(blob, root + 16) != 0x808025C8:
        raise ValueError("Guardian interaction definition lost its exact native runtime")
    return dict(inventory_sha256=hashlib.sha256(inventory_bytes).hexdigest(), inventory_rows=98,
        definition="80b1a06f", schema="8080249f", view_offset=root, runtime="808025c8",
        source_sha256=hashlib.sha256(blob).hexdigest(), source_size=len(blob),
        capture_qualification="Original Memory.owned_components capture pins process/start, live owned Guardian, owner equality atcomponent+2c and exact resolved component handle; private addresses are not exported.",
        meaning="The owner-qualified Guardian source definition instantiates the actual flags0 selected-interaction runtime, independent of bypass helper paths.",
        limit="Native four-stack held-use/incident107 acceptance and15s punishment remain unobserved by this source binding.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--runtime", action="store_true")
    parser.add_argument("--conditions", action="store_true")
    parser.add_argument("--station", action="store_true")
    parser.add_argument("--punishment", action="store_true")
    parser.add_argument("--ui-callers", action="store_true")
    parser.add_argument("--guardian-components", type=Path)
    parser.add_argument("--validate", action="store_true")
    args = parser.parse_args()
    if args.guardian_components and not args.ui_callers:
        parser.error("--guardian-components requires --ui-callers")
    if args.ui_callers:
        if args.validate:
            parser.error("use --punishment --validate for source mutations; UI callers use exact native assertions")
        args.punishment = True
    result = validate(args) if args.validate else export(args)
    if args.ui_callers:
        result["version"] = 6
        result["interaction_query_callers"] = interaction_query_callers(Image(args.native_image))
        if args.guardian_components:
            result["version"] = 7
            query = result["interaction_query_callers"]
            query["guardian_source_binding"] = guardian_interaction_binding(args.guardian_components, merged_tags(args.tags))
            query["limits"] = "The retained owner-qualified Guardian definition closes the flags0 source selection path. Actual four-stack held-use/incident107 acceptance, station attribution, expiry punishment and native deposit remain separate observations. No serving policy changes follow from this artifact."
    write_json(args.output, result)


if __name__ == "__main__":
    main()
