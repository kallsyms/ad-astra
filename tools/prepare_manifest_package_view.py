#!/usr/bin/env python3
"""Make a read-only package view for the exact registrations in a D1 manifest.

Offline extraction only. Installed but unregistered revisions must not override
the active entry tables. The native 1.24 registration worker (00366b88) enumerates
the content-manifest list; 000eaf6c then orders registered header patch revisions.
"""
from __future__ import annotations

import argparse
from dataclasses import dataclass
import hashlib
import json
from pathlib import Path
import re
import struct

SIGNED_ENVELOPE_SIZE = 264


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


@dataclass(frozen=True)
class PackageRegistration:
    namespace: int
    filename: str
    package_id: int
    header_id: int


def registrations(data: bytes) -> list[PackageRegistration]:
    result = []
    for number, _, start, end in top_level_fields(data):
        if number != 3:
            continue
        record = data[start:end]
        fields = {}
        for number, field_start, value_start, value_end in top_level_fields(record):
            if number not in (1, 2, 3, 4):
                continue
            if number in fields:
                raise ValueError(f'duplicate package registration field {number}')
            wire_type = read_varint(record, field_start)[0] & 7
            if wire_type != (2 if number == 2 else 0):
                raise ValueError(f'wrong wire type for package registration field {number}')
            fields[number] = (record[value_start:value_end].decode('utf-8') if number == 2
                              else read_varint(record, value_start)[0])
        if set(fields) != {1, 2, 3, 4}:
            raise ValueError('incomplete package registration')
        name = fields[2]
        if Path(name).name != name or not name.endswith('.pkg'):
            raise ValueError(f'unsafe package filename: {name!r}')
        result.append(PackageRegistration(fields[1], name, fields[3], fields[4]))
    return result


def prepare(entries: list[PackageRegistration], namespaces: dict[int, Path], output: Path):
    """Validate every source before creating a fresh, unambiguous symlink view."""
    if output.exists():
        raise ValueError(f'output already exists: {output}')
    sources = {}
    evidence = []
    for entry in entries:
        if entry.namespace not in namespaces:
            raise ValueError(f'unmapped namespace {entry.namespace:08x}')
        source = (namespaces[entry.namespace] / entry.filename).resolve(strict=True)
        if entry.filename in sources and sources[entry.filename] != source:
            raise ValueError(f'conflicting package filename: {entry.filename}')
        with source.open('rb') as stream:
            header = stream.read(0x24)
        if len(header) != 0x24:
            raise ValueError(f'truncated header: {source}')
        package_id = struct.unpack_from('>H', header, 4)[0]
        header_id = struct.unpack_from('>Q', header, 8)[0]
        patch_id = struct.unpack_from('>H', header, 0x20)[0]
        if (package_id, header_id) != (entry.package_id, entry.header_id):
            raise ValueError(f'manifest/header identity mismatch: {source}')
        match = re.search(r'_([0-9a-fA-F]{4})(?:_[a-z]+)?_(\d+)\.pkg$', entry.filename)
        if match is None:
            raise ValueError(f'unrecognized package filename: {source}')
        filename_identity = int(match[1], 16), int(match[2])
        if filename_identity != (package_id, patch_id):
            raise ValueError(f'filename/header identity mismatch: {source}')
        sources[entry.filename] = source
        evidence.append(dict(namespace=f'{entry.namespace:08x}', filename=entry.filename,
                             package_id=f'{package_id:04x}', patch_id=patch_id,
                             header_id=f'{header_id:016x}'))
    output.mkdir(parents=True)
    for filename, source in sources.items():
        (output / filename).symlink_to(source)
    return evidence


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--manifest', type=Path, required=True)
    parser.add_argument('--raw', action='store_true', help='input has no signed 264-byte envelope')
    parser.add_argument('--namespace', action='append', required=True, metavar='HEX=DIRECTORY')
    parser.add_argument('--output', type=Path, required=True, help='new directory for readonly symlinks')
    parser.add_argument('--report', type=Path, required=True)
    args = parser.parse_args()
    namespaces = {}
    for mapping in args.namespace:
        identifier, separator, directory = mapping.partition('=')
        if not separator:
            parser.error('--namespace requires HEX=DIRECTORY')
        namespaces[int(identifier, 16)] = Path(directory)
    data = args.manifest.read_bytes()
    raw = data if args.raw else data[SIGNED_ENVELOPE_SIZE:]
    entries = registrations(raw)
    if not entries:
        raise ValueError('manifest has no package registrations')
    report = dict(manifest_sha256=hashlib.sha256(data).hexdigest(),
                  registrations=prepare(entries, namespaces, args.output))
    args.report.write_text(json.dumps(report, indent=2) + '\n')


if __name__ == '__main__':
    main()
