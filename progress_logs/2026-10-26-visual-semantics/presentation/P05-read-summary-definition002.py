#!/usr/bin/env python3
"""Read one owned current F15 definition and F16 category seed; never write."""

import argparse
import hashlib
import json
import math
from pathlib import Path
import struct
import sys
import time


COMMON = "4786c0e0"
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"


def pointer(value):
    if not 0x10000 <= value < 0xC0000000 or value & 3:
        raise ValueError("invalid aligned guest resource pointer")
    return value


def resolve(client, handle):
    if handle == 0xFFFFFFFF:
        raise ValueError("definition handle is absent")
    u = lambda address: client.read("read32", address)
    tables = pointer(u(pointer(u(0x01896D50))))
    # Native003a4bd8/c0ef64 uses an arithmetic shift. Negative asset
    # references select the extended table bank; runtime header handles
    # commonly use the positive ten-bit bank.
    signed = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = signed >> 13
    bank_mask = ((shifted & 0xFFFFFFFF) >> 18) | 0x3FF
    table = tables + (shifted & bank_mask) * 64
    data = pointer(u(table + 0x10))
    stride, mask = u(table + 0x30), u(table + 0x34)
    if not 0 < stride <= 1 << 20:
        raise ValueError("invalid resource slot stride")
    slot = pointer(data + (handle & 0x1FFF) * stride)
    # Native subfc is followed by clrldi32; asset offsets may wrap across
    # address segments, unlike the small positive header fixtures.
    return pointer((slot - (u(slot + 8) & mask)) & 0xFFFFFFFF)


def select_sensor(catalog, family, index, schema):
    rows = [row for row in catalog["sensors"] if
            (row["key"], row["variant"], row["index"]) == (COMMON, family, index)]
    if len(rows) != 1 or rows[0]["auth_schema"] != schema:
        raise ValueError("current registry lacks the unique exact typed controller")
    return rows[0]


def definition_snapshot(client, catalog, expected_character):
    u = lambda address: client.read("read32", address)
    board = select_sensor(catalog, 15, 0, "808008d0")
    life = select_sensor(catalog, 16, 3, "808008a3")
    board_address = pointer(board["resource_address"])
    life_address = pointer(life["resource_address"])
    for row in (board, life):
        header = resolve(client, u(row["resource_address"] + 0x104))
        if header != row["sensor_address"]:
            raise ValueError("controller header/resource mapping changed")
    state = board_address + 0x110
    if u(state) != 1:
        raise ValueError("this isolated metadata fixture requires one native scoreboard row")
    row_address = state + 0x10
    character = (u(row_address) << 32) | u(row_address + 4)
    if f"{character:016x}" != expected_character:
        raise ValueError("native scoreboard row does not match the selected character")
    statistic_count = u(row_address + 0xC)
    if not 11 <= statistic_count <= 64:
        raise ValueError("native statistic count is not eligible for slot10")
    statistics = [struct.unpack(">f", u(row_address + 0x10 + 4 * i).to_bytes(4, "big"))[0]
                  for i in range(statistic_count)]
    if not all(math.isfinite(value) for value in statistics):
        raise ValueError("nonfinite current statistic")
    handle = u(state + 0x4470)
    seed_raw = u(life_address + 0x5CC)
    seed = seed_raw if seed_raw < 0x80000000 else seed_raw - 0x100000000
    definition = resolve(client, handle)
    count = u(definition + 0x28)
    if not 11 <= count <= 64:
        raise ValueError("definition does not contain a bounded slot10 descriptor")
    relative_raw = u(definition + 0x2C)
    relative = relative_raw if relative_raw < 0x80000000 else relative_raw - 0x100000000
    start = pointer(definition + relative + 0x3C)
    pointer(start + 20 * count)
    rows = []
    for index in range(count):
        address = start + 20 * index
        rows.append({"index": index, "address": f"{address:08x}",
                     "label_hash": f"{u(address):08x}",
                     "alternate_hash": f"{u(address + 4):08x}",
                     "auxiliary_hash": f"{u(address + 8):08x}",
                     "format_raw": client.read("read8", address + 12),
                     "group_raw": client.read("read8", address + 13)})
    if u(state + 0x4470) != handle or u(life_address + 0x5CC) != seed_raw:
        raise ValueError("definition handle/seed changed during read")
    return {"character_key_hex": expected_character,
            "board_resource_address": f"{board_address:08x}",
            "lifetime_resource_address": f"{life_address:08x}",
            "definition_handle": f"{handle:08x}", "definition_address": f"{definition:08x}",
            "definition_header_words": [f"{u(definition + 4 * i):08x}" for i in range(12)],
            "descriptor_start": f"{start:08x}", "descriptor_count": count,
            "seed_signed": seed, "seed_raw_hex": f"{seed_raw:08x}",
            "statistics": statistics, "rows": rows,
            "limit": "Definition domain is anchored by the exact F15 getter/typed controller; external asset tag/class and English strings are not inferred."}


