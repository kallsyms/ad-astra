"""Read exact native reserved pools for one compact-only contact candidate.

Inherits reader022's executable/process/socket/lifecycle/source checks. Source
0047c8b8 fixes pool capacities, bases, strides and schemas; zero keys are empty
reserved slots. No arbitrary count, native calls, writes or address search.
"""
import hashlib
import struct

import read_received_compact022 as prior


MAX_READ_BYTES = 12 * 1024
COMPACT = dict(raw_type=2, capacity=231, relative=0x12C68, stride=0x30,
               schema=0x80801810)
WORLD = dict(raw_type=0, capacity=20, relative=0x640, stride=0x908,
             schema=0x808017FD)
# Exact initialized compact branch and capacity/stride/base literals. These
# supplement the inherited lookup/getter/schema executable checks.
POOL_CODE = {
    0x0047CA40: 0x388000E7,  # rawtype2 capacity231
    0x0047CA88: 0x3CA00001,
    0x0047CA90: 0x60A56D08,  # compact rows manager+16d08
    0x0047CA94: 0x39200030,  # stride48
    0x0047CAA0: 0x90860004,
    0x0047CAA4: 0x91260008,
    0x0047CAA8: 0x90660000,
    0x0047C934: 0x306346E0,  # World rows manager+46e0
    0x0047C930: 0x38A00908,  # stride908
    0x0047C8E4: 0x39000014,  # World capacity20
    0x0047E798: 0x38A000E7,  # initialization reserves231 type2 parents
    0x0047E96C: 0x38A000E7,  # reset repeats231
    0x01161F38: 5,
    0x01161F3C: 0x808017FD,
    0x01161F40: 0x908,
}
original_verify_source = prior.verify_source


def verify_source(reader, source):
    original_verify_source(reader, source)
    actual = reader.many([("read32", address) for address in POOL_CODE])
    if actual != list(POOL_CODE.values()):
        raise RuntimeError("native reserved-pool branch/schema differs")


def read_pool(reader, manager, contract):
    descriptor = manager + 0x49398 + contract["raw_type"] * 0x60 + 0x10
    locations = [("read32", descriptor + offset) for offset in range(0, 16, 4)]
    header = reader.many(locations)
    capacity = struct.unpack(">h", struct.pack(">H", header[1] & 0xFFFF))[0]
    reader.descriptor_observations.append(dict(
        raw_type=contract["raw_type"], manager=manager, descriptor=descriptor,
        descriptor_words=header, reserved_capacity_signed16=capacity))
    if (header[0] != contract["relative"] or capacity != contract["capacity"]
            or header[2] != contract["stride"] or header[3] != contract["schema"]):
        raise RuntimeError("exact reserved pool base/capacity/stride/schema differs")
    rows = (manager + 0x40A0 + header[0]) & 0xFFFFFFFF
    prior.address(rows, capacity * contract["stride"], 8)
    key_locations = [("read64", rows + index * contract["stride"])
                     for index in range(capacity)]
    keys = reader.many(key_locations)
    return dict(descriptor=descriptor, header=header, locations=locations,
                rows=rows, key_locations=key_locations, keys=keys)


def stable_pool(reader, manager, pool):
    if (reader.many(pool["key_locations"]) != pool["keys"]
            or reader.many(pool["locations"]) != pool["header"]
            or reader.word(0x01AD5FA4) != manager):
        raise RuntimeError("native pool manager/descriptor/key slots changed")


def snapshot(reader):
    manager = reader.word(0x01AD5FA4)
    prior.address(manager, 0x49698, 4)
    compact = read_pool(reader, manager, COMPACT)
    target = [index for index, key in enumerate(compact["keys"])
              if key == prior.TARGET]
    if len(target) != 1:
        raise RuntimeError("exact nonzero target key is not unique in compact pool")
    index, = target
    row = compact["rows"] + index * COMPACT["stride"]
    words = reader.many([("read32", row + offset) for offset in range(0, 48, 4)])
    raw = b"".join(struct.pack(">I", word) for word in words)
    if struct.unpack_from(">Q", raw)[0] != prior.TARGET:
        raise RuntimeError("target compact row key changed")
    world = read_pool(reader, manager, WORLD)
    if prior.TARGET in world["keys"]:
        raise RuntimeError("same-key P0 character exists; fallback is unqualified")
    stable_pool(reader, manager, compact)
    stable_pool(reader, manager, world)
    return dict(manager=manager, descriptor=compact["descriptor"],
        descriptor_words=compact["header"], rows=compact["rows"],
        slot_capacity=COMPACT["capacity"], stride=COMPACT["stride"],
        empty_slots=sum(key == 0 for key in compact["keys"]),
        target_index=index, row=row, row_hex=raw.hex(),
        target_key=f"{prior.TARGET:016x}",
        observer_indices=[i for i, key in enumerate(compact["keys"])
                          if key == prior.OBSERVER],
        keys_sha256=hashlib.sha256(b"".join(
            struct.pack(">Q", key) for key in compact["keys"])).hexdigest(),
        activity_raw=struct.unpack_from(">h", raw, 8)[0],
        class_raw=struct.unpack_from(">b", raw, 10)[0],
        level_raw=struct.unpack_from(">i", raw, 12)[0],
        light_raw=struct.unpack_from(">i", raw, 16)[0],
        same_key_P0_absence=dict(descriptor=world["descriptor"],
            descriptor_words=world["header"], slot_capacity=WORLD["capacity"],
            empty_slots=sum(key == 0 for key in world["keys"]),
            target_absent=True),
        interpretation="Reserved slots, not a live-peer count; exact-key lookup only")


def install():
    if not hasattr(hashlib, "file_digest"):
        def file_digest(stream, algorithm):
            digest = hashlib.new(algorithm)
            for chunk in iter(lambda: stream.read(1024 * 1024), b""):
                digest.update(chunk)
            return digest
        hashlib.file_digest = file_digest
    prior.MAX_READ_BYTES = MAX_READ_BYTES
    prior.snapshot = snapshot
    prior.verify_source = verify_source


def main():
    install()
    return prior.main()


if __name__ == "__main__":
    raise SystemExit(main())
