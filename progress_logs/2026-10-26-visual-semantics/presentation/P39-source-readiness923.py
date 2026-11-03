"""Read Dark Within's exact F5 45 and F44 104 transform; no calls or writes."""

import argparse
import hashlib
import importlib.util
import json
import math
from pathlib import Path
import struct
import time

from rpcs3ctl import PineClient

ABSENT = 0xFFFFFFFF
KEY = 0x41D61614
SOURCE_SHA = "175eea42e5c0ca93da5033c73b00279a7b0319f46345273ca7e41e9f32409848"
BASE_SHA = "cb4d5c38103c4608cef87a2ed0ac5f9f9b85f93a1958dd3871e36f31a30b73f4"
BINDING_SHA = "5ddbee24d3b6c07bb3497e8b18edf37cdbe28984d83c090d6f2e1130fb72d2cc"
UTILITY_SHA = "9738f28e3623623b832ba355fcb380e04298aa989cf2ebc9a9869ecb2121e8dc"


def load(path, expected, name):
    if hashlib.sha256(path.read_bytes()).hexdigest() != expected:
        raise ValueError("qualified dependency changed: " + name)
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def source_pair(read, base, registry, index, secondary):
    count = read.word(base.pointer(registry + 4))
    if not 0 < count <= 64:
        raise ValueError("context registry namespace extent differs")
    matches = []
    for ordinal in range(count):
        size, start, key = read.words(registry + 8 + ordinal * 20, 3)
        if key == KEY:
            matches.append((size, start))
    if len(matches) != 1:
        raise ValueError("exact namespace is missing or ambiguous")
    size, start = matches[0]
    if not 0 <= index < size <= 8192 or start + size > 16384:
        raise ValueError("index is outside the declared namespace extent")
    address = base.pointer(registry + 0x510 + 28 * (start + index)
                           + (12 if secondary else 0), 12)
    triplet = read.words(address, 3)
    allocation = base.resource(read, triplet[0])
    receiver = base.pointer((allocation["resolved"] + triplet[1]) & ABSENT)
    return dict(tuple_address=address, tuple_words=triplet,
                allocation=allocation, receiver=receiver)


def transform(read, base, receiver):
    if receiver & 15:
        raise ValueError("selected Source receiver is not16B-aligned for native lvx")
    address = base.pointer(receiver + 0x10, 32)
    words = read.words(address, 8)
    values = [struct.unpack(">f", word.to_bytes(4, "big"))[0] for word in words]
    if not all(math.isfinite(value) for value in values):
        raise ValueError("selected source transform contains a nonfinite scalar")
    return dict(address=address, words=words, scalar_values=values,
                layout="Exact two 16-byte vectors copied by00211348..358; no axis or default origin inferred")


