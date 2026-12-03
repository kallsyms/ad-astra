#!/usr/bin/env python3
"""Read the live solo player's position from a local Linux shadPS4 build 56578 trial."""

import argparse
import json
import math
import os
from pathlib import Path
import struct

# Build 56578's own crash-report getter follows these three tables.
PLAYER_TABLE_POINTER = 0x2B3EA80
ACCESSORS = 0x2A897F0
OBJECTS = 0x2A92220


class NoLiveBody(ValueError):
    """No body is published for the current local player."""


def solo_player(fd):
    def read(address, fmt):
        layout = struct.Struct("<" + fmt)
        return layout.unpack(os.pread(fd, layout.size, address))

    def u32(address):
        return read(address, "I")[0]

    def pointer(address):
        return read(address, "Q")[0]

    # Verify the live handle load, accessor getter and final vector load.
    for address, expected in ((0x92CB6E, "8b841144060000"), (0x70D5C0, "8b472cc3"),
                              (0x92CBE7, "c5f8288408e0000000")):
        instruction = bytes.fromhex(expected)
        if os.pread(fd, len(instruction), address) != instruction:
            raise ValueError("unexpected guest image or load address")
    table = pointer(PLAYER_TABLE_POINTER)
    if u32(table + 0x10) != 0x2AF0 or u32(table + 0x5C) != 1:
        raise ValueError("expected one local player")
    player = pointer(table + 8)
    live = u32(player + 0x644)
    if live == 0xFFFFFFFF:
        raise NoLiveBody("the local player has no live body")
    accessor = pointer(ACCESSORS + 8) + (live & 0x1FFF) * u32(ACCESSORS + 0x10)
    mask, = read(ACCESSORS + 0x28, "i")
    component = (accessor - (pointer(accessor + 8) & mask)) % (1 << 64)
    handle = u32(component + 0x2C)
    if handle == 0xFFFFFFFF or u32(OBJECTS + 0x10) != 0xF0:
        raise ValueError("invalid live object")
    obj = pointer(OBJECTS + 8) + (handle & 0x1FFF) * 0xF0
    position = read(obj + 0xE0, "fff")
    if read(obj + 8, "B") != (9,) or not all(map(math.isfinite, position)):
        raise ValueError("expected a player body with a finite position")
    return {"body": f"{live:08x}", "position": position}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("pid", type=int, help="host PID of the owned emulator")
    args = parser.parse_args()
    proc = Path("/proc") / str(args.pid)
    try:
        if (proc / "comm").read_text().strip() != "shadPS4:Main":
            parser.exit(1, "expected the shadPS4 main process\n")
        with (proc / "mem").open("rb", buffering=0) as memory:
            print(json.dumps(solo_player(memory.fileno())))
    except (OSError, ValueError, struct.error) as error:
        parser.exit(1, f"{error}\n")


if __name__ == "__main__":
    main()
