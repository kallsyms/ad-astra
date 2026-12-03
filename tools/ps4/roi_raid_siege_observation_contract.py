#!/usr/bin/env python3
"""Qualify read-only Siege rig meter observations; never grant raid progress.

The output is accepted by damage_observe.py for an exact source-bound rig.
Its five meter ordinals deliberately have no turret/core gameplay labels.
"""

import argparse
import copy
from pathlib import Path
import struct

from damage_status_contract import export as damage_export, source as damage_source
from damage_status_contract import validate as damage_validate
from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_raid_foundry_contract import damage_profiles, endpoint
from roi_raid_vosik_contract import events, expressions
from roi_strike_contract import placement, pointer, rows, u32, write_json


def rig_binding(tags):
    controller = tags.get(0x8179F62E, 0x80800861)
    template = tags.get(0x8179F62F, 0x80800734)
    damage = tags.get(0x8179F6A1, 0x80800861)
    if controller is None or template is None or damage is None:
        raise ValueError("missing Siege source allocation")
    if (pointer(controller, 16), pointer(controller, 24), u32(controller, 108),
            u32(controller, 1044)) != (112, 1048, 0x8080092E, 0x808007DD):
        raise ValueError("Siege managed-object source views differ")
    if controller[1048 + 0xA4] != 1:
        raise ValueError("Siege authored feedback availability differs")
    placed = placement(controller, 1248)
    if placed["template"] != "8179f62f":
        raise ValueError("Siege controller points to another physical template")
    identity = struct.unpack_from("<Q", controller, 1248 + 128)[0]
    if identity != 0x2676DFB49358A353:
        raise ValueError("Siege full physical identity differs")
    components = [u32(template, at) for at in rows(template, 32, 0x80800715, 12)]
    if components.count(0x8179F6A1) != 1 or components.count(0x8179F69E) != 1:
        raise ValueError("Siege damage/device component ownership differs")
    if pointer(damage, 24) != 2384 or u32(damage, 2380) != 0x80AAC4E7:
        raise ValueError("Siege damage definition view differs")
    definition = damage_source(damage, "8179f6a1", 2384)
    if len(definition["meters"]) != 5:
        raise ValueError("Siege independent meter count differs")
    profiles = damage_profiles(tags, (0x8179F6A1,))["profiles"]["8179f6a1"]
    names = [section["name_hash"] for section in profiles["sections"]]
    if names != ["a630d0a2", "b7ff5c61", "b85fba88", "fb5862cd", "0581113d"]:
        raise ValueError("Siege source damage-section identities differ")
    return dict(registry="89ee93a7", family=4, index=0, config="8179f62e",
                controller_view=1048, controller_schema="808007dd",
                runtime_view=112, runtime_schema="8080092e",
                physical_identity=f"{identity:016x}", template=placed["template"],
                placement=placed, damage_component="8179f6a1", damage=definition,
                device_component="8179f69e", device_definition_view=2120,
                device_definition_schema="808025e3", damage_profile=profiles)


def local_links(image, tags):
    template = tags.get(0x8179F62F, 0x80800734)
    bindings = []
    for at in rows(template, 48, 0x8080054E, 88):
        value = dict(input=endpoint(template, at), output=endpoint(template, at + 40),
                     output_index=u32(template, at + 80))
        if any(value[key]["resource"] in ("8179f69e", "8179f6a1") for key in ("input", "output")):
            bindings.append(value)
    providers = {}
    for tag, schema, ordinal in ((0x80AB02D9, 0x808028EF, 26),
                                 (0x80AB02DB, 0x808028EF, 28),
                                 (0x80AAC4E5, 0x80802BE5, 0)):
        blob = tags.get(tag, 0x8080058A)
        if blob is None or (u32(blob, 8), u32(blob, 64), u32(blob, 68)) != (0x8080053B, schema, ordinal):
            raise ValueError("Siege local scalar provider method differs")
        providers[f"{tag:08x}"] = dict(schema=f"{schema:08x}", method=ordinal)
    if image.relative.get(0x19A30E0 + 26 * 24) != 0x5D2E00 or image.relative.get(0x19A30E0 + 28 * 24) != 0x5D2E20:
        raise ValueError("Siege local device methods differ")
    getter, setter = image.function(0x5D2E00), image.function(0x5D2E20)
    target, feedback = image.function(0x5D2920), image.function(0x403DF0)
    device_instructions = {int(row["rva"], 16): (row["operation"], row["operands"])
        for function in (getter, setter, target, feedback) for row in function["instructions"]}
    for at, expected in {
            0x5D2E00: ("vmovss", "xmm0, dword ptr [rdi + 0x2b8]"),
            0x5D2E6D: ("call", "0x5d2920"),
            0x5D2E72: ("inc", "dword ptr [rbx + 0x740]"),
            0x5D2EA5: ("jmp", "0x2d94f0"),
            0x5D297D: ("vmovss", "dword ptr [r12 + 0x2c4], xmm0"),
            0x403EB1: ("call", "0x5d2e00"),
            0x403EBF: ("mov", "eax, dword ptr [rbx + 0x740]"),
            0x403EC5: ("mov", "dword ptr [r15 + 0x214], eax"),
    }.items():
        if device_instructions.get(at) != expected:
            raise ValueError("Siege local device target/revision/feedback consumer changed")
    expression = tags.get(0x8179F699, 0x80800861)
    expression = expressions(expression, pointer(expression, 24))
    event = tags.get(0x8179F6A7, 0x80800861)
    event = events(event, pointer(event, 24))
    section_actions = [action for action in event["one_shots"] if action["schema"] == "808023ec"]
    if len(section_actions) != 2 or any(action["dispatch_kind"] != 28 or
            action["unnamed_operand_20"] != "fb5862cd" for action in section_actions):
        raise ValueError("Siege local named-section action operands differ")
    external_operands = []
    for tag in (0x8179F7F1, 0x8179F7F2, 0x8179F804, 0x8179F81D,
                0x8179F827, 0x8179F828, 0x8179F829):
        blob = tags.get(tag, 0x8080080A)
        if blob is None:
            raise ValueError("missing Siege external action operand")
        external_operands.append(dict(tag=f"{tag:08x}", resource_class="8080080a",
            children=[f"{u32(blob, at):08x}" for at in rows(blob, 56, 0x80800014, 4)]))
    return dict(bindings=bindings, scalar_providers=providers,
                device_method_table="019a30e0", device_getter=getter, device_setter=setter,
                device_target_setter=target, device_feedback=feedback,
                local_revision_path="Accepted method28 calls005d2920 (target+2c4), increments+740 and dirties the full component. F22 getter00403df0 copies current+2b8 and revision+740 into its public channel0 feedback. The damage/event condition that invokes this local setter is not yet qualified.",
                expression_component="8179f699", expression=expression,
                section_event_component="8179f6a7", named_section_actions=section_actions,
                external_action_operands=external_operands,
                external_operand_limit="These exact resources are8080080a, not80800576 message patterns. Their operands alone establish no named C12 producer.",
                limits=("These are local entity-expression/device/damage bindings and numeric action operands. "
                        "Their execution direction, damage-to-motion condition, turret/core role and public "
                        "C06/C12 producer are not established. The setter is retained as source evidence only; "
                        "the observer invokes no method and writes no memory."))


