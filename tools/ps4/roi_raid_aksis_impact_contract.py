#!/usr/bin/env python3
"""Preserve native Aksis charge-contact and vent response dependencies.

These are installed source edges and bounded consumers, not a BAP impact,
allocated charge identity, throw record or consumed-item receipt.
"""

import argparse
import hashlib
from pathlib import Path
import struct

from dynamic_type import decode as dynamic_type
from orbis_ownership_contract import Image
from roi_raid_aksis_input_contract import merged_tags
from roi_raid_vosik_contract import events
from roi_strike_collectible_layout import native_fields_for_schema, native_type_index
from roi_strike_contract import pointer, rows, u32, write_json


def contact_dispatch_receiver(image, types):
    # Action18 asks its emitter for a linked subobject and invokes a method on
    # that subobject's interface. The live concrete binding is still unknown.
    schema = 0x80802788
    guid, registry, got, runtime = 0x62CD3DF5, 0x19D51F0, 0x19B3488, 0x28FEA60
    layout = types[schema]
    if (layout["guid"], layout["parent"]) != (f"{guid:08x}", "8080065b") or (
            image.relative.get(registry), image.relative.get(got), u32(image.read(registry + 8, 4), 0)
    ) != (runtime, runtime, guid):
        raise ValueError("action18 linked interface registration changed")

    witnesses = {
        0x4CB8A0: {
            0x4CB8D3: ("lea", "rax, [rip + 0x14e7bae]"),
            0x4CB8E9: ("mov", "esi, dword ptr [rax]"),
            0x4CB8F0: ("call", "0x30c5c0"),
            0x4CB8FC: ("je", "0x4cb95f"),
            0x4CB9AF: ("jmp", "0x4cba9f"),
            0x4CBA93: ("mov", "edx, dword ptr [r14]"),
            0x4CBA96: ("mov", "esi, dword ptr [r15 + 0x24]"),
            0x4CBA9A: ("call", "0x353640"),
        },
        0x30C5C0: {0x30C5DE: ("call", "0x337fe0")},
        0x353640: {
            0x353643: ("mov", "rdi, qword ptr [rdi + 8]"),
            0x353647: ("mov", "rcx, qword ptr [rax + 0x18]"),
            0x35364B: ("add", "rdi, qword ptr [rax + rcx + 0x50]"),
            0x353650: ("mov", "rax, qword ptr [rax + rcx + 0x48]"),
            0x353659: ("mov", "rcx, qword ptr [rdi]"),
            0x35365C: ("mov", "rax, qword ptr [rax + rcx - 1]"),
            0x353661: ("jmp", "rax"),
        },
    }
    functions = {}
    for start, required in witnesses.items():
        function = image.function(start)
        decoded = {int(row["rva"], 16): (row["operation"], row["operands"])
                   for row in function["instructions"]}
        if any(decoded.get(address) != instruction for address, instruction in required.items()):
            raise ValueError(f"action18 linked interface path changed at {start:08x}")
        functions[function["start"]] = dict(sha256=function["sha256"], witnesses={
            f"{address:08x}": instruction for address, instruction in required.items()})
    return dict(schema=f"{schema:08x}", guid=f"{guid:08x}", parent=layout["parent"],
                registry=f"{registry:08x}", got=f"{got:08x}", runtime=f"{runtime:08x}",
                dispatch="00353640", implementation_offset=0x48, context_adjustment_offset=0x50,
                functions=functions,
                limit="The linked interface lookup starts from the action emitter. The concrete binding "
                      "and gameplay role are unknown. The lookup does not identify a vent or Vosik victim.")


