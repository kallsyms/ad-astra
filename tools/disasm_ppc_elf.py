#!/usr/bin/env python3
"""Disassemble a virtual-address range from a big-endian PPC64 ELF.

Run through ``uv run --with capstone`` when Capstone is not installed in the
ambient Python environment.
"""

from __future__ import annotations

import argparse
from pathlib import Path

from capstone import CS_ARCH_PPC, CS_MODE_64, CS_MODE_BIG_ENDIAN, Cs

from elf_ppc_refs import SHF_ALLOC, SHF_EXECINSTR, parse_int, parse_sections


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("elf", type=Path)
    parser.add_argument("start", type=parse_int)
    parser.add_argument("stop", type=parse_int)
    args = parser.parse_args()

    if args.stop <= args.start:
        parser.error("stop must be greater than start")

    data = args.elf.read_bytes()
    sections = parse_sections(data)
    section = next(
        (
            candidate
            for candidate in sections
            if candidate.flags & SHF_ALLOC
            and candidate.flags & SHF_EXECINSTR
            and candidate.addr <= args.start < candidate.addr + candidate.size
        ),
        None,
    )
    if section is None:
        parser.error(f"start address 0x{args.start:x} is not in an executable section")
    if args.stop > section.addr + section.size:
        parser.error("range crosses the end of its executable section")

    file_start = section.offset + args.start - section.addr
    file_stop = section.offset + args.stop - section.addr
    disassembler = Cs(CS_ARCH_PPC, CS_MODE_64 | CS_MODE_BIG_ENDIAN)

    print(
        f"section={section.name} va=0x{section.addr:x} "
        f"range=0x{args.start:x}:0x{args.stop:x}"
    )
    for instruction in disassembler.disasm(data[file_start:file_stop], args.start):
        raw = instruction.bytes.hex()
        operands = f" {instruction.op_str}" if instruction.op_str else ""
        print(f"0x{instruction.address:08x}: {raw:<8}  {instruction.mnemonic}{operands}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
