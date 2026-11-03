"""Extend the qualified exact-key reader with the same-key P0 absence guard.

The prior process/socket/UUID/runtime/source checks, exclusive output, repeated
snapshot and descriptor refusals remain unchanged. No native calls or writes.
"""
import hashlib
import struct

import read_received_compact022 as prior


MAX_READ_BYTES = 8192
WORLD_SCHEMA = [(0x01161F38, 5), (0x01161F3C, 0x808017FD), (0x01161F40, 0x908)]


def world_absence(reader, manager):
    # Same exact 0047e3cc type/class lookup as the existing P2 reader; type0,
    # class1. Stride0x908 is native808017fd's object size at01161f40.
    descriptor = manager + 0x49398 + 0x10
    locations = [("read32", descriptor + offset) for offset in range(0, 16, 4)]
    header = reader.many(locations)
    relative, count_word, stride, _ = header
    count = struct.unpack(">h", struct.pack(">H", count_word & 0xFFFF))[0]
    reader.descriptor_observations.append(dict(
        raw_type=0, manager=manager, descriptor=descriptor,
        descriptor_words=header, count_signed16=count))
    if not 0 <= count <= 64:
        raise RuntimeError("unsupported P0 descriptor count")
    keys = []
    key_locations = []
    if count:
        if relative == 0xFFFFFFFF or stride != 0x908:
            raise RuntimeError("unsupported populated P0 descriptor offset/stride")
        rows = (manager + 0x40A0 + relative) & 0xFFFFFFFF
        prior.address(rows, count * stride, 8)
        key_locations = [("read64", rows + index * stride) for index in range(count)]
        keys = reader.many(key_locations)
        if prior.TARGET in keys:
            raise RuntimeError("same-key P0 character exists; compact fallback is not qualified")
    if (reader.many(key_locations) != keys or reader.many(locations) != header
            or reader.word(0x01AD5FA4) != manager):
        raise RuntimeError("P0 manager/descriptor/keys changed within bounded read")
    return dict(raw_type=0, descriptor=descriptor, descriptor_words=header,
                count=count, target_absent=True,
                interpretation="Native0047e3cc exact same-key type0/class1 lookup returns null")


original_snapshot = prior.snapshot
original_verify_source = prior.verify_source


def snapshot(reader):
    compact = original_snapshot(reader)
    compact["same_key_P0_absence"] = world_absence(reader, compact["manager"])
    return compact


def verify_source(reader, source):
    original_verify_source(reader, source)
    actual = reader.many([("read32", address) for address, _ in WORLD_SCHEMA])
    if actual != [value for _, value in WORLD_SCHEMA]:
        raise RuntimeError("native World schema header/object size differs")


def main():
    # The qualified NVIDIA image uses Python 3.10, before file_digest existed.
    # Preserve the exact executable SHA check with bounded host-file chunks.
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
    return prior.main()


if __name__ == "__main__":
    raise SystemExit(main())
