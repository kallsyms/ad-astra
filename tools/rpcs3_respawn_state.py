#!/usr/bin/env python3
"""Read cached Destiny 1.24 restricted-respawn status; no inputs or writes.

The offsets come from shared-re/control-contract.json. These are sampled native
status fields, not a recovered renderer/widget visibility contract. This probe
also works while the local avatar is dead; it does not require an actor handle.
"""
import argparse
import json
import math
import os
from pathlib import Path
import re
import struct
import time

from rpcs3_inactivity_probe import UUID, GAMEPLAY_STAGE, pointer


STATUS_ROOT = 0x01ACBDF4
OPCODE_GUARDS = {
    0x00392930: 0x7C0802A6,
    0x00392820: 0x7C0802A6,
    0x00C07CE0: 0x88630108,  # F34 Boolean0.
    0x00C07CE8: 0x88630109,  # Separate F34 Boolean1.
    0x00EEBE24: 0x88632F3D,  # Restriction HUD-model getter.
    0x00EEBEA4: 0x88632F41,  # Outside-map HUD-model getter.
}


def verify_mapping(client, pid, spans):
    """Reuse the existing Linux /proc-to-PINE mapping check, read-only."""
    from rpcs3ctl import rpcs3_runtime_log_path
    with rpcs3_runtime_log_path().open(errors="replace") as stream:
        match = re.search(r"vm::g_base_addr = ([0-9a-fA-F]+)", stream.read(1024 * 1024))
    if not match:
        raise RuntimeError("guest mapping unavailable")
    base = int(match[1], 16)
    mappings = []
    for line in Path(f"/proc/{pid}/maps").read_text().splitlines():
        extent, permissions, *_ = line.split()
        if permissions.startswith("r"):
            mappings.append(tuple(int(part, 16) for part in extent.split("-")))
    for address, size in [(0x10000, 4), *spans]:
        if not any(lo <= base + address and base + address + size <= hi for lo, hi in mappings):
            raise RuntimeError("native status address is not in a readable guest mapping")
    fd = os.open(f"/proc/{pid}/mem", os.O_RDONLY)
    try:
        if os.pread(fd, 4, base + 0x10000) != struct.pack(">I", client.read("read32", 0x10000)):
            raise RuntimeError("PINE/host mapping mismatch")
    finally:
        os.close(fd)


def inspect(client, process_identity, mapping_check=verify_mapping):
    process = list(process_identity())
    if (client.status()["status"] != "running"
            or client.query_string("id") != "NPUB31202"
            or client.query_string("game-version") != "01.24"
            or client.query_string("uuid") != UUID):
        raise RuntimeError("running supported Destiny executable required")
    if client.read_many([("read32", address) for address in OPCODE_GUARDS]) != list(OPCODE_GUARDS.values()):
        raise RuntimeError("native respawn opcode guards do not match")
    root, controller, user_root = client.read_many([
        ("read32", STATUS_ROOT), ("read32", 0x01ABC89C), ("read32", 0x01897C48)])
    pointer(root, "native status")
    pointer(controller, "world controller")
    pointer(user_root, "selected user")
    mapping_check(client, process[0], [(STATUS_ROOT, 4), (root, 0xC1C),
                                     (controller + 0x118, 4), (user_root + 0x33C, 4)])
    # The recovered cache producer passes local index0. Do not attribute that
    # cache to an independently selected platform user.
    if client.read("read32", user_root + 0x33C) != 0:
        raise RuntimeError("selected local user zero required")
    stage = client.read("read32", controller + 0x118)
    if stage != GAMEPLAY_STAGE:
        raise RuntimeError("native gameplay stage36 required")
    flag_addresses = (root + 0xB41, root + 0xB44, root + 0xC10, root + 0xC11)
    flags = client.read_many([("read8", address) for address in flag_addresses])
    words = client.read_many([("read32", root + offset) for offset in (0xC14, 0xC18)])
    remaining, total = [struct.unpack(">f", struct.pack(">I", word))[0] for word in words]
    if (any(flag not in (0, 1) for flag in flags)
            or not all(math.isfinite(value) for value in (remaining, total))):
        raise RuntimeError("invalid native status Boolean/timer signature")
    # A transition may race a PINE read. Reject that sample instead of joining
    # flags from two updates or silently following a replacement singleton.
    after = client.read_many([("read32", STATUS_ROOT), ("read32", 0x01ABC89C),
                              ("read32", controller + 0x118), ("read32", 0x01897C48),
                              ("read32", user_root + 0x33C),
                              *[("read8", address) for address in flag_addresses]])
    if (after != [root, controller, stage, user_root, 0, *flags]
            or list(process_identity()) != process
            or client.query_string("uuid") != UUID
            or client.status()["status"] != "running"):
        raise RuntimeError("native respawn observation changed during sample")
    return dict(wall_timestamp=time.time(), process=process, uuid=UUID, stage=stage,
                status_root=root, restricted=bool(flags[0]), outside_map_status=bool(flags[1]),
                timer_boolean0=bool(flags[2]), timer_running=bool(flags[3]),
                timer_remaining=remaining, timer_total=total,
                evidence="cached_native_status_not_widget_visibility", memory_writes=0, inputs_sent=0)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--ipc-port", type=int, default=28012)
    parser.add_argument("--seconds", type=float, default=0)
    parser.add_argument("--interval", type=float, default=0.5)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if (not math.isfinite(args.seconds) or not 0 <= args.seconds <= 600
            or not math.isfinite(args.interval) or not 0.2 <= args.interval <= 15):
        parser.error("seconds must be 0..600 and interval 0.2..15")
    from rpcs3_assist_probe import process_identity
    from rpcs3ctl import PineClient
    client = PineClient(args.ipc_port)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    with args.output.open("x") as journal:
        first = inspect(client, process_identity)
        deadline = time.monotonic() + args.seconds
        current = first
        while True:
            if any(current[key] != first[key] for key in ("process", "uuid", "status_root")):
                raise RuntimeError("native status lifetime changed between samples")
            journal.write(json.dumps(current) + "\n")
            journal.flush()
            print(json.dumps(current), flush=True)
            if time.monotonic() >= deadline:
                return 0
            time.sleep(min(args.interval, max(0, deadline - time.monotonic())))
            current = inspect(client, process_identity)


if __name__ == "__main__":
    raise SystemExit(main())
