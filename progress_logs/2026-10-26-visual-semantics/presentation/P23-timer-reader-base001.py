#!/usr/bin/env python3
"""Exact owned attack timer observation; no guest calls, writes or inputs.

Prepare once after acknowledged U. Retain full handles, never compacted addresses.
Every subsequent sample resolves them again and refuses any torn observation.
"""
import argparse
import json
import math
from pathlib import Path
import struct
import sys
import time

sys.path.insert(0, "/run/tools")
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
CHARACTER = 0x2000000021F35EC8
CONFIG, TIMER, SCHEMA = 0x8108E38A, 0x816BA419, 0x8080292D
ABSENT = 0xFFFFFFFF
PLAYER_KEYS = ("owner", "roots", "row", "datum", "character", "local", "data_header", "data", "body_words")
ENTRY_KEYS = ("key", "variant", "index", "resource_handle", "resource_address",
              "sensor_address", "auth_schema", "sense_schema", "activity")


class ObservationRefused(RuntimeError):
    def __init__(self, message, partial, cause_type):
        super().__init__(message)
        self.partial = partial
        self.cause_type = cause_type


class TimerAuthorityPending(ObservationRefused):
    """All source/owner guards passed; acknowledged intended state not applied yet."""


def retained_call(function, *args, **kwargs):
    raw = {}
    try:
        return function(*args, raw=raw, **kwargs)
    except Exception as error:
        if isinstance(error, ObservationRefused) and error.partial is not raw:
            raw["nested_refusal"] = dict(cause_type=error.cause_type, message=str(error), partial=error.partial)
        kind = TimerAuthorityPending if isinstance(error, TimerAuthorityPending) else ObservationRefused
        raise kind(str(error), raw, type(error).__name__) from error


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def words(client, address, count):
    return client.read_many([("read32", address + 4 * index) for index in range(count)])


def pointer(value, size=4):
    require(value % 4 == 0 and 0x10000 <= value <= 0x70000000 - size,
            "native pointer outside qualified bounds")
    return value


def f32(word):
    return struct.unpack(">f", word.to_bytes(4, "big"))[0]


def living(client, expected_owner, *, player_snapshot, cache_snapshot):
    return retained_call(_living, client, expected_owner, player_snapshot=player_snapshot, cache_snapshot=cache_snapshot)


def _living(client, expected_owner, *, player_snapshot, cache_snapshot, raw):
    """Reuse P07/P12 full native-player/HID/cache join and normal-death body slot.

    Positive HUD current health is observational, not authoritative vitality.
    It accompanies an extant same-owner avatar and nonretired native body slot.
    """
    actor, owner = player_snapshot(client, expected_owner)
    raw.update(actor=actor, owner=owner)
    require(owner == expected_owner and actor["uuid"] == UUID,
            "owned avatar lifetime changed")
    roots = client.read_many([("read32", a) for a in (0x01A1D714, 0x01A1D728, 0x01A1D72C)])
    raw["native_player_roots"] = roots
    mapping, rows, stride = roots
    pointer(mapping, 88)
    require(stride == 0x1B0 and 0x60000000 <= rows <= 0x68000000 - 16 * stride,
            "native-player pool layout changed")
    handles = words(client, mapping + 8, 20)
    matches = [i for i, value in enumerate(handles) if value == owner]
    require(len(matches) == 1 and matches[0] < 16, "no unique full native-player owner")
    row = rows + matches[0] * stride
    character, datum = client.read_many([("read64", row + 0x18), ("read32", row + 0x4C)])
    raw.update(row=row, character=character, datum=datum)
    require(character == CHARACTER and datum != ABSENT and (datum & 0xFFFF) < 16,
            "owned native-player character/datum changed")
    local = pointer(client.read("read32", 0x01B294F0), 0x10100)
    hid = client.read_many([("read32", local + 0xC), ("read32", local + 0xCC),
                            ("read8", local + 0xD4 + (datum & 0xFFFF))])
    raw.update(local=local, hid=hid)
    require(hid == [datum, datum, 1], "native-player datum/HID local-user join differs")
    header = pointer(client.read("read32", 0x01B29450), 8)
    data = pointer(client.read("read32", header + 4), 16 * 0x2930)
    record = data + (datum & 0xFFFF) * 0x2930
    body = client.read("read32", record + 0x644)
    raw.update(data_header=header, data=data, record=record, body_word=body)
    require(body != ABSENT, "native personal body is retired/dead")
    cache = cache_snapshot(client)
    raw["cache"] = cache
    require(cache["player_index"] == 0 and cache["camera_mode"] == 4 and cache["health"] > 0,
            "positive observed health and first-person local cache required")
    require(client.read_many([("read32", a) for a in (0x01A1D714, 0x01A1D728, 0x01A1D72C)]) == roots
            and client.read("read32", mapping + 8 + matches[0] * 4) == owner
            and client.read("read64", row + 0x18) == character
            and client.read("read32", row + 0x4C) == datum
            and client.read("read32", 0x01B294F0) == local
            and client.read_many([("read32", local + 0xC), ("read32", local + 0xCC),
                                  ("read8", local + 0xD4 + (datum & 0xFFFF))]) == hid
            and client.read("read32", 0x01B29450) == header
            and client.read("read32", header + 4) == data
            and client.read("read32", record + 0x644) == body,
            "native player/body/HID mapping changed during read")
    return dict(owner=owner, actor=actor, roots=roots, row=row, datum=datum,
                character=f"{character:016x}", local=local, data_header=header,
                data=data, body_words=body, cache=cache)