def f32(value):
    return struct.unpack(">f", struct.pack(">f", value))[0]


def selected_indices(rows, seed, vector):
    quantile = f32(f32(((seed * 1664525 + 1013904223) & 0xFFFFFFFF) >> 16) * f32(1 / 65535))
    result = {}
    for group in (1, 2):
        weights = [f32(f32(.1) + (1 if index < len(vector) and vector[index] != 0 else 0))
                   if row["group_raw"] == group else 0.0 for index, row in enumerate(rows)]
        total = 0.0
        for weight in weights:
            total = f32(total + weight)
        threshold = f32(quantile * total)
        cumulative = 0.0
        selected = -1
        for index, weight in enumerate(weights):
            if weight == 0:
                continue
            selected = index
            cumulative = f32(cumulative + weight)
            if cumulative >= threshold:
                break
        result[str(group)] = {"index": selected, "weights": weights,
                              "quantile": quantile, "total": total, "threshold": threshold}
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--admission", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    parser.add_argument("--expected-phase", choices=(3, 7), default=3, type=int)
    args = parser.parse_args()
    sys.path.insert(0, "/run/tools")
    from rpcs3ctl import PineClient
    from rpcs3_memory import actor_snapshot, discover_actor_address
    from rpcs3_sensor_catalog import catalog

    gate = json.loads(args.admission.read_text())
    assert gate["checks_passed"] and gate["current"]["Index"] == 56 and gate["epoch"] == 0
    client = PineClient(28012)
    assert client.status()["status"] == "running"
    assert client.query_string("id") == "NPUB31202" and client.query_string("game-version") == "01.24"
    assert client.query_string("uuid") == UUID
    started = time.time()
    actor_address = discover_actor_address(client)
    before = actor_snapshot(client, actor_address)
    assert before["uuid"] == UUID
    if args.expected_phase == 3:
        assert before["camera"]["camera_mode"] == 4
    before_owner = client.read("read32", actor_address - 0x90 + 0xC)
    initial = catalog(client)
    lifetime = select_sensor(initial, 16, 3, "808008a3")
    phase_byte = client.read("read8", lifetime["resource_address"] + 0x108)
    assert phase_byte == args.expected_phase
    data = definition_snapshot(client, initial, gate["join"]["character_key_hex"])
    final = catalog(client)
    for family, index, schema in [(15, 0, "808008d0"), (16, 3, "808008a3")]:
        assert select_sensor(initial, family, index, schema) == select_sensor(final, family, index, schema)
    assert initial["activity_registry"] == final["activity_registry"]
    after = actor_snapshot(client, actor_address)
    assert after["uuid"] == UUID
    if args.expected_phase == 3:
        assert after["camera"]["camera_mode"] == 4
    assert client.read("read8", lifetime["resource_address"] + 0x108) == args.expected_phase
    assert client.read("read32", actor_address - 0x90 + 0xC) == before_owner
    data.update({"started_unix": started, "finished_unix": time.time(),
                 "admission_sha256": hashlib.sha256(args.admission.read_bytes()).hexdigest(),
                 "admission": gate, "actor_address": f"{actor_address:08x}",
                 "actor_owner": f"{before_owner:08x}", "actor_before": before["position"],
                 "actor_after": after["position"], "registry": initial["activity_registry"],
                 "expected_phase": args.expected_phase,
                 "camera_modes": [before["camera"]["camera_mode"], after["camera"]["camera_mode"]]})
    with args.output.open("x") as stream:
        json.dump(data, stream, indent=2)
        stream.write("\n")
    print(json.dumps(data))


if __name__ == "__main__":
    main()
