#!/usr/bin/env python3
"""Private MapBubble observer: held F34 true and separate expected cache state.

Reuses root144 native/header/owner guards; no memory writes or controller input.
"""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_respawn_state import inspect as respawn_status
from rpcs3_sensor_catalog import catalog
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--pid", type=int, required=True)
parser.add_argument("--guardian", type=int, required=True)
parser.add_argument("--phase", required=True)
parser.add_argument("--expected-map", type=int, choices=(19, 21), required=True)
parser.add_argument("--start-ticks", type=int, required=True)
parser.add_argument("--output-root", type=Path, required=True)
parser.add_argument("--frames", type=int, choices=(2, 4), default=4)
args = parser.parse_args()
if not args.phase.replace("-", "").isalnum():
    parser.error("bounded phase name required")
root = args.output_root / args.phase
root.mkdir(exist_ok=False)
client = PineClient(28012)
identity = tuple(process_identity())
if identity != (args.pid, args.start_ticks):
    raise RuntimeError("wrong tracked emulator")


def observe():
    verify_peer(28012, args.pid)
    if tuple(process_identity()) != identity:
        raise RuntimeError("emulator lifetime changed")
    outer = client.read("read32", 0x01ABC8AC)
    if not 0x10000 <= outer < 0x70000000 - 0x94 or client.read("read32", outer + 0x90) != 152:
        raise RuntimeError("actual Refinery Current152 required")
    player, owner = player_snapshot(client, args.guardian)
    sensors = catalog(client)
    entries = {}
    for family, index in ((16, 3), (34, 1)):
        matches = [r for r in sensors["sensors"] if (r["key"], r["variant"], r["index"]) == ("4786c0e0", family, index)]
        if len(matches) != 1 or matches[0]["initial_pending"] or matches[0]["update_pending"]:
            raise RuntimeError("one ready common lifetime/restriction binding required")
        entries[family] = matches[0]
    lifetime, wipe = entries[16]["resource_address"], entries[34]["resource_address"]
    if entries[34]["auth_schema"] != "808004a4":
        raise RuntimeError("wrong restriction authority schema")
    headers = {str(f): client.read_many([("read32", entries[f]["resource_address"] + 4*i) for i in range(3)]) for f in entries}
    if headers["34"] != [0x80CD0D0C, 0x168, 0x808003AC] or headers["16"] != [0x80CD0D0E, 0x650, 0x8080074C]:
        raise RuntimeError("common controller definition header differs from exact tagged source")
    native = {"lifetime_phase": client.read("read8", lifetime + 0x108),
              "lifetime_map": client.read("read32", lifetime + 0x114),
              "restriction": client.read("read8", wipe + 0x108),
              "unknown01": client.read("read8", wipe + 0x109),
              "unknown02_raw": client.read("read8", wipe + 0x10A),
              "timer_running": client.read("read8", wipe + 0x10C)}
    if native["lifetime_phase"] != 3 or native["lifetime_map"] != args.expected_map or native["restriction"] != 1:
        raise RuntimeError("native lifetime/restriction differs from the qualified source")
    cache = respawn_status(client, process_identity)
    fresh = catalog(client)
    for family, entry in entries.items():
        same = [r for r in fresh["sensors"] if (r["key"], r["variant"], r["index"]) == ("4786c0e0", family, entry["index"])]
        if same != [entry]:
            raise RuntimeError("common sensor lifetime changed during read")
    player_snapshot(client, args.guardian)
    if tuple(process_identity()) != identity:
        raise RuntimeError("emulator changed during read")
    return {"time": time.time(), "process": identity, "guardian": owner, "player": player,
            "current": 152, "entries": entries, "resource_headers": headers,
            "native": native, "cache": cache,
            "limit": "Cached restriction/timer status is not proof of a visible widget. No guest writes or input."}


for attempt in range(15):
    ready = observe()
    if ready["native"]["restriction"] == 1 and ready["cache"]["restricted"] == (args.expected_map == 19):
        break
    time.sleep(0.2)
else:
    raise RuntimeError("native restriction/cache did not reach the requested phase")
samples = []
for index in range(args.frames):
    before = observe()
    if before["native"]["restriction"] != 1 or before["cache"]["restricted"] != (args.expected_map == 19):
        raise RuntimeError("restriction drift before original frame")
    path = root / f"{index:02d}.png"
    subprocess.run([sys.executable, "/run/tools/rpcs3ctl.py", "screenshot", str(path), "--full-screen"],
                   check=True, stdout=subprocess.DEVNULL)
    after = observe()
    if after["native"]["restriction"] != 1 or after["cache"]["restricted"] != (args.expected_map == 19):
        raise RuntimeError("restriction drift after original frame")
    samples.append({"image": path.name, "sha256": hashlib.sha256(path.read_bytes()).hexdigest(),
                    "before": before, "after": after})
    (root / "samples.json").write_text(json.dumps(samples, indent=2) + "\n")
    print(json.dumps({"phase": args.phase, "frame": index, "native_restricted": 1, "expected_map": args.expected_map, "expected_cache_restricted": args.expected_map == 19}), flush=True)
    time.sleep(0.25)
