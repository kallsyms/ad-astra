#!/usr/bin/env python3
"""Read owned weapon ammunition in the supported PS3 1.24 executable.

Read-only PINE and bounded host-memory discovery; no input or guest calls.
The equipped-slot chain distinguishes zero reserve from an already loaded shot.
"""
import argparse
import json
import math
import time

from rpcs3_ammo_pickups import ABSENT, ENTITY_STRIDE, ENTITY_TABLE, SLOTS, checked_pointer, float_word
from rpcs3_assist_probe import player_snapshot, resolve_component
from rpcs3_transition_state import UUID, verify_peer

SELECTOR_DEFINITION = 0x80A75112
SELECTOR_SCHEMA = 0x808024B2
MAGAZINE_SCHEMA = 0x80802135


def read_weapons(client, owner, selector_handle):
    if client.query_string("uuid") != UUID or client.status()["status"] != "running":
        raise RuntimeError("expected supported running executable")

    def words(address, count):
        checked_pointer(address, count * 4)
        return client.read_many([("read32", address + i * 4) for i in range(count)])

    def word(address):
        return words(address, 1)[0]

    guards = []

    def remember(address, count):
        value = words(address, count)
        guards.append((address, value))
        return value

    components = {}

    def component(handle, expected_owner):
        address = resolve_component(client, handle)
        header = remember(address, 8)
        if header[5] != handle or header[7] != expected_owner:
            raise RuntimeError("weapon component ownership or generation changed")
        components[handle] = address
        return address, header

    table, stride = remember(ENTITY_TABLE, 2)
    if stride != ENTITY_STRIDE:
        raise RuntimeError("unexpected entity table stride")
    checked_pointer(table, stride * 8192)

    def entity(handle):
        if handle == ABSENT:
            raise RuntimeError("missing entity owner")
        address = table + (handle & 0x1FFF) * stride
        if remember(address + 12, 1)[0] != handle:
            raise RuntimeError("entity generation changed")
        return address

    entity(owner)
    selector, header = component(selector_handle, owner)
    if header[0] != SELECTOR_DEFINITION or header[2] != SELECTOR_SCHEMA:
        raise RuntimeError("unsupported owned weapon selector")
    active = remember(selector + 0x100, 1)[0]
    if active not in (0, 1, 2, 3, ABSENT):
        raise RuntimeError("invalid active weapon slot")
    weapons = []
    for slot, name in enumerate(SLOTS):
        weapon_owner = remember(selector + 0x110 + slot * 12, 1)[0]
        if weapon_owner == ABSENT:
            weapons.append(dict(slot=slot, ammo_type=name, equipped=False))
            continue
        weapon_entity = entity(weapon_owner)
        weapon_handle = remember(weapon_entity + 0x78, 1)[0]
        weapon, _ = component(weapon_handle, weapon_owner)
        state_handle = remember(weapon + 0x50, 1)[0]
        state, state_header = component(state_handle, weapon_owner)
        magazine_handle, offset = remember(state + 0x564, 2)
        if offset > 0x10000 or offset % 4:
            raise RuntimeError("unsupported magazine offset")
        magazine_parent, _ = component(magazine_handle, weapon_owner)
        magazine = checked_pointer(magazine_parent + offset, 0x18C)
        magazine_header = remember(magazine, 8)
        if (magazine_header[2] != MAGAZINE_SCHEMA
                or magazine_header[6:8] != [magazine_handle, offset]):
            raise RuntimeError("magazine binding changed or unsupported schema")
        # The observed embedded magazine links directly back to its component.
        # Fail closed for an unexamined composition instead of assuming a base.
        parent_delta = magazine_header[3]
        if parent_delta & 0x80000000:
            parent_delta -= 1 << 32
        if magazine + 12 + parent_delta != magazine_parent:
            raise RuntimeError("unsupported magazine parent relationship")
        magazine_capacity = float_word(word(magazine + 0xA4))
        total_capacity = float_word(word(magazine + 0xCC))
        reserve, loaded = words(magazine + 0x184, 2)
        if (any(not math.isfinite(v) or not 0 <= v <= 1000000
                for v in (magazine_capacity, total_capacity))
                or max(reserve, loaded) > 1000000):
            raise RuntimeError("invalid ammunition counts or capacity")
        weapons.append(dict(slot=slot, ammo_type=name, equipped=True,
                            weapon_owner=weapon_owner, weapon_handle=weapon_handle,
                            state_handle=state_handle, definition=f"{state_header[0]:08x}",
                            magazine_handle=magazine_handle, magazine_offset=offset,
                            magazine_address=magazine, loaded=loaded, reserve=reserve,
                            magazine_capacity=magazine_capacity,
                            total_capacity_stat=total_capacity))
    for handle, address in components.items():
        if resolve_component(client, handle) != address:
            raise RuntimeError("component compacted during observation")
    if any(words(address, len(value)) != value for address, value in guards):
        raise RuntimeError("weapon ownership or equipment changed during observation")
    if client.query_string("uuid") != UUID or client.status()["status"] != "running":
        raise RuntimeError("game lifecycle changed during observation")
    return dict(timestamp=time.time(), uuid=UUID, owner=owner,
                selector_handle=selector_handle, active_slot=active, weapons=weapons,
                scope="Guarded ownership sample; ammo may change as gameplay runs.")


def main():
    from rpcs3ctl import PineClient
    from rpcs3_vitality_assist import inspect
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--port", type=int, default=28012)
    args = parser.parse_args()
    if args.pid <= 0:
        parser.error("require a positive expected emulator PID")
    verify_peer(args.port, args.pid)
    client = PineClient(port=args.port)
    discovered = inspect(client, SELECTOR_DEFINITION, SELECTOR_SCHEMA, ())
    if discovered["pid"] != args.pid:
        raise RuntimeError("discovery process differs from expected PID")
    player_snapshot(client, discovered["owner"])
    handle = client.read("read32", discovered["component"] + 0x14)
    result = read_weapons(client, discovered["owner"], handle)
    player_snapshot(client, discovered["owner"])
    verify_peer(args.port, args.pid)
    print(json.dumps(dict(pid=args.pid, **result), indent=2))


if __name__ == "__main__":
    main()
