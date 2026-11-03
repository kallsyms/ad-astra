#!/usr/bin/env python3
"""Read the source-qualified Council side shield; never write or send input.

Run beside the maintained RPCS3 tools. The caller must separately bracket its
actual primary Current32, own fresh live F12 and wire ownership observations.
"""
import argparse
import json
import math
from pathlib import Path
import sys
import struct
import time

sys.path.insert(0, "/run/tools")


UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
ABSENT = 0xFFFFFFFF
OBJECT_CONFIG = 0x8108E391
DEVICE_CONFIG = 0x810B107D
DEVICE_SCHEMA = 0x808025E3
DEVICE_DEFINITION_OFFSET = 0x4B4
DEVICE_NATIVE_SIZE = 0x460
CHANNEL_OFFSETS = ((0x78, 0x80, 0x3E0, 0x3E4),
                   (0x2D8, 0x2E0, 0x3E8, 0x3EC),
                   (0x190, 0x198, 0x3F0, 0x3F4))
IDENTITY_FIELDS = ("key", "variant", "index", "resource_handle",
                   "resource_address", "sensor_address", "auth_schema",
                   "sense_schema", "activity")


def words(client, address, count):
    return client.read_many([("read32", address + 4 * i) for i in range(count)])


def door_entry(snapshot):
    matches = [row for row in snapshot["sensors"]
               if (row["key"], row["variant"], row["index"]) == ("f8b8a075", 4, 8)]
    if len(matches) != 1:
        raise RuntimeError("expected exactly one loaded Council side-barrier")
    entry = matches[0]
    if (entry["auth_schema"] != "808007d9" or entry["sense_schema"] != "80800387"
            or entry["activity"] != 4 or entry["initial_pending"] or entry["update_pending"]):
        raise RuntimeError("door schema/activity differs from qualified source")
    return entry


def resource_state(client, entry):
    resource, sensor = entry["resource_address"], entry["sensor_address"]
    if not all(0x60000000 <= value < 0x68000000 - 0x334
               for value in (resource, sensor)):
        raise RuntimeError("door resource/sensor outside observed arena")
    result = dict(resource_header=words(client, resource, 3),
                  sensor_header=words(client, sensor, 4),
                  sensor_handle=client.read("read32", resource + 0x104),
                  activity=client.read("read32", sensor + 0x3C),
                  auth_generation=client.read("read32", resource + 0x110),
                  enabled=client.read("read8", resource + 0x114),
                  sensed=words(client, resource + 0x1F0, 5),
                  entity_reference=words(client, resource + 0x2E0, 2),
                  initial_pending=client.read("read8", sensor + 0x15),
                  update_pending=client.read("read8", sensor + 0x42))
    if (result["resource_header"] != [OBJECT_CONFIG, 0x334, 0x808007DD]
            or result["sensor_header"] != [0xF8B8A075, 0x04000008, 0x80800387, 0x808007D9]
            or result["activity"] != entry["activity"]
            or result["auth_generation"] > 0x7FFFFFFF
            or result["sensed"][0] > 0x7FFFFFFF
            or result["enabled"] not in (0, 1)
            or result["sensed"][1] >> 24 not in (0, 1)):
        raise RuntimeError("door resource identity/layout changed")
    return result


def device_state(client, address, owner, handle, resolve):
    if not 0x60000000 <= address <= 0x68000000 - DEVICE_NATIVE_SIZE or address % 16:
        raise RuntimeError("device outside observed component arena")
    header = words(client, address, 8)
    if (header[:3] != [DEVICE_CONFIG, DEVICE_DEFINITION_OFFSET, DEVICE_SCHEMA]
            or header[5] != handle or header[7] != owner
            or resolve(client, handle) != address):
        raise RuntimeError("device header/owner/resource generation changed")
    channels = []
    for offsets in CHANNEL_OFFSETS:
        raw = client.read_many([("read32", address + offset) for offset in offsets])
        current, target = [struct.unpack(">f", value.to_bytes(4, "big"))[0] for value in raw[:2]]
        if not all(math.isfinite(value) and 0 <= value <= 1 for value in (current, target)):
            raise RuntimeError("device current/target outside native normalized range")
        channels.append(dict(current=current, target=target, revision_raw=raw[2],
                             immediate_revision_raw=raw[3]))
    group = client.read("read32", address + 0x60)
    wrapper = words(client, address + 0x3FC, 8)
    result = dict(channels=channels, group_handle_raw=group,
                  group_handle_present=group != ABSENT,
                  first_update_raw=client.read("read8", address + 0x64),
                  motion_dirty_raw=client.read("read8", address + 0x298),
                  pending_delay_raw=client.read("read32", address + 0x29C),
                  motion_wrapper_raw=wrapper,
                  motion_wrapper_ready=all(wrapper[i] != ABSENT for i in (3, 5, 6)))
    after = words(client, address, 8)
    identity_indices = (0, 1, 2, 5, 7)
    if (any(after[index] != header[index] for index in identity_indices)
            or resolve(client, handle) != address):
        raise RuntimeError("device identity changed during observation")
    result["header_words"] = header
    return result


