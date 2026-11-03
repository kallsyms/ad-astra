"""Read the exact Buried City F5 14/17/15 stop prerequisite; no calls or writes."""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import time

from rpcs3ctl import PineClient


ABSENT = 0xFFFFFFFF
KEY = 0xC588D132
SOURCE_SHA = "0cfddb02ca9fe839afd7d76c7f0ca307d60d87707da9df998725e3a278969009"
LIVENESS_SHA = "e18345937a5c6a6f6dcefd8d4af68fb7c388ba88f1c024ca149049157fdee610"
BASE_SHA = "cb4d5c38103c4608cef87a2ed0ac5f9f9b85f93a1958dd3871e36f31a30b73f4"
BINDING_SHA = "5ddbee24d3b6c07bb3497e8b18edf37cdbe28984d83c090d6f2e1130fb72d2cc"
CONTROLLERS = {
    14: (0x80D0BAF3, 0x80D0057D, 632),
    15: (0x80D0BAF4, 0x80D0057E, 632),
    17: (0x80D0BAF6, 0x80D0057F, 832),
}


def load(path, expected, name):
    if hashlib.sha256(path.read_bytes()).hexdigest() != expected:
        raise ValueError("qualified dependency changed: " + name)
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def read_raw(read, address, size):
    if size % 4:
        raise ValueError("source bytes are not a complete word extent")
    chunks = []
    for offset in range(0, size, 1024):
        words = read.words(address + offset, min(1024, size - offset) // 4)
        chunks.extend(word.to_bytes(4, "big") for word in words)
    return b"".join(chunks)


def trigger_sample(client, read, utility, body, trigger):
    # The countdown is allowed to advance naturally. Keep it outside Read's
    # invariant source map, but bracket it with repeated active-count sentinels.
    addresses = [body + 0x70, trigger + 8, trigger + 0xC, trigger + 0x10,
                 body + 0x150, body + 0x154, trigger + 8, body + 0x70]
    started = time.time()
    words = client.read_many([("read32", address) for address in addresses])
    finished = time.time()
    read.bytes += len(addresses) * 4
    if len(words) != len(addresses) or read.bytes > 32768 or time.monotonic() >= read.deadline:
        raise ValueError("incomplete or out-of-budget trigger counter sample")
    counters = [utility.signed(words[index]) for index in (1, 6)]
    if (words[0] != 1 or words[7] != 1 or min(counters) <= 0
            or words[2] >> 24 != 2 or words[3] >> 24 != 0
            or (words[4] >> 16) & 255 != 2 or words[5] & 0x30):
        raise ValueError("child trigger is expired, cancelled or no longer active")
    return dict(started_unix=started, finished_unix=finished, addresses=addresses,
                words=words, counters=counters, atomic=False,
                counter_units="native signed counter; no seconds or continuous bound assigned")


def phase_matches(rows, phase):
    def stopped(index):
        row = rows[str(index)]
        return (row["marker"] == 255 and row["start_tick"] == -1
                and row["state"] == 0 and row["child_pair"] == [ABSENT, ABSENT])

    def active(index):
        row = rows[str(index)]
        return (row["marker"] == 0 and row["start_tick"] >= 0
                and row["state"] == 2 and row["attempted"] == 1
                and "child" in row)

    def inactive(index):
        row = rows[str(index)]
        return (row["state"] == 0 and row["attempted"] == 1
                and row["child_pair"] == [ABSENT, ABSENT])

    if phase == "constructor":
        return (all(row["state"] == 0 and row["child_pair"] == [ABSENT, ABSENT]
                    for row in rows.values()) and rows["15"]["attempted"] == 0)
    if phase == "baseline":
        return all(stopped(index) for index in CONTROLLERS) and rows["15"]["attempted"] == 0
    if phase == "14-active":
        return active(14) and stopped(15) and stopped(17)
    if phase == "14-inactive":
        return inactive(14) and stopped(15) and stopped(17)
    if phase == "17-active":
        return inactive(14) and active(17) and stopped(15)
    if phase == "15-pending":
        row = rows["15"]
        return (inactive(14) and active(17) and row["marker"] == 0
                and row["start_tick"] >= 0 and row["state"] == 1
                and row["attempted"] == 0 and row["child_pair"] == [ABSENT, ABSENT])
    if phase == "released":
        return inactive(14) and stopped(17) and rows["17"]["attempted"] == 1 and active(15)
    if phase == "cleanup":
        return all(stopped(index) for index in CONTROLLERS)
    raise ValueError("unsupported exact phase")


def observe(client, args, base, binding, utility, source, liveness, result):
    result["stage"] = "process_and_selected_owner"
    base.process_guard(args.pid, args.start_ticks)
    if (client.query_string("id") != "NPUB31202"
            or client.query_string("game-version") != "01.24"
            or client.query_string("uuid") != base.UUID
            or client.status()["status"] != "running"):
        raise ValueError("game build/lifecycle differs")
    owner_before = binding.snapshot(client, args.character, args.guardian)
    result["owner_before"] = owner_before
    read = base.Read(client)
    read.deadline = time.monotonic() + 3
    result["retained_words"] = read.retained
    result["stage"] = "code_and_activity_context"
    # Same selected-world path used by the retained P12 world-context reader.
    # The binding reader's selected_state is an F12 buffer address, not Current.
    outer = base.pointer(read.word(0x01ABC8AC), 0x94)
    current = read.word(outer + 0x90)
    result["world"] = dict(outer=outer, current=current)
    if current != 144:
        raise ValueError("selected world is not the qualified Barrens entry")
    for window in source["native_spans"] + liveness["native_spans"]:
        if read_raw(read, int(window["start"], 16), window["bytes"]) != bytes.fromhex(window["raw_hex"]):
            raise ValueError("loaded stop/getter/tick source differs")
    index = read.word(0x01A1DEC0) >> 16
    offset, _, stride = read.words(0x01917100, 3)
    if not 0 < index <= 1024 or not 0 < stride <= 4096:
        raise ValueError("activity context registry shape differs")
    registry = base.pointer(read.word(base.pointer(0x01917100 + offset + index * stride + 0x30)))
    result["context"] = dict(index=index, registry=registry)
    result["pose_before"] = utility.pose(client, read, base)
    rows = {}
    result["controllers"] = rows
    result["stage"] = "exact_controller_sources_and_state"
    for sensor_index, (tag, child_tag, child_base) in CONTROLLERS.items():
        entry = utility.source_pair(read, base, registry, sensor_index, False)
        component = base.pointer(entry["receiver"], 0x144)
        if entry["pair"][2] != 0x808026B9 or read.words(component, 3) != [tag, 404, 0x808028DA]:
            raise ValueError("F5 controller/definition source differs")
        definition = base.resource(read, tag)["resolved"]
        for span in source["selected_asset_spans"]:
            if span["tag"] == f"{tag:08x}":
                if utility.raw(read, definition + span["offset"], span["bytes"]) != bytes.fromhex(span["raw_hex"]):
                    raise ValueError("actual F5 definition/prerequisite differs")
        sensor_handle = read.word(component + 0x104)
        sensor = base.pointer(base.resource(read, sensor_handle)["resolved"], 0x46)
        if read.words(sensor, 4) != [KEY, 0x05000000 | sensor_index, ABSENT, 0x808029A1]:
            raise ValueError("F5 sensor key/type differs")
        association = utility.signed(read.word(sensor + 0x3C))
        if (utility.byte(read, sensor + 0x15) or utility.byte(read, sensor + 0x42)
                or 0 <= association <= 127 and association != 18):
            raise ValueError("F5 sensor is pending or belongs to another map")
        authority = read.words(component + 0x108, 8)
        if args.phase != "constructor" and (authority[2] != 0 or authority[6:] != [0x811C9DC5, 0xFF00FFFF]):
            raise ValueError("F5 arguments or held null Source differ")
        pair = read.words(component + 0x128, 2)
        state_word = read.word(component + 0x130)
        state, attempted = state_word >> 24, (state_word >> 16) & 255
        if state not in (0, 1, 2) or attempted not in (0, 1):
            raise ValueError("F5 lifecycle flags are outside the qualified states")
        row = dict(binding=entry, receiver=component, sensor_handle=sensor_handle,
                   sensor=sensor, definition=tag, authority_words=authority,
                   start_tick=utility.signed(authority[0]), marker=authority[1] >> 24,
                   child_pair=pair, state=state, attempted=attempted)
        rows[str(sensor_index)] = row
        if state == 2:
            if pair[0] == ABSENT:
                raise ValueError("active F5 lacks its retained owner counter")
            child = utility.pool_object(read, base, pair[1])
            if read.words(child["address"], 3) != [child_tag, child_base, 0x80800610]:
                raise ValueError("active child is not the exact authored event component")
            row["child"] = child
            body = child["address"]
            if read.word(body + 0x48) != 1 or read.word(body + 0x70) != 1:
                raise ValueError("exact enclosing trigger is not retained active")
            active_index_address = (body + read.word(body + 0x78) + 0x88) & ABSENT
            active_index_word = read.word(base.pointer(active_index_address & ~3))
            active_index = (active_index_word >> (16 if (active_index_address & 2) == 0 else 0)) & 0xFFFF
            if active_index != 0:
                raise ValueError("active trigger index differs")
            entry = (body + read.word(body + 0x4C)) & ABSENT
            relative = read.word(base.pointer((entry + 0x5C) & ABSENT))
            trigger = base.pointer((entry + relative + 0x5C) & ABSENT, 0x14)
            trigger_state = utility.byte(read, trigger + 0xC)
            cancel = utility.byte(read, trigger + 0x10)
            flags = read.word(body + 0x154) & 0xFFFF
            mode = utility.byte(read, body + 0x151)
            row["trigger"] = dict(address=trigger, state=trigger_state,
                                  cancel=cancel, component_flags=flags, execution_mode=mode,
                                  active_index=active_index)
            if trigger_state != 2 or cancel or flags & 0x30 or mode != 2:
                raise ValueError("active child lacks a live uncancelled enclosing trigger")
            row["trigger"]["before"] = trigger_sample(client, read, utility, body, trigger)
            if sensor_index == 17:
                child_definition = base.resource(read, child_tag)["resolved"]
                for span in liveness["selected_asset_spans"]:
                    if read_raw(read, child_definition + span["offset"], span["bytes"]) != bytes.fromhex(span["raw_hex"]):
                        raise ValueError("actual enclosing17 trigger/one-shot definition differs")
        elif pair != [ABSENT, ABSENT]:
            raise ValueError("inactive/pending F5 has an unexpected retained pair")
    result["stage"] = "same_owner_source_and_phase_bracket"
    read.recheck()
    owner_after = binding.snapshot(client, args.character, args.guardian)
    result["owner_after"] = owner_after
    if utility.identity(owner_after) != utility.identity(owner_before):
        raise ValueError("selected owner/full generation changed during observation")
    result["pose_after"] = utility.pose(client, read, base)
    if any(abs(a - b) > 0.25 for a, b in zip(result["pose_before"]["position"], result["pose_after"]["position"])):
        raise ValueError("owned pose moved through observation")
    if any(sum(v * v for v in pose["velocity"]) > 0.0025 for pose in (result["pose_before"], result["pose_after"])):
        raise ValueError("owned player is not stationary")
    if args.prior:
        prior = json.loads(args.prior.read_text())
        if not prior.get("qualified") or utility.identity(prior["owner_before"]) != utility.identity(owner_before):
            raise ValueError("prior sample does not bind this same selected owner")
        if prior["context"] != result["context"]:
            raise ValueError("activity context changed after prior sample")
        for key, row in rows.items():
            for field in ("receiver", "sensor_handle", "sensor", "definition"):
                if row[field] != prior["controllers"][key][field]:
                    raise ValueError("F5 allocation/source changed after prior sample")
    read.recheck()
    for row in rows.values():
        if "trigger" in row:
            row["trigger"]["after"] = trigger_sample(
                client, read, utility, row["child"]["address"], row["trigger"]["address"])
    base.process_guard(args.pid, args.start_ticks)
    if client.query_string("uuid") != base.UUID or client.status()["status"] != "running":
        raise ValueError("game lifetime changed after observation")
    result.update(stage="complete", qualified=phase_matches(rows, args.phase),
                  phase=args.phase, bytes_read=read.bytes, finished_unix=time.time(),
                  limit="Non-atomic finite source/lifecycle sample; no caption/audio effect or continuous state bound from this read alone.")
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--character", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--base-reader", type=Path, required=True)
    parser.add_argument("--binding-reader", type=Path, required=True)
    parser.add_argument("--utility-reader", type=Path, required=True)
    parser.add_argument("--utility-sha256", required=True)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--liveness-source", type=Path, required=True)
    parser.add_argument("--prior", type=Path)
    parser.add_argument("--phase", choices=("constructor", "baseline", "14-active", "14-inactive", "17-active", "15-pending", "released", "cleanup"), required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = dict(pid=args.pid, start_ticks=args.start_ticks, observed_unix=time.time(),
                  qualified=False, read_only=True, guest_calls=0, data_writes=0)
    code = 2
    with args.output.open("x") as output:
        try:
            if args.pid <= 0 or args.start_ticks <= 0 or args.guardian in (0, ABSENT):
                raise ValueError("explicit process/player lifetime required")
            if hashlib.sha256(args.source.read_bytes()).hexdigest() != SOURCE_SHA:
                raise ValueError("qualified source changed")
            if hashlib.sha256(args.liveness_source.read_bytes()).hexdigest() != LIVENESS_SHA:
                raise ValueError("qualified trigger-liveness source changed")
            base = load(args.base_reader, BASE_SHA, "p12_read192")
            binding = load(args.binding_reader, BINDING_SHA, "selected_binding060")
            utility = load(args.utility_reader, args.utility_sha256, "f5_read399")
            utility.KEY = KEY  # Reuse its exact bounded registry resolver for this one namespace.
            observe(PineClient(28012), args, base, binding, utility,
                    json.loads(args.source.read_text()), json.loads(args.liveness_source.read_text()), result)
            code = 0 if result["qualified"] else 2
        except Exception as error:
            result.update(error_type=type(error).__name__, error=str(error), finished_unix=time.time())
        json.dump(result, output, indent=2)
        output.write("\n")
    return code


if __name__ == "__main__":
    raise SystemExit(main())
