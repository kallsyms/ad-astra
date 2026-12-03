#!/usr/bin/env python3
"""Qualify local charge ownership ordering without granting raid credit.

The native ownership event is distinct from player-only C12 incidents. This
export identifies its previous/new carrier order and reports retained object
lifetimes; it does not infer which concurrent ground charge a player selected.
"""

import argparse
import copy
import gzip
import hashlib
import json
from pathlib import Path
import struct

from orbis_ownership_contract import Image


def ownership_order(image):
    addresses = (0x660600, 0x6615D0, 0x662110, 0x660780, 0x72050)
    functions = {address: image.function(address) for address in addresses}
    instructions = {
        int(row["rva"], 16): (row["operation"], row["operands"])
        for function in functions.values() for row in function["instructions"]
    }
    witnesses = {
        # Setter preserves the previous 48-byte descriptor before replacing it.
        0x6615E4: ("mov", "rbx, rdx"),
        0x6615EA: ("mov", "r14, rdi"),
        0x661BB3: ("mov", "rax, qword ptr [r14 + 0x4a8]"),
        0x661BBA: ("mov", "rcx, qword ptr [r14 + 0x4b0]"),
        0x661BC1: ("mov", "rdx, qword ptr [r14 + 0x4b8]"),
        0x661BC8: ("mov", "qword ptr [rbp - 0xc8], rdx"),
        0x661BCF: ("mov", "qword ptr [rbp - 0xd0], rcx"),
        0x661BD6: ("mov", "qword ptr [rbp - 0xd8], rax"),
        0x661BDD: ("mov", "rax, qword ptr [r14 + 0x4a0]"),
        0x661BE4: ("mov", "qword ptr [rbp - 0xe0], rax"),
        0x661BEB: ("mov", "rax, qword ptr [r14 + 0x490]"),
        0x661BF2: ("mov", "rcx, qword ptr [r14 + 0x498]"),
        0x661BF9: ("mov", "qword ptr [rbp - 0xe8], rcx"),
        0x661C00: ("mov", "qword ptr [rbp - 0xf0], rax"),
        0x661C0E: ("lea", "rdi, [r14 + 0x490]"),
        0x661C15: ("mov", "rbx, qword ptr [rbp - 0x100]"),
        0x661C21: ("mov", "rax, qword ptr [rbx + 0x20]"),
        0x661C29: ("mov", "qword ptr [rdi + 0x28], rcx"),
        0x661C4C: ("mov", "qword ptr [rdi], rax"),
        0x661C66: ("lea", "rsi, [rbp - 0xf0]"),
        0x661C6D: ("mov", "rdi, r14"),
        0x661C70: ("mov", "rdx, rbx"),
        0x661C73: ("call", "0x660780"),
        # Two independent removal paths preserve old state and pass no new one.
        0x660653: ("mov", "rax, qword ptr [rbx + 0x490]"),
        0x660665: ("mov", "qword ptr [rbp - 0x40], rax"),
        0x660735: ("mov", "byte ptr [rbx + 0x488], 0"),
        0x66073C: ("call", "0x1d3770"),
        0x66074F: ("lea", "rsi, [rbp - 0x40]"),
        0x660756: ("xor", "edx, edx"),
        0x660758: ("call", "0x660780"),
        0x662174: ("mov", "rax, qword ptr [rbx + 0x490]"),
        0x662186: ("mov", "qword ptr [rbp - 0x40], rax"),
        0x66218A: ("mov", "byte ptr [rbx + 0x488], 0"),
        0x662198: ("call", "0x1d3770"),
        0x6621AB: ("lea", "rsi, [rbp - 0x40]"),
        0x6621B2: ("xor", "edx, edx"),
        0x6621B4: ("call", "0x660780"),
        # Producer resolves RSI first, RDX second, then constructs three refs.
        0x660794: ("mov", "r14, rdx"),
        0x6607A8: ("mov", "r8d, dword ptr [rsi + 0x18]"),
        0x66087D: ("call", "0x325cb0"),
        0x660882: ("mov", "r13d, eax"),
        0x66094F: ("call", "0x325cb0"),
        0x660954: ("mov", "r15d, eax"),
        0x660957: ("cmp", "r13d, r15d"),
        0x66095A: ("mov", "dword ptr [rbp - 0xe8], r13d"),
        0x660961: ("mov", "r13d, r15d"),
        0x660964: ("je", "0x660b52"),
        0x660976: ("mov", "r15d, dword ptr [r12 + 0x2c]"),
        0x66097B: ("mov", "r12d, r15d"),
        0x6609B5: ("mov", "r12d, r15d"),
        0x6609CF: ("mov", "r15d, r13d"),
        0x6609D2: ("mov", "r13d, dword ptr [rbp - 0xe8]"),
        0x6609E8: ("mov", "esi, r12d"),
        0x6609EB: ("call", "0x72050"),
        0x6609F0: ("lea", "rdi, [r14 + 8]"),
        0x6609F4: ("mov", "esi, r13d"),
        0x6609F7: ("call", "0x72050"),
        0x6609FC: ("lea", "rdi, [r14 + 0x10]"),
        0x660A00: ("mov", "esi, r15d"),
        0x660A03: ("call", "0x72050"),
        # EntityRef retains the full current-life handle, not just a pool slot.
        0x72050: ("cmp", "esi, -1"),
        0x72055: ("mov", "qword ptr [rdi], 0xffffffffffffffff"),
        0x720A5: ("mov", "dword ptr [rdi + 4], esi"),
        0x720A8: ("mov", "dword ptr [rdi], eax"),
    }
    for address, expected in witnesses.items():
        if instructions.get(address) != expected:
            raise ValueError(f"native ownership-order witness changed at {address:08x}")
    for slot in (0x19B1FE8, 0x19E3DD0):
        if image.relative.get(slot) != 0x28EAD00:
            raise ValueError("native2864 event registration changed")
    return dict(
        setter="006615d0",
        arguments=dict(carry="RDI", state_flag="ESI", new_descriptor="RDX"),
        runtime_state=dict(flag_offset=0x488, descriptor_offset=0x490, descriptor_bytes=48),
        callback="00660780",
        callback_arguments=dict(carry="RDI", previous_descriptor="RSI", new_descriptor="RDX or null"),
        event_schema="80802864",
        event_guid="fc154781",
        event_fields=[
            dict(offset=0, bytes=8, meaning="carry component's owning entity"),
            dict(offset=8, bytes=8, meaning="previous carrier entity"),
            dict(offset=16, bytes=8, meaning="new carrier entity"),
        ],
        entity_ref=dict(constructor="00072050", lookup_word_offset=0,
                        full_native_lifetime_handle_offset=4, absent="ffffffffffffffff"),
        emission_guard="Resolved previous and new carrier entities must differ.",
        independent_removal_paths=["00660600", "00662110"],
        function_hashes={function["start"]: function["sha256"]
                         for function in functions.values()},
        witnesses=[dict(rva=f"{address:08x}", operation=value[0], operands=value[1])
                   for address, value in sorted(witnesses.items())],
    )