def emitter(read, base, utility, source, child, result):
    body = child["address"]
    for span in source["native_spans"]:
        if span["label"] in ("audio_input_selector_and_dispatch", "audio_input_jump_table0",
                             "entity_bound_audio_source", "runtime_event0_relative_lookup",
                             "audio_play_return_handle_and_cleanup", "entity_audio_transform_getter",
                             "entity_world_position_vector", "canonical_sentinel_r24",
                             "conditional_persistent_or_direct_one_shot_dispatch",
                             "direct_one_shot_pack_forwarding", "one_shot_uses_same_source_converter",
                             "source_kind2_dispatch", "source_kind2_table_entry",
                             "source_kind2_optional_link_gate", "source_kind2_direct_entity_vectors",
                             "source_link_lookup_from_entity_index",
                             "one_shot_delay_selects_pending_or_immediate_start",
                             "one_shot_phase1_counter_and_start_callback",
                             "one_shot_phase_counter_tick_and_retirement", "exact_audio_start_OPD"):
            if utility.raw(read, int(span["start"], 16), span["bytes"]) != bytes.fromhex(span["raw_hex"]):
                raise ValueError("loaded event/emitter source differs")
    definition = base.resource(read, 0x80CC07B0)["resolved"]
    for span in source["selected_child_asset_spans"]:
        if utility.raw(read, definition + span["offset"], span["bytes"]) != bytes.fromhex(span["raw_hex"]):
            raise ValueError("loaded exact event/input binding differs")
    if read.word(body + 0x58) != 1:
        raise ValueError("created component lacks exact event0 extent")
    entry = base.pointer((body + read.word(body + 0x5C)) & ABSENT)
    relative = read.word(entry + 0x6C)
    if relative == 0:
        raise ValueError("runtime event0 has no relative node")
    event = base.pointer((entry + relative + 0x6C) & ABSENT, 0x14)
    event_words = read.words(event, 5)
    phase = event_words[3] >> 24
    active_count = read.word(body + 0x88)
    registered_start = read.word(0x01A21388)
    registered_code = read.word(base.pointer(registered_start))
    result["one_shot_event_phase"] = dict(words=event_words, phase=phase,
        counter=utility.signed(event_words[2]), active_one_shot_count=active_count,
        registered_start_OPD=registered_start, registered_start_code=registered_code,
        limit="Phase1 is set before start callback; current eligibility, not completed firing/playback")
    if registered_code != 0x005F9548:
        raise ValueError("exact one-shot start callback is not registered")
    if phase != 1 or active_count != 1:
        raise ValueError("exact one-shot event is not in its active callback phase")
    audio = event_words[4]
    descriptor = base.resource(read, 0x809D99CE)["resolved"]
    descriptor_words = read.words(descriptor, 3)
    if descriptor_words != [92, 0x445AB4F9, 0x811C9DC5]:
        raise ValueError("exact one-shot descriptor discriminator differs")
    if audio != ABSENT:
        raise ValueError("exact one-shot event has an unexpected persistent handle")
    handle = read.word(body + 0x1C)
    data, stride, capacity = read.words(0x01A1D9E0 + 8, 3)
    if handle == ABSENT or stride != 192 or not 1 <= capacity <= 8192 or handle & 0x1FFF >= capacity:
        raise ValueError("created entity is outside its own typed pool")
    entity = base.pointer(data + (handle & 0x1FFF) * stride, stride)
    header = read.words(entity, 4)
    if header[3] != handle:
        raise ValueError("created entity full generation changed")
    links = base.pointer(read.word(0x01A203E4))
    link_address = base.pointer(links + (handle & 0x1FFF) * 4)
    link = read.word(link_address)
    result["source_converter_eligibility"] = dict(table=links, address=link_address, value=link,
        limit="Current side-table input only; the ephemeral dispatched source+c was not read")
    if link != ABSENT:
        raise ValueError("type2 source uses an unqualified linked transform")
    entity_vectors = read.words(entity + 0xA0, 8)
    if not all(math.isfinite(struct.unpack(">f", word.to_bytes(4, "big"))[0]) for word in entity_vectors):
        raise ValueError("direct entity audio-input vectors are not finite")
    position_words = entity_vectors[4:]
    position = [struct.unpack(">f", word.to_bytes(4, "big"))[0] for word in position_words]
    if not all(math.isfinite(value) for value in position):
        raise ValueError("created entity world position is not finite")
    selected = read.word(entity + 0x7C) & 0xFFFF
    result["emitter"] = dict(event=event, audio_handle=audio, entity_handle=handle,
        entity=entity, entity_header=header, entity_pool=dict(data=data, stride=stride, capacity=capacity),
        position_words=position_words, world_position=position[:3], entity_A0_B0_words=entity_vectors,
        one_shot_descriptor_words=descriptor_words, persistent_audio_handle_expected=False, transform_index=selected,
        input_type=0, source_binding="Exact one-shot event/entity binding and current direct type2 transform eligibility. No persistent handle, actual dispatch-call witness, playback duration or final mixer state inferred")
    result["emitter"]["optional_initial_cache_required"] = False