def timer_state(client, address, owner, handle, resolve):
    return retained_call(_timer_state, client, address, owner, handle, resolve)


def _timer_state(client, address, owner, handle, resolve, *, raw):
    raw.update(address=address, expected_owner=owner, expected_handle=handle)
    require(address % 16 == 0 and 0x60000000 <= address <= 0x68000000 - 0xF0,
            "timer receiver outside observed component arena")
    header = client.read_many([("read32", address + i) for i in (0, 4, 8, 0x14, 0x1C)])
    raw["header"] = header
    require(header == [TIMER, 0x144, SCHEMA, handle, owner],
            "timer source/header/full handle/owner differs")
    require(resolve(client, handle) == address, "timer moved before observation")
    flags = client.read_many([("read8", address + i) for i in (0x20, 0x24, 0x40)])
    raw["flags"] = flags
    core = words(client, address + 0x28, 6)
    raw["core_words"] = core
    callbacks = client.read_many([("read32", address + i) for i in (0x64, 0x8C, 0xB4)])
    raw["callbacks"] = callbacks
    outputs = words(client, address + 0xE8, 2)
    raw["outputs"] = outputs
    require(all(x in (0, 1) for x in flags) and callbacks == [ABSENT] * 3,
            "timer Boolean/null callback contract differs")
    fraction, seconds = map(f32, outputs)
    require(math.isfinite(fraction) and 0 <= fraction <= 1 and math.isfinite(seconds),
            "timer output outside finite native range")
    require(resolve(client, handle) == address and
            client.read_many([("read32", address + i) for i in (0, 4, 8, 0x14, 0x1C)]) == header
            and client.read_many([("read8", address + i) for i in (0x20, 0x24, 0x40)]) == flags
            and words(client, address + 0x28, 6) == core
            and client.read_many([("read32", address + i) for i in (0x64, 0x8C, 0xB4)]) == callbacks,
            "timer receiver/authority changed during observation; discard whole sample")
    return dict(address=address, handle=handle, header=header, enabled=flags[0],
                running=flags[1], unknown20=flags[2], core_words=core,
                callback_datums=callbacks, output_words=outputs,
                fraction=fraction, seconds=seconds)


def entry(snapshot):
    found = [e for e in snapshot["sensors"]
             if (e["key"], e["variant"], e["index"]) == ("f8b8a075", 4, 3)]
    require(len(found) == 1, "one exact loaded attack F4 required")
    e = found[0]
    require(e["auth_schema"] == "808007d9" and e["sense_schema"] == "80800387"
            and e["activity"] == 4 and not e["initial_pending"] and not e["update_pending"],
            "attack F4 schema/initialization/activity differs")
    return e


def clock(client):
    return retained_call(_clock, client)


def _clock(client, *, raw):
    address = pointer(client.read("read32", 0x01AB6710), 16)
    raw["address"] = address
    hz, conversion, tick = words(client, address + 4, 3)
    raw.update(hz=hz, conversion_word=conversion, tick=tick)
    require(1 <= hz <= 240 and math.isfinite(f32(conversion)) and f32(conversion) > 0,
            "scene clock has invalid tick scale")
    require(client.read("read32", 0x01AB6710) == address, "scene clock pointer raced")
    return dict(address=address, hz=hz, conversion_word=conversion, tick=tick)


def capture(client, binding, stage, **deps):
    return retained_call(_capture, client, binding, stage, **deps)


