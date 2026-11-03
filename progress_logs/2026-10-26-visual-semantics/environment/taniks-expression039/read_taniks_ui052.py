"""Read one exact Taniks expression-to-unit-UI binding without calls or writes.

The caller supplies a fresh independently qualified player and target owner.
The live UI container is found through its exact four-entry event subscription,
not an arena scan or a supplied widget pointer. A retained output association
does not claim that a particular request instruction was observed executing.
"""

import argparse
import hashlib
import importlib.util
import json
import math
from pathlib import Path
import struct
import sys
import time


ABSENT = 0xFFFFFFFF
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
SOURCE040_SHA = "d2f28b510560c62217031e0d69052288b3a7889487a65afd41011eb746840e18"
SOURCE041_SHA = "546be66945b06ab903eb1303d34c9d7ee0b25acdcdfee00fc652f44a29827cdc"
LINKED_SHA = "a29bb3d05f59e157d5a20007ed33f59da84233bd866cb5cae290770bbc405af3"
HUD_SHA = "cb4d5c38103c4608cef87a2ed0ac5f9f9b85f93a1958dd3871e36f31a30b73f4"


def require(condition, message):
    if not condition:
        raise ValueError(message)


def checked_module(name, path, expected_sha):
    require(hashlib.sha256(path.read_bytes()).hexdigest() == expected_sha,
            f"frozen {name} helper changed")
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def pointer(address, size=4, alignment=4):
    require(address % alignment == 0 and 0x10000 <= address <= 0x80000000 - size,
            "bounded native pointer required")
    return address


def runtime_pointer(address, size):
    require(address % 4 == 0 and 0x60000000 <= address <= 0x68000000 - size,
            "runtime component pointer outside native arena")
    return address


def signed_byte(value):
    return value - 256 if value & 128 else value


def float_word(word):
    value = struct.unpack(">f", struct.pack(">I", word))[0]
    require(math.isfinite(value), "finite expression/UI value required")
    return value


