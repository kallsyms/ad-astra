"""Read one owned Dark Within F5/F58/audio readiness path; never write or call."""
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
KEY = 0x8BD80DBE
BASE_SHA = "cb4d5c38103c4608cef87a2ed0ac5f9f9b85f93a1958dd3871e36f31a30b73f4"
BINDING_SHA = "5ddbee24d3b6c07bb3497e8b18edf37cdbe28984d83c090d6f2e1130fb72d2cc"
SOURCE_SHA = "379f46cd51a419e08bb8afc79bb2c82b0b3ff2aa6129e4aa96b8f7f35749f1e7"
VALUES = (0x4C66E1F7, 0x419C2C76, 0xBED9FDF0, 0xBED9FDF1)


def load_module(path, expected, name):
    if hashlib.sha256(path.read_bytes()).hexdigest() != expected:
        raise ValueError("qualified dependency changed: " + name)
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def signed(word):
    return word if word < 0x80000000 else word - 0x100000000


def byte(read, address):
    return (read.word(address & ~3) >> (8 * (3 - (address & 3)))) & 255


def raw(read, address, size):
    if size % 4:
        raise ValueError("only aligned source words may be compared")
    return b"".join(word.to_bytes(4, "big") for word in read.words(address, size // 4))


def slw_one(raw_count):
    # PPC slw uses the low six bits; bit5 makes the result zero.
    shift = raw_count & 63
    return (1 << shift) & ABSENT if shift < 32 else 0


def source_pair(read, base, registry, index, static):
    count = read.word(base.pointer(registry + 4))
    if not 0 < count <= 64:
        raise ValueError("current registry key extent differs")
    matches = []
    for ordinal in range(count):
        size, start, key = read.words(registry + 8 + ordinal * 20, 3)
        if key == KEY:
            matches.append((size, start))
    if len(matches) != 1:
        raise ValueError("exact source namespace is missing or ambiguous")
    size, start = matches[0]
    if not 0 <= index < size <= 8192 or start + size > 16384:
        raise ValueError("source index is outside its declared extent")
    address = base.pointer(registry + 0x510 + 28 * (start + index) + (12 if static else 0), 12)
    triplet = read.words(address, 3)
    allocation = base.resource(read, triplet[0])
    receiver = base.pointer((allocation["resolved"] + triplet[1]) & ABSENT)
    return dict(pair_address=address, pair=triplet, allocation=allocation, receiver=receiver)


def pool_object(read, base, handle):
    if handle == ABSENT:
        raise ValueError("created child is absent")
    pool = 0x01A21CB0
    fields = {off: read.word(pool + off) for off in (8, 12, 16, 24, 28, 32, 36, 48)}
    if [fields[off] for off in (12, 16, 24, 28, 32, 36)] != [24, 8192, 4, 24, ABSENT, ABSENT]:
        raise ValueError("fixed child pool shape differs")
    slot = base.pointer(fields[8] + (handle & 0x1FFF) * 24, 24)
    counter = read.word(slot + fields[24])
    if base.object_token(fields[48], counter & fields[32], handle & 0x1FFF) != handle:
        raise ValueError("created child full pool generation changed")
    address = base.pointer((slot - (read.word(slot + 8) & fields[36])) & ABSENT)
    return dict(handle=handle, slot=slot, counter=counter, fields=fields, address=address)


def identity(binding):
    return {key: binding[key] for key in (
        "character", "guardian", "metadata_row", "full_player_handle", "F12_handle",
        "F12_resource", "selected_handle", "selected_offset", "selected_state",
        "selected_mode", "pool_words")}


def pose(client, read, base):
    director = base.pointer(read.word(0x01B27FE8), 0x3DC)
    players = base.pointer(read.word(0x01B28210), 0x4A0)
    if read.word(director + 0x348) != 0 or read.word(director + 0x3D8) != 4:
        raise ValueError("local first-person camera is not selected")
    address = base.pointer(players + 0x460, 64)
    read.bytes += 64
    words = client.read_many([("read32", address + 4 * i) for i in range(16)])
    if len(words) != 16 or read.bytes > 32768 or time.monotonic() >= read.deadline:
        raise ValueError("pose read extent/deadline exceeded")
    values = [struct.unpack(">f", word.to_bytes(4, "big"))[0] for word in words]
    if not all(math.isfinite(value) for value in values):
        raise ValueError("camera pose is not finite")
    return dict(address=address, position=values[:3], velocity=values[4:7], forward=values[10:13])


def observe(client, args, base, binding_reader, source, result):
    result["qualified"] = False
    result["stage"] = "process_and_selected_owner"
    base.process_guard(args.pid, args.start_ticks)
    if (client.query_string("id") != "NPUB31202" or client.query_string("game-version") != "01.24"
            or client.query_string("uuid") != base.UUID or client.status()["status"] != "running"):
        raise ValueError("game build/lifecycle differs")
    owner_before = binding_reader.snapshot(client, args.character, args.guardian)
    result["owner_before"] = owner_before
    read = base.Read(client)
    result["retained_words"] = read.retained
    result["stage"] = "native_code_and_context"
    for window in source["native_spans"]:
        # Read only the F58 predicate and named child setter's entry guards.
        if window["start"] in ("00c8e718", "00c8e864", "005f93f8", "005f6584"):
            if raw(read, int(window["start"], 16), window["bytes"]) != bytes.fromhex(window["raw_hex"]):
                raise ValueError("loaded native entry differs")
    index_word = read.word(0x01A1DEC0)
    index = index_word >> 16
    offset, _, stride = read.words(0x01917100, 3)
    if not 0 < index <= 1024 or not 0 < stride <= 4096:
        raise ValueError("activity-context registry shape differs")
    registry = base.pointer(read.word(base.pointer(0x01917100 + offset + index * stride + 0x30)))
    result["context"] = dict(index=index, registry=registry)
    before_pose = pose(client, read, base)
    result["pose_before"] = before_pose

    result["stage"] = "exact_f5_binding"
    entry = source_pair(read, base, registry, 14, False)
    result["F5"] = entry
    component = base.pointer(entry["receiver"], 0x144)
    if entry["pair"][2] != 0x808026B9 or read.words(component, 3) != [0x80CC3A8F, 404, 0x808028DA]:
        raise ValueError("F5 component/definition source differs")
    sensor = base.pointer(base.resource(read, read.word(component + 0x104))["resolved"], 0x46)
    if read.words(sensor, 4) != [KEY, 0x0500000E, ABSENT, 0x808029A1]:
        raise ValueError("F5 sensor key/type differs")
    association = signed(read.word(sensor + 0x3C))
    if byte(read, sensor + 0x15) or byte(read, sensor + 0x42) or 0 <= association <= 127 and association != 8:
        raise ValueError("F5 source is pending or belongs to another map")
    definition = base.resource(read, 0x80CC3A8F)["resolved"]
    expected = next(row for row in source["selected_asset_spans"] if row["tag"] == "80cc3a8f")
    if read.word(definition) != 763 or raw(read, definition + expected["offset"], expected["bytes"]) != bytes.fromhex(expected["raw_hex"]):
        raise ValueError("actual F5 slot/choice predicates differ")
    authority = read.words(component + 0x108, 8)
    result["authority_words"] = authority
    if signed(authority[0]) < 0 or authority[1] >> 24 == 255 or authority[2] != 1 or authority[6:] != [0x811C9DC5, 0xFF00FFFF]:
        raise ValueError("F5 is stopped or mask count/held null Source differs")
    if args.expected_mask is not None and authority[3] != args.expected_mask:
        raise ValueError("actual received mask differs from expected phase")
    groups, retained, selected_word = read.words(component + 0x138, 3)
    selected = (selected_word >> 24) & 255
    result["selection"] = dict(groups=groups, retained_mask=retained, index=selected)
    if (groups != 1 or not 0 < retained <= 15 or selected != retained.bit_length() - 1
            or retained & ~authority[3] or not retained & (1 << selected)):
        raise ValueError("no coherent retained authored choice")

    result["stage"] = "exact_volume_contacts"
    # The reused selector snapshot establishes exactly selected native row0.
    shift_word = read.word(owner_before["metadata_row"] + 0x4C)
    expected_bit = slw_one(shift_word)
    result["predicate_shift"] = dict(raw_word=shift_word, ppc_slw_bit=expected_bit)
    contacts = []
    for slot in (22, 23):
        pair = source_pair(read, base, registry, slot, True)
        words = read.words(base.pointer(pair["receiver"], 12), 3)
        contacts.append(dict(index=slot, source=pair, words=words, matched=bool(words[2] & expected_bit)))
    result["contacts"] = contacts

    result["stage"] = "same_child_audio_event"
    child_pair = read.words(component + 0x128, 2)
    result["child_pair"] = child_pair
    child = pool_object(read, base, child_pair[1])
    result["child"] = child
    body = child["address"]
    if read.words(body, 3) != [0x80CC0304, 864, 0x80800610]:
        raise ValueError("created child is not the exact audio component")
    asset = base.resource(read, 0x80CC0304)["resolved"]
    if read.word(asset) != 1612 or read.word(asset + 860) != 0x80800610:
        raise ValueError("child authored definition differs")
    authored = asset + 864
    if read.word(authored + 0xC0) != 1 or read.word(body + 0x58) != 1:
        raise ValueError("exact one-event extent differs")
    definition_entry = base.pointer((authored + read.word(authored + 0xC4)) & ABSENT)
    event_definition = base.pointer((definition_entry + read.word(definition_entry + 0xD4) + 0xD4) & ABSENT)
    if event_definition != asset + 0x568 or read.word(event_definition - 4) != 0x80801F00:
        raise ValueError("native event getter selects a different authored event")
    if byte(read, event_definition + 0x1C) != 2 or read.word(event_definition + 0x20) != 0x80CC0305:
        raise ValueError("event dispatch/audio resource differs")
    if read.word(event_definition + 0x2C) != 1:
        raise ValueError("named parameter extent differs")
    group = base.pointer((event_definition + read.word(event_definition + 0x30) + 0x40) & ABSENT)
    if read.word(group) != 0xA26A34DD:
        raise ValueError("authored argument name differs")
    runtime_entry = base.pointer((body + read.word(body + 0x5C)) & ABSENT)
    event = base.pointer((runtime_entry + read.word(runtime_entry + 0x6C) + 0x6C) & ABSENT)
    audio, count, relative = read.words(event + 0x10, 3)
    if audio == ABSENT or count != 1:
        raise ValueError("audio event is inactive or its parameter extent differs")
    value_address = base.pointer((event + relative + 0x28) & ABSENT)
    value = read.word(value_address)
    result["audio"] = dict(event=event, audio_object=audio, name_hash=0xA26A34DD,
                           value_address=value_address, value_hash=value)
    if value != VALUES[selected]:
        raise ValueError("actual named audio parameter does not match selected authored choice")

    result["stage"] = "final_owner_and_source_bracket"
    read.recheck()
    owner_after = binding_reader.snapshot(client, args.character, args.guardian)
    result["owner_after"] = owner_after
    after_pose = pose(client, read, base)
    result["pose_after"] = after_pose
    if identity(owner_after) != identity(owner_before):
        raise ValueError("selected owner/provider changed during observation")
    if any(abs(a - b) > 0.25 for a, b in zip(before_pose["position"], after_pose["position"])):
        raise ValueError("pose moved through the observation")
    stationary = all(sum(v * v for v in sample["velocity"]) <= 0.0025 for sample in (before_pose, after_pose))
    read.recheck()
    base.process_guard(args.pid, args.start_ticks)
    if client.query_string("uuid") != base.UUID or client.status()["status"] != "running":
        raise ValueError("game lifecycle changed after read")
    result.update(qualified=bool(expected_bit and all(contact["matched"] for contact in contacts) and stationary),
                  stationary=stationary, stage="complete", bytes_read=read.bytes,
                  guest_calls=0, data_writes=0,
                  limit="Non-atomic bounded native readiness only. No safe floor, audible branch, independent bank State or visible/causal result.")
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=lambda x: int(x, 0), required=True)
    parser.add_argument("--character", type=lambda x: int(x, 0), required=True)
    parser.add_argument("--base-reader", type=Path, required=True)
    parser.add_argument("--binding-reader", type=Path, required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--expected-mask", type=int, choices=(1, 2, 3, 7, 15))
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = dict(pid=args.pid, start_ticks=args.start_ticks, observed_unix=time.time(),
                  qualified=False, read_only=True, guest_calls=0, data_writes=0)
    code = 2
    with args.output.open("x") as output:
        try:
            if args.pid <= 0 or args.start_ticks <= 0 or args.guardian in (0, ABSENT):
                raise ValueError("explicit process/player lifetime is required")
            if hashlib.sha256(args.source.read_bytes()).hexdigest() != SOURCE_SHA:
                raise ValueError("qualified F5 source changed")
            source = json.loads(args.source.read_text())
            base = load_module(args.base_reader, BASE_SHA, "p12_read192")
            binding = load_module(args.binding_reader, BINDING_SHA, "selected_binding060")
            observe(PineClient(28012), args, base, binding, source, result)
            code = 0 if result["qualified"] else 2
        except Exception as error:
            result.update(error_type=type(error).__name__, error=str(error))
        json.dump(result, output, indent=2)
        output.write("\n")
    return code


if __name__ == "__main__":
    raise SystemExit(main())
