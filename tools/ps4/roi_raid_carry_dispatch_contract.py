#!/usr/bin/env python3
"""Retain the native local carry-command receiver, without granting C12 credit."""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_raid_carry_incident_contract import native_pickup, reject
from roi_strike_collectible_layout import native_type_index
from roi_strike_contract import pointer, read_json, u32, write_json


INVENTORY_SHA256 = "acb0a6fc34202faee90f48d997b4d265e8142ee976a61b920678e6bc96e0cb21"


def guardian_control(blob, inventory):
    if hashlib.sha256(inventory).hexdigest() != INVENTORY_SHA256:
        raise ValueError("unqualified owned Guardian component inventory")
    rows = json.loads(inventory)
    selected = [row for row in rows if row["definition"] == "0x80a7466f"]
    if len(rows) != 98 or len(selected) != 1 or (
            selected[0]["schema"], selected[0]["view"]) != ("0x80802708", "0xce8"):
        raise ValueError("owned Guardian control source binding changed")
    runtime, definition = pointer(blob, 16), pointer(blob, 24)
    if (runtime, definition, u32(blob, runtime - 4), u32(blob, definition - 4)) != (
            0x80, 0xCE8, 0x80802663, 0x80802708):
        raise ValueError("Guardian control component roots changed")
    if (u32(blob, 0xFA8), tuple(struct.unpack_from("<6I", blob, 0xFB0))) != (
            0x808006BF, (1, 0x808026CA, 0x80A7466F, 0, 0x5E8, 0)):
        raise ValueError("Guardian declared control interface view changed")
    return dict(definition="80a7466f", schema="80802708", definition_view=definition,
                runtime="80802663", runtime_view=runtime,
                declared_interface="808026ca", interface_view=0x5E8,
                inventory_rows=len(rows), inventory_sha256=INVENTORY_SHA256,
                qualification="Original owner-qualified Memory.owned_components capture; private addresses and handles are not exported.")


def dispatch(image):
    types = native_type_index(image.blob)
    expected = {
        0x808026CA: ("80a0d934", "8080065b", 48),
        0x808028D2: ("160d2871", "80802177", 12),
        0x80802864: ("fc154781", "80800965", 24),
    }
    for schema, identity in expected.items():
        row = types[schema]
        if (row["guid"], row["parent"], row["size"]) != identity:
            raise ValueError("native carry interface/record/event type changed")
    pointers = {
        0x19B2228: 0x28EC000, 0x19D7EB0: 0x28EC000,
        0x19B28E8: 0x28F1020, 0x19CDA50: 0x28F1020,
        0x199DB68: 0x36E2D0,
        0x1935A40: 0x19351F8, 0x19351F8: 0x1935150,
        0x1935160: 0x103EC10, 0x1935158: 0x399F80,
        0x19B1FE8: 0x28EAD00, 0x19E3DD0: 0x28EAD00,
    }
    for slot, target in pointers.items():
        if image.relative.get(slot) != target:
            raise ValueError(f"native carry dispatch relocation changed at {slot:08x}")
    if image.read(0x15E42A0, 8) != struct.pack("<II", 0x2071F825, 0x60002) or (
            image.read(0x199DB78, 8) != struct.pack("<II", 0x2071F825, 2)):
        raise ValueError("native control interface method identity changed")
    if struct.unpack("<h", image.read(0x15BEF00 + 0x26 * 2, 2))[0] != 12:
        raise ValueError("native local carry-command size changed")
    functions = {f"{at:08x}": image.function(at) for at in (
        0x3B5D30, 0x353610, 0x36E2D0, 0x3B8B20, 0x3B6360,
        0x103EC10, 0x399F80, 0x660780)}
    required = {
        0x3B6363: ("lea", "rcx, [rip + 0x157f5a6]"),
        0x3B636A: ("mov", "rax, qword ptr [rcx + rax*8]"),
        0x36E31C: ("movsx", "edx, byte ptr [r14]"),
        0x36E334: ("jmp", "0x3b8b20"),
        0x103EC27: ("mov", "r12, qword ptr [rax + 8]"),
        0x103EC2E: ("call", "0x3b5000"),
        0x103EC3E: ("call", "r12"),
        0x399FAD: ("and", "eax, dword ptr [r14 + 4]"),
        0x39A0D3: ("call", "0x6ed9f0"),
        0x39A0EC: ("call", "0xbd6c90"),
        0x39A297: ("call", "0xbd6a50"),
        0x660991: ("lea", "rax, [rip + 0x1351650]"),
        0x6609C5: ("call", "0x327f40"),
        0x6609EB: ("call", "0x72050"),
        0x6609F7: ("call", "0x72050"),
        0x660A03: ("call", "0x72050"),
    }
    actual = {int(row["rva"], 16): (row["operation"], row["operands"])
              for function in functions.values() for row in function["instructions"]}
    if any(actual.get(at) != value for at, value in required.items()):
        raise ValueError("native carry receiver instructions changed")
    return dict(types={f"{schema:08x}": types[schema] for schema in expected},
                relocations={f"{slot:08x}": f"{target:08x}" for slot, target in pointers.items()},
                method=dict(identifier="2071f825", abstract_table="015e4290",
                            concrete_slot="0199db68", target="0036e2d0"),
                local_command=dict(kind=0x26, size=12, handler_table="01935910",
                    slot="01935a40", object="019351f8", vtable="01935150",
                    apply_wrapper="0103ec10", receiver="00399f80",
                    object_field_offset=4, mode_field_offset=8),
                ownership_event=dict(schema="80802864", producer="00660780",
                    recipients="carry entity and the two carrier participants",
                    payload="three native EntityRefs: carry and two carrier participants",
                    ordering_limit="Previous/current participant ordering still needs an independent native field-semantic join."),
                functions=functions)


