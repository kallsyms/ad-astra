#!/usr/bin/env python3
"""Join the opening Plaguelands F63 to its unmanaged scanner placement.

Offline only: private installed extracts and the normalized build56578 image.
An optional independent native receipt is kept separate from source facts.
"""

import argparse
import hashlib
import json
import math
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_strike_collectible_layout import native_type_index
from roi_strike_contract import placement, pointer, read_json, rows, u32


IDENTITY = 0xA5D5606F60BB6679
SPANS = {
    0x3CFB50: ((0x3CFB94, 0x3CFBB8), (0x3CFC4B, 0x3CFC6B), (0x3CFCD0, 0x3CFCF5)),
    0x3CFA40: ((0x3CFA40, 0x3CFA61), (0x3CFAB0, 0x3CFACC)),
    0x3D51D0: ((0x3D5213, 0x3D525B),),
    0x3D5720: ((0x3D57B9, 0x3D57F4),),
    0x3D5820: ((0x3D5820, 0x3D5847),),
}
CHECKS = (
    (0x3CFBAB, "call", "0x337fe0"),
    (0x3CFCD9, "call", "0x3d5720"),
    (0x3CFCE5, "call", "0x72050"),
    (0x3CFCEE, "mov", "qword ptr [r14 + 0x20c], rax"),
    (0x3CFA57, "call", "0x71f60"),
    (0x3CFABC, "call", "0x3d5820"),
    (0x3D5224, "vmovss", "xmm0, dword ptr [rax + 0x24]"),
    (0x3D5229, "vmovss", "dword ptr [r14 + 0x288], xmm0"),
    (0x3D5243, "vmovss", "xmm0, dword ptr [rbx + 0x18]"),
    (0x3D5250, "jb", "0x3d525b"),
    (0x3D5252, "vmovss", "dword ptr [r14 + 0x288], xmm0"),
    (0x3D57BC, "cmp", "eax, dword ptr [rbx + 0x28c]"),
    (0x3D57C4, "mov", "dword ptr [rbx + 0x294], 0"),
    (0x3D57EF, "call", "0x3d4040"),
    (0x3D5820, "mov", "al, byte ptr [rdi + 0x291]"),
    (0x3D5828, "vmovss", "xmm0, dword ptr [rdi + 0x294]"),
    (0x3D5830, "vdivss", "xmm0, xmm0, dword ptr [rdi + 0x288]"),
    (0x3D583D, "mov", "eax, dword ptr [rdi + 0x28c]"),
)


def require(condition, message):
    if not condition:
        raise ValueError(message)


def native(image):
    index = native_type_index(image.blob)
    for slot, target in ((0x19D53F0, 0x28FE100), (0x19B3430, 0x28FE100),
                         (0x19A7A50, 0x3CF900), (0x19A7A68, 0x3CFA40),
                         (0x19A7A80, 0x3CFB50), (0x19B33E0, 0x28FDE20)):
        require(image.relative.get(slot) == target, "native F63 registration changed")
    require(index[0x808030DE]["guid"] == "64359378" and
            index[0x80803139]["guid"] == "8cdd522b" and
            index[0x8080311A]["guid"] == "7edc8740", "native scanner class identity changed")
    complete = {address: image.function(address) for address in SPANS}
    instructions = {int(row["rva"], 16): (row["operation"], row["operands"])
                    for function in complete.values() for row in function["instructions"]}
    for address, operation, operands in CHECKS:
        require(instructions.get(address) == (operation, operands),
                f"native scanner consumer changed at {address:08x}")
    functions = {}
    for address, spans in SPANS.items():
        function = complete[address]
        functions[f"{address:08x}"] = {key: function[key] for key in ("start", "end", "sha256")}
        functions[f"{address:08x}"]["instructions"] = [row for row in function["instructions"]
            if any(low <= int(row["rva"], 16) < high for low, high in spans)]
    return dict(image_sha256=image.sha256, functions=functions,
        schemas={f"{schema:08x}": index[schema]
                 for schema in (0x808030DE, 0x808031F0, 0x80803139, 0x8080318F, 0x808031CB, 0x8080311A)},
        logical_physical_reference="20c",
        physical_offsets=dict(duration="288", restart_revision="28c", scanning="291", progress="294"),
        semantics="Sense field0 is Scanning, field1 is progress/duration, field2 is the acknowledged restart revision. Enabled belongs to authority808030cc.")