def dispenser_retirement(image, resource, component, entity):
    if entity(0x817EBBFA).count(0x817EBC30) != 1:
        raise ValueError("drop lost its original retirement event component")
    drop = resource(0x817EBBFA, 0x80800734)
    inputs = [at for at in rows(drop, 48, 0x8080054E, 88) if (
        u32(drop, at + 8), u32(drop, at + 16), u32(drop, at + 48),
        u32(drop, at + 56), u32(drop, at + 80)) == (0x817EBC30, 15624, 0x817EC383, 3256, 1)]
    timer_links = [at for at in rows(drop, 48, 0x8080054E, 88) if (
        u32(drop, at + 8), u32(drop, at + 16), u32(drop, at + 48),
        u32(drop, at + 56)) == (0x817EC383, 3488, 0x817EC38B, 376)]
    if len(inputs) != 1 or len(timer_links) != 1:
        raise ValueError("retirement graph lost its original timer input")
    countdown, timer_root = component(0x817EC38B, 0x80802C02)
    if (pointer(countdown, 376), u32(countdown, 384), u32(countdown, 392),
            struct.unpack_from("<f", countdown, timer_root + 0x64)[0]) != (timer_root, 0x8165E3D2, 0xB29F969F, 20):
        raise ValueError("timer definition or progress property changed")
    adapter = resource(0x8165E3D2, 0x8080058A)
    if [(u32(adapter, at), u32(adapter, at + 4))
            for at in rows(adapter, 16, 0x808005C0, 24)] != [(0x80802A8A, 5)]:
        raise ValueError("timer progress adapter changed")
    if image.relative.get(0x19A4B18) != 0x3F0450:
        raise ValueError("timer progress method changed")

    event, root = component(0x817EBC30, 0x80800610)
    graph = events(event, root)
    triggers = graph["triggers"]
    if (0, 12) not in [(child["namespace"], child["index"]) for child in triggers[0]["children"]]:
        raise ValueError("original charge retirement trigger is unreachable")
    ranges = [struct.unpack_from("<ffI", event, triggers[i]["offset"] + 64) for i in (12, 13)]
    maximum = float.fromhex("0x1.fffffep+127")
    for index, child in ((12, dict(namespace=0, index=13)), (13, dict(namespace=0, index=14)),
                         (14, dict(namespace=2, index=13))):
        if child not in triggers[index]["children"]:
            raise ValueError("original retirement graph edge changed")
    action = graph["one_shots"][13]
    flags = list(event[action["offset"] + 29:action["offset"] + 32])
    if (ranges != [(1, maximum, 1), (-maximum, 0, 3)] or flags != [0, 1, 0] or
            (action["schema"], action["dispatch_kind"]) != ("80802b6b", 35) or
            any(abs(delay - 0.2) > 1e-7 for delay in action["delay_seconds"])):
        raise ValueError("original timer retirement operands changed")
    expected = {
        0x3F04A9: ("vmovss", "xmm0, dword ptr [r8 + rsi + 0x64]"),
        0x3F04BE: ("call", "0x10b410"),
        0x3F04CF: ("vdivss", "xmm1, xmm1, dword ptr [rbp - 0x14]"),
        0x3F04D9: ("vsubss", "xmm0, xmm0, xmm1"),
        0x516083: ("lea", "rax, [rip + 0x1fc6]"),
        0x51608F: ("mov", "edi, 0x23"),
        0x516097: ("call", "0x2fb9c0"),
        0x518070: ("mov", "ebx, dword ptr [r14 + 0x2c]"),
        0x5180AB: ("cmp", "byte ptr [r15 + 0x1e], 0"),
        0x5180C8: ("mov", "edi, ebx"),
        0x5180CA: ("call", "0x32e340"),
    }
    spans = {}
    for start in (0x3F0450, 0x515F50, 0x518050):
        function = image.function(start)
        spans[function["start"]] = dict(sha256=function["sha256"], instructions=[row for row in function["instructions"]
            if int(row["rva"], 16) in expected])
    actual = {int(row["rva"], 16): (row["operation"], row["operands"])
              for span in spans.values() for row in span["instructions"]}
    if actual != expected:
        raise ValueError("timer getter or owning-object retirement path changed")
    return dict(entity="817ebbfa", event_component="817ebc30", timer_component="817ec38b", timer_adapter="8165e3d2",
                graph_inputs=inputs, timer_links=timer_links, ranges=ranges, original_action=action,
                retirement_flags=flags, native_functions=spans,
                limit="An original dispenser charge can retire after its local clock reaches the checked threshold. "
                      "The second range's gameplay meaning and any impact or network receipt remain unqualified.")


