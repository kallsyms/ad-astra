#!/usr/bin/env python3
"""Bounded read-only normal-key/config snapshot, beside the accepted owner reader."""

import hashlib
import struct
import time


KEY = 0x1F8692DE
REAL = 0x8080000F
CODE = {
    0x00213E74: 0x8084001C,
    0x00286428: 0x81460004,
    0x0028643C: 0x30C60018,
    0x003AD760: 0xC03D001C,
    0x003AD7F0: 0x80A5947C,
    0x003AD804: 0xD0210078,
    0x003AD840: 0x807F125C,
    0x003AD84C: 0x30991260,
    0x0057C17C: 0x80630004,
}


def pointer(value, extent=4):
    if value % 4 or not 0x10000 <= value <= 0x70000000 - extent:
        raise RuntimeError("normal-key pointer outside the guarded guest range")
    return value


def words(client, addresses):
    return client.read_many([("read32", address) for address in addresses])


def config_snapshot(client):
    addresses = [0x01ACBE74 + index * 4 for index in range(4)]
    selection = words(client, addresses)
    handle, offset = selection[2:]
    if handle != 0x80B1A06D or offset != 0xE0:
        raise RuntimeError("selected runtime configuration is not the qualified Restoration row")
    # This selected pair is the pinned asset reference, not a positive datum.
    # Exact00395040 srawi/srwi/or/and selects its separate cache bank0x58d.
    # The earlier positive-only reader and receiver arena are inapplicable.
    root = pointer(client.read("read32", 0x01896D50))
    tables = pointer(client.read("read32", root))
    signed = handle - (1 << 32)
    shifted = (signed >> 13) & 0xFFFFFFFF
    bank = shifted & ((shifted >> 18) | 0x3FF)
    if bank != 0x58D:
        raise RuntimeError("pinned asset cache-bank arithmetic changed")
    table = pointer(tables + bank * 64, 64)
    data, stride, mask = words(client, [table + item for item in (0x10, 0x30, 0x34)])
    if not 0 < stride <= 1 << 20:
        raise RuntimeError("selected configuration slot stride is outside the guard")
    slot = pointer(data + (handle & 0x1FFF) * stride, 12)
    indirect = client.read("read32", slot + 8)
    base = (slot - (indirect & mask)) & 0xFFFFFFFF
    # Asset bank0x58d materializes this exact tagged view above0x70000000.
    # This read-only asset guard is separate from native receiver/slot guards.
    if base % 4 or not 0x10000 <= base <= 0x80000000 - 138834:
        raise RuntimeError("selected asset view exceeds its bounded readable range")
    selected = base + offset
    head = words(client, [selected + item for item in (0, 0x1C)])
    if head != [0x648999F4, 0x40A00000]:
        raise RuntimeError("selected configuration category/default differs from the pinned 5-second row")
    checks = [(0x01896D50, root), (root, tables), (table + 0x10, data),
              (table + 0x30, stride), (table + 0x34, mask), (slot + 8, indirect)]
    checks.extend(zip(addresses, selection))
    checks.extend([(selected, head[0]), (selected + 0x1C, head[1])])
    return {"selection_words": selection, "asset_reference": f"{handle:08x}", "bank": bank, "offset": offset,
            "root": root, "tables": tables, "table": table, "data": data,
            "stride": stride, "mask": mask, "slot": slot, "indirection": indirect,
            "resolved_asset_base": base, "selected": selected, "category": "648999f4",
            "default_raw": "40a00000", "default_seconds": 5.0}, checks


def snapshot(client, binding, verify_subject, expected_seconds):
    """The caller supplies the unchanged006 stable_subject guard, not an owner guess."""
    start = time.time()
    verify_subject(client, binding)
    if expected_seconds not in (3, 5, 7):
        raise RuntimeError("unplanned effective-map expectation")
    if words(client, list(CODE)) != list(CODE.values()):
        raise RuntimeError("normal-key exact code guards changed")
    static_addresses = [0x01897C80, 0x01ACC25C, 0x01ACC268,
                        0x013ECA48 + 0x1C, 0x0185D558, 0x01AA947C]
    expected_static = [0x01ACC268, 0x013E9248, 0x013ECA48,
                       0x0185D558, 0x0057C174, KEY]
    if words(client, static_addresses) != expected_static:
        raise RuntimeError("normal-key singleton/interface/key binding changed")
    config, config_checks = config_snapshot(client)
    address = pointer(client.read("read32", 0x01ACC260))
    count = client.read("read32", address)
    # Conservative read limit, not a claim about the native map's capacity.
    if not 0 < count <= 256:
        raise RuntimeError("effective map count exceeds this bounded snapshot")
    pointer(address, 4 + count * 24)
    raw = words(client, [address + 4 + index * 4 for index in range(count * 6)])
    entries = []
    for index in range(count):
        row = raw[index * 6:(index + 1) * 6]
        entries.append({"index": index, "key": f"{row[0]:08x}",
                        "schema": f"{row[1]:08x}",
                        "raw_hex": struct.pack(">6I", *row).hex()})
    matches = [entry for entry in entries if entry["key"] == f"{KEY:08x}"]
    if len(matches) != 1 or matches[0]["schema"] != f"{REAL:08x}":
        raise RuntimeError("effective map lacks one uniquely typed normal Real")
    normal_raw = bytes.fromhex(matches[0]["raw_hex"])
    seconds = struct.unpack(">f", normal_raw[8:12])[0]
    if seconds != expected_seconds:
        raise RuntimeError(f"effective normal-key is {seconds}, expected {expected_seconds}")
    checks = list(zip(static_addresses, expected_static)) + config_checks
    checks.extend([(0x01ACC260, address), (address, count)])
    if words(client, [where for where, _ in checks]) != [expected for _, expected in checks]:
        raise RuntimeError("map/configuration pointers changed during non-atomic read")
    # Recheck the full bounded bytes; no assumption that a stable pointer/count
    # makes an in-place rebuild atomic with this observation.
    again = words(client, [address + 4 + index * 4 for index in range(count * 6)])
    if again != raw:
        raise RuntimeError("effective map entries changed during the read")
    verify_subject(client, binding)
    packed = struct.pack(">{}I".format(len(raw)), *raw)
    siblings = b"".join(bytes.fromhex(entry["raw_hex"]) for entry in entries
                        if entry["key"] != f"{KEY:08x}")
    return {"start_unix": start, "end_unix": time.time(), "non_atomic": True,
            "map": address, "count": count, "entries": entries,
            "normal_seconds": seconds, "normal_index": matches[0]["index"],
            "map_sha256": hashlib.sha256(packed).hexdigest(),
            "siblings_sha256": hashlib.sha256(siblings).hexdigest(),
            "selected_configuration": config, "memory_writes": 0, "native_calls": 0}
