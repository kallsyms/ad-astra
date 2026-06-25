#!/usr/bin/env python3
"""Inspect D1 package-entry metadata for a tag across patch variants.

This is a metadata-only helper: it reads D1 legacy package headers and entry
table records directly, without decompressing the entry body. It is useful when
the latest package variant for a pkg id has fewer entries than an older patch
variant, because tiger-pkg's PackageManager indexes one latest package per pkg
id and can make valid older-variant entry handles look missing.
"""

from __future__ import annotations

import argparse
from dataclasses import dataclass
from pathlib import Path
import re
import struct
import sys


TAG_BASE = 0x80800000
TAG_ENTRY_MASK = 0x1FFF
ENTRY_SIZE = 16


@dataclass(frozen=True)
class PackageHeader:
    path: Path
    file_patch: int | None
    version: int
    platform: int
    pkg_id: int
    patch_id: int
    language: int
    entry_count: int
    entry_offset: int
    block_count: int
    block_offset: int
    file_size: int


@dataclass(frozen=True)
class EntryMeta:
    reference: int
    file_type: int
    file_subtype: int
    starting_block: int
    starting_block_offset: int
    file_size: int


PKG_NAME_RE = re.compile(r"_(?P<pkg>[0-9a-fA-F]{4})_(?P<patch>\d+)\.pkg$")


def parse_int(text: str) -> int:
    return int(text, 0)


def tag_pkg_id(tag: int) -> int:
    return (tag - TAG_BASE) >> 13


def tag_entry_index(tag: int) -> int:
    return tag & TAG_ENTRY_MASK


def tag_from_parts(pkg_id: int, entry_index: int) -> int:
    return TAG_BASE + (pkg_id << 13) + (entry_index & TAG_ENTRY_MASK)


def parse_filename(path: Path) -> tuple[int | None, int | None]:
    m = PKG_NAME_RE.search(path.name)
    if not m:
        return None, None
    return int(m.group("pkg"), 16), int(m.group("patch"), 10)


def iter_pkg_files(package_dir: Path, pkg_id: int) -> list[Path]:
    paths: list[tuple[int, Path]] = []
    for path in package_dir.iterdir():
        if not path.is_file() or path.suffix.lower() != ".pkg":
            continue
        name_pkg, patch = parse_filename(path)
        if name_pkg == pkg_id:
            paths.append((patch if patch is not None else -1, path))
    return [path for _, path in sorted(paths)]


def read_header(path: Path) -> PackageHeader:
    data = path.read_bytes()
    if len(data) < 0x140:
        raise ValueError(f"{path}: too short for D1 legacy package header")
    file_pkg, file_patch = parse_filename(path)
    version = struct.unpack_from(">H", data, 0x00)[0]
    platform = struct.unpack_from(">H", data, 0x02)[0]
    pkg_id = struct.unpack_from(">H", data, 0x04)[0]
    patch_id = struct.unpack_from(">H", data, 0x20)[0]
    language = struct.unpack_from(">H", data, 0x22)[0]
    entry_count = struct.unpack_from(">I", data, 0xB4)[0]
    entry_offset = struct.unpack_from(">I", data, 0xB8)[0]
    block_count = struct.unpack_from(">I", data, 0xD0)[0]
    block_offset = struct.unpack_from(">I", data, 0xD4)[0]
    file_size = struct.unpack_from(">I", data, 0x13C)[0]
    if file_pkg is not None and file_pkg != pkg_id:
        raise ValueError(f"{path}: filename pkg 0x{file_pkg:04x} != header 0x{pkg_id:04x}")
    if entry_offset + entry_count * ENTRY_SIZE > len(data):
        raise ValueError(
            f"{path}: entry table 0x{entry_offset:x}+0x{entry_count * ENTRY_SIZE:x} "
            f"extends past file size 0x{len(data):x}"
        )
    return PackageHeader(
        path=path,
        file_patch=file_patch,
        version=version,
        platform=platform,
        pkg_id=pkg_id,
        patch_id=patch_id,
        language=language,
        entry_count=entry_count,
        entry_offset=entry_offset,
        block_count=block_count,
        block_offset=block_offset,
        file_size=file_size,
    )


def read_entry(path: Path, header: PackageHeader, index: int) -> EntryMeta | None:
    if index >= header.entry_count:
        return None
    data = path.read_bytes()
    off = header.entry_offset + index * ENTRY_SIZE
    reference, thing, block_info = struct.unpack_from(">IIQ", data, off)
    return EntryMeta(
        reference=reference,
        file_type=(thing >> 16) & 0xFF,
        file_subtype=thing & 0xFF,
        starting_block=block_info & 0x3FFF,
        starting_block_offset=((block_info >> 14) & 0x3FFF) << 4,
        file_size=(block_info >> 28) & 0x3FFFFFFF,
    )


def format_header(header: PackageHeader) -> str:
    patch = header.file_patch if header.file_patch is not None else header.patch_id
    return (
        f"{header.path.name} patch={patch} header_patch={header.patch_id} "
        f"count={header.entry_count}(0x{header.entry_count:x})"
    )


def inspect_tag(package_dir: Path, tag: int) -> int:
    pkg_id = tag_pkg_id(tag)
    entry_index = tag_entry_index(tag)
    roundtrip = tag_from_parts(pkg_id, entry_index)
    if tag < TAG_BASE or roundtrip != tag:
        print(f"tag=0x{tag:08x}: invalid D1 tag handle", file=sys.stderr)
        return 1

    paths = iter_pkg_files(package_dir, pkg_id)
    print(f"tag=0x{tag:08x} pkg=0x{pkg_id:04x} entry=0x{entry_index:04x}")
    if not paths:
        print(f"  no package variants found under {package_dir}")
        return 1

    failures = 0
    for path in paths:
        try:
            header = read_header(path)
            entry = read_entry(path, header, entry_index)
        except Exception as exc:  # noqa: BLE001 - diagnostic tool should keep scanning.
            failures += 1
            print(f"  {path.name}: ERROR {exc}")
            continue
        if entry is None:
            print(f"  {format_header(header)}: missing")
            continue
        print(
            f"  {format_header(header)}: "
            f"ref=0x{entry.reference:08x} "
            f"type=0x{entry.file_type:02x} subtype=0x{entry.file_subtype:02x} "
            f"size=0x{entry.file_size:x} "
            f"block={entry.starting_block} block_off=0x{entry.starting_block_offset:x}"
        )
    return 1 if failures else 0


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("package_dir", type=Path, help="directory containing D1 .pkg files")
    parser.add_argument("tag", type=parse_int, nargs="+", help="tag handle(s), e.g. 0x80a62e14")
    args = parser.parse_args(argv)

    package_dir = args.package_dir
    if not package_dir.is_dir():
        parser.error(f"not a package directory: {package_dir}")

    rc = 0
    for i, tag in enumerate(args.tag):
        if i:
            print()
        rc |= inspect_tag(package_dir, tag)
    return rc


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))