def export(image_path, directories, dispatch_receiver=False, charge_retirement=False):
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
            raise ValueError("source component definition changed")
        return blob, root

    def entity(tag):
        blob = resource(tag, 0x80800734)
        return [u32(blob, at) for at in rows(blob, 32, 0x80800715, 12)]

    metadata = dynamic_type(resource(0x80AAC4E7, 0x80800000))
    named = {row["name"]: row["ordinal_or_offset"] for row in metadata["members"]}
    if (named["base_vitality"], named["damage_sections"],
            named["kill_incident_dead_object_data"]) != (448, 456, 1252):
        raise ValueError("source native damage metadata changed")
    vents = []
    for ordinal, template in enumerate(range(0x8179E401, 0x8179E40E, 2)):
        candidates = []
        for tag in entity(template):
            blob = tags.get(tag)
            if blob is None or tags.paths[tag][1] != 0x80800861:
                continue
            root = pointer(blob, 24)
            if root is not None and u32(blob, root - 4) == 0x80AAC4E7:
                candidates.append(tag)
        if len(candidates) != 1:
            raise ValueError("vent has no unique source damage component")
        damage_tag = candidates[0]
        blob, root = component(damage_tag, 0x80AAC4E7)
        vitality = struct.unpack_from("<f", blob, root + 448)[0]
        if vitality != 15600 or blob[root + 1252] != 0:
            raise ValueError("vent vitality/dead-object incident data changed")
        sections = []
        for section in rows(blob, root + 456, 0x808029BC, 208):
            rules = []
            for at in rows(blob, section + 192, 0x80802B6A, 84):
                rules.append(dict(offset=at, raw=blob[at:at + 84].hex(),
                    included_types=u32(blob, at), skip_gates=list(blob[at + 72:at + 76]),
                    scale=struct.unpack_from("<f", blob, at + 80)[0]))
            responses = []
            for response in rows(blob, section + 96, 0x808029B6, 184):
                actions = []
                for wrapper in rows(blob, response + 160, 0x8080270F, 8):
                    action = pointer(blob, wrapper)
                    if action is None:
                        raise ValueError("vent response action is absent")
                    actions.append(dict(offset=action, schema=f"{u32(blob, action - 4):08x}",
                                        entity=f"{u32(blob, action + 8):08x}"))
                responses.append(dict(offset=response, name_hash=f"{u32(blob, response):08x}",
                    threshold=struct.unpack_from("<f", blob, response + 8)[0],
                    crossing=blob[response + 12], actions=actions))
            sections.append(dict(offset=section, name_hash=f"{u32(blob, section + 24):08x}",
                kind=u32(blob, section + 160),
                default_scale=struct.unpack_from("<f", blob, section + 188)[0],
                rules=rules, responses=responses))
        accepted = [section for section in sections if section["name_hash"] == "e1c5a72c"]
        if len(accepted) != 1 or accepted[0]["kind"] != 0 or accepted[0]["default_scale"] != 0:
            raise ValueError("vent source section changed")
        rules = accepted[0]["rules"]
        if len(rules) != 1 or (rules[0]["included_types"], rules[0]["skip_gates"],
                              rules[0]["scale"]) != (16, [0, 1, 1, 1], 1.0):
            raise ValueError("vent no longer has the qualified type4-only rule")
        terminal = [row for row in accepted[0]["responses"] if row["threshold"] == 0]
        if len(terminal) != 1 or terminal[0]["crossing"] != 1 or [
                row["schema"] for row in terminal[0]["actions"]] != ["80802461", "80802291"]:
            raise ValueError("vent zero-vitality source response changed")
        vents.append(dict(ordinal=ordinal, template=f"{template:08x}", damage=f"{damage_tag:08x}",
                          root=root, vitality=vitality, dead_object_data=0, sections=sections))

    if entity(0x817EC392) != [0x80AADB7D, 0x817EC3A0, 0x817EC3A1, 0x817EC3A2]:
        raise ValueError("charge contact-created entity components changed")
    event, root = component(0x817EC3A1, 0x80800610)
    definition, table, fields = native_fields_for_schema(image.blob, 0x80800610, types)
    if (fields[28]["kind"], fields[28]["offset"]) != (3, 312):
        raise ValueError("native event action array field changed")
    actions = [pointer(event, at) for at in rows(event, root + 304, 0x80800629, 8)]
    if len(actions) != 1 or actions[0] is None:
        raise ValueError("contact-created entity action count changed")
    action = actions[0]
    if u32(event, action - 4) != 0x80802045 or event[action + 28] != 18:
        raise ValueError("contact-created entity action type changed")
    functions = {}
    for start, expected in (
            (0x4CB7F0, ((0x4CB874, "mov", "edi, 0x12"),
                       (0x4CB879, "call", "0x2fb9c0"))),
            (0x4CB8A0, ((0x4CBA96, "mov", "esi, dword ptr [r15 + 0x24]"),
                       (0x4CBA9A, "call", "0x353640"))),
            (0x4CBAD0, ((0x4CBB31, "call", "0x353640"),))):
        function = image.function(start)
        by_rva = {int(row["rva"], 16): row for row in function["instructions"]}
        for address, operation, operands in expected:
            row = by_rva.get(address)
            if row is None or (row["operation"], row["operands"]) != (operation, operands):
                raise ValueError(f"native action18 consumer changed at {address:08x}")
        functions[f"{start:08x}"] = function
    result = dict(version=1, native_image_sha256=image.sha256, sources=sources, vents=vents,
        contact_created_entity=dict(entity="817ec392", event_component="817ec3a1", root=root,
            definition=definition, field_table=table, fields=fields, action_offset=action,
            action_schema="80802045", kind=18, raw_dispatch_selector=u32(event, action + 36)),
        functions=functions,
        limits=("Seven installed vents accept only raw damage-type4 in the qualifying section. "
                "The charge contact-created entity has action18 and its native registration "
                "and indirect353640 dispatch are retained numerically. This does not identify "
                "that dispatch's receiver, join it to a hit or BAP report, prove a vent death "
                "from disappearance, or establish charge owner/allocation/throw/consumption."))
    if dispatch_receiver or charge_retirement:
        result["version"] = 2
        result["contact_dispatch_receiver"] = contact_dispatch_receiver(image, types)
        result["limits"] = ("The seven vents' qualifying section accepts damage type4. "
                            "The contact dispatch selects a linked interface on the emitter. "
                            "Its live concrete binding, projectile cause, victim and consumption remain unqualified.")
    if charge_retirement:
        result["version"] = 3
        result["dispenser_retirement"] = dispenser_retirement(image, resource, component, entity)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--native-image", required=True, type=Path)
    parser.add_argument("--tags", required=True, action="append", type=Path)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--dispatch-receiver", action="store_true",
                        help="resolve the registered linked interface used by action18")
    parser.add_argument("--dispenser-retirement", action="store_true",
                        help="join the original Nest dispenser charge timer to its retirement action")
    args = parser.parse_args()
    write_json(args.output, export(args.native_image, args.tags, args.dispatch_receiver, args.dispenser_retirement))


if __name__ == "__main__":
    main()