def source_guard(read, source040, source041):
    excluded = {int(address, 16) for address in source041["live_verification_word_exclusions"]}
    require(read.u(0x01179D38) == 0x9FB9B3CC and read.u(0x010D09B4) == 0x3FD3A9FC,
            "exact authored interface GUID descriptors changed")
    require(excluded == {0x018C0A44, 0x018993C8}, "live registry exclusions changed")
    for row in source040["raw_native_spans"] + source041["spans"]:
        start = int(row["start"], 16)
        raw = bytes.fromhex(row["raw_hex"])
        expected = list(struct.unpack(">" + "I" * (len(raw) // 4), raw))
        for index, word in enumerate(expected):
            address = start + index * 4
            if address not in excluded:
                require(read.u(address) == word, f"native source changed at {address:08x}")


def linked_components(read, entity, owner, type_global, type_object, registry, interface_guid):
    """Reuse061's native typed-record lookup on this entity's current list."""
    require(read.u(type_global) == type_object, "exact runtime type object changed")
    type_id = read.u(type_object)
    require(type_id not in (0, ABSENT) and read.u(registry) == type_id,
            "current runtime class registration is missing or ambiguous")
    groups, stride, mask = [read.u(a) for a in
                            (0x01A21CB8, 0x01A21CBC, 0x01A21CD4)]
    require(0 < stride <= 1 << 20, "component group stride changed")
    handle = read.u(entity + 0x3C)
    visited, found = set(), []
    while handle != ABSENT:
        require(handle not in visited and len(visited) < 64,
                "component list cycle or observation bound exceeded")
        visited.add(handle)
        slot = runtime_pointer(groups + (handle & 0x1FFF) * stride, 0x18)
        group = runtime_pointer((slot - (read.u(slot + 8) & mask)) & ABSENT, 0x20)
        following = read.u(slot + 0x14)
        if not read.u(group) & 2:
            definition = (read.resource(read.u(group + 4), installed=True)
                          + read.u(group + 8))
            for record in read.interface_records(pointer(definition, 0x3C), interface_guid):
                component = runtime_pointer(read.resource(handle) + read.u(record + 4), 0x20)
                component_handle = read.u(component + 0x14)
                require(read.u(record + 0xC) == type_id
                        and component_handle not in (0, ABSENT)
                        and read.resource(component_handle) == component
                        and read.u(component + 0x1C) == owner,
                        "typed component self-handle, address or owner changed")
                found.append((component_handle, component))
        handle = following
    require(len(found) == 1, "exact linked component is missing or ambiguous")
    return found[0]


def expression_binding(read, entity, owner):
    handle, component = linked_components(
        read, entity, owner, 0x018DF0B8, 0x01AADC90, 0x018993C8, 0x9FB9B3CC)
    require(read.words(0x018993CC, 2) == [0x012E80B0, 12],
            "exact expression methods changed")
    require(read.words(component, 3) == [0x80D547D8, 0xDA8, 0x808008F6],
            "exact Taniks expression definition changed")
    definition = pointer(read.resource(0x80D547D8, installed=True) + 0xDA8, 0x98)
    require(read.u(definition + 0x70) > 26, "expression output26 is absent")
    channel = pointer(definition + read.u(definition + 0x74) + 0x84 + 26 * 64, 64)
    require(read.u(channel) == 0xDDB0F48B and read.half(channel + 0x2C) == 7,
            "authored channel26/writable slot7 differs")
    require(read.u(channel + 4) == 0 and read.u(channel + 0x20) == 0,
            "selected channel is no longer empty with native evaluator0")
    count = read.u(component + 0x30)
    retained_count = read.u(component + 0x38)
    require(26 < count <= 256 and 7 < retained_count <= 256,
            "expression vector counts outside source-qualified bound")
    output = pointer(component + 0x34 + read.u(component + 0x34) + 0x10 + 26 * 16, 16)
    retained = pointer(component + 0x3C + read.u(component + 0x3C) + 0x10 + 7 * 16, 16)
    output_words, retained_words = read.words(output, 4), read.words(retained, 4)
    for word in output_words + retained_words:
        float_word(word)
    return dict(handle=handle, address=component, definition=definition,
                channel=26, writable_slot=7, output_address=output,
                retained_address=retained, output_words=output_words,
                retained_words=retained_words)


def request_binding(read, entity, owner, expression):
    handle, component = linked_components(
        read, entity, owner, 0x018F1E2C, 0x01BD3D88, 0x018C0A44, 0x3FD3A9FC)
    require(read.words(0x018C0A48, 2) == [0x0136DF10, 25],
            "exact unit UI methods changed")
    require(read.words(component, 3) == [0x809DD0AD, 0x240, 0x80802089],
            "exact Taniks unit UI definition changed")
    producer = read.words(component + 0x188, 4)
    require(producer[0] not in (0, ABSENT) and producer[3] == 26
            and read.resource(producer[0]) + producer[1] == expression["address"],
            "actual third getter does not bind exact expression output26")
    node = component + 0x68
    reference = read.words(node, 7)
    require(reference[:3] == [0x809DD0AD, 0x27C, 0x80AAF353]
            and reference[5:] == [0x8080209B, owner]
            and reference[3] not in (0, ABSENT)
            and read.resource(reference[3]) + reference[4] == component,
            "registered unit UI request reference differs")
    root = pointer(read.u(0x01ACBD2C), 8)
    current, offset = read.words(root, 2)
    visited, matches = set(), []
    while current != ABSENT:
        pair = (current, offset)
        require(pair not in visited and len(visited) < 256,
                "request-list cycle or bounded observation exceeded")
        visited.add(pair)
        at = pointer(read.resource(current) + offset, 0x34)
        if at == node:
            matches.append(at)
        current, offset = read.words(at + 0x24, 2)
    require(matches == [node], "exact request node is not currently registered once")
    metadata = pointer(read.resource(0x80AAF353, installed=True), 0x14)
    methods = pointer(metadata + read.u(metadata + 0x10), 0x30)
    method, adjustment = read.u(methods + 0x28), read.u(methods + 0x2C)
    require([method, adjustment] == [0x0185D378, 0],
            "actual registered request method/receiver adjustment differs")
    require(read.words(method, 2) == [0x00577408, 0x01891798],
            "actual request OPD/code/TOC differs")
    return dict(handle=handle, address=component, node=node,
                producer_words=producer, list_root=root, list_nodes=len(visited),
                metadata=metadata, method=method, adjustment=adjustment,
                receiver=component)


def unit_ui_row(read, local_ordinal, owner):
    data = 0x01AB6B30 + local_ordinal * 0x2650
    count = read.u(data + 0x550)
    require(0 <= count <= 32, "per-player unit UI list exceeds native32 bound")
    found = []
    for index in range(count):
        head = data + 0x550 + index * 0xB0
        if read.u(head + 0x10) == owner and read.byte(head + 0x92):
            category = signed_byte(read.byte(head + 0x7B)) & ABSENT
            found.append(dict(index=index, header_address=head,
                              record_address=head + 0x10, value_word=read.u(head + 0x3C),
                              key=[owner, category, 0]))
    require(len(found) == 1, "exact eligible target unit UI row is absent or ambiguous")
    found[0]["per_player_data"] = data
    float_word(found[0]["value_word"])
    return found[0]


def ui_instance(read, local_ordinal, key):
    """Follow the exact container subscription and native key/style pools."""
    bus = 0x01C60E80
    count = read.u(bus + 0x20)
    require(0 <= count <= 4, "container event subscription exceeds native4 bound")
    matches = []
    for index in range(count):
        container, callback = read.words(bus + index * 8, 2)
        if callback != 0x01870330:
            continue
        pointer(container, 0x1610)
        if read.u(container) != 0x013F74D0:
            continue
        require(read.byte(container + 0x1604) == 1, "UI container subscription is not live")
        if not read.half(container + 0x12) & 0x80:
            continue
        context = read.u(container + 0x15D0)
        require(0 <= context < 7, "current UI context outside native seven slots")
        context_row = 0x01B2C7F8 + context * 0x5D0
        if read.u(context_row + 4) != local_ordinal:
            continue
        keys = (container + 0x91F) & ~3
        key_count = read.u(container + 0x15CC)
        require(0 <= key_count <= 58, "current UI key count exceeds native58")
        entries = [keys + item * 56 for item in range(key_count)
                   if read.words(keys + item * 56, 3) == key]
        require(len(entries) <= 1, "duplicate current full-owner UI keys")
        if not entries:
            continue
        entry = entries[0]
        style = read.u(entry + 0x30)
        require(style != 0x811C9DC5, "current unit UI style is native-null")
        styles = (container + 0x6DB) & ~3
        style_count = read.u(container + 0x918)
        require(0 <= style_count <= 48, "UI style count exceeds native48")
        owners = [read.u(styles + item * 12 + 8) for item in range(style_count)
                  if read.u(styles + item * 12) == style]
        require(len(owners) == 1, "current UI style is missing or ambiguous")
        style_owner = pointer(owners[0], 0x2484)
        instance_count = read.u(style_owner + 0x2480)
        require(0 <= instance_count <= 24, "UI instance count exceeds native24")
        instances = (style_owner + 0x7F) & ~0xF
        found = [instances + item * 0x180 for item in range(instance_count)
                 if read.words(instances + item * 0x180, 3) == key]
        require(len(found) == 1, "current styled UI instance is missing or ambiguous")
        instance = found[0]
        payload = (instance + 0x3F) & ~0xF
        require(read.u(instance + 8) == 0, "unit UI instance kind changed")
        layout = pointer(read.u(instance + 0xC), 0x18)
        require(read.u(layout + 0x14) == style, "instance layout/style association changed")
        # 750b58 initializes the index and state as separate halfwords.
        # 75107c and the normal update path mutate +12 UI state. Preserve it
        # as observation while keeping +10 index and the other prefix words
        # in the complete identity recheck.
        layout_prefix = read.words(layout, 4)
        layout_index = read.half(layout + 0x10)
        layout_state = read.client.read("read16", layout + 0x12)
        layout_prefix.extend([(layout_index << 16) | layout_state,
                              read.u(layout + 0x14)])
        value = read.u(payload + 0x28)
        float_word(value)
        matches.append(dict(container=container, subscription=index, context=context,
                            context_row=context_row, context_flags=read.u(context_row),
                            key_entry=entry, key=key, style=style, style_owner=style_owner,
                            instance=instance, payload=payload, layout=layout,
                            layout_prefix=layout_prefix, layout_index=layout_index,
                            layout_state_before=layout_state, value_word=value))
    require(len(matches) == 1, "one exact live local unit UI instance required")
    return matches[0]


def sample(client, binding, linked, hud, source040, source041, diagnostic):
    read = linked.Reader(client)
    read.word = read.u  # P12's existing exact HUD pool guard uses this spelling.
    diagnostic["reads"] = read.reads
    diagnostic["stage"] = "native_source"
    source_guard(read, source040, source041)
    diagnostic["stage"] = "selected_player"
    player = read.player(binding["player"])
    from player_body043 import owned_body
    owned_body(read, player, binding["player_owner"])
    inputs = pointer(read.u(0x01B294F0), 0xD4)
    ordinals = [index for index in range(2)
                if read.u(inputs + 0xCC + 4 * index) == player["datum"]]
    require(len(ordinals) == 1, "selected player datum does not join one local ordinal")
    local_ordinal = ordinals[0]
    native_hud = hud.hud_object(read, read.u(player["userdata"] + 0x25BC))
    require(native_hud["prefix"][7] == binding["player_owner"], "owned HUD wrapper differs")
    context = pointer(read.u(0x01A1DC80), 0x1110)
    require(read.u(context + 0x110C) == binding["current_index"], "native Current differs")
    diagnostic.update(player=player, local_ordinal=local_ordinal, hud=native_hud)
    diagnostic["stage"] = "target_entity"
    from rpcs3_mission_target import current_target
    target = current_target(client, binding["target_owner"], 0x80D54778)
    diagnostic["target"] = target
    diagnostic["stage"] = "expression"
    expression = expression_binding(read, target["entity"], target["owner"])
    diagnostic["expression"] = expression
    diagnostic["stage"] = "registered_request"
    request = request_binding(read, target["entity"], target["owner"], expression)
    diagnostic["request"] = request
    diagnostic["stage"] = "retained_unit_UI_row"
    row = unit_ui_row(read, local_ordinal, target["owner"])
    diagnostic["unit_UI_row"] = row
    diagnostic["stage"] = "current_unit_UI_instance"
    instance = ui_instance(read, local_ordinal, row["key"])
    diagnostic["unit_UI_instance"] = instance
    diagnostic["stage"] = "full_binding_recheck"
    require(current_target(client, target["owner"], target["definition"]) == target,
            "target full allocation or definition changed")
    for operation, address, original in read.reads:
        current = read.client.read(operation, address)
        if current != original:
            diagnostic["recheck_failure"] = dict(operation=operation, address=address,
                                                 original=original, current=current)
        require(current == original, "source, root, allocation or receiver changed during sample")
    # current_target reads its own entity headers outside Reader.reads. Rejoin
    # that full lifetime after the long source/UI reread as well.
    require(current_target(client, target["owner"], target["definition"]) == target,
            "target full allocation or definition changed during final reread")
    instance["layout_state_after"] = read.client.read("read16", instance["layout"] + 0x12)
    values = dict(retained=expression["retained_words"][0],
                  expression_output=expression["output_words"][0],
                  retained_unit_UI=row["value_word"], unit_UI_instance=instance["value_word"])
    return dict(qualified=True, player=player, local_ordinal=local_ordinal,
                target=target, expression=expression, request_dispatch_binding=request,
                retained_unit_UI_row=row, unit_UI_instance=instance, value_words=values,
                values={key: float_word(value) for key, value in values.items()},
                value_words_equal=len(set(values.values())) == 1,
                sampled_request_instruction=False, writes=0, guest_calls=0,
                read_count=len(read.reads))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--source040", type=Path, required=True)
    parser.add_argument("--source041", type=Path, required=True)
    parser.add_argument("--linked-reader", type=Path, required=True)
    parser.add_argument("--hud-reader", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    require(not args.output.exists(), "preserve prior evidence")
    for path, digest in [(args.source040, SOURCE040_SHA), (args.source041, SOURCE041_SHA)]:
        require(hashlib.sha256(path.read_bytes()).hexdigest() == digest,
                "frozen native source receipt changed")
    source041 = json.loads(args.source041.read_text())
    for helper in source041["reused_helpers"]:
        if Path(helper["path"]).parent.name == "tools":
            actual = args.tools / Path(helper["path"]).name
            require(hashlib.sha256(actual.read_bytes()).hexdigest() == helper["sha256"],
                    f"qualified tools input changed: {actual.name}")
    sys.path.insert(0, str(args.tools))
    linked = checked_module("linked061", args.linked_reader, LINKED_SHA)
    hud = checked_module("hud192", args.hud_reader, HUD_SHA)
    from rpcs3_assist_probe import process_identity
    from rpcs3_memory import relocation_lifetime
    from rpcs3_transition_state import verify_peer
    from rpcs3ctl import PineClient
    binding = json.loads(args.binding.read_text())
    identity = tuple(binding["process"])
    diagnostic = {"stage": "owned_process"}
    started = time.time()
    result = None
    try:
        require(process_identity() == identity, "owned emulator process changed")
        verify_peer(28012, identity[0])
        client = PineClient(28012)
        lifetime, _ = relocation_lifetime(client)
        require(lifetime["process"] == identity and lifetime["uuid"] == UUID
                and lifetime["owner"] == binding["player_owner"], "owned player lifetime differs")
        result = sample(client, binding, linked, hud,
                        json.loads(args.source040.read_text()),
                        source041, diagnostic)
        relocation_lifetime(client, expected=lifetime)
        verify_peer(28012, identity[0])
        require(process_identity() == identity, "owned process changed after sample")
    except (RuntimeError, ValueError, KeyError, OSError) as error:
        result = dict(qualified=False, refusal=str(error), diagnostic=diagnostic,
                      writes=0, guest_calls=0)
    result.update(started_unix=started, completed_unix=time.time(),
                  binding_sha256=hashlib.sha256(args.binding.read_bytes()).hexdigest(),
                  scope="Exact retained unit UI binding only; no shield/damage/draw-property claim.")
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    if not result["qualified"]:
        raise SystemExit(2)


if __name__ == "__main__":
    main()
