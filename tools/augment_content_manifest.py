#!/usr/bin/env python3
"""Modify a captured Destiny content manifest for local preservation runs.

The tracked retail capture has a 264-byte signed envelope followed by the raw
protobuf consumed when the v1.24 content-manifest signature flag is disabled.
This tool preserves every existing protobuf field and inserts additional
package-registration entries immediately before the trailing field-5 token.
It can also rewrite equal-length content IDs inside entitlement (field-2)
records without changing the surrounding protobuf layout, or experimentally
remove the nested license-requirement field from selected entitlement records.
These mutations do not grant a platform entitlement; live RPCS3 tests showed
that they do not populate the client-local account-offer ownership state.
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


def rewrite_entitlement_content_ids(
    raw: bytes, rewrites: list[tuple[bytes, bytes]]
) -> tuple[bytes, list[tuple[str, str, int]]]:
    result = bytearray(raw)
    counts = [0] * len(rewrites)
    for field_number, _, value_start, field_end in top_level_fields(raw):
        if field_number != 2:
            continue
        record = raw[value_start:field_end]
        for index, (old_value, new_value) in enumerate(rewrites):
            offset = 0
            while True:
                found = record.find(old_value, offset)
                if found < 0:
                    break
                absolute = value_start + found
                result[absolute : absolute + len(old_value)] = new_value
                counts[index] += 1
                offset = found + len(old_value)

    summary = []
    for (old_value, new_value), count in zip(rewrites, counts, strict=True):
        summary.append((old_value.decode("utf-8"), new_value.decode("utf-8"), count))
    return bytes(result), summary


def remove_entitlement_license_requirements(
    raw: bytes, entitlement_ids: list[int]
) -> tuple[bytes, list[tuple[int, int]]]:
    """Remove field 3 from selected top-level field-2 entitlement records."""
    wanted = set(entitlement_ids)
    counts = {entitlement_id: 0 for entitlement_id in entitlement_ids}
    result = bytearray()
    for field_number, field_start, value_start, field_end in top_level_fields(raw):
        if field_number != 2:
            result += raw[field_start:field_end]
            continue

        record = raw[value_start:field_end]
        record_fields = top_level_fields(record)
        logical_id = None
        for nested_number, _, nested_value_start, _ in record_fields:
            if nested_number == 1:
                logical_id, _ = read_varint(record, nested_value_start)
                break
        if logical_id not in wanted:
            result += raw[field_start:field_end]
            continue

        rewritten = bytearray()
        removed = 0
        for nested_number, nested_start, _, nested_end in record_fields:
            if nested_number == 3:
                removed += 1
                continue
            rewritten += record[nested_start:nested_end]
        result += encode_varint((field_number << 3) | 2)
        result += encode_varint(len(rewritten))
        result += rewritten
        counts[logical_id] += removed

    return bytes(result), [(entitlement_id, counts[entitlement_id]) for entitlement_id in entitlement_ids]


def parse_entitlement_rewrite(value: str) -> tuple[bytes, bytes]:
    old_value, separator, new_value = value.partition("=")
    if not separator or not old_value or not new_value:
        raise argparse.ArgumentTypeError("expected OLD_CONTENT_ID=NEW_CONTENT_ID")
    old_bytes = old_value.encode("utf-8")
    new_bytes = new_value.encode("utf-8")
    if len(old_bytes) != len(new_bytes):
        raise argparse.ArgumentTypeError(
            "entitlement content IDs must have the same encoded length"
        )
    return old_bytes, new_bytes


def parse_int(value: str) -> int:
    try:
        return int(value, 0)
    except ValueError as exc:
        raise argparse.ArgumentTypeError(f"invalid integer: {value}") from exc


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Append installed package registrations to a Destiny content manifest"
    )
    parser.add_argument("input", type=Path, help="captured signed or raw manifest")
    parser.add_argument("output", type=Path, help="raw protobuf manifest to write")
    parser.add_argument(
        "--package",
        action="append",
        default=[],
        type=Path,
        help="installed .pkg file to register; repeat for multiple revisions",
    )
    parser.add_argument(
        "--entitlement-content-rewrite",
        action="append",
        default=[],
        type=parse_entitlement_rewrite,
        metavar="OLD=NEW",
        help=(
            "rewrite an equal-length content ID only inside entitlement records; "
            "repeat for multiple IDs"
        ),
    )
    parser.add_argument(
        "--entitlement-remove-license-requirement",
        action="append",
        default=[],
        type=parse_int,
        metavar="ID",
        help=(
            "experimental: remove protobuf field 3 from the selected entitlement "
            "record; repeat for multiple logical IDs"
        ),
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
    if (
        not args.package
        and not args.entitlement_content_rewrite
        and not args.entitlement_remove_license_requirement
    ):
        raise SystemExit(
            "at least one --package, --entitlement-content-rewrite, or "
            "--entitlement-remove-license-requirement is required"
        )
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
    result, rewrites = rewrite_entitlement_content_ids(
        result, args.entitlement_content_rewrite
    )
    result, removals = remove_entitlement_license_requirements(
        result, args.entitlement_remove_license_requirement
    )
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_bytes(result)
    print(f"wrote {args.output} ({len(raw)} -> {len(result)} bytes)")
    if added:
        for name in added:
            print(f"added {name}")
    else:
        print("all requested packages were already registered")
    for old_value, new_value, count in rewrites:
        print(f"rewrote entitlement content ID {old_value} -> {new_value} ({count} record(s))")
        if count == 0:
            raise SystemExit(f"entitlement content ID not found: {old_value}")
    for entitlement_id, count in removals:
        print(
            "removed entitlement license requirement "
            f"0x{entitlement_id:08x} ({count} field(s))"
        )
        if count == 0:
            raise SystemExit(
                f"entitlement license requirement not found: 0x{entitlement_id:08x}"
            )
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
