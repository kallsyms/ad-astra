#!/usr/bin/env python3
"""Export native Aksis cannon barrel references and projectile candidates.

The named weapon barrel and its two typed resource fields are independent of
the generic carried-player effects. This source contract does not identify a
BAP shot, charged hit, projectile lifetime or impact/consumption producer.
"""

import argparse
import hashlib
from pathlib import Path
import re
import struct

from dynamic_type import decode as dynamic_type
from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_strike_collectible_layout import native_fields_for_schema, native_type_index
from roi_strike_contract import pointer, rows, u32, write_json


def hit_producer_contract(image):
    """Retain the actual native hit-to-incident copies without naming an attack."""
    functions = {}

    def require(start, expected):
        function = image.function(start)
        by_rva = {int(row["rva"], 16): row for row in function["instructions"]}
        for address, operation, operands in expected:
            row = by_rva.get(address)
            if row is None or (row["operation"], row["operands"]) != (operation, operands):
                raise ValueError(f"native applied-hit producer changed at {address:08x}")
        functions[f"{start:08x}"] = function

    require(0x511300, (
        (0x511309, "lea", "rdi, [rsi + 0x28]"),
        (0x511310, "call", "0x316940"),
    ))
    require(0x5112F0, ((0x5112F0, "mov", "al, byte ptr [rdi + 0x26]"),))
    require(0x534E80, (
        (0x5353E4, "test", "byte ptr [rbp - 0x570], 1"),
        (0x5353EB, "je", "0x535449"),
        (0x535406, "lea", "rdi, [rbp - 0x3e0]"),
        (0x53540D, "mov", "rsi, r15"),
        (0x535410, "call", "0x511300"),
        (0x53541C, "mov", "qword ptr [rbp - 0x74], rax"),
        (0x535427, "mov", "qword ptr [rbp - 0x7c], rax"),
        (0x535439, "mov", "qword ptr [rbp - 0x84], rcx"),
        (0x535440, "mov", "qword ptr [rbp - 0x8c], rax"),
        (0x5354BA, "call", "0x5112f0"),
        (0x5354BF, "mov", "byte ptr [rbp - 0xb0], al"),
        (0x535E1D, "lea", "rbx, [rbp - 0x370]"),
        (0x535E73, "mov", "rdx, rbx"),
        (0x535E76, "call", "0x24bc80"),
    ))
    require(0x1045B70, (
        (0x1045C43, "mov", "eax, dword ptr [rax + 0x2bc]"),
        (0x1045C49, "mov", "dword ptr [rbx + 0x3c], eax"),
        (0x1045C50, "mov", "al, byte ptr [rax + 0x2c0]"),
        (0x1045C56, "mov", "byte ptr [rbx + 0x40], al"),
        (0x1045C89, "lea", "rdi, [rbx + 0x4b]"),
        (0x1045C91, "add", "rsi, 0x2e4"),
        (0x1045C98, "call", "0x3168e0"),
    ))
    require(0x3168E0, (
        (0x3168ED, "call", "0x318050"),
        (0x3168FD, "mov", "rdx, rbx"),
        (0x316904, "jmp", "0x317ba0"),
    ))
    require(0x316940, (
        (0x31694D, "call", "0x318050"),
        (0x31695D, "mov", "rdx, rbx"),
        (0x316964, "jmp", "0x317e50"),
    ))
    require(0x317BA0, (
        (0x317BE0, "mov", "edx, 7"),
        (0x317BF5, "movzx", "ebx, byte ptr [rax + r14 + 0x40]"),
        (0x317D60, "movzx", "eax, byte ptr [rbx]"),
        (0x317D63, "movzx", "esi, byte ptr [rbx + 1]"),
        (0x317D70, "call", "0x8fa00"),
        (0x317D7A, "lea", "eax, [rax + rcx + 1]"),
    ))
    require(0x317E50, (
        (0x317E89, "mov", "edx, 7"),
        (0x317EA8, "movzx", "r14d, byte ptr [rax + rbx + 0x40]"),
        (0x317FD3, "call", "0x72c70"),
        (0x317FD8, "test", "eax, eax"),
        (0x317FE0, "cmp", "eax, ecx"),
        (0x317FE4, "dec", "eax"),
        (0x317FE6, "movzx", "ecx, byte ptr [rbx]"),
        (0x317FF8, "or", "dword ptr [r13 + rcx*4], eax"),
    ))
    return dict(functions=functions, hit_labels_offset=0x28, hit_type_offset=0x26,
        context_base_stack_offset=-0x370, context_labels_offset=0x2E4,
        context_type_offset=0x2C0, incident_labels_offset=0x4B, incident_type_offset=0x40,
        limits=("The branch at5353e4 copies the actual hit's classification into the dispatched "
                "context, and the native publisher copies that classification into C12. This does "
                "not join a script damage-impulse specification to that hit, name its type byte, "
                "prove cannon uniqueness/charging, or establish possession, allocation, throw, "
                "impact target or consumption. Out-of-range compact selectors are skipped by "
                "the native inverse; a server eligibility decoder may reject them entirely."))


