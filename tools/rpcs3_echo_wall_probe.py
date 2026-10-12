#!/usr/bin/env python3
"""One read-only Echo wall allocation snapshot under exact process/player guards.

No controls, guest calls, memory writes, retries, unit/body/bone follows or
safe-clearance claims. Native qualification of the wall-specific path is pending.
"""
import argparse
import json
import math
from pathlib import Path
import struct
import time

from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_interaction_target import read_target
from rpcs3_sensor_catalog import catalog
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient


UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
REGISTRY = 0x9A907E17
# F4 controller, logical F22 controller, placed physical component.
WALLS = ((1, 0x80FEAAAC, 45, 0x80FEAA1B, 0x80FEAAFF),
         (2, 0x80FEAAAE, 46, 0x80FEAA1C, 0x80FEAB06))
PHYSICAL_OFFSETS = (0x78, 0x80, 0x190, 0x198, 0x3E0, 0x3F0, 0x14, 0x1C)


def bounded(address, length=4):
    if address % 4 or length <= 0 or not 0x10000 <= address <= 0x70000000 - length:
        raise RuntimeError("bounded guest pointer guard failed")
    return address


class Reader:
    def __init__(self, client):
        self.client = client

    def word(self, address):
        return self.client.read("read32", bounded(address))

    def words(self, address, count):
        bounded(address, count * 4)
        return self.client.read_many([("read32", address + 4 * index) for index in range(count)])

    def binding(self, reference, expected_config):
        marker, handle = reference
        if handle == 0xFFFFFFFF:
            if marker != 0xFFFFFFFF:
                raise RuntimeError("unsupported partial empty binding")
            return None
        index, slot_index = (handle >> 13) & 0x3FF, handle & 0x1FFF
        allocation_root = bounded(self.word(0x01896D4C), 0x14)
        allocation_base = self.word(allocation_root)
        # Native00bee098 uses u32 element4, hence +0x10, not +4.
        allocation_stride = self.word(allocation_root + 0x10)
        if not 0 < allocation_stride <= 4096:
            raise RuntimeError("unsupported allocation stride")
        table = bounded(allocation_base + index * allocation_stride, 0x1C)
        metadata = bounded(self.word(table + 0x18), 0x20)
        description, data, marker_offset, marker_stride = [self.word(metadata + offset) for offset in (0, 8, 0x18, 0x1C)]
        bounded(description, 0x20)
        capacity = self.client.read("read16", description + 0x1C)
        if (not 0x60000000 <= data < 0x68000000 or slot_index >= capacity
                or not 0 < marker_stride <= 1 << 20):
            raise RuntimeError("allocation metadata or capacity guard failed")
        marker_address = bounded(data + marker_offset + slot_index * marker_stride)
        if not 0x60000000 <= marker_address <= 0x68000000 - 4 or self.word(marker_address) != marker:
            raise RuntimeError("bound allocation lifetime marker changed")

        resource_root = bounded(self.word(0x01896D50))
        tables = bounded(self.word(resource_root))
        pool = bounded(tables + index * 64, 64)
        pool_data, pool_stride, mask = [self.word(pool + offset) for offset in (0x10, 0x30, 0x34)]
        if not 0x60000000 <= pool_data < 0x68000000 or not 0 < pool_stride <= 1 << 20:
            raise RuntimeError("unsupported physical resource pool")
        slot = bounded(pool_data + slot_index * pool_stride, 12)
        if not 0x60000000 <= slot <= 0x68000000 - 12:
            raise RuntimeError("physical resource slot outside arena")
        component = (slot - (self.word(slot + 8) & mask)) & 0xFFFFFFFF
        if (component % 16 or not 0x60000000 <= component <= 0x68000000 - 0x400
                or self.words(component, 3) != [expected_config, 0x4B4, 0x808025E3]
                or self.word(component + 0x14) != handle):
            raise RuntimeError("physical component identity or generation changed")
        return {"reference": reference, "component": component, "marker_address": marker_address,
                "header": self.words(component, 3), "resource_handle": handle}

    def physical_state(self, binding):
        values = [self.word(binding["component"] + offset) for offset in PHYSICAL_OFFSETS]
        floats = [struct.unpack(">f", struct.pack(">I", value))[0] for value in values[:4]]
        if not all(math.isfinite(value) and 0 <= value <= 1 for value in floats):
            raise RuntimeError("unsupported physical current or target value")
        if values[6] != binding["resource_handle"]:
            raise RuntimeError("physical resource lifetime changed")
        return {"words": [f"{value:08x}" for value in values],
                "power_current": floats[0], "power_target": floats[1],
                "motion_current": floats[2], "motion_target": floats[3],
                "owner": values[7]}


def select(snapshot, variant, index):
    rows = [row for row in snapshot["sensors"]
            if row["key"] == f"{REGISTRY:08x}" and row["variant"] == variant and row["index"] == index]
    if len(rows) != 1:
        raise RuntimeError("one exact loaded wall sensor required")
    entry = rows[0]
    schemas = ("80800387", "808007d9") if variant == 4 else ("80803167", "80803217")
    if (entry["activity"] != 25 or entry["initial_pending"] or entry["update_pending"]
            or (entry["sense_schema"], entry["auth_schema"]) != schemas):
        raise RuntimeError("wall schema, activity or readiness changed")
    return entry


