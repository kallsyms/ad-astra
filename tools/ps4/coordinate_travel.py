#!/usr/bin/env python3
"""Place the solo shadPS4 player at a measured coordinate during a same-map lab load."""

import argparse
from contextlib import closing, contextmanager
import json
import math
import os
from pathlib import Path
import signal
import struct
import subprocess
import time

from assist_memory import Memory
from player_position import NoLiveBody
from route_follow import controller_lock, valid_point

RECORD = struct.Struct("<4f4fI12x")
XYZ = struct.Struct("<3f")
PAGE = os.sysconf("SC_PAGE_SIZE")
CHUNK = 8 << 20


def placement_table(path, group, fallback_groups):
    """Build the exact identity-placement table exported by map_spawns.py."""
    groups = json.loads(path.read_text())
    entry, = [entry for entry in groups if any(p["group"] == group for p in entry["points"])]
    transform = entry["transform"]
    if transform["position"] != [0, 0, 0] or transform["rotation"] != [0, 0, 0, 1]:
        raise ValueError("local-to-world placement transform is not identity")
    rows = entry["points"]
    if len(rows) < 2:
        raise ValueError("need multiple rows for table identification")
    original = b"".join(RECORD.pack(*row["rotation"], *row["position"], 1, int(row["group"], 16))
                        for row in rows)
    selected = {group, *fallback_groups}
    if not selected.issubset({row["group"] for row in rows}):
        raise ValueError("fallback group is outside the requested placement table")
    offsets = [i * RECORD.size + 16 for i, row in enumerate(rows) if row["group"] in selected]
    return original, offsets