def damage_rule_contract(image, resource, component):
    """Join the source Servitor rule to its native numeric matching consumer."""
    metadata = dynamic_type(resource(0x80AAC4E7, 0x80800000))
    named = {row["name"]: row for row in metadata["members"]}
    if named["damage_sections"]["ordinal_or_offset"] != 0x1C8:
        raise ValueError("native damage-section metadata changed")
    blob, root = component(0x8179E486, 0x80AAC4E7)
    sections = []
    for at in rows(blob, root + 0x1C8, 0x808029BC, 208):
        rules = []
        for rule in rows(blob, at + 192, 0x80802B6A, 84):
            masks = [struct.unpack_from("<I", blob, rule + offset)[0]
                     for offset in (0, 4)]
            labels = [struct.unpack_from("<8I", blob, rule + offset)
                      for offset in (8, 40)]
            rules.append(dict(offset=rule, raw=blob[rule:rule + 84].hex(),
                included_types=[index for index in range(8) if masks[0] & (1 << index)],
                excluded_types=[index for index in range(8) if masks[1] & (1 << index)],
                included_labels=[index for index in range(256)
                                 if labels[0][index // 32] & (1 << (index % 32))],
                excluded_labels=[index for index in range(256)
                                 if labels[1][index // 32] & (1 << (index % 32))],
                skip_gates=list(blob[rule + 72:rule + 76]),
                scale=struct.unpack_from("<f", blob, rule + 80)[0]))
        sections.append(dict(offset=at, name_hash=f"{u32(blob, at + 24):08x}",
            kind=u32(blob, at + 160), default_scale=struct.unpack_from("<f", blob, at + 188)[0],
            rules=rules))
    matching = [section for section in sections if section["name_hash"] == "9d34d4bd"]
    if len(matching) != 1 or matching[0]["kind"] != 3 or matching[0]["default_scale"] != 0:
        raise ValueError("source Servitor scaled section changed")
    rules = matching[0]["rules"]
    if len(rules) != 1 or any(rules[0][key] != value for key, value in (
            ("included_types", [1, 2, 3]), ("excluded_types", []),
            ("included_labels", [3]), ("excluded_labels", []),
            ("skip_gates", [0, 1, 0, 1]), ("scale", 1.0))):
        raise ValueError("source Servitor damage rule changed")
    functions = {}
    for start, expected in (
            (0x4F4CF0, (
                (0x4F4CFD, "cmp", "byte ptr [rbx + 0x48], 0"),
                (0x4F4D17, "mov", "edx, dword ptr [rbx + rdx*4]"),
                (0x4F4D1F, "cmp", "byte ptr [rbx + 0x49], 0"),
                (0x4F4D37, "mov", "edx, dword ptr [rbx + rax*4 + 4]"),
                (0x4F4D42, "cmp", "byte ptr [rbx + 0x4a], 0"),
                (0x4F4D48, "lea", "rdi, [rbx + 8]"),
                (0x4F4D4F, "call", "0x3167a0"),
                (0x4F4D5E, "cmp", "byte ptr [rbx + 0x4b], 0"),
                (0x4F4D64, "add", "rbx, 0x28"),
                (0x4F4D6E, "call", "0x3167a0"),
                (0x4F4D73, "xor", "al, 1"))),
            (0x5157A0, (
                (0x5157CD, "vmovss", "xmm0, dword ptr [rbx + 0xb8]"),
                (0x5157E1, "call", "0x511300"),
                (0x515812, "call", "0x5112f0"),
                (0x51581C, "lea", "r12, [r12 + 0x54]"),
                (0x515828, "call", "0x4f4cf0"),
                (0x51582F, "je", "0x515800"),
                (0x515831, "vmovss", "xmm0, dword ptr [r13 + r12 - 4]"))),
            (0x3167A0, (
                (0x3167D8, "and", "dword ptr [rbp - 0x30], eax"),
                (0x316806, "and", "dword ptr [rbp - 0x14], eax"),
                (0x316809, "mov", "esi, 0x100"),
                (0x31680E, "call", "0x8f800"),
                (0x31681C, "xor", "al, 1"))),
            (0x8F800, (
                (0x8F820, "cmp", "dword ptr [rdi + rdx*4], 0"),
                (0x8F824, "sete", "al"),
                (0x8F84E, "test", "edx, edi"),
                (0x8F850, "sete", "cl"))),
    ):
        function = image.function(start)
        by_rva = {int(row["rva"], 16): row for row in function["instructions"]}
        for address, operation, operands in expected:
            row = by_rva.get(address)
            if row is None or (row["operation"], row["operands"]) != (operation, operands):
                raise ValueError(f"native damage-rule consumer changed at {address:08x}")
        functions[f"{start:08x}"] = function
    return dict(component="8179e486", root=root, sections=sections, functions=functions,
        semantics=("Type inclusion, type exclusion, any included-label overlap, no excluded-label "
                   "overlap; each byte at72..75 independently skips its gate. The scale selector "
                   "takes the first passing84-byte rule, otherwise the section default."),
        limits=("This shared Servitor section accepts types1/2/3 and label3. It does not itself "
                "establish matching-element or charged-cannon permission. Section kind3, the "
                "label name, complete routing/shield policy, and script impulse import remain "
                "separate boundaries; no actor damage or progression is changed."))


def dictionary_binding_contract(image, report_path):
    report = report_path.read_text()
    if len(re.findall(r"same-reference 0x808006ba count=1\b", report)) != 1:
        raise ValueError("installed attack dictionary is not unique by source class")
    entries = re.findall(r"^\s+ps4_globals_0156_5\.pkg 342:0b82 tag=0x80aacb82 "
                         r"type=0x10 subtype=0x00 size=0x6a8\s*$", report, re.MULTILINE)
    all_entries = re.findall(r"^[ \t]+\S+\.pkg .*?tag=0x([0-9a-f]{8})\b", report, re.MULTILINE)
    if len(entries) != 1 or all_entries != ["80aacb82"]:
        raise ValueError("unique installed attack dictionary entry changed")
    types = native_type_index(image.blob)
    if (types[0x808006BA]["guid"] != "12f25aea" or
            image.relative[0x1927450] != 0x269F640 or
            image.relative[0x191A910] != 0x269F640 or
            u32(image.read(0x1927458, 4), 0) != 0x12F25AEA or
            any(row["parent"] == "808006ba" for row in types.values())):
        raise ValueError("native dictionary class registration or descendants changed")
    functions = {}
    for start, expected in (
            (0x318180, (
                (0x318191, "mov", "r14, qword ptr [rip + 0x23717a0]"),
                (0x318198, "lea", "rax, [rip + 0x1602771]"),
                (0x31819F, "mov", "rbx, qword ptr [rax]"),
                (0x3181A7, "mov", "esi, dword ptr [rbx]"),
                (0x3181AC, "call", "0x340000"),
                (0x3181B1, "mov", "dword ptr [r14], eax"))),
            (0x318050, ((0x318052, "mov", "rcx, qword ptr [rip + 0x23718df]"),)),
            (0x340000, (
                (0x340154, "mov", "rsi, qword ptr [rbp - 0x30]"),
                (0x340158, "call", "0xe8bd0"),
                (0x340161, "mov", "eax, dword ptr [r13 + r15*8 + 0x14]"))),
            (0xE8BD0, (
                (0xE8BE7, "mov", "ecx, dword ptr [rdi + 8]"),
                (0xE8BEA, "cmp", "ecx, dword ptr [rsi + 8]"),
                (0xE8BED, "je", "0xe8c3b"))),
    ):
        function = image.function(start)
        by_rva = {int(row["rva"], 16): row for row in function["instructions"]}
        for address, operation, operands in expected:
            row = by_rva.get(address)
            if row is None or (row["operation"], row["operands"]) != (operation, operands):
                raise ValueError(f"native attack dictionary selector changed at {address:08x}")
        functions[f"{start:08x}"] = function
    return dict(schema="808006ba", guid="12f25aea", class_registry="01927450",
        class_got="0191a910", class_storage="0269f640", handle_cache="02689938",
        unique_installed_tag="80aacb82", package_class_report=report.splitlines(),
        package_class_report_sha256=hashlib.sha256(report_path.read_bytes()).hexdigest(),
        functions=functions,
        limits=("The native hit codec's cache is populated by the global resource's class, "
                "not by a guessed low tag byte. The installed class has exactly one package "
                "entry and no native derived classes. This static source binding does not "
                "supply a new live cannon, charged hit, allocation or impact observation."))


def export(image_path, directories, damage_labels=False, hit_producer=False, damage_rules=False,
           package_class_report=None):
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
            raise ValueError("projectile source component definition changed")
        return blob, root

    def entity(tag):
        blob = resource(tag, 0x80800734)
        return [u32(blob, at) for at in rows(blob, 32, 0x80800715, 12)]

    weapon_metadata = dynamic_type(resource(0x80AACB58, 0x80800000))
    barrel = [row for row in weapon_metadata["members"] if row["name"] == "barrel"]
    if len(barrel) != 1 or (barrel[0]["schema"], barrel[0]["ordinal_or_offset"], barrel[0]["kind"]) != (
            "808022bd", 3712, 28):
        raise ValueError("native named weapon barrel metadata changed")
    definition, table, fields = native_fields_for_schema(image.blob, 0x808022BD, types)
    selected = []
    for ordinal, offset in ((43, 2376), (45, 2392)):
        if fields[ordinal]["offset"] != offset or fields[ordinal]["kind"] != 4:
            raise ValueError("native barrel resource field changed")
        selected.append(fields[ordinal])

    weapons = {}
    for element, drop, weapon, projectile in (
            ("arc", 0x8179E54B, 0x817A9BA5, 0x817A9A6E),
            ("solar", 0x8179E54C, 0x8179E5E1, 0x817A84F2),
            ("void", 0x8179E54D, 0x8179E5E3, 0x817A854C)):
        if weapon not in entity(drop):
            raise ValueError("authored cannon drop lost its actual weapon component")
        blob, root = component(weapon, 0x80AACB58)
        barrel_root = root + barrel[0]["ordinal_or_offset"]
        if u32(blob, barrel_root + 16) != 0x8080221A:
            raise ValueError("embedded native barrel runtime type changed")
        references = []
        for field in selected:
            at = barrel_root + field["offset"]
            if struct.unpack_from("<II", blob, at) != (projectile, 0):
                raise ValueError("typed cannon barrel reference changed")
            references.append(dict(ordinal=field["index"], offset=field["offset"],
                                   source_offset=at, entity=f"{projectile:08x}"))
        weapons[element] = dict(drop=f"{drop:08x}", weapon_component=f"{weapon:08x}",
            weapon_root=root, barrel_root=barrel_root, references=references,
            referenced_entity_components=[f"{child:08x}" for child in entity(projectile)])

    code = {}
    for start, length, offset in ((0x6FDB40, 0x190, "0x948"), (0x6FDCD0, 0x190, "0x958")):
        blob = image.read(start, length)
        instructions = [dict(rva=f"{row.address:08x}", operation=row.mnemonic, operands=row.op_str)
                        for row in image.decoder.disasm(blob, start)]
        if not any(row["operation"] == "mov" and row["operands"] == f"eax, dword ptr [rdx + rsi + {offset}]"
                   for row in instructions):
            raise ValueError("native barrel resource getter changed")
        code[f"{start:08x}"] = dict(length=length, sha256=hashlib.sha256(blob).hexdigest(),
                                   instructions=instructions)
    result = dict(version=1, native_image_sha256=image.sha256, sources=sources,
        named_barrel_metadata=barrel[0], barrel_definition=types[0x808022BD],
        barrel_definition_rva=definition, barrel_field_table_rva=table,
        complete_barrel_fields=fields, selected_fields=selected, weapons=weapons,
        native_resource_getters=code,
        limits=("Named barrel and typed installed resource references only. The two fields use the same "
                "entity in each cannon variant; their separate gameplay roles are unresolved. No BAP shot, "
                "charge duration, matching-element kill attribution, projectile allocation, impact, "
                "player possession or consumption producer is established."))
    if not damage_labels:
        return result

    impulse_metadata = dynamic_type(resource(0x80AACBA2, 0x80800000))
    named = {row["name"]: row for row in impulse_metadata["members"]}
    for name, schema, offset, kind in (
            ("damage_type", "80804f9b", 184, 33),
            ("damage_labels_spec", "80800914", 192, 25)):
        if (named[name]["schema"], named[name]["ordinal_or_offset"], named[name]["kind"]) != (schema, offset, kind):
            raise ValueError("native named damage-impulse field changed")
    definition, table, projectile_fields = native_fields_for_schema(image.blob, 0x808020AC, types)
    impulse_field = projectile_fields[12]
    if (impulse_field["offset"], impulse_field["kind"]) != (0x128, 4):
        raise ValueError("native projectile damage-impulse resource field changed")
    dictionary = resource(0x80AACB82, 0x808006BA)
    hashes = [u32(dictionary, at) for at in rows(dictionary, 8, 0x80800070, 4)]
    ranges = [dict(first=dictionary[at], count=dictionary[at + 1])
              for at in rows(dictionary, 40, 0x808005E4, 2)]
    if len(hashes) != 225 or len(set(hashes)) != 225 or len(ranges) != 12 or ranges[0]["first"] != 14:
        raise ValueError("native attack classification dictionary changed")
    end = 14
    for row in ranges:
        if row["first"] != end or row["count"] < 1:
            raise ValueError("native compact attack ranges are discontinuous")
        end += row["count"]
    if end != len(hashes) or 14 + sum(row["count"].bit_length() for row in ranges) != 56:
        raise ValueError("native compact attack bit count changed")
    impulses = {}
    for element, projectile, target, expected_type in (
            ("arc", 0x817A9A7E, 0x817A9A90, 2),
            ("solar", 0x817A84F9, 0x8166A1FB, 1),
            ("void", 0x817A8558, 0x817A855E, 3)):
        if projectile not in [int(tag, 16) for tag in weapons[element]["referenced_entity_components"]]:
            raise ValueError("cannon projectile lost its actual motion/damage component")
        blob, root = component(projectile, 0x808020AC)
        if u32(blob, root + 0x128) != target:
            raise ValueError("cannon projectile damage-impulse target changed")
        blob, root = component(target, 0x80AACBA2)
        labels = []
        for at in rows(blob, root + 192, 0x80800365, 24):
            label = u32(blob, at)
            if u32(blob, at + 16) != 0x80AACB82 or label not in hashes:
                raise ValueError("cannon damage label has no exact native dictionary join")
            labels.append(dict(hash=f"{label:08x}", index=hashes.index(label)))
        if u32(blob, root + 184) != expected_type or labels != [
                dict(hash="b79bb03c", index=3), dict(hash="bcc56192", index=206),
                dict(hash="02bb5344", index=94)]:
            raise ValueError("cannon native damage type or labels changed")
        impulses[element] = dict(projectile_component=f"{projectile:08x}", impulse=f"{target:08x}",
                                 impulse_root=root, damage_type=expected_type, labels=labels)
    result.update(version=2, damage_impulse_metadata=impulse_metadata,
        projectile_definition=dict(type=types[0x808020AC], definition=definition, table=table,
                                   fields=projectile_fields, impulse_reference=impulse_field),
        damage_impulses=impulses, attack_dictionary=dict(tag="80aacb82", hashes=[f"{value:08x}" for value in hashes],
            flags=14, ranges=ranges, storage_bits=56, padding_bits=0),
        damage_label_limits="Exact source labels and damage types of the three cannon projectile variants. No C12 applied-hit producer association, charge duration, held allocation, matching-element kill, throw or impact receipt is supplied.")
    if hit_producer:
        result.update(version=3, native_applied_hit_producer=hit_producer_contract(image),
            damage_label_limits=("The installed projectile's three labels and damage type are exact. "
                "The independent native hit-to-C12 copy is qualified, but the script impulse "
                "specification's import into that hit remains unresolved. Neither two shared "
                "labels nor a raw type byte establishes cannon ownership, charge duration, "
                "allocation, matching-element kill, throw or impact consumption."))
    if damage_rules:
        result.update(version=4, servitor_damage_rule=damage_rule_contract(image, resource, component))
    if package_class_report is not None:
        result.update(version=5, native_dictionary_binding=dictionary_binding_contract(image, package_class_report))
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", required=True, type=Path)
    parser.add_argument("--tags", required=True, action="append", type=Path)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--damage-labels", action="store_true")
    parser.add_argument("--hit-producer", action="store_true",
                        help="also verify native hit-to-C12 copies; implies --damage-labels")
    parser.add_argument("--damage-rules", action="store_true",
                        help="also join the shared Servitor numeric rule; implies --hit-producer")
    parser.add_argument("--package-class-report", type=Path,
                        help="tag_meta --same-reference80aacb82 output; implies --hit-producer")
    args = parser.parse_args()
    include_producer = args.hit_producer or args.damage_rules or args.package_class_report is not None
    write_json(args.output, export(args.native_image, args.tags,
                                  args.damage_labels or include_producer, include_producer,
                                  args.damage_rules, args.package_class_report))


if __name__ == "__main__":
    main()