def retained_lifetimes(path):
    data = path.read_bytes()
    observation = json.loads(gzip.decompress(data))
    episodes = []
    for journal in observation["journals"]:
        for event in journal.get("events", []):
            candidates = event.get("observation", {}).get("candidates", [])
            charges = [dict(component=row["handle"], entity=row["owner"])
                       for row in candidates if row["definition"] == "817ec384"]
            if not charges:
                continue
            episodes.append(dict(time_unix=event["time"], event=event["event"],
                charges=charges, held_effects=[row["definition"] for row in candidates
                    if row["definition"] in ("817ec398", "817ec399")]))
    return dict(source_sha256=hashlib.sha256(data).hexdigest(), samples=episodes,
        limit="The samples omit carry runtime+490 and event2864. Concurrent ground objects, expiration and transient enumeration gaps prevent assigning the held charge from disappearance alone.")


def held_pattern_context(image, directories, overrides=None):
    """Join the recovered pattern to its owner-context callback, without credit."""
    from roi_strike_collectible_layout import native_fields_for_schema, native_type_index
    from roi_strike_contract import Tags, pointer, rows, u32

    tags = Tags(directories[0])
    for directory in directories[1:]:
        for tag, value in Tags(directory).paths.items():
            if tag in tags.paths and tags.paths[tag][0].read_bytes() != value[0].read_bytes():
                raise ValueError(f"conflicting charge source revisions for {tag:08x}")
            tags.paths[tag] = value

    def get(tag, kind):
        blob = tags.get(tag, kind)
        if blob is None:
            raise ValueError(f"missing recovered charge dependency {tag:08x}")
        return overrides.get(tag, blob) if overrides else blob

    def components(tag):
        blob = get(tag, 0x80800734)
        return [u32(blob, at) for at in rows(blob, 32, 0x80800715, 12)]

    if 0x817EC39C not in components(0x817EC390):
        raise ValueError("held entity lost the pattern component")
    clear_components = components(0x817EC391)
    if clear_components != [0x80AAE3A4, 0x817EC39D, 0x80AADE40]:
        raise ValueError("recovered clear-state component array changed")
    clear = get(0x817EC39D, 0x80800861)
    clear_root = pointer(clear, 24)
    if clear_root != 1152 or u32(clear, clear_root - 4) != 0x80800610:
        raise ValueError("recovered clear-state component definition changed")
    clear_actions = rows(clear, clear_root + 304, 0x80800629, 8)
    if len(clear_actions) != 1:
        raise ValueError("clear-state action count changed")
    clear_action = pointer(clear, clear_actions[0])
    if (clear_action != 1968 or u32(clear, clear_action - 4) != 0x808028A6
            or u32(clear, clear_action + 28) != 26
            or struct.unpack_from("<Qq", clear, clear_action + 0x1C0) != (0, 0)):
        raise ValueError("clear-state raw action or empty target-payload array changed")
    held = get(0x817EC39C, 0x80800861)
    root, runtime = pointer(held, 24), pointer(held, 16)
    if (root != 200 or runtime != 128 or u32(held, root - 4) != 0x808028B6
            or u32(held, runtime - 4) != 0x8080230C
            or u32(held, root + 0x68) != 0x817EC3BE):
        raise ValueError("held component runtime or pattern binding changed")
    if struct.unpack_from("<Qq", held, root + 0x70) != (0, 0):
        raise ValueError("held component gained periodic patterns")

    pattern = get(0x817EC3BE, 0x80800576)
    actions = rows(pattern, 8, 0x808007D2, 16)
    if len(actions) != 1:
        raise ValueError("recovered held pattern action count changed")
    action = pointer(pattern, actions[0] + 8)
    if (action != 68 or len(pattern) != 72 or u32(pattern, action - 4) != 0x80802761
            or u32(pattern, action) != 0x316C179F):
        raise ValueError("recovered held incident action changed")

    bindings = []
    for offset, tag, interface, implementation, ordinal, callback in (
            (0x80, 0x80AAFEE1, 0x80800581, 0x808008FE, 2, 0x3EEA60),
            (0x90, 0x80AAFEE2, 0x808007E9, 0x808004CD, 3, 0x3EEBB0)):
        adapter = get(tag, 0x8080058A)
        entries = rows(adapter, 16, 0x808005C0, 24)
        if (pointer(held, root + offset) != root
                or u32(held, root + offset + 8) != tag
                or (u32(adapter, 8), u32(adapter, 12)) != (interface, implementation)
                or len(entries) != 1
                or (u32(adapter, entries[0]), u32(adapter, entries[0] + 4)) != (0x8080230C, ordinal)
                or image.relative.get(0x19A49A0 + ordinal * 24) != callback):
            raise ValueError("held component reflected callback binding changed")
        bindings.append(dict(definition_offset=offset, adapter=f"{tag:08x}",
            interface=f"{interface:08x}", implementation=f"{implementation:08x}",
            ordinal=ordinal, callback=f"{callback:08x}"))

    registrations = {0x19D7E20: 0x28F8900, 0x19B2E58: 0x28F8900}
    if any(image.relative.get(slot) != target for slot, target in registrations.items()):
        raise ValueError("held runtime class registration changed")
    if u32(image.read(0x19D7E28, 4), 0) != 0x805BB277:
        raise ValueError("held runtime class registration GUID changed")
    functions = {at: image.function(at)
                 for at in (0xBF5670, 0x3EEA30, 0x3EEA60, 0x3E1740, 0x111680)}
    actual = {int(row["rva"], 16): (row["operation"], row["operands"])
              for function in functions.values() for row in function["instructions"]}
    expected = {
        0xBF8923: ("lea", "rax, [rip + 0xdba52e]"),
        0xBF892A: ("mov", "r14, qword ptr [rax]"),
        0xBF8B0C: ("mov", "eax, dword ptr [r14]"),
        0xBF8B15: ("lea", "rax, [rip + 0xdabe84]"),
        0xBF8B1C: ("mov", "qword ptr [rip + 0x1ce71ed], rax"),
        0x3EEA83: ("mov", "eax, dword ptr [r12 + 0x2c]"),
        0x3EEA9C: ("bt", "ecx, eax"),
        0x3EEA9F: ("jae", "0x3eeb81"),
        0x3EEAF0: ("cmp", "dword ptr [r15 + rbx + 0x68], -1"),
        0x3EEB06: ("mov", "edi, dword ptr [r12 + 0x24]"),
        0x3EEB15: ("call", "0x3e1740"),
        0x3EEB1A: ("mov", "esi, dword ptr [r12 + 0x2c]"),
        0x3EEB22: ("call", "0x111680"),
        0x3EEB2E: ("mov", "eax, dword ptr [rbx + r15 + 0x68]"),
        0x3EEB7C: ("call", "0x1116b0"),
        0x3E1776: ("mov", "dword ptr [r14 + 4], eax"),
        0x3E177D: ("mov", "dword ptr [r14 + 8], eax"),
        0x111690: ("mov", "dword ptr [rdi + rax*4 + 0x14], esi"),
    }
    for address, expected_instruction in expected.items():
        if actual.get(address) != expected_instruction:
            raise ValueError(f"held owner-context witness changed at {address:08x}")
    types = native_type_index(image.blob)
    schemas = {}
    for schema in (0x80800734, 0x80800576, 0x80802761, 0x808028B6, 0x8080230C):
        descriptor, table, fields = native_fields_for_schema(image.blob, schema, types)
        schemas[f"{schema:08x}"] = dict(type=types[schema], descriptor=descriptor,
            field_table=table, fields=fields)
    if types[0x80802761]["size"] != 4 or types[0x8080230C]["guid"] != "805bb277":
        raise ValueError("recovered leaf action or runtime native shape changed")
    return dict(held_entity="817ec390", component="817ec39c", definition_root=root,
        runtime_root=runtime, pattern="817ec3be", action_schema="80802761",
        incident_identifier="316c179f", native_incident=717, reflected_bindings=bindings,
        context=dict(constructor="003e1740", input_target_append="00111680",
            component_context_offset=0x24, component_entity_offset=0x2C,
            actor_offsets=[4, 8], pattern_executor="001116b0"),
        clear_entity_components=[f"{tag:08x}" for tag in clear_components],
        clear_component=dict(tag="817ec39d", root=clear_root, action_offset=clear_action,
            action_schema="808028a6", raw_kind=26, target_payload_count=0,
            limit="An empty target-payload list supplies no attributed damage or impact action."),
        native_schemas=schemas, source_hashes=tags.sources,
        function_hashes={function["start"]: function["sha256"] for function in functions.values()},
        witnesses=[dict(rva=f"{at:08x}", operation=value[0], operands=value[1])
                   for at, value in sorted(expected.items())],
        publisher_contract="progress_logs/ps4-port/roi-raid-named-incident-source-v2.json.gz",
        limits=["The reflected callback binds the component owner context; it does not expose the selected original charge allocation.",
                "The owning-entity bitmap guard is not an independent full-generation check.",
                "The generic callback invocation order and once-per-possession lifetime remain unqualified; no pickup permission is added.",
                "Native717's player-only payload, held effects and this pattern do not prove release, target impact or charge consumption."])


