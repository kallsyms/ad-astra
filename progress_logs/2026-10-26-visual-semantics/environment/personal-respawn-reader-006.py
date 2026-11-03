#!/usr/bin/env python3
"""One owned normal-death counter observation. No guest writes or input."""
import argparse
import importlib.util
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

UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
CODE = {0x0072917C: 0x80630030, 0x007291C0: 0x80630030,
        0x00732DA4: 0x8083000C, 0x007290F8: 0x80630644,
        0x00C07CE0: 0x88630108}
OFFSETS = (0x2C, 0x30, 0x34, 0x5B0, 0x644)


def write_new(path, value):
    with path.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")


def load_owner(path, current):
    spec = importlib.util.spec_from_file_location("personal_respawn_owner", path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    module.CURRENT_SLICE = current
    return module


def f32(word):
    return struct.unpack(">f", word.to_bytes(4, "big"))[0]


def stable_subject(client, binding):
    owner = binding["owner"]
    if (list(process_identity()) != list(owner["process"])
            or client.query_string("uuid") != UUID
            or client.status()["status"] != "running"):
        raise RuntimeError("process/image lifetime changed")
    values = client.read_many([
        ("read32", 0x01A1D714), ("read32", 0x01A1D728), ("read32", 0x01A1D72C),
        ("read64", owner["native_player_row"] + 0x18),
        ("read64", owner["native_player_row"] + 8),
        ("read32", owner["native_player_row"] + 0x4C),
        ("read32", 0x01B294F0), ("read32", owner["local_mapping"] + 0xC),
        ("read32", owner["local_mapping"] + 0xCC),
        ("read32", 0x01B29450), ("read32", owner["data_header"] + 4),
        ("read32", 0x01A1DC7C + 4), ("read32", owner["current_manager"] + 0x110C),
    ])
    expected = [*owner["native_player_roots"], int(owner["character_key_hex"], 16),
                binding["hardware_word"], owner["native_player_datum"],
                owner["local_mapping"], owner["native_player_datum"],
                owner["native_player_datum"], owner["data_header"], owner["data_base"],
                owner["current_manager"], binding["current"]]
    if values != expected:
        raise RuntimeError("owned character/datum/HUD-user mapping/current changed")
    if client.read_many([("read32", a) for a in CODE]) != list(CODE.values()):
        raise RuntimeError("personal-counter native opcode mismatch")
    entry = binding["f34"]
    resource, sensor = entry["resource_address"], entry["sensor_address"]
    for link in binding["runtime_links"]:
        actual = client.read_many([
            ("read32", 0x01896D50), ("read32", link["root"]),
            ("read32", link["table"] + 0x10), ("read32", link["table"] + 0x30),
            ("read32", link["table"] + 0x34), ("read32", link["slot"] + 8),
        ])
        if actual != [link[key] for key in ("root", "tables", "data", "stride", "mask", "indirection")]:
            raise RuntimeError("captured F34 resource/sensor indirection changed")
    expected_sensor = [0x4786C0E0, (34 << 24) | 1, int(entry["auth_schema"], 16)]
    words = client.read_many([("read32", sensor), ("read32", sensor + 4),
                              ("read32", sensor + 12)])
    if (words != expected_sensor or client.read("read8", sensor + 0x15)
            or client.read("read32", resource + 0x104) != binding["sensor_handle"]
            or client.read("read8", resource + 0x108) != 0):
        raise RuntimeError("initialized unrestricted F34 binding changed")


def sample(client, binding):
    started = time.time()
    stable_subject(client, binding)
    owner = binding["owner"]
    record = owner["data_base"] + (owner["native_player_datum"] & 0xFFFF) * 0x2930
    clock = client.read("read32", 0x01AB6710)
    if clock % 4 or not 0x10000 <= clock < 0x70000000 - 0x10:
        raise RuntimeError("native scene-clock pointer invalid")
    requests = [("read32", record + off) for off in OFFSETS]
    requests += [("read32", clock + off) for off in (4, 8, 12)]
    values = client.read_many(requests)
    hz, seconds_word, tick = values[-3:]
    if not 1 <= hz <= 240 or not math.isfinite(f32(seconds_word)) or f32(seconds_word) <= 0:
        raise RuntimeError("native scene-clock scale invalid")
    cache = respawn_status(client, process_identity)
    if cache["restricted"]:
        raise RuntimeError("natural unrestricted-death condition lost")
    camera = pose_snapshot(client)
    if camera["player_index"] != 0:
        raise RuntimeError("selected local user changed")
    # The dead body may retire. Do not require its old actor generation to be
    # live while sampling; retain the exact character/HID/player datum instead.
    actor_owner_word = client.read("read32", owner["native_player_roots"][0]
                                   + 8 + owner["native_player_index"] * 4)
    stable_subject(client, binding)
    if client.read("read32", 0x01AB6710) != clock:
        raise RuntimeError("native clock object changed during non-atomic read")
    return dict(start_unix=started, end_unix=time.time(),
                player_record=record, player_words=dict(zip([f"{x:x}" for x in OFFSETS], values[:5])),
                clock=dict(pointer=clock, hz=hz, seconds_per_tick_word=seconds_word, tick=tick),
                observed_actor_owner_word=actor_owner_word, cache=cache, camera=camera,
                memory_writes=0, inputs_sent=0, non_atomic=True)


def prepare(client, owner_path, current):
    verify_peer(28012, process_identity()[0])
    owner_module = load_owner(owner_path, current)
    owner = owner_module.owner_snapshot(client)
    entries = [e for e in catalog(client)["sensors"]
               if (e["key"], e["variant"], e["index"]) == ("4786c0e0", 34, 1)]
    if len(entries) != 1 or entries[0]["initial_pending"] or entries[0]["auth_schema"] != "808004a4":
        raise RuntimeError("one initialized ordinary common F34 required")
    binding = dict(owner=owner, current=current, f34=entries[0],
                   hardware_word=client.read("read64", owner["native_player_row"] + 8),
                   sensor_handle=client.read("read32", entries[0]["resource_address"] + 0x104))
    binding["runtime_links"] = [owner_module.runtime_resource(client, handle)
                                for handle in (entries[0]["resource_handle"], binding["sensor_handle"])]
    if binding["runtime_links"][1]["resolved"] != entries[0]["sensor_address"]:
        raise RuntimeError("actual initialized F34 sensor resolver disagrees")
    binding["first"] = sample(client, binding)
    return binding


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("prepare", "sample"))
    parser.add_argument("--binding", required=True, type=Path)
    parser.add_argument("--owner-reader", type=Path)
    parser.add_argument("--current", choices=(48, 56), type=int, default=56)
    parser.add_argument("--output", type=Path)
    parser.add_argument("--seconds", type=float, default=90)
    parser.add_argument("--stop-file", type=Path)
    args = parser.parse_args()
    client = PineClient(28012)
    if args.mode == "prepare":
        if args.owner_reader is None:
            parser.error("prepare requires --owner-reader")
        result = prepare(client, args.owner_reader, args.current)
        write_new(args.binding, result)
        print(json.dumps(result), flush=True)
        return
    if args.output is None or not 0 < args.seconds <= 300:
        parser.error("sample requires a new output and seconds in(0,300]")
    binding = json.loads(args.binding.read_text())
    deadline = time.monotonic() + args.seconds
    with args.output.open("x") as stream:
        while True:
            try:
                row = sample(client, binding)
            except Exception as error:
                stream.write(json.dumps(dict(time_unix=time.time(), exception_type=type(error).__name__,
                                             representation=repr(error))) + "\n")
                stream.flush()
                raise
            stream.write(json.dumps(row) + "\n")
            stream.flush()
            if time.monotonic() >= deadline or (args.stop_file is not None and args.stop_file.exists()):
                return
            time.sleep(0.1)


if __name__ == "__main__":
    main()
