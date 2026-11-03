#!/usr/bin/env python3
"""Read one exact owned player's received, assembled and materialized stats.

Private source canary only. No guest calls, input, writes or control mutation.
Run inside the assigned client with the existing standard tools on PYTHONPATH.
"""

import argparse
import json
import math
from pathlib import Path
import struct
import time

from rpcs3_ammo_pickups import checked_pointer
from rpcs3_transition_state import UUID, verify_peer
from rpcs3ctl import PineClient


CHARACTER = 0x200000000EF35EC8
PRIMARY = 0x60000019D4484597
POOL_POINTER = 0x01B29450
RESOURCE_POINTER = 0x01AD5FA4


def signed32(value):
    return value - (1 << 32) if value & 0x80000000 else value


def stat_rows(words):
    if len(words) != 32:
        raise RuntimeError("require the exact sixteen native stat pairs")
    rows = []
    for index in range(16):
        code = words[index * 2] >> 24
        code = code - 256 if code >= 128 else code
        rows.append({"index": code, "value": signed32(words[index * 2 + 1])})
    return rows


def sample(client):
    guards = []

    def words(address, count, hold=False):
        checked_pointer(address, count * 4)
        values = client.read_many([("read32", address + index * 4) for index in range(count)])
        if hold:
            guards.append((address, values))
        return values

    def key(address, hold=False):
        values = words(address, 2, hold)
        return (values[0] << 32) | values[1]

    resource_manager = words(RESOURCE_POINTER, 1, True)[0]
    checked_pointer(resource_manager, 0x49400)
    descriptor_address = resource_manager + 0x49398 + 0x10
    descriptor = words(descriptor_address, 4, True)
    offset, count, stride, schema = descriptor
    count &= 0xFFFF
    if schema != 0x808017FD or stride != 0x908 or not 1 <= count <= 64:
        raise RuntimeError("unexpected role 0/class 1 descriptor: " + json.dumps(descriptor))
    offset = signed32(offset)
    if offset == -1:
        raise RuntimeError("role 0/class 1 has no native records")
    resource_base = resource_manager + 0x40A0 + offset
    checked_pointer(resource_base, count * stride)
    world_matches = [resource_base + index * stride for index in range(count)
                     if key(resource_base + index * stride, True) == CHARACTER]
    if len(world_matches) != 1:
        raise RuntimeError("require one exact native World character record")
    world = world_matches[0]
    world_vector = words(world + 0x30 + 0x748, 32, True)

    pool = words(POOL_POINTER, 1, True)[0]
    bitmap, storage, pool_stride, capacity = words(pool, 4, True)
    if pool_stride != 0x2930 or not 1 <= capacity <= 128:
        raise RuntimeError("unexpected exact player pool stride/capacity")
    checked_pointer(storage, capacity * pool_stride)
    bits = words(bitmap, (capacity + 31) // 32, True)
    matches = []
    for index in range(capacity):
        if not bits[index // 32] & (1 << (index % 32)):
            continue
        record = storage + index * pool_stride
        if key(record + 0x718, True) == CHARACTER:
            matches.append((index, record))
    if len(matches) != 1:
        raise RuntimeError("require one active player record with the exact character key")
    index, record = matches[0]
    generation = words(record, 1, True)[0] >> 16
    handle = (generation << 16) | index
    account_key = key(record + 0x710, True)
    primary_key = key(record + 0x1890, True)
    if primary_key != PRIMARY:
        raise RuntimeError("materialized Primary runtime key differs from the held Marshal")
    assembled_vector = words(record + 0x840 + 0xB50, 32, True)
    rating_word = words(record + 0x1B90, 1, True)[0]
    rating = struct.unpack(">f", struct.pack(">I", rating_word))[0]
    if not math.isfinite(rating) or rating < 0:
        raise RuntimeError("materialized Attack rating is absent or invalid")
    for address, expected in guards:
        if words(address, len(expected)) != expected:
            raise RuntimeError("native ownership, generation, descriptor or sampled value changed")
    return {
        "timestamp": time.time(), "character_key": f"{CHARACTER:016x}",
        "primary_runtime_key": f"{primary_key:016x}",
        "resource_manager": resource_manager, "descriptor_address": descriptor_address,
        "descriptor_words": descriptor, "native_world_record": world,
        "world_primary_native_words": world_vector, "world_primary_stats": stat_rows(world_vector),
        "pool_manager": pool, "player_record": record, "player_handle": handle,
        "pool_index": index, "generation": generation,
        "account_key": f"{account_key:016x}",
        "assembled_primary_native_words": assembled_vector,
        "assembled_primary_stats": stat_rows(assembled_vector),
        "world_and_assembled_vectors_equal": world_vector == assembled_vector,
        "materialized_attack_rating_word": f"{rating_word:08x}",
        "materialized_attack_rating": rating,
        "all_sampled_readbacks_held": True,
        "scope": "Read-only exact-key native source/precedence observation; no visual or damage result.",
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--port", type=int, default=28012)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.pid <= 0 or args.output.exists():
        parser.error("require a positive owned PID and a new output path")
    verify_peer(args.port, args.pid)
    client = PineClient(port=args.port)
    if client.query_string("uuid") != UUID or client.status()["status"] != "running":
        raise RuntimeError("require the exact supported running executable")
    result = sample(client)
    if client.query_string("uuid") != UUID or client.status()["status"] != "running":
        raise RuntimeError("native game lifecycle changed during source observation")
    verify_peer(args.port, args.pid)
    with args.output.open("x") as stream:
        stream.write(json.dumps({"pid": args.pid, "uuid": UUID, **result}, indent=2) + "\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