def observe(client, args, base, binding, utility, source, result):
    started = time.monotonic()
    base.process_guard(args.pid, args.start_ticks)
    if (client.query_string("id") != "NPUB31202"
            or client.query_string("game-version") != "01.24"
            or client.query_string("uuid") != base.UUID
            or client.status()["status"] != "running"):
        raise ValueError("game build/lifecycle differs")
    result["stage"] = "selected_owner"
    before = binding.snapshot(client, args.character, args.guardian)
    result["owner_before"] = before
    read = base.Read(client)
    read.deadline = time.monotonic() + 3
    result["retained_words"] = read.retained
    result["stage"] = "native_code_and_world"
    for span in source["native_spans"]:
        if span["label"] in ("F44_dispatch_secondary_tuple_then_copy32B",
                             "current_context_secondary_reference_resolution",
                             "bounded_key_index_and12B_tuple_lookup"):
            if utility.raw(read, int(span["start"], 16), span["bytes"]) != bytes.fromhex(span["raw_hex"]):
                raise ValueError("loaded reference/transform source differs")
    outer = base.pointer(read.word(0x01ABC8AC), 0x94)
    current = read.word(outer + 0x90)
    result["world"] = dict(outer=outer, current=current)
    if current != 64:
        raise ValueError("selected world is not the qualified private Dark Within context")
    context_index = read.word(0x01A1DEC0) >> 16
    offset, _, stride = read.words(0x01917100, 3)
    if not 0 < context_index <= 1024 or not 0 < stride <= 4096:
        raise ValueError("activity-context registry shape differs")
    registry = base.pointer(read.word(base.pointer(
        0x01917100 + offset + context_index * stride + 0x30)))
    result["context"] = dict(index=context_index, registry=registry)
    result["pose_before"] = utility.pose(client, read, base)
    result["stage"] = "exact_F5_45"
    controller = source_pair(read, base, registry, 45, False)
    result["controller"] = controller
    component = base.pointer(controller["receiver"], 0x144)
    if (controller["tuple_words"][2] != 0x808026B9
            or read.words(component, 3) != [0x80CB88E4, 404, 0x808028DA]):
        raise ValueError("F5 controller/definition differs")
    sensor = base.pointer(base.resource(read, read.word(component + 0x104))["resolved"], 0x46)
    if read.words(sensor, 4) != [KEY, 0x0500002D, ABSENT, 0x808029A1]:
        raise ValueError("F5 sensor key/type differs")
    association = utility.signed(read.word(sensor + 0x3C))
    if (utility.byte(read, sensor + 0x15) or utility.byte(read, sensor + 0x42)
            or 0 <= association <= 127 and association != 8):
        raise ValueError("F5 sensor is pending or belongs to another map")
    authority = read.words(component + 0x108, 8)
    if authority[2] != 0 or authority[6:] not in (
            [0x811C9DC5, 0xFF00FFFF], [KEY, 0x2C000068]):
        raise ValueError("F5 arguments or Source differ from this exact candidate")
    result["authority_words"] = authority
    result["child_pair"] = read.words(component + 0x128, 2)
    state = read.word(component + 0x130)
    retained_state, attempted = state >> 24, (state >> 16) & 255
    if retained_state not in (0, 1, 2) or attempted not in (0, 1):
        raise ValueError("F5 lifecycle flags are outside qualified states")
    result.update(f5_retained_state=retained_state, start_attempt_latched=attempted)
    if retained_state == 2:
        child = utility.pool_object(read, base, result["child_pair"][1])
        result["child"] = child
        if (result["child_pair"][0] == ABSENT
                or read.words(child["address"], 3) != [0x80CC07B0, 832, 0x80800610]):
            raise ValueError("retained child is not the exact authored component")
        result["child_prefix"] = read.words(child["address"], 8)
    result["stage"] = "initialized_F44_104_transform"
    selected = source_pair(read, base, registry, 104, True)
    result["source104"] = selected
    result["transform104"] = transform(read, base, selected["receiver"])
    if args.require_emitter:
        result["stage"] = "exact_created_entity_audio_binding"
        if "child" not in result:
            raise ValueError("no exact full-generation retained child is currently available")
        emitter(read, base, utility, source, result["child"], result)
    result["stage"] = "final_same_lifetime_source_bracket"
    read.recheck()
    after = binding.snapshot(client, args.character, args.guardian)
    result["owner_after"] = after
    result["pose_after"] = utility.pose(client, read, base)
    if utility.identity(before) != utility.identity(after):
        raise ValueError("selected owner/provider changed during the read")
    if any(abs(a - b) > 0.25 for a, b in zip(
            result["pose_before"]["position"], result["pose_after"]["position"])):
        result["listener_moved_during_readiness"] = True
    read.recheck()
    base.process_guard(args.pid, args.start_ticks)
    if (client.query_string("uuid") != base.UUID or client.status()["status"] != "running"
            or time.monotonic() - started > 8):
        raise ValueError("game lifecycle or total read budget changed")
    result.update(qualified=True, stage="complete", bytes_read=read.bytes,
                  elapsed_seconds=time.monotonic() - started,
                  limit="Non-atomic readiness only. One-shot created entity/current transform eligibility when requested, no future lifetime/default origin/audible direction or field grade. Listener pose is recorded; controlled audio comparisons require separately held pose.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--character", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--base-reader", type=Path, required=True)
    parser.add_argument("--binding-reader", type=Path, required=True)
    parser.add_argument("--utility-reader", type=Path, required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--require-emitter", action="store_true")
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = dict(id="P39-source-readiness923", pid=args.pid, start_ticks=args.start_ticks,
                  started_unix=time.time(), qualified=False, read_only=True,
                  guest_calls=0, data_writes=0, stage="dependencies")
    code = 2
    with args.output.open("x") as output:
        try:
            if args.pid <= 0 or args.start_ticks <= 0 or args.guardian in (0, ABSENT):
                raise ValueError("explicit process/player lifetime is required")
            if hashlib.sha256(args.source.read_bytes()).hexdigest() != SOURCE_SHA:
                raise ValueError("qualified candidate source changed")
            source = json.loads(args.source.read_text())
            base = load(args.base_reader, BASE_SHA, "p12_read192")
            binding = load(args.binding_reader, BINDING_SHA, "selected_binding060")
            utility = load(args.utility_reader, UTILITY_SHA, "f5_utility399")
            observe(PineClient(28012), args, base, binding, utility, source, result)
            code = 0
        except Exception as error:
            result.update(error_type=type(error).__name__, error=str(error))
        result["finished_unix"] = time.time()
        json.dump(result, output, indent=2)
        output.write("\n")
    return code


if __name__ == "__main__":
    raise SystemExit(main())
