#!/usr/bin/env python3
"""Join the registered collectible class by GUID and complete typed field order.

Only normalized metadata and the Wretched Eye interaction target are exported.
Inputs remain private extracted executables and the installed component tag.
The known legacy consumer identifies the field; equal typed order provides its
native offset. The importable source-schema index also handles changed GUIDs
and recursive fixed-array field metadata. A metadata join does not independently
name other fields or recover native interactions.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct


GUID = 0xEA5E68B4
LEGACY_DESCRIPTOR_VA = 0x0114F800
COLLECTIBLE_CLASS = 0x808034A1
NATIVE_TYPE_INDEX = 0x12B1130
NATIVE_TYPE_COUNT = 14848
NATIVE_METADATA_IMAGES = {
    "8f0009a268f5ebd13ae38bac0dd752a95df737574af720e01ac97570d535b660",
    "672f03411c0503dfbcda804cbb9fb27cdd9a8d73a8bcb71bf0c4f688073b0833",
}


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
        fixed_array = None
        if kind == 12:
            extra = list(struct.unpack_from(endian + "II", pairs, cursor))
            cursor += 8
        elif kind == 11:
            # Inline fixed-array metadata has three padded u32 words, then a
            # bounded nested field table. Count/typed children are invariant;
            # the element stride changes with native pointer width.
            count, zero0, stride, zero1, child_pairs, zero2 = struct.unpack_from(
                endian + "6I", pairs, cursor)
            cursor += 24
            end = cursor + child_pairs * 8
            if (zero0 or zero1 or zero2 or not 0 < count <= 4096 or
                    not 0 < stride <= 65536 or end > len(pairs)):
                raise ValueError("invalid inline fixed-array metadata")
            children = decode_fields(pairs[cursor:end], endian, packed_kind)
            cursor = end
            extra = dict(count=count, fields=[
                dict(kind=child["kind"], extra=child["extra"]) for child in children])
            fixed_array = dict(count=count, stride=stride, fields=children)
        row = dict(index=len(fields), offset=offset, kind=kind, extra=extra)
        if fixed_array is not None:
            row["fixed_array"] = fixed_array
        fields.append(row)
    if cursor != len(pairs):
        raise ValueError("incomplete registered field descriptor")
    return fields


def native_type_index(image):
    """Resolve source schema IDs through the verified build56578 type index.

    The bank/ordinal are distinct little-endian shorts. Reusing a legacy GUID
    misses classes whose typed fields remain compatible but whose GUID changed.
    Runtime descriptors also have longer spans than the simple84-byte records.
    """
    if hashlib.sha256(image).hexdigest() not in NATIVE_METADATA_IMAGES:
        raise ValueError("unsupported native metadata image")
    if len(image) < NATIVE_TYPE_INDEX + NATIVE_TYPE_COUNT * 16 or struct.unpack_from(
            "<IQ", image, NATIVE_TYPE_INDEX - 12) != (0x808000E9, NATIVE_TYPE_COUNT):
        raise ValueError("unsupported native type-index header")
    result, last_guid = {}, -1
    for entry in range(NATIVE_TYPE_INDEX, NATIVE_TYPE_INDEX + NATIVE_TYPE_COUNT * 16, 16):
        delta, bank, index, reserved = struct.unpack_from("<qHHI", image, entry)
        descriptor = entry + delta
        if (bank > 2 or index >= 8192 or reserved or descriptor < 0 or
                descriptor + 32 > len(image)):
            raise ValueError("invalid native type-index entry")
        span, guid, _, parent, size = struct.unpack_from("<Q4I", image, descriptor)
        if (not 32 <= span <= 1048576 or descriptor + span > len(image) or
                size > 16777216 or guid <= last_guid):
            raise ValueError("invalid native type descriptor")
        if parent != 0xFFFFFFFF and not 0x80800000 <= parent < 0x80806000:
            raise ValueError("invalid native source parent schema")
        schema = 0x80800000 | bank << 13 | index
        if schema in result:
            raise ValueError("duplicate native source schema")
        result[schema] = dict(
            schema=f"{schema:08x}", guid=f"{guid:08x}", index_offset=entry,
            descriptor_offset=descriptor, span=span, size=size,
            parent=None if parent == 0xFFFFFFFF else f"{parent:08x}")
        last_guid = guid
    return result


def native_fields_for_schema(image, schema, index=None):
    """Return (descriptor_offset, field_table_offset, fields) for a source ID."""
    if index is None:
        index = native_type_index(image)
    if schema not in index:
        raise ValueError("source schema absent from native type index")
    row = index[schema]
    descriptor = row["descriptor_offset"]
    if row["span"] < 64:
        raise ValueError("native type has no supported registered field-table header")
    field = descriptor + 56
    delta = struct.unpack_from("<q", image, field)[0]
    table = field + delta
    if not delta or table < 0 or table + 8 > len(image):
        raise ValueError("native registered field table is absent or out of bounds")
    count = struct.unpack_from("<Q", image, table)[0]
    end = table + 8 + count * 8
    if count > 4096 or end > len(image):
        raise ValueError("native registered field table exceeds bounds")
    return descriptor, table, decode_fields(image[table + 8:end], "<")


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