def _capture(client, binding, stage, *, identity, verify_peer, player_snapshot,
             cache_snapshot, catalog, read_target, resolve, raw):
    started = time.time()
    raw.update(started=started, stage=stage)
    require(stage in ("u", "a", "b", "a2"), "fixed timer stage required")
    require(list(identity()) == binding["process"], "emulator PID/start changed")
    verify_peer(28012, binding["process"][0])
    require(client.query_string("uuid") == UUID and client.query_string("id") == "NPUB31202"
            and client.query_string("game-version") == "01.24"
            and client.status()["status"] == "running", "runtime executable changed")
    controller = pointer(client.read("read32", 0x01ABC8AC), 0x94)
    require(client.read("read32", controller + 0x90) == 32, "actual native Finale Current32 required")
    who = living(client, binding["guardian"], player_snapshot=player_snapshot, cache_snapshot=cache_snapshot)
    raw["living"] = who
    if "player_identity" in binding:
        require({k: who[k] for k in PLAYER_KEYS} == binding["player_identity"], "native player/HID/body identity differs from prepared baseline")
    snap = catalog(client)
    raw["catalog_registry"] = snap["activity_registry"]
    raw["selected_entries"] = [e for e in snap["sensors"] if (e["key"], e["variant"], e["index"]) == ("f8b8a075", 4, 3)]
    e = entry(snap)
    require(snap["activity_registry"] == binding["activity_registry"] and
            all(e[k] == binding["entry"][k] for k in ENTRY_KEYS), "native F4 occurrence changed")
    target = read_target(client, e, CONFIG)
    raw["target"] = target
    require(target["entity_handle"] == binding["target_owner"] and target["sensed_has_live_entity"],
            "attack entity generation/liveness changed")
    resource = e["resource_address"]
    outer = client.read_many([("read32", resource + 0x110), ("read8", resource + 0x114)])
    raw["outer"] = outer
    require(outer == [binding["generation"], 1], "outer F4 generation/Enabled changed")
    address = resolve(client, binding["timer_handle"])
    timer = timer_state(client, address, int(binding["target_owner"], 16), binding["timer_handle"], resolve)
    raw["timer"] = timer
    expected = [0, 300, 0 if stage == "u" else 300, 300 if stage == "u" else 0,
                binding["sample_tick"] & ABSENT, 0]
    now = clock(client)
    raw["clock"] = now
    # The broad final catalog precedes every final owner/source/current check.
    final = catalog(client)
    raw["final_catalog_registry"] = final["activity_registry"]
    raw["final_selected_entries"] = [e for e in final["sensors"] if (e["key"], e["variant"], e["index"]) == ("f8b8a075", 4, 3)]
    final_entry = entry(final)
    require(final["activity_registry"] == snap["activity_registry"] and
            all(final_entry[k] == e[k] for k in ENTRY_KEYS), "final F4 catalog identity changed")
    final_timer = timer_state(client, address, int(binding["target_owner"], 16), binding["timer_handle"], resolve)
    raw["final_timer"] = final_timer
    for k in ("header", "enabled", "running", "unknown20", "core_words", "callback_datums"):
        require(final_timer[k] == timer[k], "timer authority changed at final observation bracket")
    require(read_target(client, e, CONFIG) == target, "final attack target identity changed")
    who_after = living(client, binding["guardian"], player_snapshot=player_snapshot, cache_snapshot=cache_snapshot)
    raw["living_after"] = who_after
    for k in PLAYER_KEYS:
        require(who_after[k] == who[k], "owned character/native body replaced during observation")
    for actor in (who["actor"], who_after["actor"]):
        require(math.dist(actor["position"], binding["pose"]) <= 0.15
                and math.dist(actor["angles"], binding["angles"]) <= 0.01,
                "held player/camera pose changed")
    require(client.read_many([("read32", resource + 0x110), ("read8", resource + 0x114)]) == outer
            and resolve(client, binding["timer_handle"]) == address
            and client.read("read32", 0x01ABC8AC) == controller
            and client.read("read32", controller + 0x90) == 32
            and client.read("read32", 0x01AB6710) == now["address"]
            and words(client, now["address"] + 4, 2) == [now["hz"], now["conversion_word"]]
            and list(identity()) == binding["process"]
            and client.query_string("uuid") == UUID
            and client.query_string("id") == "NPUB31202"
            and client.query_string("game-version") == "01.24"
            and client.status()["status"] == "running", "final source/current/clock/process bracket changed")
    verify_peer(28012, binding["process"][0])
    if not (timer["core_words"] == expected and timer["running"] == 1 and timer["unknown20"] == 0
            and timer["enabled"] == int(stage in ("u", "b"))):
        raise TimerAuthorityPending("source/owner qualified but intended timer authority not yet applied", raw, "TimerAuthorityPending")
    return dict(started=started, ended=time.time(), stage=stage, timer=timer, clock=now,
                living=who, living_after=who_after, target=target, outer=outer,
                process=binding["process"], memory_writes=0, inputs_sent=0, non_atomic=True,
                limit="Positive HUD health plus extant body/player is a sampled living guard; no invulnerability or isolated kind20 pixel claim.")