def export(image, tags, player, reference_node):
    # Reuse the independently qualified native getter/method-table proof. The
    # reference node supplies that builder's original control definition only;
    # the emitted target below is the exact Siege source, never that node.
    result = damage_export(image, player, reference_node)
    binding = rig_binding(tags)
    result["definitions"][1] = binding["damage"]
    result["managed_node_configs"] = ["8179f62e"]
    result["siege_binding"] = binding
    result["local_links"] = local_links(image, tags)
    result["source_hashes"] = tags.sources
    result["limits"] = (
        "Read-only native five-meter evidence on the exact installed rig. "
        "Meter/section ordinals have no qualified turret/core labels. "
        "No C06 per-meter publisher, damage credit, section enable, ramp target "
        "or autonomous device motion is established by this artifact.")
    return result


def validate(image, tags, player, reference_node):
    result = damage_validate(image, player, reference_node)
    original = tags.get(0x8179F62E, 0x80800861)

    class ChangedTags:
        sources = tags.sources

        def __init__(self, tag, offset, payload):
            self.tag, self.offset, self.payload = tag, offset, payload

        def get(self, tag, reference):
            value = tags.get(tag, reference)
            if tag == self.tag:
                changed = bytearray(value)
                changed[self.offset:self.offset + len(self.payload)] = self.payload
                return bytes(changed)
            return value

    meter = tags.get(0x8179F6A1, 0x80800861)
    field = 2384 + 0x2F0
    header = field + struct.unpack_from("<q", meter, field)[0]
    controls = result["source_controls"]
    for name, tag, offset, payload in (
            ("rig-template", 0x8179F62E, 1248, struct.pack("<I", 0x8179F655)),
            ("rig-full-identity", 0x8179F62E, 1248 + 128, struct.pack("<Q", 1)),
            ("controller-class", 0x8179F62E, 1044, struct.pack("<I", 0x8080092E)),
            ("feedback-availability", 0x8179F62E, 1048 + 0xA4, b"\x00"),
            ("rig-meter-index", 0x8179F6A1, header + 16, struct.pack("<i", 1)),
            ("rig-meter-flags", 0x8179F6A1, header + 16 + 12, b"\x80")):
        try:
            rig_binding(ChangedTags(tag, offset, payload))
        except ValueError:
            controls.append(dict(kind="source", field=name, rejected=True))
        else:
            raise ValueError(f"changed Siege {name} was accepted")
    if original != tags.get(0x8179F62E, 0x80800861):
        raise ValueError("source mutation modified the original input")

    class ChangedImage:
        relative = image.relative

        def __init__(self, address):
            self.address = address

        def function(self, address):
            value = copy.deepcopy(image.function(address))
            for row in value["instructions"]:
                if int(row["rva"], 16) == self.address:
                    row["operands"] += " changed"
            return value

    for address in (0x5D2E00, 0x5D297D, 0x5D2E72, 0x403EC5):
        try:
            local_links(ChangedImage(address), tags)
        except ValueError:
            controls.append(dict(kind="instruction", rva=f"{address:08x}", rejected=True))
        else:
            raise ValueError("changed local device consumer was accepted")
    result["source_mutations"] = len(controls)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--player-definition", type=Path, required=True)
    parser.add_argument("--reference-node-definition", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--validation", type=Path, required=True)
    args = parser.parse_args()
    image, tags = Image(args.native_image), merged_tags(args.tags)
    player = args.player_definition.read_bytes()
    reference_node = args.reference_node_definition.read_bytes()
    write_json(args.output, export(image, tags, player, reference_node))
    write_json(args.validation, validate(image, tags, player, reference_node))


if __name__ == "__main__":
    main()