def capture(client, pid, start_ticks, guardian, activity_registry, *, identity,
            verify_peer, catalog, read_target, discover, resolve, player_snapshot):
    expected = (pid, start_ticks)

    def check_life():
        if identity() != expected:
            raise RuntimeError("emulator PID/start changed")
        if (client.query_string("uuid") != UUID or client.query_string("id") != "NPUB31202"
                or client.query_string("game-version") != "01.24"
                or client.status()["status"] != "running"):
            raise RuntimeError("executable or emulator state changed")
        outer = client.read("read32", 0x01ABC8AC)
        if not 0x10000 <= outer < 0x70000000 - 0x94 or outer % 4:
            raise RuntimeError("invalid native activity controller")
        if client.read("read32", outer + 0x90) != 32:
            raise RuntimeError("actual Council Current32 required")
        actor, owner = player_snapshot(client, guardian)
        if owner != guardian or actor["uuid"] != UUID:
            raise RuntimeError("owned player lifetime changed")

    verify_peer(28012, pid)
    check_life()
    snapshot = catalog(client)
    if snapshot["activity_registry"] != activity_registry:
        raise RuntimeError("native activity registry changed")
    entry = door_entry(snapshot)
    resource = resource_state(client, entry)
    target, observations, component, handle = None, [], None, None
    if resource["entity_reference"][1] != ABSENT:
        target = read_target(client, entry, OBJECT_CONFIG)
        owner = int(target["entity_handle"], 16)
        if owner != resource["entity_reference"][1]:
            raise RuntimeError("door target differs from bracketed bound entity")
        found_pid, component = discover(client, owner, DEVICE_CONFIG, DEVICE_SCHEMA)
        if found_pid != pid:
            raise RuntimeError("component discovery used a different process")
        check_life()
        if not 0x60000000 <= component <= 0x68000000 - DEVICE_NATIVE_SIZE or component % 16:
            raise RuntimeError("discovered device outside observed component arena")
        handle = client.read("read32", component + 0x14)
        for _ in range(2):
            observations.append(device_state(client, component, owner, handle, resolve))
            if read_target(client, entry, OBJECT_CONFIG) != target:
                raise RuntimeError("door bound entity changed")
    if resource_state(client, entry) != resource:
        raise RuntimeError("door authority/entity scope changed")
    fresh = catalog(client)
    final_entry = door_entry(fresh)
    if (fresh["activity_registry"] != activity_registry
            or any(final_entry[key] != entry[key] for key in IDENTITY_FIELDS)
            or client.read("read16", 0x01A1DEC0) != activity_registry):
        raise RuntimeError("door catalog/resource occurrence changed")
    check_life()
    verify_peer(28012, pid)
    return dict(timestamp=time.time(), qualified=True, pid=pid, start_ticks=start_ticks, guardian=guardian,
                uuid=UUID, activity_registry=activity_registry, sensor=entry,
                resource=resource, target=target, device_address=component,
                device_handle=handle, observations=observations,
                device_state_stable=len(observations) == 2 and observations[0] == observations[1],
                bound_entity_present=target is not None, memory_writes=0, inputs_sent=0,
                limits=["Two read-only observations are not an atomic native tick snapshot.",
                        "Current/target evolution is allowed; identity replacement is rejected.",
                        "Group/wrapper fields are raw handles; no handle is followed.",
                        "Resource activity/wire SIM do not establish the native activity-side predicate.",
                        "F4 Enabled does not measure the separate entity device-path authority bit.",
                        "Caller must bracket actual Current32 and own fresh live F12 separately."])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--activity-registry", type=int, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if (args.pid <= 0 or args.start_ticks <= 0 or not 0 < args.guardian < ABSENT
            or not 0 < args.activity_registry <= 1024):
        parser.error("positive exact process lifetime, guardian and activity registry required")
    if args.output.exists():
        raise RuntimeError("refuse existing shield observation")
    from rpcs3ctl import PineClient
    from rpcs3_assist_probe import process_identity, resolve_component, player_snapshot
    from rpcs3_transition_state import verify_peer
    from rpcs3_sensor_catalog import catalog
    from rpcs3_interaction_target import read_target
    from rpcs3_vitality_assist import discover_owned_component
    try:
        result = capture(PineClient(28012), args.pid, args.start_ticks, args.guardian,
                         args.activity_registry, identity=process_identity,
                         verify_peer=verify_peer, catalog=catalog, read_target=read_target,
                         discover=discover_owned_component, resolve=resolve_component,
                         player_snapshot=player_snapshot)
    except Exception as error:
        print(json.dumps(dict(timestamp=time.time(), qualified=False,
                              guard_failure=str(error), memory_writes=0, inputs_sent=0)))
        return 1
    with args.output.open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps({"output": str(args.output), "qualified": result["qualified"],
                      "bound_entity_present": result["bound_entity_present"]}))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
