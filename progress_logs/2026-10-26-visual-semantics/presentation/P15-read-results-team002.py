#!/usr/bin/env python3
"""Read the owned UI-only Results/configuration/Team state; never write or call guest code."""

import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys
import time


sys.path.insert(0, "/run/tools")
from rpcs3ctl import PineClient
from rpcs3_sensor_catalog import catalog


UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"


def pointer(value):
    if value & 3 or not 0x10000 <= value < 0xC0000000:
        raise RuntimeError("unaligned/out-of-range guest pointer")
    return value


def raw(client, address, size):
    pointer(address)
    if size & 3 or not 0 < size <= 0x10000 or address + size >= 0xC0000000:
        raise RuntimeError("unplanned read extent")
    values = client.read_many([("read32", address + i) for i in range(0, size, 4)])
    return b"".join(struct.pack(">I", value) for value in values)


def resolve(client, handle):
    if handle == 0xFFFFFFFF:
        raise RuntimeError("absent resource handle")
    u = lambda address: client.read("read32", address)
    tables = pointer(u(pointer(u(0x01896D50))))
    signed = handle if handle < 0x80000000 else handle - 0x100000000
    shifted = signed >> 13
    bank = shifted & ((((shifted & 0xFFFFFFFF) >> 18) | 0x3FF))
    table = pointer(tables + bank * 64)
    data = pointer(u(table + 0x10))
    stride, mask = u(table + 0x30), u(table + 0x34)
    if not 0 < stride <= 1 << 20:
        raise RuntimeError("invalid resource slot stride")
    slot = pointer(data + (handle & 0x1FFF) * stride)
    return pointer((slot - (u(slot + 8) & mask)) & 0xFFFFFFFF)


def sensor(rows, family, index, schema):
    matches = [row for row in rows["sensors"] if
               (row["key"], row["variant"], row["index"]) == ("4786c0e0", family, index)]
    if len(matches) != 1 or matches[0]["auth_schema"] != schema or matches[0]["initial_pending"]:
        raise RuntimeError("exact initialized typed controller is not uniquely owned")
    return matches[0]


def process_guard(args):
    proc = Path("/proc") / str(args.pid)
    stat = (proc / "stat").read_text().rsplit(")", 1)[1].split()
    if int(stat[19]) != args.start_ticks or b"/run/rpcs3" not in (proc / "cmdline").read_bytes():
        raise RuntimeError("native process identity changed")


def subject_guard(client, args):
    process_guard(args)
    if client.status()["status"] != "running" or client.query_string("uuid") != UUID:
        raise RuntimeError("wrong native process/build")
    if client.query_string("id") != "NPUB31202" or client.query_string("game-version") != "01.24":
        raise RuntimeError("wrong title/version")
    gate = json.loads(args.admission.read_text())
    if not gate["checks_passed"] or gate["C03"]["character_key"] != args.character:
        raise RuntimeError("full original admission/selected character is not qualified")
    if gate["current"]["Index"] != 56 or gate["epoch"] != 0 or gate["generation"] != 1:
        raise RuntimeError("UI-only trial admission lifetime differs")


def configuration(client, source):
    u = lambda address: client.read("read32", address)
    root = pointer(u(0x01B28860))
    state = pointer(root + 8)
    selection = client.read_many([("read16", state + 0x1820), ("read16", state + 0x1822),
                                  ("read32", state + 0x1824), ("read16", state + 0x17EE)])
    if selection != [163, 95, 0, 163]:
        raise RuntimeError("actual S01 selection does not match fixed synthetic context")
    handle, offset, override_a, override_b = client.read_many([
        ("read32", 0x01ACBE7C), ("read32", 0x01ACBE80),
        ("read32", 0x01ACBE74), ("read32", 0x01ACBE78)])
    if offset != source["selected_configuration"]["row_offset"] or override_b != 0x811C9DC5:
        raise RuntimeError("selected configuration offset/override differs")
    resource = resolve(client, handle)
    count, relative = u(resource + 4), u(resource + 8)
    if count != 53 or relative != 8:
        raise RuntimeError("selected config resource is not the registered finite table")
    address = pointer(resource + offset)
    row = raw(client, address, 0xC0)
    if row.hex() != source["selected_configuration"]["row_hex"]:
        raise RuntimeError("actual selected configuration bytes do not match registered source")
    return {"simulation_root": root, "simulation_state": state, "indices": selection,
            "configuration_handle": f"{handle:08x}", "configuration_resource": resource,
            "configuration_offset": offset, "configuration_address": address,
            "configuration_raw_hex": row.hex(), "override_words": [override_a, override_b]}


def parse_teams(blob):
    count = struct.unpack_from(">I", blob, 8 + 0x4210)[0]
    if count > 8:
        raise RuntimeError("native team vector exceeds its schema capacity")
    result = []
    for i in range(count):
        start = 8 + 0x4214 + i * 0x38
        team = struct.unpack_from(">b", blob, start)[0]
        n = struct.unpack_from(">I", blob, start + 4)[0]
        if n > 12:
            raise RuntimeError("native team statistics exceed their schema capacity")
        values = list(struct.unpack_from(">" + "f" * n, blob, start + 8))
        result.append({"Team": team, "Statistics": values})
    return result


