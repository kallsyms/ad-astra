#!/usr/bin/env python3
"""Verify D1 PS3 compressed package blocks before an offline tag extraction.

Use a manifest-selected package view from prepare_manifest_package_view.py,
not an unrestricted union of installed revisions. Its highest registered
entry/block tables can refer to older patch files. Verify their SHA1 before
decompression: a mixed selection may otherwise extract zero-filled tags.
This is read-only and does not load/decompress assets or control RPCS3.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import struct


def exact_read(path, offset, size):
    with path.open('rb') as stream:
        stream.seek(offset)
        data = stream.read(size)
    if len(data) != size:
        raise ValueError(f'{path}: truncated extent {offset:#x}+{size:#x}')
    return data


def verify(root, tags):
    latest = {}
    for path in root.glob('*.pkg'):
        match = re.search(r'_([0-9a-fA-F]{4})(?:_[a-z]+)?_(\d+)\.pkg$', path.name)
        if match is None:
            continue
        identifier, revision = int(match[1], 16), int(match[2])
        if identifier not in latest or revision > latest[identifier][0]:
            latest[identifier] = revision, path
    checked, issues = set(), []
    for raw in tags:
        tag = int(raw, 16)
        package = (tag >> 13) & 0x3ff
        if tag & 0x01000000:
            package |= 0x400
        path = latest[package][1]
        header = exact_read(path, 0, 0x100)
        entries = struct.unpack_from('>I', header, 0xb8)[0]
        blocks = struct.unpack_from('>I', header, 0xd4)[0]
        entry = exact_read(path, entries + (tag & 0x1fff) * 16, 16)
        bits = struct.unpack_from('>Q', entry, 8)[0]
        block = bits & 0x3fff
        offset = ((bits >> 14) & 0x3fff) * 16
        remaining = (bits >> 28) & 0x3fffffff
        if remaining == 0:
            raise ValueError(f'{raw}: empty entry, cannot verify scenario content')
        while remaining:
            key = path.name, block
            if key not in checked:
                info = exact_read(path, blocks + block * 32, 32)
                start, size, patch, _flags = struct.unpack('>IIHH', info[:12])
                source = path.with_name(path.stem.rsplit('_', 1)[0] + f'_{patch}.pkg')
                actual = hashlib.sha1(exact_read(source, start, size)).hexdigest()
                expected = info[12:].hex()
                checked.add(key)
                if actual != expected:
                    issues.append(dict(package=path.name, block=block, source=source.name,
                                       offset=start, size=size, expected=expected,
                                       actual=actual, first_tag=raw))
            remaining -= min(remaining, 0x40000 - offset)
            offset = 0
            block += 1
    return dict(tags=len(tags), blocks=len(checked), issues=issues)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--packages', required=True, type=Path)
    parser.add_argument('--tags', required=True, type=Path, help='JSON array of eight-digit tag IDs')
    args = parser.parse_args()
    report = verify(args.packages, json.loads(args.tags.read_text()))
    print(json.dumps(report, indent=2))
    return 1 if report['issues'] else 0


if __name__ == '__main__':
    raise SystemExit(main())