def prepare(client, generation, sample_tick, *, discover_owned_component, **deps):
    return retained_call(_prepare, client, generation, sample_tick,
                         discover_owned_component=discover_owned_component, deps=deps)


def _prepare(client, generation, sample_tick, *, discover_owned_component, deps, raw):
    player_snapshot, identity = deps["player_snapshot"], deps["identity"]
    verify_peer, catalog, read_target = deps["verify_peer"], deps["catalog"], deps["read_target"]
    actor, guardian = player_snapshot(client)
    process = list(identity())
    verify_peer(28012, process[0])
    raw.update(process=process, guardian=guardian, actor=actor)
    snap = catalog(client)
    raw["catalog_registry"] = snap["activity_registry"]
    raw["selected_entries"] = [e for e in snap["sensors"] if (e["key"], e["variant"], e["index"]) == ("f8b8a075", 4, 3)]
    e = entry(snap)
    target = read_target(client, e, CONFIG)
    raw["target"] = target
    pid, component = discover_owned_component(client, int(target["entity_handle"], 16), TIMER, SCHEMA)
    require(pid == process[0], "discovery used another emulator lifetime")
    binding = dict(process=process, guardian=guardian, activity_registry=snap["activity_registry"],
                   entry=e, target_owner=target["entity_handle"], generation=generation,
                   sample_tick=sample_tick, timer_handle=client.read("read32", component + 0x14),
                   pose=actor["position"], angles=actor["angles"])
    raw["binding"] = binding
    result = capture(client, binding, "u", **deps)
    binding["player_identity"] = {k: result["living"][k] for k in PLAYER_KEYS}
    return binding, result


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument("mode", choices=("prepare", "sample"))
    p.add_argument("--binding", type=Path, required=True)
    p.add_argument("--output", type=Path, required=True)
    p.add_argument("--stage", choices=("u", "a", "b", "a2"), default="u")
    p.add_argument("--generation", type=int)
    p.add_argument("--sample-tick", type=int)
    args = p.parse_args()
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity, player_snapshot, resolve_component
    from rpcs3_transition_state import verify_peer
    from rpcs3_sensor_catalog import catalog
    from rpcs3_interaction_target import read_target
    from rpcs3_vitality_assist import discover_owned_component
    from rpcs3_vitals import snapshot as cache_snapshot
    client = PineClient(28012)
    deps = dict(identity=process_identity, verify_peer=verify_peer, player_snapshot=player_snapshot,
                cache_snapshot=cache_snapshot, catalog=catalog, read_target=read_target, resolve=resolve_component)
    if args.mode == "prepare":
        require(args.generation is not None and 0 <= args.generation <= 0x7FFFFFFF
                and args.sample_tick is not None and 0 <= args.sample_tick <= 0x7FFFFFFF,
                "exact acknowledged U generation/sample tick required")
        binding, result = prepare(client, args.generation, args.sample_tick,
                                  discover_owned_component=discover_owned_component, **deps)
        with args.binding.open("x") as f:
            json.dump(binding, f, indent=2)
            f.write("\n")
    else:
        binding = json.loads(args.binding.read_text())
        require("player_identity" in binding and set(binding["player_identity"]) == set(PLAYER_KEYS), "sample requires an exact prepared native player identity")
        result = capture(client, binding, args.stage, **deps)
    with args.output.open("x") as f:
        json.dump(result, f, indent=2)
        f.write("\n")
    print(json.dumps(result))


if __name__ == "__main__":
    try:
        main()
    except ObservationRefused as error:
        # Parse the already supplied output path without making any extra read.
        output = Path(sys.argv[sys.argv.index("--output") + 1])
        row = dict(qualified=False, refusal=str(error), cause_type=error.cause_type,
                   partial=error.partial, memory_writes=0, inputs_sent=0, time=time.time())
        with output.open("x") as stream:
            json.dump(row, stream, indent=2)
            stream.write("\n")
        print(json.dumps(row))
        raise SystemExit(1)