def throw_initiate_candidate(image):
    name = b"biped_throw_initiate\0"
    if image.read(0x1698A65, len(name)) != name:
        raise ValueError("native named throw-initiate event changed")
    registrations = {
        0x196EEF8: 0x28A6618,
        0x196EF00: 0x28A6630,
        0x196EF90: 0xBB8BA0,
        0x1935978: 0x1933268,
        0x1933268: 0x19331B0,
        0x19331C0: 0x37D250,
    }
    for slot, target in registrations.items():
        if image.relative.get(slot) != target:
            raise ValueError(f"native throw-candidate registration changed at {slot:08x}")
    functions = {address: image.function(address)
                 for address in (0xBB8D90, 0xBB8BA0, 0x37D250)}
    actual = {int(row["rva"], 16): (row["operation"], row["operands"])
              for function in functions.values() for row in function["instructions"]}
    expected = {
        0xBB8F32: ("lea", "rsi, [rip + 0xadfb2c]"),
        0xBB8F8C: ("mov", "qword ptr [rip + 0x1ced695], rsi"),
        0xBB8BC7: ("mov", "edi, dword ptr [r14]"),
        0xBB8BCA: ("call", "0x6ed9f0"),
        0xBB8D26: ("mov", "byte ptr [rsp], 0xd"),
        0xBB8D2F: ("mov", "eax, dword ptr [r14 + 4]"),
        0xBB8D33: ("mov", "dword ptr [rsp + 0x38], eax"),
        0xBB8D5B: ("call", "0x36e2d0"),
        0x37D29A: ("lea", "rdi, [rbx + 0x20]"),
        0x37D29E: ("call", "0x71f60"),
        0x37D2AB: ("cmp", "eax, -1"),
        0x37D2AE: ("je", "0x37e587"),
    }
    for address, value in expected.items():
        if actual.get(address) != value:
            raise ValueError(f"native throw-candidate witness changed at {address:08x}")
    return dict(name="biped_throw_initiate", string_rva="01698a65",
        initializer="00bb8d90", event_consumer="00bb8ba0",
        first_word="Consumed by the existing native6ed9f0 player resolver.",
        second_word="Copied unchanged into local command+38; meaning not assigned.",
        local_command=13, command_dispatch="0036e2d0",
        handler_table_slot="01935978", handler_object="01933268",
        handler_vtable="019331b0", apply_callback="0037d250",
        command_reference_guard="Callback resolves command+20 with71f60 and rejects absent refs.",
        function_hashes={function["start"]: function["sha256"]
                         for function in functions.values()},
        witnesses=[dict(rva=f"{address:08x}", operation=value[0], operands=value[1])
                   for address, value in sorted(expected.items())],
        limits="Named simulation event and local-command correlation only. No SIVA-specific R2 producer, selected charge, projectile, target or impact/consumption permission is established.")