def installed(source, tags, mutations=None):
    mutations = mutations or {}
    sources = {}

    def resource(tag, schema):
        data = tags.get(tag, schema)
        require(data is not None, f"missing source {tag:08x}")
        sources[f"{tag:08x}"] = dict(schema=f"{schema:08x}", bytes=len(data),
                                    sha256=hashlib.sha256(data).hexdigest())
        return mutations.get(tag, data)

    scenes = [row for row in source["scenario"]["scenes"]
              if (row["map_bubble"], row["state_index"]) == (14, 0)]
    require(len(scenes) == 1 and "817a990d" in scenes[0]["object_groups"][2],
            "opening Rocketyard resource-group binding changed")
    descriptor = [row for row in source["descriptors"]
                  if (row["key"], row["variant"], row["index"]) == ("cb140fae", 63, 0)]
    require(len(descriptor) == 1 and descriptor[0]["config_tag"] == "817a9918",
            "opening F63 source binding changed")
    logical = resource(0x817A9918, 0x80800861)
    root = pointer(logical, 24)
    require((root, u32(logical, root - 4), u32(logical, pointer(logical, 16) - 4),
             struct.unpack_from("<Q", logical, root + 104)[0]) ==
            (648, 0x808031F0, 0x808030DE, IDENTITY), "F63 target identity/class changed")

    group = resource(0x817A990D, 0x8080076E)
    declarations = [at for at in rows(group, 48, 0x808005E9, 40)
                    if u32(group, at + 16) == 0x817A991F]
    require(declarations == [464] and struct.unpack_from("<iI", group, 464) == (-1, 0x811C9DC5),
            "unmanaged scanner placement declaration changed")
    table = resource(0x817A991F, 0x808009A2)
    placed = list(rows(table, 8, 0x80800406, 144))
    require(placed == [48] and struct.unpack_from("<Q", table, 48 + 128)[0] == IDENTITY,
            "unmanaged scanner full placement identity changed")
    target = placement(table, placed[0])
    require(target["template"] == "817bcd5f" and target["arguments"] == [],
            "scanner target template/overrides changed")
    entity = resource(0x817BCD5F, 0x80800734)
    components = [u32(entity, at) for at in rows(entity, 32, 0x80800715, 12)]
    require(len(components) == 10 and components[2] == 0x817BCD62,
            "physical scanner component ordinal changed")
    scanner = resource(0x817BCD62, 0x80800861)
    initial, runtime, definition = (pointer(scanner, at) for at in (8, 16, 24))
    require((initial, runtime, definition, u32(scanner, initial - 4),
             u32(scanner, runtime - 4), u32(scanner, definition - 4)) ==
            (104, 144, 824, 0x808031CB, 0x8080318F, 0x80803139),
            "physical scanner source roots/classes changed")
    override = struct.unpack_from("<f", scanner, initial + 24)[0]
    require(override == -1, "authored scanner duration no longer inherits its default")
    return dict(sources=sources, controller=dict(descriptor[0], definition_root=root,
                    placement_identity=f"{IDENTITY:016x}", authority="808030cc", sense="8080315e"),
        unmanaged_source=dict(object_tag="817a990d", registry="79d0106b", resource_group=2,
            declaration_row=464, map=-1, phase_hash="811c9dc5", table_tag="817a991f",
            placement=dict(identity=f"{IDENTITY:016x}", **target),
            components=[f"{tag:08x}" for tag in components]),
        scanner=dict(component_ordinal=2, tag="817bcd62", definition="80803139", definition_root=824,
            runtime="8080318f", runtime_view=144, initial="808031cb", initial_view=104),
        duration=dict(authored_override=override, override_offset=initial + 24,
            policy="Negative override inherits the resolved generic interaction definition+24; no numeric default duration or wall-clock time is inferred.",
            inherited_numeric_value=None),
        boundary="This unmanaged target is separate from F1 member demand. The prior 860 direct world placements omitted this declared scenario placement table.")


