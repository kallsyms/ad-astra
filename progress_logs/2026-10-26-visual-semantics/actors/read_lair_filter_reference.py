#!/usr/bin/env python3
"""Read the exact owned Refinery console and its external-filter cache."""
import argparse
import json
from pathlib import Path
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3_assist_probe import player_snapshot, process_identity, resolve_component
from rpcs3_interaction_target import UUID, read_target
from rpcs3_memory import pose_snapshot
from rpcs3_sensor_catalog import catalog
from rpcs3_transition_state import verify_peer
from rpcs3_vitality_assist import discover_owned_component
from rpcs3ctl import PineClient


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--pid", required=True, type=int)
parser.add_argument("--start-ticks", required=True, type=int)
parser.add_argument("--guardian", required=True, type=lambda value: int(value, 0))
parser.add_argument("--component-handle", type=lambda value: int(value, 0))
parser.add_argument("--expected-owner", type=lambda value: int(value, 0))
parser.add_argument("--binding", type=Path)
parser.add_argument("--reference", choices=("authored", "null"), required=True)
parser.add_argument("--required", choices=(0, 1), default=1, type=int)
parser.add_argument("--output", required=True, type=Path)
args = parser.parse_args()
identity = process_identity()
if identity != (args.pid, args.start_ticks):
    raise RuntimeError("owned emulator lifetime changed")
verify_peer(28012, args.pid)
client = PineClient(28012)
if client.query_string("uuid") != UUID:
    raise RuntimeError("wrong gameplay executable")
player, guardian = player_snapshot(client, args.guardian)
pose = pose_snapshot(client)
director = client.read("read32", 0x01ABC8AC)
current = client.read("read32", director + 0x90)
if current != 152:
    raise RuntimeError("not the qualified Refinery Current")
if args.binding:
    binding = json.loads(args.binding.read_text())
    entry = binding["entry"]
else:
    snapshot = catalog(client)
    entry, = [entry for entry in snapshot["sensors"]
              if (entry["key"], entry["variant"], entry["index"]) == ("4c63792c", 4, 66)]
if entry["activity"] != 19 or entry["initial_pending"]:
    raise RuntimeError("wrong map slice-set or pending controller")
target = read_target(client, entry, 0x80CB9304)
owner = int(target["entity_handle"], 16)
if args.expected_owner is not None and owner != args.expected_owner:
    raise RuntimeError("console entity lifetime changed")
resource, sensor = entry["resource_address"], entry["sensor_address"]


def words(address, count):
    return client.read_many([("read32", address + 4 * index) for index in range(count)])


header = words(resource, 3)
if header != [0x80CB9304, 0x334, 0x808007DD]:
    raise RuntimeError("source console resource differs")
if words(sensor, 4) != [0x4C63792C, 0x04000042, 0x80800387, 0x808007D9] or client.read("read32", sensor + 0x3C) != 19:
    raise RuntimeError("pinned controller schema or map changed")
if client.read("read8", sensor + 0x15) or client.read("read8", sensor + 0x42):
    raise RuntimeError("controller initialization/update is pending")
controller = dict(generation=client.read("read32", resource + 0x110),
                  enabled=client.read("read8", resource + 0x114),
                  sensor_handle=client.read("read32", resource + 0x104),
                  sensed=words(resource + 0x1F0, 5))
if args.component_handle is None:
    pid, component = discover_owned_component(client, owner, 0x80AAD784, 0x8080298A)
    if pid != args.pid:
        raise RuntimeError("component discovery changed process")
    handle = client.read("read32", component + 0x14)
else:
    handle = args.component_handle
    component = resolve_component(client, handle)
expected_header = [0x80AAD784, 0x234, 0x8080298A, handle, owner]
component_header = client.read_many([("read32", component + offset) for offset in (0, 4, 8, 0x14, 0x1C)])
if component_header != expected_header or resolve_component(client, handle) != component:
    raise RuntimeError("source component or full owner differs")


def filter_state():
    return dict(required=client.read("read8", component + 0x1B8),
                key=f"{client.read('read32', component + 0x1BC):08x}",
                family=client.read("read8", component + 0x1C0),
                index=client.read("read16", component + 0x1C2))


observed = filter_state()
expected = dict(required=args.required, key="4c63792c", family=33, index=67) if args.reference == "authored" else dict(required=args.required, key="811c9dc5", family=255, index=65535)
after_target = read_target(client, entry, 0x80CB9304)
after_player, after_guardian = player_snapshot(client, args.guardian)
if (process_identity() != identity or after_target["entity_handle"] != target["entity_handle"]
        or words(resource, 3) != header or filter_state() != observed
        or resolve_component(client, handle) != component or guardian != after_guardian
        or client.read_many([("read32", component + offset) for offset in (0, 4, 8, 0x14, 0x1C)]) != component_header):
    raise RuntimeError("binding changed within observation")
result = dict(time=time.time(), pid=args.pid, start_ticks=args.start_ticks, guardian=guardian,
              current=current, player=player, player_after=after_player, pose=pose,
              target=target, controller=controller, entry=entry, component=component,
              component_handle=handle, component_header=component_header,
              native_filter=observed, expected_filter=expected, qualified=observed == expected,
              limit="Read-only source-pinned console/cache observation; screenshots establish prompt behavior separately.")
with args.output.open("x") as output:
    json.dump(result, output, indent=2)
    output.write("\n")
if observed != expected:
    raise RuntimeError("common filter cache does not match the source-qualified expectation; no mutation authorized")
print(json.dumps(dict(output=str(args.output), qualified=True, component_handle=handle)))