def release_configuration(image, blob):
    if len(blob) != 3328:
        raise ValueError("common charge component extent changed")
    root = 24 + struct.unpack_from("<q", blob, 24)[0]
    if root != 1464 or struct.unpack_from("<I", blob, root - 4)[0] != 0x80802580:
        raise ValueError("common charge definition changed")
    references = [struct.unpack_from("<I", blob, root + offset)[0]
                  for offset in (0x490, 0x4A0, 0x4B0)]
    if references != [0x817EC390, 0x817EC391, 0xFFFFFFFF]:
        raise ValueError("common charge carry/clear-state source references changed")
    if tuple(blob[root + 0x464:root + 0x466]) != (253, 1):
        raise ValueError("common charge lifetime flags changed")
    if struct.unpack_from("<Qq", blob, root + 0x538) != (0, 0):
        raise ValueError("common charge gained alternate configurations")
    functions = {address: image.function(address)
                 for address in (0x6615D0, 0x32EA00, 0x32E4F0)}
    actual = {int(row["rva"], 16): (row["operation"], row["operands"])
              for function in functions.values() for row in function["instructions"]}
    expected = {
        0x66195B: ("test", "r15b, r15b"),
        0x66195E: ("jne", "0x661bb3"),
        0x6619F1: ("lea", "rbx, [rdx + rax + 0x460]"),
        0x6619F9: ("lea", "rsi, [rdx + rax + 0x4b0]"),
        0x661A01: ("lea", "rdi, [rdx + rax + 0x4a0]"),
        0x661A09: ("mov", "r12d, dword ptr [r14 + 0x2c]"),
        0x661A0D: ("mov", "r13d, dword ptr [rsi]"),
        0x661A10: ("mov", "esi, dword ptr [rdi]"),
        0x661A12: ("xor", "r15b, r15b"),
        0x661A15: ("test", "byte ptr [rbx + 5], 1"),
        0x661A19: ("jne", "0x661a68"),
        0x661A6D: ("mov", "edi, r12d"),
        0x661A70: ("mov", "edx, r12d"),
        0x661A73: ("call", "0x32ea00"),
        0x661A7E: ("and", "r15b, al"),
        0x661B9F: ("test", "r15b, r15b"),
        0x661BA9: ("je", "0x661bb3"),
        0x661BAB: ("mov", "edi, r12d"),
        0x661BAE: ("call", "0x32e340"),
        0x32EA12: ("mov", "r14d, edx"),
        0x32EA15: ("mov", "r15d, edi"),
        0x32EA79: ("call", "0x308ca0"),
        0x32EA89: ("call", "0x100fd30"),
        0x32EA8E: ("mov", "dword ptr [rax + 0x40], r15d"),
        0x32EA92: ("mov", "dword ptr [rax + 0x44], r14d"),
        0x32EA99: ("call", "0x32e4f0"),
        0x32E525: ("mov", "esi, dword ptr [rbx + 0x40]"),
        0x32E5C0: ("mov", "edi, dword ptr [rbp - 0xfc]"),
        0x32E5C6: ("mov", "rsi, rbx"),
        0x32E5C9: ("call", "0x30ae30"),
    }
    for address, value in expected.items():
        if actual.get(address) != value:
            raise ValueError(f"native carrier-clear lifetime witness changed at {address:08x}")
    return dict(component="817ec384", source_sha256=hashlib.sha256(blob).hexdigest(),
        definition_root=root, variant_count=0, default_flags=[253, 1],
        source_refs=[dict(offset=offset, entity=f"{tag:08x}")
                     for offset, tag in zip((0x490, 0x4A0, 0x4B0), references)],
        false_state_application=dict(source="817ec391", call="00661a73",
            arguments="32ea00(original entity, source817ec391, original entity)",
            context_entity_offsets=[0x40, 0x44], delegate="0032e4f0",
            existing_entity_application="0030ae30"),
        retirement="Default flag+5 bit0 is set: R15B remains zero and661ba9 skips32e340 on the original entity. The carrier-clear setter does not itself consume that allocation.",
        ordering="The817ec391 application step occurs before the old/new carrier event at661c73.",
        limits="FALSE state is not independently identified as R2. The missing817ec391 dependency, original entity attachment parent, physical throw behavior and later impact/retirement remain separate. This is not the canonical F4 new-entity32e080/32dbf0 path.",
        function_hashes={function["start"]: function["sha256"]
                         for function in functions.values()},
        witnesses=[dict(rva=f"{address:08x}", operation=value[0], operands=value[1])
                   for address, value in sorted(expected.items())])