def feedback_operands(image, registry):
    """Preserve a correlation without interpreting the incident-rule grammar."""
    node = pointer(registry, 0x5A20 + 8)
    if (u32(registry, 0x5A20), node, u32(registry, node - 4),
            u32(registry, node), u32(registry, node + 16),
            u32(registry, node + 20), u32(registry, node + 36),
            u32(registry, node + 40)) != (
                0x316C179F, 0x3D3DC, 0x808008C3, 2,
                0x808003C2, 0xB60EBD27, 0x808005A2, 0xEED18F7F):
        raise ValueError("native717 rule operands changed")
    for slot, target in ((0x1935B68, 0x1932CA8), (0x1932CA8, 0x1932C00),
                         (0x1932C10, 0x377500)):
        if image.relative.get(slot) != target:
            raise ValueError("native local4b control handler changed")
    functions = {f"{at:08x}": image.function(at) for at in (
        0x24E000, 0x377500, 0x3A8790, 0x3A8A80, 0x3AA940)}
    expected = {
        0x24E147: ("mov", "dword ptr [rax], 0xb60ebd27"),
        0x37760A: ("call", "0x3a8790"),
        0x3A8888: ("call", "0x3a8a80"),
        0x3A8FEE: ("call", "0x3aa940"),
        0x3AA9DF: ("inc", "dword ptr [r12 + 0x144]"),
        0x3AAAD5: ("lea", "rax, [rip + 0x22a71c4]"),
        0x3AAAF5: ("call", "0x24bc80"),
    }
    actual = {int(row["rva"], 16): (row["operation"], row["operands"])
              for function in functions.values() for row in function["instructions"]}
    if any(actual.get(at) != value for at, value in expected.items()):
        raise ValueError("native player-event operand path changed")
    return dict(incident=717, rule_pointer=node, root_schema="808008c3", root_value=2,
                source_operand=dict(schema="808003c2", identifier="b60ebd27"),
                adjacent_operand=dict(schema="808005a2", identifier="eed18f7f"),
                matching_native_global="02651ca0", initializer="0024e147",
                local_control_kind=0x4B, local_control_receiver="00377500",
                player_event_sender="003aa940", generic_dispatch="0024bc80",
                functions=functions,
                established="The incident rule and this distinct rate-limited native player-event path share the exact b60ebd27 operand.",
                limits="The003c2/005a2 rule interpreter and the feedback's gameplay meaning remain unqualified. This is not a proven public717 publisher or an accepted pickup/ownership witness.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--guardian-inventory", type=Path, required=True)
    parser.add_argument("--carry-contract", type=Path, required=True)
    parser.add_argument("--feedback-operands", action="store_true",
                        help="also retain the unqualified717 rule/native operand path; extract81656598")
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--validation", type=Path)
    args = parser.parse_args()
    image, tags = Image(args.native_image), merged_tags(args.tags)
    original = read_json(args.carry_contract)
    if original["image_sha256"] != image.sha256 or original["native_pickup"] != native_pickup(image):
        raise ValueError("independent intrinsic carry source no longer matches")
    blob = tags.get(0x80A7466F, 0x80800861)
    if blob is None:
        raise ValueError("extract owned Guardian control component80a7466f")
    inventory = args.guardian_inventory.read_bytes()
    result = dict(version=1, build=56578, image_sha256=image.sha256,
                  intrinsic_contract_sha256=hashlib.sha256(args.carry_contract.read_bytes()).hexdigest(),
                  guardian=guardian_control(blob, inventory), dispatch=dispatch(image), sources=tags.sources,
                  established="Native local0x26 queue reaches actual receiver399f80; the native ownership-change event producer is independently identified.",
                  missing=["Receiver399f80/ownership-event2864 through the native717 C12 publisher.",
                           "Held-weapon/R2 producer through1920/843 and target-specific impact.",
                           "Player-only incident payload does not identify the selected ground allocation."],
                  limits="No new allowlist entry, ownership assignment, charge consumption, phase credit, checkpoint or reward.")
    registry = None
    if args.feedback_operands:
        registry = tags.get(0x81656598, 0x80800659)
        if registry is None:
            raise ValueError("extract native incident registry81656598")
        result["unqualified_feedback_operands"] = feedback_operands(image, registry)
        result["version"] = 2
        result["sources"] = tags.sources
    write_json(args.output, result)
    if args.validation:
        controls = []
        changed = bytearray(blob)
        struct.pack_into("<I", changed, 0xFB4, 0x808026CB)
        controls.append(reject("guardian-interface", lambda: guardian_control(changed, inventory)))
        for label, slot in (("concrete-control-method", 0x199DB68),
                            ("local26-table-object", 0x1935A40),
                            ("local26-actual-receiver", 0x1935158),
                            ("ownership-event-class", 0x19B1FE8)):
            old = image.relative[slot]
            try:
                image.relative[slot] = old + 1
                controls.append(reject(label, lambda: dispatch(image)))
            finally:
                image.relative[slot] = old
        if registry is not None:
            for label, at in (("feedback-rule-operand", 0x3D3F0),
                              ("feedback-adjacent-operand", 0x3D404)):
                changed = bytearray(registry)
                struct.pack_into("<I", changed, at, u32(changed, at) ^ 1)
                controls.append(reject(label, lambda value=changed: feedback_operands(image, value)))
            old = image.relative[0x1932C10]
            try:
                image.relative[0x1932C10] = old + 1
                controls.append(reject("feedback-control-handler", lambda: feedback_operands(image, registry)))
            finally:
                image.relative[0x1932C10] = old
        write_json(args.validation, dict(version=1, build=56578, controls=controls,
            contract_sha256=hashlib.sha256(args.output.read_bytes()).hexdigest()))
    print("native local0x26 receiver399f80; ownership event2864; C12 publisher remains separate")


if __name__ == "__main__":
    main()
