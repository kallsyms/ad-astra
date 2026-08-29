#!/usr/bin/env python3
"""Experimentally redirect Destiny 1 retail camera modes to flying camera.

This helper targets the US PS3 01.24 EBOOT currently used by this repository.
It changes only guest memory through RPCS3 PINE IPC.  ``restore`` writes the
original camera-mode dispatch table back, so restarting RPCS3 also restores the
baseline automatically.
"""

from __future__ import annotations

import argparse
import json
from typing import Any

from rpcs3ctl import DEFAULT_IPC_PORT, PineClient


DESTINY_GAME_ID = "NPUB31202"
DESTINY_GAME_VERSION = "01.24"

DIRECTOR_GLOBAL = 0x01B27FE8
DIRECTOR_CAMERA_OFFSET = 0x10
DIRECTOR_PLAYER_INDEX_OFFSET = 0x348
DIRECTOR_MODE_CACHE_OFFSET = 0x3D8

CAMERA_MODE_DISPATCH = 0x0132A020
FLYING_CAMERA_BRANCH = 0x006FC7F8
FLYING_CAMERA_VTABLE = 0x013EEA28

# Camera modes 0..17 in EBOOT.1.24.elf.  Entry 2 is the native flying-camera
# branch.  The other entries construct following/orbiting/first-person/etc.
ORIGINAL_MODE_BRANCHES = (
    0x006FC6F4,
    0x006FC77C,
    0x006FC7F8,
    0x006FC814,
    0x006FC83C,
    0x006FC8C0,
    0x006FC8DC,
    0x006FC980,
    0x006FCBF0,
    0x006FC99C,
    0x006FC9B0,
    0x006FC9CC,
    0x006FCA48,
    0x006FCAC0,
    0x006FCB38,
    0x006FCBB0,
    0x006FCBC4,
    0x006FCBD8,
)


def hex32(value: int) -> str:
    return f"0x{value:08x}"


def read_dispatch(client: PineClient) -> list[int]:
    return [
        client.read("read32", CAMERA_MODE_DISPATCH + index * 4)
        for index in range(len(ORIGINAL_MODE_BRANCHES))
    ]


def validate_game(client: PineClient) -> dict[str, str]:
    identity = {
        "title": client.query_string("title"),
        "game_id": client.query_string("id"),
        "game_version": client.query_string("game-version"),
    }
    if identity["game_id"] != DESTINY_GAME_ID:
        raise RuntimeError(
            f"expected {DESTINY_GAME_ID}, got {identity['game_id']!r}"
        )
    if identity["game_version"] != DESTINY_GAME_VERSION:
        raise RuntimeError(
            f"expected Destiny {DESTINY_GAME_VERSION}, "
            f"got {identity['game_version']!r}"
        )
    return identity


def validate_dispatch(values: list[int]) -> None:
    unexpected = []
    for index, (value, original) in enumerate(zip(values, ORIGINAL_MODE_BRANCHES)):
        if value not in (original, FLYING_CAMERA_BRANCH):
            unexpected.append(
                {
                    "mode": index,
                    "address": hex32(CAMERA_MODE_DISPATCH + index * 4),
                    "expected": [hex32(original), hex32(FLYING_CAMERA_BRANCH)],
                    "actual": hex32(value),
                }
            )
    if unexpected:
        raise RuntimeError(
            "camera dispatch table does not match the 01.24 baseline: "
            + json.dumps(unexpected)
        )


def director_snapshot(client: PineClient) -> dict[str, Any]:
    director = client.read("read32", DIRECTOR_GLOBAL)
    result: dict[str, Any] = {
        "global_address": hex32(DIRECTOR_GLOBAL),
        "director": hex32(director),
    }
    if director == 0:
        return result

    result.update(
        {
            "director_vtable": hex32(client.read("read32", director)),
            "camera": hex32(director + DIRECTOR_CAMERA_OFFSET),
            "camera_vtable": hex32(
                client.read("read32", director + DIRECTOR_CAMERA_OFFSET)
            ),
            "flying_camera_vtable": hex32(FLYING_CAMERA_VTABLE),
            "player_index": client.read(
                "read32", director + DIRECTOR_PLAYER_INDEX_OFFSET
            ),
            "cached_mode": client.read(
                "read32", director + DIRECTOR_MODE_CACHE_OFFSET
            ),
        }
    )
    return result


def status(client: PineClient) -> dict[str, Any]:
    identity = validate_game(client)
    values = read_dispatch(client)
    validate_dispatch(values)
    if values == list(ORIGINAL_MODE_BRANCHES):
        patch_state = "baseline"
    elif all(value == FLYING_CAMERA_BRANCH for value in values):
        patch_state = "freecam"
    else:
        patch_state = "mixed"
    return {
        **identity,
        "dispatch_table": hex32(CAMERA_MODE_DISPATCH),
        "dispatch": [hex32(value) for value in values],
        "patch_state": patch_state,
        "flying_branch_modes": [
            index for index, value in enumerate(values) if value == FLYING_CAMERA_BRANCH
        ],
        "director": director_snapshot(client),
    }


def write_dispatch(client: PineClient, values: tuple[int, ...]) -> None:
    current = read_dispatch(client)
    validate_dispatch(current)
    for index, value in enumerate(values):
        address = CAMERA_MODE_DISPATCH + index * 4
        if current[index] != value:
            client.write("write32", address, value)

    actual = read_dispatch(client)
    if actual != list(values):
        raise RuntimeError(
            "camera dispatch verification failed: "
            + json.dumps([hex32(value) for value in actual])
        )


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("status", "apply", "restore"))
    parser.add_argument("--port", type=int, default=DEFAULT_IPC_PORT)
    return parser.parse_args()


def main() -> int:
    args = parse_args()
    client = PineClient(args.port)

    if args.action == "status":
        print(json.dumps(status(client), indent=2, sort_keys=True))
        return 0

    validate_game(client)
    if args.action == "apply":
        write_dispatch(
            client, tuple(FLYING_CAMERA_BRANCH for _ in ORIGINAL_MODE_BRANCHES)
        )
    else:
        write_dispatch(client, ORIGINAL_MODE_BRANCHES)

    result = status(client)
    result["action"] = args.action
    result["activation_note"] = (
        "The table takes effect the next time Destiny requests a camera-mode "
        "transition; this helper does not call the setter."
    )
    print(json.dumps(result, indent=2, sort_keys=True))
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
