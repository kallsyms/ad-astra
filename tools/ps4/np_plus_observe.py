#!/usr/bin/env python3
"""Observe 56578's private multiplayer permission without emitting identities.

Linux only; the caller must own the named shadPS4 trial. This opens process
memory read-only and never calls guest code. It prints only fixed feature
booleans, task status and identity equality, with exact source fingerprints.
"""

import argparse
import json
import os
from pathlib import Path
import struct
import time

from orbis_ownership_contract import Image


IMAGE_BASE = 0x400000
PLATFORM_ROOT = 0x26519D8
GAME_PRIMARY = 0x26BC510
FINGERPRINTS = ((0x247950, 0x90), (0x2457F0, 0x80), (0x587520, 0x57))


def process_start(proc):
    if (proc / "comm").read_text().strip() != "shadPS4:Main":
        raise ValueError("expected the owned shadPS4 main process")
    return int((proc / "stat").read_text().rsplit(")", 1)[1].split()[19])


def observe(pid, image):
    proc = Path("/proc") / str(pid)
    started = process_start(proc)
    regions = []
    for line in (proc / "maps").read_text().splitlines():
        fields = line.split()
        if fields[1].startswith("rw"):
            regions.append(tuple(int(value, 16) for value in fields[0].split("-")))

    fd = os.open(proc / "mem", os.O_RDONLY)
    try:
        def read(address, length):
            data = os.pread(fd, length, address)
            if len(data) != length:
                raise ValueError("short fixed-field memory read")
            return data

        def unpack(address, layout):
            codec = struct.Struct("<" + layout)
            return codec.unpack(read(address, codec.size))[0]

        def mapped(address, length):
            return address != 0 and any(low <= address and address + length <= high
                                        for low, high in regions)

        for address, length in FINGERPRINTS:
            if read(IMAGE_BASE + address, length) != image.read(address, length):
                raise ValueError(f"native source fingerprint mismatch at {address:x}")

        root = unpack(IMAGE_BASE + PLATFORM_ROOT, "Q")
        primary = unpack(IMAGE_BASE + GAME_PRIMARY, "Q")
        if not mapped(root, 0x800) or not mapped(primary, 0x30):
            raise ValueError("native platform or game primary root is absent")

        primary_type = unpack(primary, "B")
        game_id = unpack(primary + 1, "Q") if primary_type == 3 else 0
        primary_controller = unpack(root + 0x790, "i")
        rows = []
        for index in range(4):
            row = root + 0x108 + index * 0x198
            platform_id = unpack(row, "Q")
            if platform_id == 0:
                continue
            flags = unpack(row + 0x50, "I")
            rows.append({
                "slot": index,
                "game_platform_id_matches": bool(game_id and platform_id == game_id),
                "primary_controller_matches": unpack(row + 0x38, "i") == primary_controller,
                "check_plus_authorized": bool(unpack(row + 0xE0, "B")),
                "check_plus_task_state": unpack(row + 0xC8, "i"),
                "check_plus_error": unpack(row + 0xC4, "i"),
                "check_plus_processed": bool(unpack(row + 0x108, "B")),
                "feature_bit14": bool(flags & 0x4000),
                "feature_bit15": bool(flags & 0x8000),
                "feature_bit24": bool(flags & 0x1000000),
                "native_online_bit": bool(flags & 1),
            })

        if (process_start(proc) != started or
                unpack(IMAGE_BASE + PLATFORM_ROOT, "Q") != root or
                unpack(IMAGE_BASE + GAME_PRIMARY, "Q") != primary):
            raise ValueError("process lifetime or native primary roots changed")
        return {
            "schema": "d1-orbis56578-private-feature-observation-v1",
            "pid": pid,
            "start_ticks": started,
            "observed_unix": time.time(),
            "read_only": True,
            "source_sha256": image.sha256,
            "guest_image_base": f"{IMAGE_BASE:x}",
            "game_primary_type": primary_type,
            "game_primary_present": bool(game_id),
            "rows": rows,
            "limits": ("Only fixed public feature booleans/status and identity equality; "
                       "no identity values, credentials or key bytes are emitted."),
        }
    finally:
        os.close(fd)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("pid", type=int)
    parser.add_argument("--image", required=True, type=Path,
                        help="private original or normalized build-56578 ELF")
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    result = observe(args.pid, Image(args.image))
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
