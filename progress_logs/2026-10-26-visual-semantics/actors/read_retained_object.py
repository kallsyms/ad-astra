#!/usr/bin/env python3
"""Read one source-pinned F4 controller, including a genuinely absent binding."""
import argparse
import json
from pathlib import Path
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_interaction_target import UUID, read_target
from rpcs3_sensor_catalog import catalog
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--pid", type=int, required=True)
parser.add_argument("--guardian", type=lambda s: int(s, 0), required=True)
parser.add_argument("--index", type=int, required=True)
parser.add_argument("--config", type=lambda s: int(s, 16), required=True)
parser.add_argument("--output", type=Path, required=True)
args = parser.parse_args()
identity = process_identity()
if identity[0] != args.pid:
    raise RuntimeError("owned emulator process changed")
verify_peer(28012, args.pid)
client = PineClient(28012)
if client.query_string("uuid") != UUID:
    raise RuntimeError("wrong executable")
player_snapshot(client, args.guardian)
snapshot = catalog(client)
matches = [e for e in snapshot["sensors"] if (e["key"], e["variant"], e["index"]) == ("4c63792c", 4, args.index)]
if len(matches) != 1:
    raise RuntimeError("expected one current authored F4 controller")
entry = matches[0]
if entry["initial_pending"] or entry["activity"] != 19:
    raise RuntimeError("wrong activity or pending initialization")
resource, sensor = entry["resource_address"], entry["sensor_address"]
words = lambda a, n: client.read_many([("read32", a + 4 * i) for i in range(n)])
header, sensor_header = words(resource, 3), words(sensor, 4)
if header != [args.config, 0x334, 0x808007DD] or sensor_header != [0x4C63792C, 0x04000000 | args.index, 0x80800387, 0x808007D9]:
    raise RuntimeError("source-pinned controller layout differs")
sensor_handle = client.read("read32", resource + 0x104)
authority_generation = client.read("read32", resource + 0x110)
enabled = client.read("read8", resource + 0x114)
sensed = words(resource + 0x1F0, 5)
owner = client.read("read32", resource + 0x2E4)
if authority_generation > 0x7FFFFFFF or enabled not in (0, 1):
    raise RuntimeError("invalid native authority")
target = read_target(client, entry, args.config) if owner != 0xFFFFFFFF else None
if (words(resource, 3) != header or words(sensor, 4) != sensor_header
        or client.read("read32", resource + 0x104) != sensor_handle
        or client.read("read32", resource + 0x110) != authority_generation
        or client.read("read8", resource + 0x114) != enabled
        or words(resource + 0x1F0, 5) != sensed
        or client.read("read32", resource + 0x2E4) != owner
        or client.read("read16", 0x01A1DEC0) != snapshot["activity_registry"]):
    raise RuntimeError("controller lifetime changed during read")
player_snapshot(client, args.guardian)
if process_identity() != identity:
    raise RuntimeError("emulator lifetime changed during read")
result = dict(timestamp=time.time(), pid=args.pid, guardian=args.guardian, entry=entry,
              controller_header=header, authority_generation=authority_generation,
              enabled=bool(enabled), sensed_words=sensed, bound_entity_handle=f"{owner:08x}",
              target=target, absence_is_death=False, safe_player_landing=False)
with args.output.open("x") as stream:
    json.dump(result, stream, indent=2)
    stream.write("\n")
print(json.dumps(result, indent=2))