def snapshot(client, context):
    reader = Reader(client)
    before_context = context()
    before_catalog = catalog(client)
    results = []
    for object_index, object_config, device_index, device_config, physical_config in WALLS:
        object_entry = select(before_catalog, 4, object_index)
        device_entry = select(before_catalog, 22, device_index)
        object_resource, object_sensor = object_entry["resource_address"], object_entry["sensor_address"]
        device_resource, device_sensor = device_entry["resource_address"], device_entry["sensor_address"]
        object_header = [object_config, 0x334, 0x808007DD]
        device_header = [device_config, 0x1C0, 0x8080297B]
        object_identity = [REGISTRY, 0x04000000 | object_index, 0x80800387, 0x808007D9]
        device_identity = [REGISTRY, 0x16000000 | device_index, 0x80803167, 0x80803217]
        if (reader.words(object_resource, 3) != object_header or reader.words(device_resource, 3) != device_header
                or reader.words(object_sensor, 4) != object_identity or reader.words(device_sensor, 4) != device_identity):
            raise RuntimeError("exact wall config or view identity changed")
        sensed = reader.words(object_resource + 0x1F0, 5)
        object_owner = reader.word(object_resource + 0x2E4)
        handles = [reader.word(address + 0x104) for address in (object_resource, device_resource)]
        logical = reader.words(device_resource + 0x158, 8)
        binding = reader.binding(logical[6:], physical_config)
        target = None
        if object_owner != 0xFFFFFFFF:
            target = read_target(client, object_entry, object_config)
            if not target["sensed_has_live_entity"] or target["sensed_selected_placement"] != 0:
                raise RuntimeError("wall object is not the current live authored placement")
        physical_before = reader.physical_state(binding) if binding else None
        if binding and (target is None or physical_before["owner"] != object_owner):
            raise RuntimeError("bound physical and F4 wall owners differ")
        physical_after = reader.physical_state(binding) if binding else None
        if (reader.words(object_resource, 3) != object_header or reader.words(device_resource, 3) != device_header
                or reader.words(object_sensor, 4) != object_identity or reader.words(device_sensor, 4) != device_identity
                or reader.words(object_resource + 0x1F0, 5) != sensed or reader.word(object_resource + 0x2E4) != object_owner
                or [reader.word(address + 0x104) for address in (object_resource, device_resource)] != handles
                or reader.words(device_resource + 0x158, 8) != logical
                or reader.binding(logical[6:], physical_config) != binding
                or (target is not None and read_target(client, object_entry, object_config) != target)):
            raise RuntimeError("wall controller, allocation or owner changed during read")
        results.append({"object_index": object_index, "device_index": device_index,
                        "object_entry": object_entry, "device_entry": device_entry,
                        "object_sense_words": [f"{value:08x}" for value in sensed],
                        "object_owner": f"{object_owner:08x}", "object_target": target,
                        "logical_words": [f"{value:08x}" for value in logical],
                        "binding": binding, "physical_before": physical_before, "physical_after": physical_after,
                        "coherent_state": physical_before == physical_after,
                        "bound_empty": binding is None})
    after_catalog = catalog(client)
    if before_catalog["activity_registry"] != after_catalog["activity_registry"] or context() != before_context:
        raise RuntimeError("activity or guardian lifetime changed")
    for result in results:
        if (select(after_catalog, 4, result["object_index"]) != result["object_entry"]
                or select(after_catalog, 22, result["device_index"]) != result["device_entry"]):
            raise RuntimeError("wall sensor lifetime changed")
    return {"time": time.time(), "current": 200, "identity_qualified": True,
            "results": results, "writes": 0, "inputs_sent": 0,
            "safe_party_clearance_proven": False, "motion_polarity_known": False,
            "unit_body_or_bone_followed": False}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--starttime", type=int, required=True)
    parser.add_argument("--guardian", type=lambda value: int(value, 0), required=True)
    parser.add_argument("--ipc-port", type=int, default=28012)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.pid <= 0 or args.starttime <= 0 or not 0 < args.guardian < 0xFFFFFFFF or not 0 < args.ipc_port < 65536:
        parser.error("positive process lifetime, full guardian owner and valid IPC port required")
    # Exclusive create precedes any peer or guest-memory access.
    with args.output.open("x") as output:
        try:
            client = PineClient(args.ipc_port)

            def context():
                verify_peer(args.ipc_port, args.pid)
                if process_identity() != (args.pid, args.starttime):
                    raise RuntimeError("owned process lifetime changed")
                if (client.query_string("uuid") != UUID or client.query_string("id") != "NPUB31202"
                        or client.query_string("game-version") != "01.24" or client.status()["status"] != "running"):
                    raise RuntimeError("owned executable or lifecycle changed")
                reader = Reader(client)
                outer = bounded(reader.word(0x01ABC8AC), 0x94)
                if reader.word(outer + 0x90) != 200:
                    raise RuntimeError("Tracker Current200 required")
                actor, owner = player_snapshot(client, args.guardian)
                return outer, actor["address"], owner

            result = snapshot(client, context)
            result.update(pid=args.pid, starttime=args.starttime, guardian=args.guardian, uuid=UUID)
            json.dump(result, output, indent=2)
            output.write("\n")
        except Exception as exc:
            json.dump({"guard_stop": str(exc), "writes": 0, "inputs_sent": 0}, output, indent=2)
            output.write("\n")
            raise


if __name__ == "__main__":
    main()
