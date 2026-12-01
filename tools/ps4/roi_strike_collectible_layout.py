#!/usr/bin/env python3
"""Join the registered collectible class by GUID and complete typed field order.

Only normalized metadata and the Wretched Eye interaction target are exported.
Inputs remain private extracted executables and the installed component tag.
The known legacy consumer identifies the field; equal typed order provides its
native offset. This does not name other fields or recover native interactions.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct


GUID = 0xEA5E68B4
LEGACY_DESCRIPTOR_VA = 0x0114F800
COLLECTIBLE_CLASS = 0x808034A1


def read_at(handle, offset, size):
    if offset < 0:
        raise ValueError("negative metadata offset")
    handle.seek(offset)
    value = handle.read(size)
    if len(value) != size:
        raise ValueError("metadata extends outside the image")
    return value


def legacy_fields(path, descriptor_va=LEGACY_DESCRIPTOR_VA, guid=GUID):
    with path.open("rb") as handle:
        header = read_at(handle, 0, 64)
        if header[:6] != b"\x7fELF\x02\x02":
            raise ValueError("expected legacy big-endian ELF64")
        phoff = struct.unpack_from(">Q", header, 32)[0]
        stride, count = struct.unpack_from(">HH", header, 54)
        offsets = []
        for index in range(count):
            kind, _, offset, address, _, size, _, _ = struct.unpack(
                ">IIQQQQQQ", read_at(handle, phoff + index * stride, 56))
            if kind == 1 and address <= descriptor_va < address + size:
                offsets.append(offset + descriptor_va - address)
        if len(offsets) != 1:
            raise ValueError("legacy descriptor has no unique file mapping")
        descriptor = offsets[0]
        body = read_at(handle, descriptor, 48)
        if struct.unpack_from(">I", body, 4)[0] != guid:
            raise ValueError("legacy collectible GUID changed")
        table = descriptor + 40 + struct.unpack_from(">i", body, 40)[0]
        count = struct.unpack(">I", read_at(handle, table, 4))[0]
        pairs = read_at(handle, table + 4, count * 8)
        return descriptor, decode_fields(pairs, ">", packed_kind=True)


def decode_fields(pairs, endian, packed_kind=False):
    fields, cursor = [], 0
    while cursor < len(pairs):
        offset, kind = struct.unpack_from(endian + "II", pairs, cursor)
        cursor += 8
        if packed_kind:
            if kind & 0xFFFFFF:
                raise ValueError("unexpected legacy field kind payload")
            kind >>= 24
        if kind < 1 or kind > 12:
            raise ValueError("unsupported registered field kind")
        extra = []
        if kind == 12:
            extra = list(struct.unpack_from(endian + "II", pairs, cursor))
            cursor += 8
        fields.append(dict(index=len(fields), offset=offset, kind=kind, extra=extra))
    if cursor != len(pairs):
        raise ValueError("incomplete registered field descriptor")
    return fields


def native_fields(image, guid=GUID):
    needle = struct.pack("<II", guid, 0)
    descriptors, after = [], 0
    while (found := image.find(needle, after)) >= 0:
        after = found + len(needle)
        descriptor = found - 8
        if descriptor < 8 or struct.unpack_from("<II", image, descriptor - 8) != (0x80800050, 0):
            continue
        if struct.unpack_from("<Q", image, descriptor)[0] != 84:
            continue
        field = descriptor + 56
        table = field + struct.unpack_from("<q", image, field)[0]
        count = struct.unpack_from("<Q", image, table)[0]
        if count > 4096 or table + 8 + count * 8 > len(image):
            raise ValueError("invalid native registered field extent")
        descriptors.append((descriptor, table, decode_fields(image[table + 8:table + 8 + count * 8], "<")))
    if len(descriptors) != 1:
        raise ValueError("native collectible GUID has no unique registered descriptor")
    return descriptors[0]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--legacy-elf", type=Path, required=True)
    parser.add_argument("--native-image", type=Path, required=True)
    parser.add_argument("--component", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    legacy_descriptor, legacy = legacy_fields(args.legacy_elf)
    image = args.native_image.read_bytes()
    with args.legacy_elf.open("rb") as handle:
        legacy_hash = hashlib.file_digest(handle, "sha256").hexdigest()
    descriptor, table, native = native_fields(image)
    if [(f["kind"], f["extra"]) for f in legacy] != [(f["kind"], f["extra"]) for f in native]:
        raise ValueError("typed field order changed; ordinal join is unqualified")
    targets = [f["index"] for f in legacy if f["offset"] == 0x194]
    if len(targets) != 1:
        raise ValueError("legacy consumer field has no unique descriptor")
    index = targets[0]
    blob = args.component.read_bytes()
    if struct.unpack_from("<Q", blob)[0] != len(blob):
        raise ValueError("component resource size mismatch")
    root = 24 + struct.unpack_from("<q", blob, 24)[0]
    if struct.unpack_from("<I", blob, root - 4)[0] != COLLECTIBLE_CLASS:
        raise ValueError("component does not contain collectible class")
    offset = native[index]["offset"]
    target = struct.unpack_from("<I", blob, root + offset)[0]
    output = dict(version=1, legacyClass=f"{COLLECTIBLE_CLASS:08x}", guid=f"{GUID:08x}",
                  legacyDescriptorVA=f"{LEGACY_DESCRIPTOR_VA:08x}", legacyDescriptorOffset=f"{legacy_descriptor:08x}",
                  nativeDescriptorOffset=f"{descriptor:08x}", nativeFieldTableOffset=f"{table:08x}",
                  legacy=legacy, native=native, sameTypedFieldOrder=True,
                  legacyExecutableSHA256=legacy_hash,
                  nativeImageSHA256=hashlib.sha256(image).hexdigest(),
                  componentSHA256=hashlib.sha256(blob).hexdigest(),
                  componentRoot=root, targetFieldIndex=index, nativeTargetOffset=offset,
                  collectibleTarget=f"{target:08x}")
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(output, indent=2) + "\n")
    print(f"{len(native)} matched typed fields; target ordinal {index}, native +{offset:#x}: {target:08x}")


if __name__ == "__main__":
    main()