def snapshot(client, args, source, code):
    started = time.time()
    process_guard(args)
    subject_guard(client, args)
    for window in code["windows"]:
        if raw(client, window["address"], window["bytes"]).hex() != window["raw_hex"]:
            raise RuntimeError("actual loaded source differs: " + window["label"])
    first_catalog = catalog(client)
    board = sensor(first_catalog, 15, 0, "808008d0")
    lifetime = sensor(first_catalog, 16, 3, "808008a3")
    for row in (board, lifetime):
        if resolve(client, client.read("read32", row["resource_address"] + 0x104)) != row["sensor_address"]:
            raise RuntimeError("controller resource/header binding changed")
    config = configuration(client, source)
    state = pointer(board["resource_address"] + 0x110)
    if client.read("read32", state) != 1:
        raise RuntimeError("isolated scoreboard must have exactly one selected character")
    character = raw(client, state + 0x10, 8).hex()
    if character != args.character:
        raise RuntimeError("native scoreboard character differs from actual admission")
    handle = client.read("read32", state + 0x4470)
    if handle != 0x80AA3D8B:
        raise RuntimeError("selected native scoreboard asset is not the qualified team definition")
    definition = resolve(client, handle)
    header = raw(client, definition, 64)
    if header.hex() != source["definition"]["header_hex"]:
        raise RuntimeError("native selected definition header differs from registered source")
    n, relative = struct.unpack_from(">II", header, 0x30)
    if n != 3 or relative + 0x44 != source["definition"]["team_descriptor_offset"]:
        raise RuntimeError("native team descriptor shape differs")
    team_rows = raw(client, definition + relative + 0x44, n * 20)
    if team_rows.hex() != source["definition"]["team_descriptor_hex"]:
        raise RuntimeError("native team descriptor bytes differ")
    count, relative_players = struct.unpack_from(">II", header, 0x28)
    if count != 39:
        raise RuntimeError("native player descriptor count differs")
    player_rows = raw(client, definition + relative_players + 0x3C, count * 20)
    if player_rows.hex() != source["definition"]["player_descriptor_hex"]:
        raise RuntimeError("native player descriptor bytes differ")
    phase_address = lifetime["resource_address"] + 0x108
    if client.read("read8", phase_address) != args.phase:
        raise RuntimeError("native lifetime phase differs from this leg")
    board_raw = raw(client, board["resource_address"] + 0x108, 0x447C)
    life_raw = raw(client, lifetime["resource_address"] + 0x108, 0x4E8)
    again = raw(client, board["resource_address"] + 0x108, 0x447C)
    ticks = 8 + 0x4460
    if board_raw[:ticks] + board_raw[ticks + 4:] != again[:ticks] + again[ticks + 4:]:
        raise RuntimeError("non-clock F15 bytes changed during the bounded read")
    first_tick = struct.unpack_from(">i", board_raw, ticks)[0]
    last_tick = struct.unpack_from(">i", again, ticks)[0]
    if last_tick < first_tick:
        raise RuntimeError("F15 native clock moved backwards")
    if configuration(client, source) != config or client.read("read8", phase_address) != args.phase:
        raise RuntimeError("configuration/lifetime drift during read")
    last_catalog = catalog(client)
    if first_catalog["activity_registry"] != last_catalog["activity_registry"]:
        raise RuntimeError("activity registry changed during read")
    for family, index, schema, original in [(15, 0, "808008d0", board), (16, 3, "808008a3", lifetime)]:
        if sensor(last_catalog, family, index, schema) != original:
            raise RuntimeError("typed controller lifetime changed during read")
    subject_guard(client, args)
    if raw(client, state + 0x10, 8).hex() != args.character:
        raise RuntimeError("native selected character changed during read")
    return {"started_unix": started, "finished_unix": time.time(), "non_atomic": True,
            "pid": args.pid, "process_start_ticks": args.start_ticks, "character_key": character,
            "ui_only": True, "physical_actor_required": False,
            "fixture_limit": "Fixed synthetic configuration has black world/camera5; no gameplay or living-actor claim.",
            "registry": first_catalog["activity_registry"], "board": board, "lifetime": lifetime,
            "phase": args.phase, "configuration": config, "definition_address": definition,
            "definition_header_hex": header.hex(), "team_descriptor_hex": team_rows.hex(),
            "player_descriptor_hex": player_rows.hex(), "teams": parse_teams(again),
            "F15_native_hex": again.hex(), "F15_native_sha256": hashlib.sha256(again).hexdigest(),
            "F16_native_hex": life_raw.hex(), "F16_native_sha256": hashlib.sha256(life_raw).hexdigest(),
            "native_ticks_before": first_tick, "native_ticks_after": last_tick,
            "memory_writes": 0, "native_calls": 0}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--character", required=True)
    parser.add_argument("--phase", type=int, choices=(3, 7), required=True)
    parser.add_argument("--admission", type=Path, default=Path("/run/evidence/probe/admission001.json"))
    parser.add_argument("--source", type=Path, default=Path("/run/source/configuration-source001.json"))
    parser.add_argument("--code", type=Path, default=Path("/run/source/native-source-windows001.json"))
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    source = json.loads(args.source.read_text())
    code = json.loads(args.code.read_text())
    result = snapshot(PineClient(28012), args, source, code)
    result.update(source_sha256=hashlib.sha256(args.source.read_bytes()).hexdigest(),
                  code_sha256=hashlib.sha256(args.code.read_bytes()).hexdigest(),
                  admission_sha256=hashlib.sha256(args.admission.read_bytes()).hexdigest())
    with args.output.open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: result[key] for key in ["pid", "process_start_ticks", "phase", "teams", "native_ticks_before", "native_ticks_after"]}))


if __name__ == "__main__":
    main()
