#!/usr/bin/env python3
"""Exact cached Lair F34 read, including while dead. No input or guest write."""
import argparse
import json
import math
from pathlib import Path
import struct
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3_assist_probe import process_identity
from rpcs3_memory import pose_snapshot
from rpcs3_respawn_state import inspect as respawn_status
from rpcs3_sensor_catalog import catalog
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient

HEADERS = {16: [0x80CD0D0E, 0x650, 0x8080074C], 34: [0x80CD0D0C, 0x168, 0x808003AC]}


def resolve(client, handle):
    if not 0 <= handle < 0x80000000:
        raise RuntimeError("only a captured positive runtime handle is supported")
    root = client.read("read32", client.read("read32", 0x01896D50))
    table = root + ((handle >> 13) & 0x3FF) * 64
    data, stride, mask = client.read_many([("read32", table + offset) for offset in (0x10, 0x30, 0x34)])
    if not 0 < stride <= 1 << 20:
        raise RuntimeError("invalid captured runtime slot stride")
    slot = data + (handle & 0x1FFF) * stride
    return slot - (client.read("read32", slot + 8) & mask)


def binding(client, entry, family):
    resource, sensor = entry["resource_address"], entry["sensor_address"]
    if client.read_many([("read32", resource + 4*i) for i in range(3)]) != HEADERS[family]:
        raise RuntimeError("captured controller header changed")
    handle = client.read("read32", resource + 0x104)
    if resolve(client, entry["resource_handle"]) + entry["resource_offset"] != resource or resolve(client, handle) != sensor:
        raise RuntimeError("captured resource/sensor mapping changed")
    schema = lambda value: 0xFFFFFFFF if value is None else int(value, 16)
    expected = [0x4786C0E0, (family << 24) | entry["index"], schema(entry["sense_schema"]), schema(entry["auth_schema"])]
    if client.read_many([("read32", sensor + 4*i) for i in range(4)]) != expected:
        raise RuntimeError("captured sensor identity changed")
    if client.read("read8", sensor + 0x15):
        raise RuntimeError("captured sensor lost initial authority")
    return handle


def snapshot(client, qualified, expected=None):
    identity = list(process_identity())
    if identity != qualified["process"]:
        raise RuntimeError("tracked process lifetime changed")
    verify_peer(28012, identity[0])
    current = client.read("read32", 0x01ABC8AC)
    if current != qualified["current_pointer"] or client.read("read32", current + 0x90) != 152:
        raise RuntimeError("actual Current152 changed")
    handles = {f: binding(client, qualified["entries"][str(f)], f) for f in (16, 34)}
    life, wipe = [qualified["entries"][str(f)]["resource_address"] for f in (16, 34)]
    if client.read("read8", life + 0x108) != 3 or client.read("read32", life + 0x114) != 19:
        raise RuntimeError("Playing/map19 lifetime changed")
    flags = client.read_many([("read8", wipe + offset) for offset in (0x108, 0x109, 0x10A, 0x10C)])
    words = client.read_many([("read32", wipe + offset) for offset in (0x110, 0x114, 0x118, 0x11C, 0x120, 0x124)])
    signed = lambda word: word - (1 << 32) if word >= 1 << 31 else word
    timer = dict(zip(("min", "max", "elapsed", "remaining", "sample", "rate_word"), [signed(w) for w in words]))
    timer["rate"] = struct.unpack(">f", struct.pack(">I", words[-1]))[0]
    cache = respawn_status(client, process_identity)
    camera = pose_snapshot(client)
    if camera["player_index"] != 0 or not all(math.isfinite(v) for key in ("position", "velocity", "forward", "up") for v in camera[key]):
        raise RuntimeError("invalid selected local camera")
    if expected is not None and (flags[3] != 1 or timer["remaining"] != expected or timer["rate"] != 0 or timer["elapsed"] != 0
            or not cache["timer_running"] or cache["timer_total"] < 2 or abs(cache["timer_remaining"] - expected/10) > 0.08):
        raise RuntimeError("non-aging countdown/cache refusal: " + json.dumps(dict(expected=expected, flags=flags, timer=timer, cache=cache)))
    if list(process_identity()) != identity or client.read("read32", 0x01ABC8AC) != current:
        raise RuntimeError("process/current changed during read")
    if handles != {f: binding(client, qualified["entries"][str(f)], f) for f in (16, 34)}:
        raise RuntimeError("runtime sensor link changed during read")
    return dict(time_unix=time.time(), process=identity, current=152, flags=flags, timer=timer, cache=cache,
                camera=camera, sensor_handles=handles, memory_writes=0, inputs_sent=0)


def prepare(client):
    entries = {}
    loaded = catalog(client)
    for family, index in ((16, 3), (34, 1)):
        matches = [e for e in loaded["sensors"] if (e["key"], e["variant"], e["index"]) == ("4786c0e0", family, index)]
        if len(matches) != 1 or matches[0]["initial_pending"]:
            raise RuntimeError("one initialized exact common controller required")
        entry = dict(matches[0])
        # Native catalog reports the component base plus its registered offset.
        entry["resource_offset"] = entry["resource_address"] - resolve(client, entry["resource_handle"])
        if not 0 <= entry["resource_offset"] <= 65536:
            raise RuntimeError("resource registration offset out of bounds")
        entries[str(family)] = entry
    result = dict(process=list(process_identity()), current_pointer=client.read("read32", 0x01ABC8AC), entries=entries)
    result["before_death"] = snapshot(client, result)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("prepare", "read", "wait"))
    parser.add_argument("--qualification", type=Path, required=True)
    parser.add_argument("--expected", type=int, choices=(10, 20))
    parser.add_argument("--seconds", type=float, default=60)
    args = parser.parse_args()
    client = PineClient(28012)
    if args.mode == "prepare":
        result = prepare(client)
        with args.qualification.open("x") as stream:
            json.dump(result, stream, indent=2)
    else:
        qualification = json.loads(args.qualification.read_text())
        stop = time.monotonic() + min(90, max(0, args.seconds))
        while True:
            result = snapshot(client, qualification)
            # The initial death camera5 normally changes to the observed
            # Waiting to Revive camera1. Qualify that stage before capture;
            # keep every existing process/binding/timer guard unchanged.
            ready = result["flags"][3] == 1 and result["camera"]["camera_mode"] == 1
            if args.mode == "read" or ready:
                if args.expected is not None:
                    result = snapshot(client, qualification, args.expected)
                break
            if time.monotonic() >= stop:
                raise TimeoutError("no natural checkpoint countdown within bounded wait")
            time.sleep(0.12)
    print(json.dumps(result), flush=True)


if __name__ == "__main__":
    main()