def observed(path, result):
    receipt = read_json(path)
    completion = receipt["native_completion"]
    require(receipt["activity"] == "the-plaguelands" and receipt["stageIndex"] == 1 and
            receipt["earnedStages"].get("scan-dead-vandal") is True and
            receipt["stats"]["kills"] == 0 and receipt["assists"] == [] and
            math.isfinite(completion["progress"]) and completion["progress"] >= 1 and
            completion["restart_revision"] == 1 and completion["sequence"] > 0,
            "independent native first-scan receipt changed")
    position = result["unmanaged_source"]["placement"]["position"]
    require(all(abs(a - b) < 0.00001 for a, b in zip(position, receipt["target_position"])),
            "native target position differs from the authored scanner")
    return dict(source="progress_logs/ps4-port/roi-plaguelands-native-first-scan.json",
        sha256=hashlib.sha256(path.read_bytes()).hexdigest(), native_completion=completion,
        target_position=receipt["target_position"], input_position=receipt["input_position"],
        persisted_stage=1, earned_scan=True, kills=0, assists=[],
        boundary="Access-owned ordinary input and original completion; source exporter performs no live access. Zero kills independently excludes a mandatory opening F1 kill prerequisite.")


def validate(source, tags, image, native_receipt=None):
    controls = []
    for tag, offset, value, label in (
        (0x817A9918, 648 + 104, 0, "wrong-F63-target-identity"),
        (0x817A990D, 464 + 16, 0xFFFFFFFF, "missing-unmanaged-table-declaration"),
        (0x817A991F, 48 + 128, 0, "wrong-unmanaged-instance"),
        (0x817A991F, 48, 0x817C311A, "live-Vandal-template-substitution"),
        (0x817BCD62, 824 - 4, 0x80803138, "wrong-physical-scanner-schema"),
        (0x817BCD62, 104 + 24, 0x40400000, "fabricated-duration-override"),
    ):
        changed = bytearray(tags.get(tag))
        struct.pack_into("<I", changed, offset, value)
        try:
            installed(source, tags, {tag: changed})
        except ValueError:
            controls.append(label)
        else:
            raise ValueError(f"mutation accepted: {label}")

    class ChangedImage:
        blob, relative = image.blob, image.relative

        def function(self, address):
            function = image.function(address)
            function["instructions"] = [dict(row, operation="vmulss")
                if row["rva"] == "003d5830" else row for row in function["instructions"]]
            return function

    try:
        native(ChangedImage())
    except ValueError:
        controls.append("wrong-progress-normalization")
    else:
        raise ValueError("mutation accepted: wrong-progress-normalization")
    if native_receipt is not None:
        altered = installed(source, tags)
        altered["unmanaged_source"]["placement"]["position"] = (379.215, -274.735, 8.994)
        try:
            observed(native_receipt, altered)
        except ValueError:
            controls.append("old-Grid-as-scanner-position")
        else:
            raise ValueError("mutation accepted: old-Grid-as-scanner-position")
    return controls


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for argument in ("source", "image", "output"):
        parser.add_argument("--" + argument, type=Path, required=True)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--native-receipt", type=Path)
    parser.add_argument("--validate", action="store_true")
    args = parser.parse_args()
    source, tags, image = read_json(args.source), merged_tags(args.tags), Image(args.image)
    result = dict(version=1, build=56578, native=native(image),
                  source_catalog_sha256=hashlib.sha256(args.source.read_bytes()).hexdigest())
    result.update(installed(source, tags))
    if args.native_receipt is not None:
        result["independent_native_observation"] = observed(args.native_receipt, result)
    if args.validate:
        result["rejected_mutations"] = validate(source, tags, image, args.native_receipt)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest())))


if __name__ == "__main__":
    main()
