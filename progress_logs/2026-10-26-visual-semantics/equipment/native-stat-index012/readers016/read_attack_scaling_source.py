"""Read the exact current scaling asset and three bounded native overrides.

Private read-only trial guard. No input, writes, guest calls, retry or scan.
The variable-list enumeration is the exact bounded native213e58/286404 lookup.
"""

import argparse
import hashlib
import json
import math
from pathlib import Path
import struct
import time

from rpcs3_ammo_pickups import checked_pointer
from rpcs3_transition_state import UUID, verify_peer
from rpcs3ctl import PineClient


ASSET = 0x80B1A005
ASSET_SIZE = 3920
ASSET_SHA = "ea0da971f3e3759690a34e1d804005f888be63887fa8cd5a8c8eae0202db797a"
OVERRIDES = {
    0xF958F59E: ("incoming_and_target_lower_override", 0.0),
    0x015902F0: ("incoming_and_target_upper_override", 0.0),
    0x0DFED454: ("incoming1_target2_relative_bound_override", -10.0),
}


def resource_bank(handle):
    signed = handle - 0x100000000 if handle & 0x80000000 else handle
    shifted = signed >> 13
    return shifted & (((shifted & 0xFFFFFFFF) >> 18) | 0x3FF)


class GuardedReads:
    def __init__(self, client):
        self.client = client
        self.bytes = 0
        self.guards = []
        self.deadline = time.monotonic() + 10

    def words(self, address, count, hold=True):
        if time.monotonic() > self.deadline:
            raise RuntimeError("scaling read exceeds its 10-second bound")
        if count < 0 or self.bytes + count * 4 > 32768:
            raise RuntimeError("scaling read exceeds its 32 KiB bound")
        checked_pointer(address, count * 4)
        self.bytes += count * 4
        values = self.client.read_many([("read32", address + i * 4) for i in range(count)])
        if hold:
            self.guards.append((address, values))
        return values

    def word(self, address, hold=True):
        return self.words(address, 1, hold)[0]

    def recheck(self):
        for address, wanted in tuple(self.guards):
            if self.words(address, len(wanted), False) != wanted:
                raise RuntimeError("scaling source or selected lifetime changed during read")


def read_overrides(read):
    if read.word(0x01897C80) != 0x01ACC268:
        raise RuntimeError("registered variable receiver differs from the qualified singleton")
    if read.word(0x01ACC268) != 0x013ECA48:
        raise RuntimeError("variable receiver vtable differs")
    if read.word(0x013ECA64) != 0x0185D558 or read.word(0x0185D558) != 0x0057C174:
        raise RuntimeError("variable-list getter differs from source 57c174")
    table = read.word(0x01ACC260)
    count = read.word(table)
    if not 0 <= count <= 250:
        raise RuntimeError("variable count exceeds its exact 250-entry allocation")
    rows = read.words(table + 4, count * 6, False)
    # The native lookup keeps the last match. Hold every key to qualify absent
    # selectors, but only retain the selected override payloads as value guards.
    selected = {}
    for index in range(count):
        row = rows[index * 6:index * 6 + 6]
        address = table + 4 + index * 24
        if read.word(address) != row[0]:
            raise RuntimeError("variable keys changed during enumeration")
        if row[0] in OVERRIDES:
            selected[row[0]] = (address, row)
    float_selector_pointer = read.word(0x018F0B94)
    float_selector = read.word(float_selector_pointer)
    result = {}
    for key, (name, default) in OVERRIDES.items():
        match = selected.get(key)
        record = dict(hash=f"{key:08x}", source_name=name, native_default=default,
                      present=match is not None, used_as_float=False, effective_value=default)
        if match is not None:
            address, wanted = match
            row = read.words(address, 6)
            if row != wanted:
                raise RuntimeError("selected variable changed during enumeration")
            record.update(address=address, words=row)
            if row[1] == float_selector:
                value = struct.unpack(">f", struct.pack(">I", row[2]))[0]
                if not math.isfinite(value):
                    raise RuntimeError("nonfinite scaling override")
                record.update(used_as_float=True, effective_value=value)
        if record["effective_value"] != default:
            raise RuntimeError("scaling override differs from the reviewed sensitivity context: " + name)
        result[f"{key:08x}"] = record
    return dict(receiver=0x01ACC268, table=table, count=count,
                float_type_selector=float_selector, overrides=result)


def sample(client):
    read = GuardedReads(client)
    handle = read.word(0x01ACDB38)
    if handle != ASSET:
        raise RuntimeError("current scaling resource is not the exact manifest-qualified 80b1a005")
    owner = read.word(0x01896D50)
    pools = read.word(owner)
    bank = resource_bank(handle)
    descriptor = pools + bank * 64
    storage = read.word(descriptor + 0x10)
    stride = read.word(descriptor + 0x30)
    mask = read.word(descriptor + 0x34)
    if not 0 < stride <= 0x100000:
        raise RuntimeError("invalid exact resource-slot stride")
    slot = storage + (handle & 0x1FFF) * stride
    relocation = read.word(slot + 8)
    address = (slot - (relocation & mask)) & 0xFFFFFFFF
    words = read.words(address, ASSET_SIZE // 4)
    raw = struct.pack(">" + "I" * len(words), *words)
    if hashlib.sha256(raw).hexdigest() != ASSET_SHA:
        raise RuntimeError("current scaling asset does not match the exact qualified serialized layout")
    # Origin/type808024f4 is pinned by the manifest/tag receipt, not by treating
    # the array count at raw+4 as a schema. Fixed type size504 is not3920 extent.
    overrides = read_overrides(read)
    read.recheck()
    return dict(timestamp=time.time(), resource_handle=f"{handle:08x}",
                manifest_origin_type="808024f4", resource_bank=bank,
                resource_descriptor=descriptor, slot_stride=stride, slot=slot,
                address=address, payload_bytes=ASSET_SIZE, payload_sha256=ASSET_SHA,
                relative_bounds_1_to_2=[-10.0, 9999.0], runtime_overrides=overrides,
                read_bytes=read.bytes, all_sampled_readbacks_held=True,
                scope="Exact current scaling-source guard only; no damage or visual effect.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--port", type=int, default=28012)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    if args.pid <= 0 or args.output.exists():
        parser.error("require an owned PID and a new output")
    verify_peer(args.port, args.pid)
    client = PineClient(port=args.port)
    if client.query_string("uuid") != UUID or client.status()["status"] != "running":
        raise RuntimeError("exact supported running client required")
    result = sample(client)
    if client.query_string("uuid") != UUID or client.status()["status"] != "running":
        raise RuntimeError("client lifetime changed during source guard")
    verify_peer(args.port, args.pid)
    with args.output.open("x") as stream:
        stream.write(json.dumps(dict(pid=args.pid, uuid=UUID, **result), indent=2) + "\n")
    print(json.dumps(result, indent=2))


if __name__ == "__main__":
    main()
