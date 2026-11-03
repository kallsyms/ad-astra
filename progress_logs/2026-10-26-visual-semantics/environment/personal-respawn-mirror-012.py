"""Bounded current-S01 mirror read; no writes or native calls."""

import hashlib
import struct
import time


KEY = 0x1F8692DE
REAL = 0x8080000F
CODE = {0x0071A338: 0x3C6001B3, 0x0071A33C: 0x80638860,
        0x0071A340: 0x30630008, 0x0071A344: 0x4E800020,
        0x003AD840: 0x807F125C, 0x003AD84C: 0x30991260}


def snapshot(client, binding, verify_subject, expected):
    if expected not in (3, 7):
        raise RuntimeError("unplanned current-mirror expectation")
    start = time.time()
    verify_subject(client, binding)
    if client.read_many([("read32", where) for where in CODE]) != list(CODE.values()):
        raise RuntimeError("current-mirror exact getter/layout code changed")
    root = client.read("read32", 0x01B28860)
    state = root + 8
    if state % 4 or not 0x10000 <= state < 0x70000000 - 0x1824:
        raise RuntimeError("current simulation view outside the bounded range")
    addresses = [("read32", state + 0x125C), ("read16", state + 0x1820),
                 ("read16", state + 0x17EE), ("read32", state + 0x16B0)]
    header = client.read_many(addresses)
    count, active, resolved, variable_hash = header
    if (count, active, resolved) != (7, 163, 163):
        raise RuntimeError("current S01 mirror count/activity/resolved selection differs")
    locations = [("read32", state + 0x1260 + index * 4) for index in range(count * 6)]
    raw = client.read_many(locations)
    entries = [raw[index:index + 6] for index in range(0, len(raw), 6)]
    matches = [entry for entry in entries if entry[0] == KEY]
    if len(matches) != 1 or matches[0][1] != REAL:
        raise RuntimeError("current S01 mirror lacks the unique typed normal key")
    actual = struct.unpack(">f", struct.pack(">I", matches[0][2]))[0]
    if actual != expected:
        raise RuntimeError(f"current S01 normal-key is {actual}, expected {expected}")
    if client.read_many(locations) != raw or client.read_many(addresses) != header or client.read("read32", 0x01B28860) != root:
        raise RuntimeError("current S01 mirror changed during non-atomic read")
    verify_subject(client, binding)
    siblings = b"".join(struct.pack(">6I", *entry) for entry in entries if entry[0] != KEY)
    return {"start_unix": start, "end_unix": time.time(), "non_atomic": True,
            "root": root, "state": state, "count": count, "active": active,
            "resolved": resolved, "variable_state_hash": variable_hash,
            "normal_seconds": actual, "entries_raw_words": entries,
            "siblings_sha256": hashlib.sha256(siblings).hexdigest(),
            "memory_writes": 0, "native_calls": 0}
