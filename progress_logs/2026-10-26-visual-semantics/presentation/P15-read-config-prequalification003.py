#!/usr/bin/env python3
"""Read current player metadata and the exact S01/config/F15 recipient, without writes."""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import struct
import sys
import time


sys.path.insert(0, "/run/tools")
from rpcs3ctl import PineClient
from rpcs3_memory import actor_snapshot, discover_actor_address
from rpcs3_sensor_catalog import catalog

spec = importlib.util.spec_from_file_location("qualified_results_reader", "/run/local-tools/P15-read-results-team002.py")
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)


def player_metadata(client, character):
    addresses = [0x01A1D714, 0x01A1D728, 0x01A1D72C]
    mapping, players, stride = client.read_many([("read32", address) for address in addresses])
    reader.pointer(mapping)
    reader.pointer(players)
    if stride != 0x1B0 or not 0x60000000 <= players < 0x68000000:
        raise RuntimeError("unqualified current player metadata pool")
    handles = client.read_many([("read32", mapping + 8 + 4 * i) for i in range(20)])
    keys = client.read_many([("read64", players + stride * i + 0x18) for i in range(20)])
    matches = [i for i, value in enumerate(keys) if value == int(character, 16)]
    if len(matches) != 1:
        return {"eligible": False, "reason": "selected CharacterKey is not unique in the bounded20-slot metadata pool",
                "match_count": len(matches), "roots": [mapping, players, stride]}
    index = matches[0]
    row = players + stride * index
    source, guardian = client.read_many([("read32", row + 0x50), ("read32", row + 0x54)])
    if handles[index] != guardian or guardian in (0, 0xFFFFFFFF):
        return {"eligible": False, "reason": "full guardian mapping disagrees", "index": index}
    nested, offset, resolved = None, None, None
    if source != 0xFFFFFFFF:
        resource = reader.resolve(client, source)
        nested, offset = client.read_many([("read32", resource + 0x13C), ("read32", resource + 0x140)])
        if nested != 0xFFFFFFFF and offset < 1 << 20:
            resolved = reader.pointer(reader.resolve(client, nested) + offset)
    if client.read_many([("read32", address) for address in addresses]) != [mapping, players, stride]:
        raise RuntimeError("player metadata pool changed during read")
    if client.read_many([("read32", row + 0x50), ("read32", row + 0x54),
                         ("read32", mapping + 8 + 4 * index), ("read64", row + 0x18)]) != [source, guardian, guardian, int(character, 16)]:
        raise RuntimeError("selected player metadata/source changed during read")
    return {"eligible": resolved is not None, "index": index, "row_address": row,
            "guardian": guardian, "source_handle": f"{source:08x}", "nested_handle": None if nested is None else f"{nested:08x}",
            "nested_offset": offset, "resolved_source": resolved, "roots": [mapping, players, stride]}


def selected_configuration(client):
    u = lambda address: client.read("read32", address)
    root = reader.pointer(u(0x01B28860))
    state = root + 8
    raw_indices = client.read_many([("read16", state + 0x1820), ("read16", state + 0x1822),
                                    ("read32", state + 0x1824), ("read16", state + 0x17EE)])
    indices = [raw_indices[0], raw_indices[1] if raw_indices[1] < 0x8000 else raw_indices[1] - 0x10000,
               raw_indices[2] if raw_indices[2] < 0x80000000 else raw_indices[2] - 0x100000000, raw_indices[3]]
    if indices[0] != 163 or indices[3] != 163 or indices[1:3] not in [[-1, -1], [95, 0]]:
        raise RuntimeError("current S01 selector escaped the original/one fixed setup pair")
    handle, offset = client.read_many([("read32", 0x01ACBE7C), ("read32", 0x01ACBE80)])
    resource = reader.resolve(client, handle)
    if u(resource + 4) != 53 or u(resource + 8) != 8 or offset not in (0xE0, 0x920):
        raise RuntimeError("unqualified selected configuration table/row")
    row = reader.raw(client, resource + offset, 0xC0)
    category, asset = struct.unpack_from(">I", row)[0], struct.unpack_from(">I", row, 0x34)[0]
    if (category, asset) not in [(0x648999F4, 0x80AA3D87), (0xEBB81A5F, 0x80AA3D8B)]:
        raise RuntimeError("selected configuration is outside the qualified Story/Team pair")
    return {"indices": indices, "handle": f"{handle:08x}", "offset": offset,
            "category": f"{category:08x}", "scoreboard_asset": f"{asset:08x}", "row_hex": row.hex()}


