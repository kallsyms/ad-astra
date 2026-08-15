#!/usr/bin/env python3
"""Add installed package revisions to a captured Destiny content manifest.

The tracked retail capture has a 264-byte signed envelope followed by the raw
protobuf consumed when the v1.24 content-manifest signature flag is disabled.
This tool preserves every existing protobuf field and inserts additional
package-registration entries immediately before the trailing field-5 token.
"""

from __future__ import annotations

import argparse
from pathlib import Path
import struct


SIGNED_ENVELOPE_SIZE = 264
UPDATE_PACKAGE_NAMESPACE = 0xA0000001


def read_varint(data: bytes, offset: int) -> tuple[int, int]:
    value = 0
    shift = 0
    while offset < len(data) and shift < 70:
        byte = data[offset]
        offset += 1
        value |= (byte & 0x7F) << shift
        if byte < 0x80:
            return value, offset
        shift += 7
    raise ValueError("truncated or oversized protobuf varint")


def encode_varint(value: int) -> bytes:
    if value < 0:
        raise ValueError("protobuf varints must be non-negative")
    out = bytearray()
    while value >= 0x80:
        out.append((value & 0x7F) | 0x80)
        value >>= 7
    out.append(value)
    return bytes(out)


def field_bounds(data: bytes, offset: int) -> tuple[int, int, int]:
    """Return (field_number, value_start, field_end) for one wire field."""
    key, value_start = read_varint(data, offset)
    field_number = key >> 3
    wire_type = key & 7
    if field_number == 0:
        raise ValueError(f"invalid protobuf field zero at offset {offset:#x}")
    if wire_type == 0:
        _, field_end = read_varint(data, value_start)
    elif wire_type == 1:
        field_end = value_start + 8
    elif wire_type == 2:
        size, payload_start = read_varint(data, value_start)
        value_start = payload_start
        field_end = payload_start + size
    elif wire_type == 5:
        field_end = value_start + 4
    else:
        raise ValueError(f"unsupported protobuf wire type {wire_type} at {offset:#x}")
    if field_end > len(data):
        raise ValueError(f"truncated protobuf field at offset {offset:#x}")
    return field_number, value_start, field_end


def top_level_fields(data: bytes) -> list[tuple[int, int, int, int]]:
    fields = []
    offset = 0
    while offset < len(data):
        field_start = offset
        field_number, value_start, field_end = field_bounds(data, offset)
        fields.append((field_number, field_start, value_start, field_end))
        offset = field_end
    return fields


def nested_string_field(data: bytes, wanted_field: int) -> str | None:
    for field_number, _, value_start, field_end in top_level_fields(data):
        if field_number == wanted_field:
            return data[value_start:field_end].decode("utf-8")
    return None


def package_entry(path: Path) -> tuple[str, bytes]:
    header = path.read_bytes()[:16]
    if len(header) != 16:
        raise ValueError(f"package header is shorter than 16 bytes: {path}")
    package_id = struct.unpack(">H", header[4:6])[0]
    header_id64 = struct.unpack(">Q", header[8:16])[0]
    name = path.name
    name_bytes = name.encode("utf-8")

    nested = bytearray()
    nested += b"\x08" + encode_varint(UPDATE_PACKAGE_NAMESPACE)
    nested += b"\x12" + encode_varint(len(name_bytes)) + name_bytes
    nested += b"\x18" + encode_varint(package_id)
    nested += b"\x20" + encode_varint(header_id64)
    return name, b"\x1a" + encode_varint(len(nested)) + nested


def augment(raw: bytes, packages: list[Path]) -> tuple[bytes, list[str]]:
    fields = top_level_fields(raw)
    existing_names = set()
    insert_at = len(raw)
    for field_number, field_start, value_start, field_end in fields:
        if field_number == 3:
            name = nested_string_field(raw[value_start:field_end], 2)
            if name is not None:
                existing_names.add(name)
        elif field_number == 5 and insert_at == len(raw):
            insert_at = field_start

    additions = bytearray()
    added_names = []
    for path in packages:
        name, entry = package_entry(path)
        if name in existing_names:
            continue
        additions += entry
        added_names.append(name)
        existing_names.add(name)
    return raw[:insert_at] + additions + raw[insert_at:], added_names


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Append installed package registrations to a Destiny content manifest"
    )
    parser.add_argument("input", type=Path, help="captured signed or raw manifest")
    parser.add_argument("output", type=Path, help="raw protobuf manifest to write")
    parser.add_argument(
        "--package",
        action="append",
        required=True,
        type=Path,
        help="installed .pkg file to register; repeat for multiple revisions",
    )
    parser.add_argument(
        "--input-is-raw",
        action="store_true",
        help="do not strip the 264-byte signed envelope from the input",
    )
    parser.add_argument("--force", action="store_true", help="replace an existing output")
    return parser.parse_args()


def main() -> int:
    args = parse_args()
    if args.output.exists() and not args.force:
        raise SystemExit(f"output already exists (pass --force): {args.output}")

    captured = args.input.read_bytes()
    if args.input_is_raw:
        raw = captured
    else:
        if len(captured) <= SIGNED_ENVELOPE_SIZE:
            raise SystemExit("signed input is shorter than its 264-byte envelope")
        raw = captured[SIGNED_ENVELOPE_SIZE:]

    result, added = augment(raw, args.package)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_bytes(result)
    print(f"wrote {args.output} ({len(raw)} -> {len(result)} bytes)")
    if added:
        for name in added:
            print(f"added {name}")
    else:
        print("all requested packages were already registered")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