def resident_ranges(fd, start, end):
    for base in range(start, end, CHUNK):
        limit = min(base + CHUNK, end)
        count = (limit - base) // PAGE
        bits = os.pread(fd, count * 8, base // PAGE * 8)
        if len(bits) != count * 8:
            raise ValueError("short pagemap read")
        first = None
        for i, (entry,) in enumerate(struct.iter_unpack("<Q", bits)):
            addr = base + i * PAGE
            if entry >> 63:
                if first is None:
                    first = addr
            elif first is not None:
                yield first, addr
                first = None
        if first is not None:
            yield first, limit


def find_table(memory, original):
    matches = set()
    with (memory.proc / "pagemap").open("rb", buffering=0) as pagemap:
        for line in (memory.proc / "maps").read_text().splitlines():
            limits, perm, *_ = line.split()
            if not perm.startswith("rw"):
                continue
            start, end = (int(v, 16) for v in limits.split("-"))
            previous_end, carry = None, b""
            for low, high in resident_ranges(pagemap.fileno(), max(start, 0x2c00000), min(end, 0x400000000)):
                if low != previous_end:
                    carry = b""
                segment = os.pread(memory.fd, high - low, low)
                if len(segment) != high - low:
                    raise ValueError("mapping changed during scan")
                data = carry + segment
                offset = data.find(original)
                while offset >= 0:
                    address = low - len(carry) + offset
                    if address % 16 == 0:
                        matches.add(address)
                    offset = data.find(original, offset + 1)
                carry = data[-(len(original) - 1):]
                previous_end = high
    if len(matches) != 1:
        locations = ", ".join(hex(address) for address in sorted(matches))
        raise ValueError(
            f"expected one resident copy of the full placement table, found {len(matches)}: {locations}")
    return matches.pop()


@contextmanager
def paused(memory):
    memory.check_process()
    try:
        os.kill(memory.pid, signal.SIGSTOP)
        deadline = time.monotonic() + 2
        while time.monotonic() < deadline:
            states = []
            for task in (memory.proc / "task").iterdir():
                try:
                    states.append((task / "stat").read_text().rsplit(")", 1)[1].split()[0])
                except FileNotFoundError:
                    continue
            if states and all(state in ("T", "t") for state in states):
                break
            time.sleep(.01)
        else:
            raise ValueError("emulator did not pause")
        yield
    finally:
        memory.check_process()
        os.kill(memory.pid, signal.SIGCONT)


def request(socket, body=None):
    # Relative paths also work when the full run directory exceeds AF_UNIX's path limit.
    cmd = ["curl", "-fsS", "--max-time", "6", "--unix-socket", socket.name]
    if body is None:
        return json.loads(subprocess.check_output(cmd + ["http://localhost/"], cwd=socket.parent))
    subprocess.run(cmd + ["-H", "Content-Type: application/json", "--data", json.dumps(body),
                          "http://localhost/travel"], cwd=socket.parent, check=True)


def current(args):
    state, = request(args.socket)
    if (state["session"], state["activity"], state["phase"]) != (args.session, args.activity, args.phase):
        raise ValueError("unexpected activity session or objective")
    return state


def settled(state, scene):
    return (state["current"] == scene and state["scene_ready"] and
            state["goal_phase"] == 0 and not state["load_pending"])


def travel(args, memory, log):
    original, offsets = placement_table(args.placements, args.group, args.fallback_group)
    body = memory.player()
    if memory.start_ticks != args.start_ticks:
        raise ValueError("unexpected emulator lifetime")
    state = current(args)
    if not settled(state, args.current):
        raise ValueError("source scene is not settled")
    table = find_table(memory, original)
    if args.inspect:
        log("located", address=hex(table), player=memory.guard_player(body), state=current(args))
        return
    target = args.xyz
    if not valid_point(target):
        raise ValueError("expected a finite world coordinate")
    before = current(args)
    if (not settled(before, args.current) or
            args.group not in [row["group"] for row in before["groups"]]):
        raise ValueError("need an eligible group at the settled source")
    previous = memory.guard_player(body)
    time.sleep(.15)
    if math.dist(previous["position"], memory.guard_player(body)["position"]) > .08:
        raise ValueError("player is moving")
    value = XYZ.pack(*target)
    replacement = bytearray(original)
    for offset in offsets:
        replacement[offset:offset + XYZ.size] = value
    log("prepared", address=hex(table), group=args.group, offsets=offsets, target=target,
        fallback_groups=args.fallback_group, original=original.hex(), player=previous, state=before)
    applied = []
    try:
        with paused(memory):
            memory.guard_player(body)
            if os.pread(memory.fd, len(original), table) != original:
                raise ValueError("placement table changed before use")
            for offset in offsets:
                applied.append(offset)
                memory.write(table + offset, value)
            if os.pread(memory.fd, len(original), table) != replacement:
                raise ValueError("placed table failed readback")
        request(args.socket, dict(session=args.session, activity=args.activity, group=args.group))
        log("accepted")
        deadline = time.monotonic() + 20
        while time.monotonic() < deadline:
            state = current(args)
            if (settled(state, args.current) and state["current_hash"] == args.group and
                    state.get("observation_occurrence", 0) > before.get("observation_occurrence", 0)):
                try:
                    landed = memory.player()
                except NoLiveBody:
                    time.sleep(.12)
                    continue
                if body["body"] == landed["body"] or math.dist(landed["position"], target) > .65:
                    raise ValueError("new local body did not settle at requested position")
                log("landed", player=landed, state=state)
                break
            time.sleep(.12)
        else:
            raise ValueError("same-scene load timed out")
    finally:
        if applied:
            with paused(memory):
                live = bytearray(os.pread(memory.fd, len(original), table))
                for offset in applied:
                    field = slice(offset, offset + XYZ.size)
                    if live[field] not in (value, original[field]):
                        raise ValueError("table ownership changed; inspect trial before further use")
                    live[field] = original[field]
                if live != original:
                    raise ValueError("placement table changed; inspect trial before further use")
                for offset in applied:
                    memory.write(table + offset, original[offset:offset + XYZ.size])
                if os.pread(memory.fd, len(original), table) != original:
                    raise ValueError("placement restoration failed")
            log("restored")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("trial", "socket", "placements", "journal"):
        parser.add_argument("--" + name, required=True, type=Path)
    for name in ("pid", "start-ticks", "current"):
        parser.add_argument("--" + name, required=True, type=int)
    for name in ("activity", "session", "phase", "group"):
        parser.add_argument("--" + name, required=True)
    parser.add_argument("--fallback-group", action="append", default=[], metavar="HASH",
                        help="also place a measured native fallback group in this same table")
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--xyz", nargs=3, type=float, metavar=("X", "Y", "Z"))
    mode.add_argument("--inspect", action="store_true", help="locate source placements read-only")
    args = parser.parse_args()
    def interrupted(signum, frame):
        raise InterruptedError(f"received signal {signum}")

    signal.signal(signal.SIGTERM, interrupted)
    with controller_lock(args.trial), args.journal.open("x") as journal:
        def log(kind, **data):
            journal.write(json.dumps(dict(kind=kind, time=time.time(), **data)) + "\n")
            journal.flush()
            os.fsync(journal.fileno())
        with closing(Memory(args.pid, writable=not args.inspect)) as memory:
            travel(args, memory, log)


if __name__ == "__main__":
    main()