def team_definitions(client, registry):
    # Exact finite category13 locator retained by the independent source worker.
    bank = registry["registry_address"]
    start, count = client.read_many([("read16", bank + 0x16D44), ("read16", bank + 0x16D46)])
    start = start if start < 0x8000 else start - 0x10000
    count = count if count < 0x8000 else count - 0x10000
    if count <= 0:
        return {"start": start, "count": count, "rows": []}
    if not 0 <= start < 3072 or count > 32 or start + count > 3072:
        raise RuntimeError("category13 list exceeds the finite setup-read policy")
    rows = []
    for ordinal in range(count):
        raw_index = client.read("read16", bank + 0x15510 + 2 * (start + ordinal))
        index = raw_index if raw_index < 0x8000 else raw_index - 0x10000
        if index == -1:
            rows.append({"ordinal": ordinal, "asset_index": -1, "absent": True})
            continue
        if not 0 <= index < 3072:
            raise RuntimeError("registered Team asset row outside the bounded table")
        address = bank + 28 * index + 0x510
        handle, offset, extra = client.read_many([("read32", address + i) for i in (0, 4, 8)])
        if handle == 0xFFFFFFFF:
            rows.append({"ordinal": ordinal, "asset_index": index, "absent": True})
            continue
        if offset >= 1 << 20:
            raise RuntimeError("registered Team reference is unbounded")
        candidate = reader.pointer(reader.resolve(client, handle) + offset)
        code = client.read("read8", candidate + 0x108)
        rows.append({"ordinal": ordinal, "asset_index": index, "handle": f"{handle:08x}", "offset": offset,
                     "extra": extra, "candidate": candidate, "Team": code if code < 128 else code - 256})
    if client.read_many([("read16", bank + 0x16D44), ("read16", bank + 0x16D46)]) != [start, count]:
        raise RuntimeError("registered Team list changed during read")
    return {"start": start, "count": count, "rows": rows}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--character", required=True)
    parser.add_argument("--admission", type=Path, default=Path("/run/evidence/probe/admission001.json"))
    parser.add_argument("--require-actor", action="store_true")
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    client = PineClient(28012)
    reader.subject_guard(client, args)
    started = time.time()
    code = json.loads(Path("/run/source/native-source-windows001.json").read_text())
    for window in code["windows"]:
        if reader.raw(client, window["address"], window["bytes"]).hex() != window["raw_hex"]:
            raise RuntimeError("actual source changed: " + window["label"])
    eligibility = json.loads(Path("/run/source/eligibility-code003.json").read_text())
    for window in eligibility["windows"]:
        if reader.raw(client, window["address"], window["bytes"]).hex() != window["raw_hex"]:
            raise RuntimeError("actual eligibility source changed: " + window["label"])
    config = selected_configuration(client)
    first = catalog(client)
    board = reader.sensor(first, 15, 0, "808008d0")
    lifetime = reader.sensor(first, 16, 3, "808008a3")
    state = board["resource_address"] + 0x110
    if client.read("read32", state) != 1 or reader.raw(client, state + 0x10, 8).hex() != args.character:
        raise RuntimeError("current F15 character count/identity differs")
    asset = client.read("read32", state + 0x4470)
    if asset not in (0x80AA3D87, 0x80AA3D8B):
        raise RuntimeError("F15 asset escaped the qualified pair")
    phase = client.read("read8", lifetime["resource_address"] + 0x108)
    if phase != 3:
        raise RuntimeError("config prequalification requires current Playing lifetime")
    metadata = player_metadata(client, args.character)
    definitions = team_definitions(client, first)
    definition_pointer = client.read("read32", 0x01899968)
    definition_word = None if not definition_pointer else client.read("read32", reader.pointer(definition_pointer))
    actor = None
    if args.require_actor:
        address = discover_actor_address(client)
        actor = actor_snapshot(client, address)
        if actor["camera"]["camera_mode"] != 4 or not metadata["eligible"] or client.read("read32", address - 0x90 + 0xC) != metadata["guardian"]:
            raise RuntimeError("normal admission lacks its matched playable player/source")
    full_board = reader.raw(client, board["resource_address"] + 0x108, 0x447C)
    last = catalog(client)
    if first["activity_registry"] != last["activity_registry"] or reader.sensor(last, 15, 0, "808008d0") != board:
        raise RuntimeError("current typed registry changed during read")
    if selected_configuration(client) != config or player_metadata(client, args.character) != metadata:
        raise RuntimeError("configuration/player metadata changed during read")
    reader.subject_guard(client, args)
    result = {"started_unix": started, "finished_unix": time.time(), "non_atomic": True,
              "pid": args.pid, "start_ticks": args.start_ticks, "character": args.character,
              "configuration": config, "F15_asset": f"{asset:08x}", "F15_native_hex": full_board.hex(),
              "board": board, "phase": phase, "player_metadata": metadata, "actor": actor,
              "registered_Team_definitions": definitions, "UI_definition_pointer": definition_pointer,
              "UI_definition_first_word": definition_word,
              "memory_writes": 0, "guest_calls": 0}
    with args.output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: result[key] for key in ["configuration", "F15_asset", "player_metadata", "phase"]}))


if __name__ == "__main__":
    main()
