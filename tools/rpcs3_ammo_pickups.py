#!/usr/bin/env python3
"""Observe native PS3 1.24 ammo drops over read-only PINE.

Uses the ammo subsystem's owned component list, not visual color or arbitrary
entity flags. No input, pause, guest calls, inventory edits, or memory writes.
Run beside rpcs3ctl.py in the custom Linux container with its expected PID.
"""
import argparse
import json
import math
import struct
import time

from rpcs3_transition_state import UUID, verify_peer

AMMO_GLOBAL_POINTER = 0x01AD6F1C
AMMO_POOL = 0x01A21CB0
AMMO_INTERFACE_REGISTRY = 0x018C1968
AMMO_INTERFACE = 0x8080225B
ENTITY_TABLE = 0x01A1D9E8
ENTITY_STRIDE = 0xC0
ABSENT = 0xFFFFFFFF
SLOTS = ("primary", "special", "heavy")


def checked_pointer(value, size=4):
    if value < 0x10000 or value + size > 0xBFFFFE00 or value % 4:
        raise RuntimeError("invalid guest pointer")
    return value


def float_word(value):
    return struct.unpack(">f", struct.pack(">I", value))[0]


def read_pickups(client, limit=256):
    if client.query_string("uuid") != UUID:
        raise RuntimeError("unsupported executable UUID")
    if client.status()["status"] not in ("running", "paused"):
        raise RuntimeError("game is not running or paused")

    def words(address, count):
        checked_pointer(address, count * 4)
        return client.read_many([("read32", address + i * 4) for i in range(count)])

    def word(address):
        return words(address, 1)[0]

    if word(AMMO_INTERFACE_REGISTRY) != AMMO_INTERFACE:
        raise RuntimeError("unexpected native ammo interface")
    globals_address = checked_pointer(word(AMMO_GLOBAL_POINTER), 16)
    initial = words(globals_address, 4)
    pool = words(AMMO_POOL, 10)
    entries, stride, capacity, mask = pool[2], pool[3], pool[4], pool[9]
    # This is a24-byte indirection slot, not the component body's size.
    if stride != 0x18 or not 1 <= capacity <= 8192:
        raise RuntimeError("unexpected ammo indirection pool")
    checked_pointer(entries, stride * capacity)
    entity_table, entity_stride = words(ENTITY_TABLE, 2)
    if entity_stride != ENTITY_STRIDE:
        raise RuntimeError("unexpected entity table stride")
    checked_pointer(entity_table, entity_stride * 8192)
    handle = initial[3]
    seen = set()
    pickups = []
    while handle != ABSENT:
        if handle in seen:
            raise RuntimeError("ammo list cycle")
        if len(pickups) >= limit or handle & 0x1FFF >= capacity:
            raise RuntimeError("ammo list exceeds inspection bound")
        seen.add(handle)
        slot_address = entries + (handle & 0x1FFF) * stride
        indirect = word(slot_address + 8)
        component = checked_pointer((slot_address - (indirect & mask)) & ABSENT, 0x1D8)
        header = words(component, 8)
        if header[5] != handle:
            raise RuntimeError("ammo component generation changed")
        owner = header[7]
        if owner == ABSENT:
            raise RuntimeError("ammo component has no entity owner")
        ammo_slot, fraction_bits, unknown_1d0, next_handle = words(component + 0x1C8, 4)
        fraction = float_word(fraction_bits)
        if ammo_slot >= len(SLOTS) or not math.isfinite(fraction) or fraction < 0:
            raise RuntimeError("invalid native ammo state")
        entity = entity_table + (owner & 0x1FFF) * entity_stride
        entity_header = words(entity, 4)
        if entity_header[3] != owner:
            raise RuntimeError("ammo entity generation changed")
        position = [float_word(v) for v in words(entity + 0x90, 3)]
        if any(not math.isfinite(v) or abs(v) >= 10000 for v in position):
            raise RuntimeError("invalid pickup position")
        if (word(slot_address + 8) != indirect or words(component, 8) != header
                or word(entity + 12) != owner or word(component + 0x1D4) != next_handle):
            raise RuntimeError("ammo ownership changed during sample")
        pickups.append(dict(component_handle=handle, component_address=component,
                            definition_handle=f"{header[0]:08x}", owner=owner,
                            entity_flags=f"{entity_header[1]:08x}",
                            ammo_slot=ammo_slot, ammo_type=SLOTS[ammo_slot],
                            remaining_fraction=fraction, position=position,
                            unknown_1d0=f"{unknown_1d0:08x}"))
        handle = next_handle
    final = words(globals_address, 4)
    stable = (initial == final and word(AMMO_GLOBAL_POINTER) == globals_address
              and words(AMMO_POOL, 10) == pool
              and words(ENTITY_TABLE, 2) == [entity_table, entity_stride])
    observed_counts = [sum(p["ammo_slot"] == slot for p in pickups) for slot in range(3)]
    stable = stable and observed_counts == final[:3]
    if client.query_string("uuid") != UUID or client.status()["status"] not in ("running", "paused"):
        raise RuntimeError("game lifecycle changed during sample")
    return dict(timestamp=time.time(), uuid=UUID, stable=stable,
                counts=dict(zip(SLOTS, final[:3])), pickups=pickups,
                scope="Positions identify drops; they are not verified teleport landing points.")


def main():
    from rpcs3ctl import PineClient
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--port", type=int, default=28012)
    parser.add_argument("--limit", type=int, default=256)
    args = parser.parse_args()
    if args.pid <= 0 or not 1 <= args.limit <= 8192:
        parser.error("require positive PID and limit1..8192")
    verify_peer(args.port, args.pid)
    result = read_pickups(PineClient(port=args.port), args.limit)
    verify_peer(args.port, args.pid)
    print(json.dumps(dict(pid=args.pid, **result), indent=2))


if __name__ == "__main__":
    main()
