#!/usr/bin/env python3
"""Export Foundry's full-position event and native SIVA-charge constructor path.

This preserves authored activation/ordering, not an observed drop, owner or hit.
"""

import argparse
import hashlib
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_raid_foundry_contract import endpoint
from roi_raid_vosik_contract import events, expressions
from roi_strike_contract import pointer, read_json, rows, u32, write_json


STATION = 0x817E83B1
EVENTS = 0x817E8405
EXPRESSIONS = 0x817E83FB


def export(args, mutations=None):
    image = Image(args.image)
    tags = merged_tags(args.tags)
    mutations = mutations or {}

    def resource(tag, schema):
        blob = tags.get(tag, schema)
        if blob is None:
            raise ValueError(f"missing Foundry dispenser source {tag:08x}")
        return mutations.get(tag, blob)

    def component(tag, schema):
        blob = resource(tag, 0x80800861)
        root = pointer(blob, 24)
        if root is None or u32(blob, root - 4) != schema:
            raise ValueError("Foundry dispenser component class changed")
        return blob, root

    entity = resource(STATION, 0x80800734)
    components = [u32(entity, at) for at in rows(entity, 32, 0x80800715, 12)]
    if not {EVENTS, EXPRESSIONS, 0x817E83FD}.issubset(components):
        raise ValueError("actual station lost its event/expression/device components")
    bindings = [dict(input=endpoint(entity, at), output=endpoint(entity, at + 40),
                     output_index=u32(entity, at + 80))
                for at in rows(entity, 48, 0x8080054E, 88)]
    input_bindings = [row for row in bindings if row["input"]["resource"] == f"{EVENTS:08x}"
                      and row["input"]["view_offset"] == 21744]
    if len(input_bindings) != 1 or (
            input_bindings[0]["input"]["schema"], input_bindings[0]["output"]["resource"],
            input_bindings[0]["output"]["schema"], input_bindings[0]["output_index"]) != (
                "80800927", f"{EXPRESSIONS:08x}", "808005ab", 5):
        raise ValueError("station event input lost its exact expression-channel binding")
    expression_blob, expression_root = component(EXPRESSIONS, 0x808008F6)
    expression = expressions(expression_blob, expression_root)
    if expression["channels"][5]["name_hash"] != "6d408b83" or not any(
            row["channel"] == 5 and row["name_hash"] == "6d408b83"
            for row in expression["native_input_names"]):
        raise ValueError("station expression no longer names native device_position")

    blob, root = component(EVENTS, 0x80800610)
    graph = events(blob, root)
    selected = {index: dict(graph["triggers"][index]) for index in (6, 10, 11, 12, 13, 14)}
    trigger = selected[6]
    at = trigger["offset"]
    lower, upper = struct.unpack_from("<2f", blob, at + 64)
    if (trigger["schema"], trigger["dispatch_kind"], lower, upper, u32(blob, at + 72)) != (
            "80800757", 6, 1.0, struct.unpack("<f", bytes.fromhex("ffff7f7f"))[0], 0):
        raise ValueError("station full-position range or input changed")
    trigger.update(range=[lower, upper], input_index=0, inclusive=True)
    for parent, namespace, child in ((6, 0, 10), (10, 0, 11), (11, 0, 12), (11, 2, 12)):
        if dict(namespace=namespace, index=child) not in selected[parent]["children"]:
            raise ValueError("station full-position spawn edge changed")
    if [row["index"] for row in selected[11]["children"]] != [12, 12, 13, 14] or (
            [row["namespace"] for row in selected[11]["children"]] != [0, 2, 2, 2]):
        raise ValueError("station spawn ordering changed")
    for index in (10, 11):
        if (selected[index]["schema"], selected[index]["dispatch_kind"]) != ("808007b0", 0):
            raise ValueError("station sequential trigger class changed")
    repeat = blob[selected[11]["offset"] + 29]
    if repeat != 8 or blob[selected[11]["offset"] + 30] != 0:
        raise ValueError("station finite completion-repeat configuration changed")
    selected[11]["completion_repeat_limit"] = repeat
    wait = graph["sustained"][10]
    if (wait["dispatch_kind"], wait["duration_seconds"]) != (2, (3.0, 3.0)):
        raise ValueError("station authored pre-spawn wait changed")
    spawn = dict(graph["one_shots"][12])
    if (spawn["schema"], spawn["dispatch_kind"], spawn["unnamed_operand_20"]) != (
            "808003bb", 10, "817ebbfa") or blob[spawn["offset"] + 29] != 2 or (
                struct.unpack_from("<q", blob, spawn["offset"] + 48)[0] != 0):
        raise ValueError("station actual carry creation branch changed")
    spawn.update(source_mode=2, alternate_placement_pointer=0)

    common = read_json(args.common_charge_source)
    if (common["spawned_entity"], common["carry_component"], common["carried_child"],
            common["released_child"]) != ("817ebbfa", "817ec384", "817ec390", "ffffffff"):
        raise ValueError("independent common native carry contract changed")
    if {row["identifier"] for row in common["carried_effects"]} != {"4d0ea064", "244e6500"}:
        raise ValueError("independent common charge attachment contract changed")

    expected = {
        0x2FABE8: ("movsxd", "rax, dword ptr [r15 + 0x48]"),
        0x2FAC54: ("vucomiss", "xmm0, dword ptr [r15 + 0x40]"),
        0x2FAC5A: ("jae", "0x2fac6b"),
        0x2FAC71: ("vucomiss", "xmm1, xmm0"),
        0x2FAC75: ("setae", "al"),
        0x2FAC88: ("mov", "byte ptr [r14 + 0x14], 1"),
        0x2FACDD: ("call", "0x2f8cd0"),
        0x2FACF5: ("mov", "byte ptr [r14 + 0x14], 0"),
        0x2F9372: ("mov", "eax, dword ptr [rcx + rax*4 + 0x10]"),
        0x2F93A8: ("call", "0x2f9e90"),
        0x2F93B8: ("mov", "dword ptr [r13 + 0x14], eax"),
        0x2F93BE: ("je", "0x2f9360"),
        0x2FABAD: ("call", "0x2f9e90"),
        0x2FABBE: ("je", "0x2fab65"),
        0x2F971C: ("mov", "al, byte ptr [rbx + 0x1d]"),
        0x2F9743: ("inc", "cl"),
        0x2F974B: ("cmp", "cl, al"),
        0x2F974D: ("jb", "0x2f9755"),
        0x2F9768: ("jmp", "0x2f8cd0"),
    }
    functions, actual = {}, {}
    for address in expected:
        function = image.function(address)
        functions[function["start"]] = {k: v for k, v in function.items() if k != "instructions"}
        actual.update({int(row["rva"], 16): (row["operation"], row["operands"])
                       for row in function["instructions"]})
    if any(actual.get(address) != instruction for address, instruction in expected.items()):
        raise ValueError("native range, sequential dispatch or repeat consumer changed")
    tables = {"start": (0x2F9558, 0x2F9330), "update": (0x2FAD1C, 0x2FAB3D)}
    decoded_tables = {}
    for name, (address, target) in tables.items():
        entries = [address + value for value in struct.unpack("<7i", image.read(address, 28))]
        if entries[0] != target:
            raise ValueError("native kind0 no longer selects the sequential branch")
        decoded_tables[name] = dict(address=f"{address:08x}",
                                    targets=[f"{value:08x}" for value in entries])
    for name, function in common["functions"].items():
        data = image.read(int(function["start"], 16), int(function["end"], 16) - int(function["start"], 16))
        if hashlib.sha256(data).hexdigest() != function["sha256"]:
            raise ValueError("independent native kind10 constructor consumer changed")
        functions[name] = function

    return dict(version=1, build=56578, executable_sha256=image.sha256,
        station=f"{STATION:08x}", event_component=f"{EVENTS:08x}",
        input_binding=input_bindings[0], native_expression_channel=expression["channels"][5],
        triggers=[selected[index] for index in selected], pre_spawn_wait=wait, spawn_event=spawn,
        common_charge_contract_sha256=hashlib.sha256(args.common_charge_source.read_bytes()).hexdigest(),
        common_charge={key: common[key] for key in ("spawned_entity", "carry_component", "carried_child",
                                                   "released_child", "carried_effects")},
        functions=functions, native_dispatch_tables=decoded_tables,
        instructions=[dict(rva=f"{address:08x}", operation=op, operands=value)
                      for address, (op, value) in sorted(expected.items())], sources=tags.sources,
        limits=["The actual event range is inclusive device_position>=1 and latches entry, not each report.",
                "Kind0 starts ordered children and resumes after child completion; source repeat limit is8.",
                "Timing uses native simulation and cancellation; no wall-clock or live eight-drop count is asserted.",
                "Source names the native input device_position; its property getter/live full-position activation is not independently observed here.",
                "Native full-station drop, player-held owner, allocation identity and impact remain unobserved.",
                "No synthetic pickup, generator increment, encounter completion or award is produced."])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--image", type=Path, required=True)
    parser.add_argument("--common-charge-source", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--validate", action="store_true")
    args = parser.parse_args()
    result = export(args)
    if args.validate:
        tags = merged_tags(args.tags)
        blob = tags.get(EVENTS, 0x80800861)
        root = pointer(blob, 24)
        graph = events(blob, root)
        first = graph["triggers"][6]["offset"]
        repeated = graph["triggers"][11]["offset"]
        spawn = graph["one_shots"][12]["offset"]
        spawn_edge = rows(blob, first + 32, 0x8080052C, 4)[1]
        controls = []
        for name, offset, fmt, value in (
                ("full-position-threshold", first + 64, "<f", 0.25),
                ("event-input", first + 72, "<I", 1),
                ("spawn-edge", spawn_edge + 2, "<H", 9),
                ("spawn-namespace", spawn_edge, "<B", 1),
                ("sequential-kind", repeated + 28, "<B", 1),
                ("completion-repeat", repeated + 29, "<B", 0),
                ("spawn-entity", spawn + 32, "<I", 0xFFFFFFFF),
                ("spawn-mode", spawn + 29, "<B", 0),
                ("alternate-placement", spawn + 48, "<q", 8)):
            changed = bytearray(blob)
            struct.pack_into(fmt, changed, offset, value)
            try:
                export(args, {EVENTS: bytes(changed)})
            except ValueError:
                controls.append(dict(name=name, rejected=True))
            else:
                raise ValueError(f"actual source mutation survived: {name}")
        result = dict(version=1, executable_sha256=result["executable_sha256"], controls=controls)
    write_json(args.output, result)


if __name__ == "__main__":
    main()