def mutated_instruction(image, address, replacement, validator=ownership_order):
    original = image.function

    def changed_function(start):
        function = copy.deepcopy(original(start))
        for row in function["instructions"]:
            if int(row["rva"], 16) == address:
                row["operands"] = replacement
        return function

    image.function = changed_function
    try:
        validator(image)
    except ValueError as error:
        return dict(rejected=True, reason=str(error))
    finally:
        image.function = original
    raise ValueError(f"source mutation accepted at {address:08x}")


def write(path, value):
    data = (json.dumps(value, indent=2) + "\n").encode()
    path.write_bytes(gzip.compress(data, mtime=0) if path.suffix == ".gz" else data)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--observation", type=Path)
    parser.add_argument("--carry-component", type=Path,
                        help="actual extracted817ec384/80800861 component")
    parser.add_argument("--charge-tags", type=Path, action="append",
                        help="Extracted held/recovered dependency directories; repeat to merge.")
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--validation", type=Path)
    args = parser.parse_args()
    image = Image(args.native_image)
    result = dict(version=2, build=56578, image_sha256=image.sha256,
        ownership=ownership_order(image),
        throw_candidate=throw_initiate_candidate(image),
        limits=["The local ownership event alone does not establish a C12 publisher or pickup authorization.",
                "No selected allocation, throw projectile, boss-target impact or consumption is inferred.",
                "No emulator access, runtime writes, shared raid policy changes or report replay."])
    if args.observation:
        result["retained_lifetimes"] = retained_lifetimes(args.observation)
    carry = args.carry_component.read_bytes() if args.carry_component else None
    if carry is not None:
        result["release_configuration"] = release_configuration(image, carry)
        result["version"] = 3
    if args.charge_tags:
        result["held_pattern_context"] = held_pattern_context(image, args.charge_tags)
        result["version"] = 4
    write(args.output, result)
    if args.validation:
        controls = []
        for label, address, replacement in (
                ("old-descriptor", 0x661C66, "rsi, rbx"),
                ("new-descriptor", 0x661C70, "rdx, rsi"),
                ("removal-new-null", 0x660756, "edx, 1"),
                ("previous-field", 0x6609F4, "esi, r15d"),
                ("new-field", 0x660A00, "esi, r13d"),
                ("full-lifetime-handle", 0x720A5, "dword ptr [rdi + 4], ecx")):
            controls.append(dict(control=label, **mutated_instruction(image, address, replacement)))
        for label, address, replacement in (
                ("throw-command-kind", 0xBB8D26, "byte ptr [rsp], 0xe"),
                ("throw-argument-copy", 0xBB8D33, "dword ptr [rsp + 0x3c], eax"),
                ("throw-missing-ref-guard", 0x37D2AE, "0x37d2b4")):
            controls.append(dict(control=label, **mutated_instruction(
                image, address, replacement, throw_initiate_candidate)))
        if carry is not None:
            for label, offset in (("middle-source-entity", 1464 + 0x4A0),
                                  ("clear-state-lifetime-flag", 1464 + 0x465),
                                  ("alternate-configuration", 1464 + 0x538)):
                changed = bytearray(carry)
                changed[offset] ^= 1
                try:
                    release_configuration(image, changed)
                except ValueError as error:
                    controls.append(dict(control=label, rejected=True, reason=str(error)))
                else:
                    raise ValueError(f"source mutation accepted: {label}")
            controls.append(dict(control="original-retirement-branch", **mutated_instruction(
                image, 0x661BA9, "0x661bab", lambda value: release_configuration(value, carry))))
        if args.charge_tags:
            for label, address, replacement in (
                    ("held-owner-bitmap-guard", 0x3EEA9F, "0x3eeaa5"),
                    ("held-context-source", 0x3EEB06, "edi, dword ptr [r12 + 0x2c]"),
                    ("held-target-source", 0x3EEB1A, "esi, dword ptr [r12 + 0x24]"),
                    ("held-pattern-call", 0x3EEB7C, "0x111680")):
                controls.append(dict(control=label, **mutated_instruction(
                    image, address, replacement,
                    lambda value: held_pattern_context(value, args.charge_tags))))
            for label, tag, offset in (
                    ("held-incident-identifier", 0x817EC3BE, 68),
                    ("held-pattern-reference", 0x817EC39C, 200 + 0x68),
                    ("clear-action-target-payload", 0x817EC39D, 1968 + 0x1C0)):
                paths = [path for directory in args.charge_tags
                         for path in directory.glob(f"{tag:08x}_*")]
                changed = bytearray(paths[0].read_bytes())
                changed[offset] ^= 1
                try:
                    held_pattern_context(image, args.charge_tags, {tag: changed})
                except ValueError as error:
                    controls.append(dict(control=label, rejected=True, reason=str(error)))
                else:
                    raise ValueError(f"held source mutation accepted: {label}")
        write(args.validation, dict(version=result["version"], controls=controls,
            source_sha256=hashlib.sha256(args.output.read_bytes()).hexdigest()))
    print("native2864 fields: carry entity, previous carrier, new carrier; no C12 permission")


if __name__ == "__main__":
    main()
