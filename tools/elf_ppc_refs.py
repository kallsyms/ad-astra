#!/usr/bin/env python3
"""Find simple PPC64 ELF references without requiring Ghidra.

This is intentionally small: it parses ELF64 big-endian section headers,
searches executable sections for direct PowerPC b/bl targets, and searches
allocated sections for big-endian 32-bit address words.
"""

from __future__ import annotations

import argparse
import struct
from dataclasses import dataclass
from pathlib import Path


SHF_ALLOC = 0x2
SHF_EXECINSTR = 0x4


@dataclass(frozen=True)
class Section:
    name: str
    offset: int
    addr: int
    size: int
    flags: int

    def contains_file_offset(self, offset: int) -> bool:
        return self.offset <= offset < self.offset + self.size

    def file_offset_to_va(self, offset: int) -> int:
        return self.addr + offset - self.offset


def parse_int(text: str) -> int:
    return int(text, 0)


def sign_extend(value: int, bits: int) -> int:
    sign = 1 << (bits - 1)
    return (value ^ sign) - sign


def parse_sections(data: bytes) -> list[Section]:
    if data[:4] != b"\x7fELF" or data[4] != 2 or data[5] != 2:
        raise ValueError("expected an ELF64 big-endian file")

    (
        _e_type,
        _e_machine,
        _e_version,
        _e_entry,
        _e_phoff,
        e_shoff,
        _e_flags,
        _e_ehsize,
        _e_phentsize,
        _e_phnum,
        e_shentsize,
        e_shnum,
        e_shstrndx,
    ) = struct.unpack_from(">HHIQQQIHHHHHH", data, 16)

    raw_sections = []
    for index in range(e_shnum):
        offset = e_shoff + index * e_shentsize
        raw_sections.append(struct.unpack_from(">IIQQQQIIQQ", data, offset))

    shstr = b""
    if e_shstrndx < len(raw_sections):
        sh = raw_sections[e_shstrndx]
        shstr = data[sh[4] : sh[4] + sh[5]]

    sections: list[Section] = []
    for sh in raw_sections:
        name_off, _sh_type, flags, addr, offset, size, _link, _info, _align, _entsize = sh
        name = ""
        if name_off < len(shstr):
            end = shstr.find(b"\0", name_off)
            if end >= 0:
                name = shstr[name_off:end].decode("ascii", errors="replace")
        sections.append(Section(name=name, offset=offset, addr=addr, size=size, flags=flags))
    return sections


def section_for_offset(sections: list[Section], offset: int) -> Section | None:
    for section in sections:
        if section.contains_file_offset(offset):
            return section
    return None


def iter_direct_branches(data: bytes, section: Section):
    end = section.offset + section.size
    for offset in range(section.offset, end - 3, 4):
        word = struct.unpack_from(">I", data, offset)[0]
        if (word & 0xFC000000) != 0x48000000:
            continue
        displacement = sign_extend(word & 0x03FFFFFC, 26)
        absolute = bool(word & 0x2)
        link = bool(word & 0x1)
        source = section.file_offset_to_va(offset)
        target = displacement if absolute else source + displacement
        yield source, target & 0xFFFFFFFF, link, absolute, word


def find_branch_hits(data: bytes, sections: list[Section], target: int):
    hits = []
    for section in sections:
        if not (section.flags & SHF_ALLOC and section.flags & SHF_EXECINSTR):
            continue
        for source, branch_target, link, absolute, word in iter_direct_branches(data, section):
            if branch_target == (target & 0xFFFFFFFF):
                hits.append((source, link, absolute, word, section.name))
    return hits


def find_be32_hits(data: bytes, sections: list[Section], target: int):
    pattern = struct.pack(">I", target & 0xFFFFFFFF)
    hits = []
    start = 0
    while True:
        offset = data.find(pattern, start)
        if offset < 0:
            break
        section = section_for_offset(sections, offset)
        va = section.file_offset_to_va(offset) if section else None
        name = section.name if section else "<file>"
        flags = section.flags if section else 0
        if section is None or flags & SHF_ALLOC:
            hits.append((offset, va, name))
        start = offset + 1
    return hits


def find_be64_hits(data: bytes, sections: list[Section], target: int):
    pattern = struct.pack(">Q", target & 0xFFFFFFFFFFFFFFFF)
    hits = []
    start = 0
    while True:
        offset = data.find(pattern, start)
        if offset < 0:
            break
        section = section_for_offset(sections, offset)
        va = section.file_offset_to_va(offset) if section else None
        name = section.name if section else "<file>"
        flags = section.flags if section else 0
        if section is None or flags & SHF_ALLOC:
            hits.append((offset, va, name))
        start = offset + 1
    return hits


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("elf", type=Path)
    parser.add_argument("addresses", nargs="+", type=parse_int)
    parser.add_argument("--limit", type=int, default=200)
    args = parser.parse_args()

    data = args.elf.read_bytes()
    sections = parse_sections(data)

    for target in args.addresses:
        print(f"target 0x{target & 0xFFFFFFFF:08x}")

        branch_hits = find_branch_hits(data, sections, target)
        print(f"  direct_branch_hits={len(branch_hits)}")
        for source, link, absolute, word, name in branch_hits[: args.limit]:
            mnemonic = "bl" if link else "b"
            aa = " absolute" if absolute else ""
            print(f"    0x{source:08x} {mnemonic}{aa} word=0x{word:08x} section={name}")
        if len(branch_hits) > args.limit:
            print(f"    ... {len(branch_hits) - args.limit} more")

        word_hits = find_be32_hits(data, sections, target)
        print(f"  be32_hits={len(word_hits)}")
        for offset, va, name in word_hits[: args.limit]:
            va_text = f"0x{va:08x}" if va is not None else "<unmapped>"
            print(f"    {va_text} file=0x{offset:x} section={name}")
        if len(word_hits) > args.limit:
            print(f"    ... {len(word_hits) - args.limit} more")

        qword_hits = find_be64_hits(data, sections, target)
        print(f"  be64_hits={len(qword_hits)}")
        for offset, va, name in qword_hits[: args.limit]:
            va_text = f"0x{va:08x}" if va is not None else "<unmapped>"
            print(f"    {va_text} file=0x{offset:x} section={name}")
        if len(qword_hits) > args.limit:
            print(f"    ... {len(qword_hits) - args.limit} more")

    return 0


if __name__ == "__main__":
    raise SystemExit(main())
