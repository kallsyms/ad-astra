#!/usr/bin/env python3
"""Read three guarded Council fallback samples; never change guest state."""

import argparse
import hashlib
import json
from pathlib import Path
import time

from rpcs3_assist_probe import process_identity
from rpcs3_memory import (
    actor_snapshot,
    discover_actor_address,
    referenced_player_transform,
)
from rpcs3ctl import PineClient


UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
CHARACTER_KEY = 0x200000000EF35EC8
CURRENT_SLICE = 32


def pointer(value, extent=4):
    if value % 4 or not 0x10000 <= value <= 0x70000000 - extent:
        raise RuntimeError("native pointer outside the readable guest range")
    return value


def snapshot(client):
    started = time.time()
    process = process_identity()
    if (client.query_string("uuid") != UUID
            or client.query_string("id") != "NPUB31202"
            or client.query_string("game-version") != "01.24"
            or client.status()["status"] != "running"):
        raise RuntimeError("expected the qualified running custom Destiny build")
    actor = actor_snapshot(client, discover_actor_address(client))
    if (actor["camera"]["player_index"] != 0
            or actor["camera"]["camera_mode"] != 4):
        raise RuntimeError("the owned first-person player is required")
    pose_pool = pointer(client.read("read32", 0x01B28210), 0xA4C)
    if referenced_player_transform(client, pose_pool) != actor["address"]:
        raise RuntimeError("full local-player references disagree")
    owner = client.read("read32", actor["address"] - 0x90 + 0xC)
    if owner in (0, 0xFFFFFFFF):
        raise RuntimeError("invalid full actor generation")

    # The accepted P12/P07 join uses the native-player rows, not actor rows.
    roots = client.read_many([("read32", address) for address in
                              (0x01A1D714, 0x01A1D728, 0x01A1D72C)])
    owner_mapping, players, stride = roots
    pointer(owner_mapping, 8 + 20 * 4)
    if stride != 0x1B0 or not 0x60000000 <= players < 0x68000000:
        raise RuntimeError("native-player pool layout changed")
    handles = client.read_many([("read32", owner_mapping + 8 + index * 4)
                                for index in range(20)])
    matches = [index for index, handle in enumerate(handles) if handle == owner]
    if len(matches) != 1 or matches[0] >= 16:
        raise RuntimeError("no unique native-player row for the full owner")
    player = players + matches[0] * stride
    identity = client.read_many([("read8", player + 4), ("read64", player + 8),
                                ("read64", player + 0x18), ("read32", player + 0x4C)])
    datum = identity[3]
    if identity[2] != CHARACTER_KEY or datum == 0xFFFFFFFF or (datum & 0xFFFF) >= 16:
        raise RuntimeError("unexpected owned character or native-player datum")
    local_mapping = pointer(client.read("read32", 0x01B294F0), 0x10100)
    reverse = client.read("read32", local_mapping + 0xCC)
    membership = client.read("read8", local_mapping + 0xD4 + (datum & 0xFFFF))
    if reverse != datum or membership != 1:
        raise RuntimeError("full native-player datum does not map to local index zero")

    # Exact 0071d75c arithmetic; +580 is relative to its +50 return value.
    data_header = pointer(client.read("read32", 0x01B29450), 8)
    data_base = pointer(client.read("read32", data_header + 4), 16 * 0x2930)
    data = data_base + (datum & 0xFFFF) * 0x2930 + 0x50
    fallback = client.read("read32", data + 0x580)
    current_manager = pointer(client.read("read32", 0x01A1DC7C + 4), 0x1110)
    current = client.read("read32", current_manager + 0x110C)
    if current != CURRENT_SLICE:
        raise RuntimeError("native current slice is not the qualified Council slice")

    # Recheck all identity and pointer edges; never adopt a replacement lifetime.
    if (process_identity() != process or client.query_string("uuid") != UUID
            or client.read("read32", 0x01B28210) != pose_pool
            or referenced_player_transform(client, pose_pool) != actor["address"]
            or client.read("read32", actor["address"] - 0x90 + 0xC) != owner
            or client.read_many([("read32", address) for address in
                                 (0x01A1D714, 0x01A1D728, 0x01A1D72C)]) != roots
            or client.read("read32", owner_mapping + 8 + matches[0] * 4) != owner
            or client.read_many([("read8", player + 4), ("read64", player + 8),
                                 ("read64", player + 0x18), ("read32", player + 0x4C)]) != identity
            or client.read("read32", 0x01B294F0) != local_mapping
            or client.read("read32", local_mapping + 0xCC) != datum
            or client.read("read8", local_mapping + 0xD4 + (datum & 0xFFFF)) != 1
            or client.read("read32", 0x01B29450) != data_header
            or client.read("read32", data_header + 4) != data_base
            or client.read("read32", 0x01A1DC7C + 4) != current_manager
            or client.read("read32", current_manager + 0x110C) != current
            or client.read("read32", data + 0x580) != fallback):
        raise RuntimeError("owner, datum, current, pointer or fallback changed during the read")
    return {
        "started_unix": started, "completed_unix": time.time(),
        "process": process, "uuid": UUID, "owner": owner, "actor": actor,
        "native_player_roots": roots, "native_player_index": matches[0],
        "native_player_row": player, "native_player_datum": datum,
        "character_key_hex": f"{identity[2]:016x}",
        "hardware_sha256": hashlib.sha256(identity[1].to_bytes(8, "big")).hexdigest(),
        "local_mapping": local_mapping, "local_membership": membership,
        "data_header": data_header, "data_base": data_base, "getter_result": data,
        "fallback_address": data + 0x580, "fallback_raw": fallback,
        "fallback_hex": f"{fallback:08x}", "current_manager": current_manager,
        "current_slice_raw": current,
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output-dir", required=True, type=Path)
    args = parser.parse_args()
    args.output_dir.mkdir()
    client = PineClient(28012)
    expected = None
    with (args.output_dir / "samples.jsonl").open("x") as stream:
        for index in range(3):
            sample = snapshot(client)
            identity = tuple(sample[key] for key in (
                "process", "owner", "native_player_datum", "data_header",
                "data_base", "current_manager", "current_slice_raw", "fallback_raw"))
            if expected is not None and identity != expected:
                raise RuntimeError("the qualified lifetime or fallback changed between samples")
            expected = identity
            stream.write(json.dumps(sample) + "\n")
            stream.flush()
            if index < 2:
                time.sleep(0.5)


if __name__ == "__main__":
    main()
