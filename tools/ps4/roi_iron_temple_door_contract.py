#!/usr/bin/env python3
"""Join Temple F22 doors to world instances and bound their native initialization.

Read-only offline exporter for build56578 and private installed extracts. Numeric
motion defaults, interaction eligibility and physical passage are separate facts.
No account grants, source patches, native controls or guest memory are used.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from device_controllers import export as device_export
from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_raid_foundry_contract import endpoint
from roi_raid_vosik_contract import expressions
from roi_strike_collectible_layout import native_fields_for_schema, native_type_index
from roi_strike_contract import placement, pointer, read_json, rows, u32


DEVICES = (
    (58, "d_tomb_door_l", 0x818133E4, "95332c7e10895b62", 0x81823BB3),
    (59, "d_tomb_door_r", 0x818133E5, "4895be47836147a4", 0x81823BB2),
    (60, "d_iron_tower_gate", 0x818133E6, "fe3f558555494174", 0x81813F04),
)
NATIVE_SPANS = {
    0x5D0E00: ((0x5D0E20, 0x5D0EB9), (0x5D0EFF, 0x5D0F48)),
    0x5D1180: ((0x5D1473, 0x5D14CD), (0x5D1712, 0x5D1734)),
    0x5D7560: ((0x5D77A7, 0x5D77C6), (0x5D7826, 0x5D7855)),
    0x5D7D20: ((0x5D7D20, 0x5D7D68),),
    0x5D2920: ((0x5D2920, 0x5D29F0),),
    0x5D1960: ((0x5D198A, 0x5D19A6),),
    0x5D2E00: ((0x5D2E00, 0x5D2E10),),
    0x5D3EB0: ((0x5D3EE2, 0x5D3F0F),),
    0x5D1CC0: ((0x5D1CE1, 0x5D1D19), (0x5D1D75, 0x5D1D83),
               (0x5D1E05, 0x5D1E18), (0x5D1E74, 0x5D1E82)),
    0x5D0FE0: ((0x5D10E2, 0x5D110B),),
    0x5D08B0: ((0x5D0940, 0x5D0977), (0x5D09E2, 0x5D0A0E)),
    0x491050: ((0x491050, 0x49108B),),
    0x491010: ((0x491010, 0x49103C),),
    0x5D0A90: ((0x5D0AD3, 0x5D0AE4),),
    0x5E0D80: ((0x5E0EAA, 0x5E0EDD),),
    0x5E0F10: ((0x5E0F81, 0x5E0FA0), (0x5E0FBB, 0x5E1010),
               (0x5E1139, 0x5E117A), (0x5E11F0, 0x5E1201)),
}
NATIVE_CHECKS = (
    (0x5D0F13, "mov", "dword ptr [rbx + 0x2b8], 0"),
    (0x5D0F1D, "mov", "dword ptr [rbx + 0x2c4], 0"),
    (0x5D0F27, "mov", "qword ptr [rbx + 0x740], 0xffffffffffffffff"),
    (0x5D1481, "call", "0x5d7d20"),
    (0x5D14AB, "call", "0x5d2920"),
    (0x5D297D, "vmovss", "dword ptr [r12 + 0x2c4], xmm0"),
    (0x5D2991, "vmovss", "dword ptr [r12 + 0x2b8], xmm0"),
    (0x5D199A, "inc", "dword ptr [rbx + 0x744]"),
    (0x5D19A0, "inc", "dword ptr [rbx + 0x740]"),
    (0x5D2E00, "vmovss", "xmm0, dword ptr [rdi + 0x2b8]"),
    (0x5D3F08, "mov", "dword ptr [rbx + 0x740], r14d"),
    (0x5D784D, "mov", "dword ptr [r14 + 0x4c], 0"),
    (0x5D7D62, "vmovss", "xmm0, dword ptr [rcx + 0x4c]"),
    (0x5D1720, "lea", "rsi, [rcx + rax + 0x338]"),
    (0x5D172F, "call", "0x5d1cc0"),
    (0x5D1CE1, "vmovss", "xmm0, dword ptr [r14 + 0xe0]"),
    (0x5D1CEA, "vmovss", "xmm1, dword ptr [rbx + 0x20]"),
    (0x5D1D75, "cmp", "byte ptr [r14 + 0x148], 0"),
    (0x5D1E74, "cmp", "byte ptr [r14 + 0x148], 0"),
    (0x5D10E2, "mov", "eax, dword ptr [r8 + rdi + 0x490]"),
    (0x5D1106, "call", "0x5d08b0"),
    (0x5D0955, "call", "0x491050"),
    (0x5D0969, "call", "0x491010"),
    (0x5D09E2, "movsx", "eax, word ptr [rdi + 0x128]"),
    (0x5D09E9, "dec", "eax"),
    (0x5D0AD3, "vcvtsi2ss", "xmm3, xmm0, dword ptr [rdi + 4]"),
    (0x5D0AE0, "vmulss", "xmm3, xmm0, xmm3"),
    (0x491078, "cmp", "ecx, dword ptr [rsi]"),
    (0x49101F, "movsx", "rcx, word ptr [rcx + rax + 0x28]"),
    (0x491037, "mov", "eax, dword ptr [rax + rcx*4 + 0x10]"),
    (0x5E0EB3, "call", "0x5e0f10"),
    (0x5E0F81, "cmp", "qword ptr [rsi + 0x10], 0"),
    (0x5E0FBB, "mov", "r12, qword ptr [rdx + rcx + 0xa0]"),
    (0x5E0FFE, "cmp", "r15d, ecx"),
    (0x5E1007, "mov", "ecx, dword ptr [r9 + r11*8 + 4]"),
    (0x5E100C, "mov", "dword ptr [r14 + r8*4], ecx"),
    (0x5E1172, "cmp", "ebx, ecx"),
)


def require(condition, message):
    if not condition:
        raise ValueError(message)


def fnv1(value):
    result = 0x811C9DC5
    for octet in value.encode("ascii"):
        result = ((result * 0x1000193) & 0xFFFFFFFF) ^ octet
    return result


def scoped_source(source):
    names = {(row["key"], row["variant"], row["index"]): row["name"]
             for obj in source["objects"] for row in obj["slots"]}
    controllers = []
    for descriptor in source["descriptors"]:
        key = descriptor["key"], descriptor["variant"], descriptor["index"]
        if descriptor["key"] != "2d745a7a" or descriptor["variant"] not in (4, 22):
            continue
        value = dict(descriptor, name=names[key])
        controllers.append(value)
    require([(row["index"], row["name"]) for row in controllers if row["variant"] == 22] ==
            [(slot, name) for slot, name, *_ in DEVICES], "Temple F22 inventory changed")
    return dict(controllers=controllers)


def native(image):
    types = native_type_index(image.blob)
    require((types[0x808025E3]["guid"], types[0x808028EF]["guid"]) ==
            ("a12c4a68", "7e06a5b5"), "Temple physical-device class changed")
    for slot, target in ((0x19D7AB0, 0x28F5A20), (0x19B2AC0, 0x28F5A20),
                         (0x19A3278, 0x5D0E00), (0x19A32C0, 0x5D1180),
                         (0x19D64B0, 0x28E60C0), (0x19B1BD8, 0x28E60C0),
                         (0x1999BE0, 0x5E0D80)):
        require(image.relative.get(slot) == target, "physical-device registration changed")
    complete = {address: image.function(address) for address in NATIVE_SPANS}
    instructions = {int(row["rva"], 16): (row["operation"], row["operands"])
                    for function in complete.values() for row in function["instructions"]}
    for address, operation, operands in NATIVE_CHECKS:
        require(instructions.get(address) == (operation, operands),
                f"physical-device consumer changed at {address:08x}")
    functions = {}
    for address, spans in NATIVE_SPANS.items():
        function = complete[address]
        functions[f"{address:08x}"] = {
            key: function[key] for key in ("start", "end", "sha256")}
        functions[f"{address:08x}"]["instructions"] = [row for row in function["instructions"]
            if any(low <= int(row["rva"], 16) < high for low, high in spans)]
    layouts = {}
    for schema in (0x808025E3, 0x808028EF):
        descriptor, table, fields = native_fields_for_schema(image.blob, schema, types)
        layouts[f"{schema:08x}"] = dict(type=types[schema], descriptor=descriptor,
                                      field_table=table, fields=fields)
    return dict(functions=functions, layouts=layouts, constructor_position=0,
                constructor_target=0, constructor_applied_revision=-1,
                new_device_group_position=0,
                cold_enable="A bound group may restore its retained position; a newly allocated group defaults to 0.",
                channel0=dict(current_offset="2b8", target_offset="2c4", revision_offset="740",
                              immediate_revision_offset="744", initialized_offset="74",
                              group_index_offset="70", motion_wrapper_offset="74c"))


def authored_motion(resource, devices):
    """Retain the actual clip graph without interpreting its unknown packed codec."""
    result = []
    expected = {58: (0x81823CD6, 0x81823D99, 0x81823E24),
                59: (0x81823CCF, 0x81823D96, 0x81823E23)}
    selector = resource(0x818282E3, 0x80800861)
    selector_root = pointer(selector, 24)
    slots = {}
    for at in rows(selector, selector_root + 160, 0x80802423, 24):
        choices = [u32(selector, row) for row in rows(selector, at + 8, 0x80800070, 4)]
        slots[u32(selector, at + 4)] = dict(offset=at, unnamed_00=u32(selector, at),
            choices=[f"{value:08x}" for value in choices])
    require(set(slots) == {0x9375C65E, 0x1A6871B1}, "paired-door named selector slots changed")
    for device in devices:
        if device["slot"] not in expected:
            continue
        component, bundle_tag, clip_tag = expected[device["slot"]]
        require(device["component_tags"][5] == f"{component:08x}" and
                device["component_tags"][8] == "818282e3", "door motion/selector component order changed")
        data = resource(component, 0x80800861)
        root = pointer(data, 24)
        require(u32(data, root - 4) == 0x808020BB and u32(data, root + 144) == bundle_tag,
                "door animation bundle reference changed")
        bundle = resource(bundle_tag, 0x80802C0E)
        references = [u32(bundle, at) for at in rows(bundle, 8, 0x8080408D, 4)]
        motions = list(rows(bundle, 104, 0x80800577, 32))
        require(len(motions) == 1, "door named motion count changed")
        motion = motions[0]
        clip_index = struct.unpack_from("<h", bundle, motion + 24)[0]
        require(u32(bundle, motion + 16) == fnv1("open") and clip_index == 0 and
                references == [clip_tag], "door named motion resolves a different clip")
        clip = resource(clip_tag, 0x808005A1)
        static, animated = pointer(clip, 16), pointer(clip, 24)
        require(u32(clip, 0x110) == fnv1("open") and
                struct.unpack_from("<h", clip, 0x128)[0] == 3 and
                (u32(clip, static - 4), u32(clip, animated - 4)) == (0x808004A9, 0x80800432),
                "door clip header/frame count/codec changed")
        words = list(rows(clip, animated + 16, 0x80800006, 4))
        require(len(words) == 9, "door packed motion storage changed")
        packed = b"".join(clip[at:at + 4] for at in words)
        target = device["target"]
        table = resource(int(target["tag"], 16))
        arguments = target["arguments"]
        require(len(arguments) == 1 and arguments[0]["schema"] == "80802b15" and
                arguments[0]["component_index"] == 8, "paired-door selector override changed")
        initial = arguments[0]["offset"]
        selections = {u32(table, at): u32(table, at + 4)
                      for at in rows(table, initial + 16, 0x80802A4E, 8)}
        require(selections == {0x1A6871B1: 0xF3051E56, 0x9375C65E: 0xB6062B56} and
                u32(table, initial + 32) == 0x811C9DC5,
                "paired-door authored named choices changed")
        require(all(f"{value:08x}" in slots[key]["choices"] for key, value in selections.items()),
                "paired-door initializer choice is outside the source slot")
        result.append(dict(slot=device["slot"], component_tag=f"{component:08x}",
            definition="808020bb", definition_root=root, bundle_field=144,
            bundle_tag=f"{bundle_tag:08x}", bundle_schema="80802c0e", motion_row=motion,
            motion_name="open", motion_hash=f"{fnv1('open'):08x}", clip_index=clip_index,
            authored_duration=struct.unpack_from("<f", bundle, motion + 20)[0],
            clip_tag=f"{clip_tag:08x}", clip_schema="808005a1", frames=3, last_frame=2,
            static_codec=dict(schema="808004a9", offset=static),
            animated_codec=dict(schema="80800432", offset=animated),
            packed_motion_storage=dict(words=9, sha256=hashlib.sha256(packed).hexdigest()),
            placement_initializer=dict(schema="80802b15", offset=initial,
                component_index=8, component_tag="818282e3", selector_hash="811c9dc5",
                selections=[dict(slot_hash=f"{key:08x}", choice_hash=f"{value:08x}")
                            for key, value in sorted(selections.items())]),
            endpoint_transform=None))
    require(len(result) == 2 and result[0]["packed_motion_storage"] == result[1]["packed_motion_storage"],
            "paired doors no longer share the same packed motion data")
    return dict(doors=result, named_selector_slots={f"{key:08x}": value for key, value in slots.items()},
                native_sampling="005d08b0 resolves the named row through00491050/00491010 and stores frame count minus one;005d0a90 multiplies normalized position by that last-frame index.",
                source_endpoint_boundary="The motion wrapper timeline maps normalized1 to final frame2. The packed codec and final bone/world transforms remain undecoded; open/closed endpoint direction is unqualified.",
                initializer_boundary="Both component8 named choices are present in their source slots and are accepted by005e0f10. This initializer does not supply channel0 motion, a device group or a door eligibility rule.")


def installed(source, tags, targets, mutations=None):
    mutations = mutations or {}

    def resource(tag, schema=None):
        blob = tags.get(tag, schema)
        require(blob is not None, f"missing Temple door source {tag:08x}")
        return mutations.get(tag, blob)

    devices = []
    for slot, name, config, identity, template in DEVICES:
        matches = [row for row in targets["controllers"] if row["index"] == slot]
        require(len(matches) == 1, "Temple device controller is ambiguous")
        row = matches[0]
        blob = resource(config, 0x80800861)
        root = pointer(blob, 24)
        require((u32(blob, root - 4), struct.unpack_from("<Q", blob, root + 104)[0]) ==
                (0x8080297B, int(identity, 16)), "Temple door target identity changed")
        require(row["name"] == name and len(row["target_placements"]) == 1,
                "Temple door has no unique full-identity target")
        target = row["target_placements"][0]
        table = resource(int(target["tag"], 16))
        at = target["offset"]
        require((u32(table, at), struct.unpack_from("<Q", table, at + 128)[0]) ==
                (template, int(identity, 16)), "Temple placed door identity/template changed")
        entity = resource(template, 0x80800734)
        components = [u32(entity, at) for at in rows(entity, 32, 0x80800715, 12)]
        device = dict(slot=slot, name=name, config_tag=f"{config:08x}",
                      placement_identity=identity, target=target,
                      component_tags=[f"{tag:08x}" for tag in components])
        if slot in (58, 59):
            require(len(components) == 9 and components[3] == 0x81823CD4,
                    "Temple paired-door physical component changed")
            schemas = []
            for component in components:
                data = resource(component, 0x80800861)
                schemas.append(f"{u32(data, pointer(data, 24) - 4):08x}")
            require("8080298a" not in schemas and "80802b43" not in schemas,
                    "Temple paired door acquired an ordinary interaction component")
            device.update(component_definitions=schemas, physical_component_ordinal=3,
                          wall_line_y_plus_0_7x=target["position"][1] + 0.7 * target["position"][0])
        devices.append(device)

    physical = resource(0x81823CD4, 0x80800861)
    root = pointer(physical, 24)
    initial = pointer(physical, 8)
    require((root, u32(physical, root - 4), u32(physical, pointer(physical, 16) - 4)) ==
            (2120, 0x808025E3, 0x808028EF), "Temple physical source roots changed")
    require((initial, u32(physical, initial - 4), pointer(physical, initial + 16)) ==
            (104, 0x808028FA, None), "Temple physical group initializer changed")
    require((struct.unpack_from("<f", physical, root + 0x418)[0], physical[root + 0x480],
             u32(physical, root + 0x484), u32(physical, root + 0x488),
             u32(physical, root + 0x48C), u32(physical, root + 0x490)) ==
            (0.5, 0, 0x811C9DC5, fnv1("position_on"), fnv1("position_off"), fnv1("open")),
            "Temple authored channel-0 motion/threshold selection changed")

    f4 = resource(0x81813528, 0x80800861)
    f4root = pointer(f4, 24)
    require((f4root, u32(f4, f4root - 4), f4[f4root + 0xA4]) ==
            (1048, 0x808007DD, 1), "Temple F4:20 feedback gate changed")
    placed = [placement(f4, at) for at in rows(f4, f4root + 0x68, 0x80800406, 144)]
    require(len(placed) == 1 and placed[0]["template"] == "81813489",
            "Temple ordinary door interaction placement changed")
    interaction = resource(0x81813560, 0x80800861)
    interaction_root = pointer(interaction, 24)
    require((interaction_root, u32(interaction, interaction_root - 4),
             u32(interaction, pointer(interaction, 16) - 4)) ==
            (920, 0x8080298A, 0x808028DB), "Temple door interaction class changed")
    criteria = list(rows(interaction, interaction_root + 0x140, 0x808003AE, 16))
    flags = [u32(interaction, interaction_root + at) for at in (0x150, 0x158)]
    require((criteria, flags, interaction[interaction_root + 0x2D8],
             u32(interaction, interaction_root + 0x2DC)) ==
            ([], [0x811C9DC5, 0x811C9DC5], 0, 0x811C9DC5),
            "Temple door intrinsic use eligibility/message changed")
    expression = resource(0x81813F35, 0x80800861)
    external = expressions(expression, pointer(expression, 24))
    require([row["name_hash"] for row in external["channels"]] == ["29b60592", "270bacaf"] and
            all(not row["bytecode"] and not row["constants"] for row in external["channels"]),
            "Temple door writable external inputs changed")
    entity = resource(0x81813489, 0x80800734)
    bindings = [dict(offset=at, input=endpoint(entity, at), output=endpoint(entity, at + 40))
                for at in rows(entity, 48, 0x8080054E, 88)
                if endpoint(entity, at + 40)["resource"] != "ffffffff"]
    return dict(devices=devices, authored_motion=authored_motion(resource, devices),
                paired_motion=dict(source_tag="81823cd4", root=root, runtime_view=144,
                    initial_view=initial, initial_schema="808028fa", initial_group_string=None,
                    motion_name="open",
                    motion_hash=f"{fnv1('open'):08x}", threshold=0.5,
                    threshold_selection_enabled=False, selector_group="811c9dc5",
                    above="position_on", below_or_equal="position_off",
                    endpoint_polarity="Unqualified: the motion name and normalized position do not establish physical open/closed endpoints."),
                separate_f4_interaction=dict(registry="2d745a7a", slot=20, tag="81813528",
                    feedback_enabled=True, placements=placed, interaction_tag="81813560",
                    availability_flags=[f"{flag:08x}" for flag in flags], intrinsic_criteria=0,
                    activation_mode=0, named_use_identifier="811c9dc5", external_inputs=external,
                    bindings=bindings,
                    eligibility="No named ownership flag is present in these intrinsic fields. External writable input values, higher-level account checks and their producers remain unresolved."))


def export(source_path, directories, image_path, wire_path):
    source = scoped_source(read_json(source_path))
    tags = merged_tags(directories)
    for controller in source["controllers"]:
        if controller["variant"] == 4:
            blob = tags.get(int(controller["config_tag"], 16), 0x80800861)
            root = pointer(blob, 24)
            controller["placements"] = [placement(blob, at)
                for at in rows(blob, root + 0x68, 0x80800406, 144)]
    targets = device_export(source, directories, image_path, wire_path, (0x818220FE,), True)
    image = Image(image_path)
    result = dict(version=1, build=56578, source_contract_sha256=hashlib.sha256(source_path.read_bytes()).hexdigest(),
                  device_target_contract=targets, native_initialization=native(image))
    result.update(installed(source, tags, targets))
    result["source_hashes"] = tags.sources
    result["boundaries"] = [
        "The exact two tomb-door world instances coincide with the native blocked line; static compound rays omitted these dynamic instances.",
        "Constructor and newly allocated device-group motion position are 0. Retained group state and incoming authority can change that value.",
        "The separately placed F4:20 interaction is far from the paired tomb doors; no source binding to those doors is established.",
        "No completed-Lighting condition, automatic proximity opener, local accepted-use pattern action, server policy, purchase/account eligibility or endpoint polarity is established here.",
        "A local motion name is not authorization. Source audit neither changes nor bypasses ownership flags, entitlement checks or account state.",
    ]
    return result, source, tags, image


def reference_scan(directories):
    """Bound an exact-reference negative to a fingerprinted retained corpus."""
    tags = merged_tags(directories)
    needles = {
        "left_world_identity": struct.pack("<Q", 0x95332C7E10895B62),
        "right_world_identity": struct.pack("<Q", 0x4895BE47836147A4),
        "left_F22_reference": struct.pack("<II", 0x2D745A7A, (58 << 16) | 22),
        "right_F22_reference": struct.pack("<II", 0x2D745A7A, (59 << 16) | 22),
    }
    matches = {name: [] for name in needles}
    corpus = hashlib.sha256()
    total = 0
    for tag, (path, schema) in sorted(tags.paths.items()):
        data = path.read_bytes()
        digest = hashlib.sha256(data).hexdigest()
        total += len(data)
        corpus.update(f"{tag:08x}:{schema:08x}:{len(data)}:{digest}\n".encode("ascii"))
        for name, needle in needles.items():
            after = 0
            while (at := data.find(needle, after)) >= 0:
                matches[name].append(dict(tag=f"{tag:08x}", offset=at, sha256=digest))
                after = at + 1
    expected = {
        "left_world_identity": [("818133e4", 776), ("81823ba1", 1184)],
        "right_world_identity": [("818133e5", 776), ("81823ba1", 1040)],
        "left_F22_reference": [("818133e4", 736)],
        "right_F22_reference": [("818133e5", 736)],
    }
    require(all([(row["tag"], row["offset"]) for row in matches[name]] == positions
                for name, positions in expected.items()), "retained exact door references changed")
    return dict(tags=len(tags.paths), bytes=total, corpus_sha256=corpus.hexdigest(), matches=matches,
                boundary="Only these exact identities and packed F22 references were searched. No direct opener reference occurs in this retained corpus. Indirect names and absent original authoritative scripts remain unresolved.")


def validate(result, source, tags, image):
    controls = []
    for tag, offset, value, label in (
        (0x818133E4, 672 + 104, 0, "wrong-full-door-identity"),
        (0x81823BA1, 912, 0x81823BB3, "wrong-right-door-template"),
        (0x81823CD4, 2120 + 0x490, fnv1("closed"), "wrong-authored-motion"),
        (0x81823CD4, 2120 + 0x480, 1, "enabled-threshold-selection"),
        (0x81813528, 1048 + 0xA4, 0, "disabled-F4-feedback"),
        (0x81813560, 920 + 0x150, 0xCCED544A, "added-character-availability-flag"),
        (0x81813560, 920 + 0x2DC, 0xBC3294BF, "wrong-native-use-identifier"),
        (0x81823CCF, 952 + 144, 0x81823D99, "wrong-right-animation-bundle"),
        (0x81823D96, 0x1A0, fnv1("closed"), "wrong-named-motion-row"),
        (0x81823E23, 0x128, 2, "wrong-motion-frame-count"),
        (0x81823BA1, 0x504, 0x811C9DC5, "wrong-placement-selector-choice"),
    ):
        altered = bytearray(tags.get(tag))
        struct.pack_into("<I", altered, offset, value)
        try:
            installed(source, tags, result["device_target_contract"], {tag: altered})
        except ValueError:
            controls.append(label)
        else:
            raise ValueError(f"mutation accepted: {label}")
    class ChangedImage:
        blob, relative = image.blob, image.relative

        def function(self, address):
            value = image.function(address)
            value["instructions"] = [dict(row, operands="dword ptr [rbx + 0x2b8], 1")
                if row["rva"] == "005d0f13" else row for row in value["instructions"]]
            return value

    try:
        native(ChangedImage())
    except ValueError:
        controls.append("changed-constructor-default")
    else:
        raise ValueError("mutation accepted: changed-constructor-default")
    return controls


def native_baseline(path, result):
    """Normalize an operator's independent read-only receipt, without a live read."""
    receipt = read_json(path)
    require(receipt["policy"].startswith("O_RDONLY;") and
            receipt["source_method_fingerprints_verified"] == 5,
            "native receipt lacks the qualified read-only guards")
    devices = receipt["devices"]
    require(len(devices) == 2, "native receipt is not the paired-door baseline")
    expected = {row["slot"]: row for row in result["devices"] if row["slot"] in (58, 59)}
    normalized = []
    for device in devices:
        source = expected.get(device["controller"])
        require(source is not None and
                (device["instance"], device["definition"], device["definition_view"],
                 device["schema"], device["runtime_schema"]) ==
                (source["placement_identity"], "81823cd4", 2120, "808025e3", "808028ef"),
                "native baseline differs from the exact source door binding")
        require(tuple(device["position"]) == tuple(source["target"]["position"]),
                "native baseline source placement differs")
        normalized.append({key: device[key] for key in (
            "controller", "instance", "definition", "definition_view", "schema", "runtime_schema",
            "position", "channel0_current", "channel0_target", "applied_revision",
            "immediate_revision", "group_index", "initialized")})
    require({row["controller"] for row in normalized} == {58, 59},
            "native baseline omits a distinct door")
    return dict(receipt_sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                at_unix=receipt["at_unix"], origin="Access-owned independent native read-only observer",
                source_method_fingerprints_verified=5, scene=receipt["scene"], devices=normalized,
                boundary="This receipt records numeric current state. Access separately observed a physical wall while both devices were at 0. Endpoint 1, passage and activation eligibility remain unqualified.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for argument in ("source", "image", "wire-descriptors", "output"):
        parser.add_argument("--" + argument, type=Path, required=True)
    parser.add_argument("--tags", type=Path, action="append", required=True)
    parser.add_argument("--native-baseline", type=Path,
                        help="optional independent read-only receipt; performs no live access")
    parser.add_argument("--reference-tags", type=Path, action="append",
                        help="optional retained directories for the bounded exact-reference scan")
    parser.add_argument("--validate", action="store_true")
    args = parser.parse_args()
    result, source, tags, image = export(args.source, args.tags, args.image, args.wire_descriptors)
    if args.validate:
        result["rejected_mutations"] = validate(result, source, tags, image)
    if args.native_baseline is not None:
        result["independent_native_baseline"] = native_baseline(args.native_baseline, result)
    if args.reference_tags:
        result["retained_exact_reference_scan"] = reference_scan(args.reference_tags)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest())))


if __name__ == "__main__":
    main()
