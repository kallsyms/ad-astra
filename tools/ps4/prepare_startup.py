#!/usr/bin/env python3
"""Prepare shadPS4's startup patch XML from the 01.33 lab installation."""

import argparse
import hashlib
import struct
import xml.etree.ElementTree as ET
from pathlib import Path


EBOOT_SHA256 = "8f0009a268f5ebd13ae38bac0dd752a95df737574af720e01ac97570d535b660"
IMAGE_BASE = 0x400000
PHDR = struct.Struct("<IIQQQQQQ")
# The worker change uses space in the retail log routine after its redirect.
PATCH_GROUPS = (
    "D1 diagnostics: route retail_log sink to stdout (1.33)",
    "D1 diagnostics: threshold T=1 (1.33)",
    "D1 DLC: mark a task running before its completion signal (1.33)",
    "D1 startup: null-safe worker context getter for the Graphics Heartbeat race (1.33)",
)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("eboot", type=Path)
    parser.add_argument("manifest", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    image = args.eboot.read_bytes()
    if hashlib.sha256(image).hexdigest() != EBOOT_SHA256:
        raise ValueError("unsupported executable")
    table = struct.unpack_from("<Q", image, 32)[0]
    stride, count = struct.unpack_from("<HH", image, 54)
    segments = [PHDR.unpack_from(image, table + i * stride) for i in range(count)]
    source = ET.parse(args.manifest).getroot()
    root = ET.Element("Patch")
    for name in PATCH_GROUPS:
        matches = [group for group in source.findall("Metadata") if group.get("Name") == name]
        if len(matches) != 1 or matches[0].get("AppVer") != "01.33":
            raise ValueError(f"missing or ambiguous 01.33 patch group {name!r}")
        group = matches[0]
        lines = group.findall("PatchList/Line")
        if not lines:
            raise ValueError(f"empty patch group {name!r}")
        for line in lines:
            va = int(line.attrib["Address"], 16) - IMAGE_BASE
            expected = bytes.fromhex(line.attrib["Original"])
            replacement = bytes.fromhex(line.attrib["Value"])
            if line.get("Type") != "bytes" or not expected or len(expected) != len(replacement):
                raise ValueError(f"invalid byte replacement at {va:#x}")
            for kind, _, offset, start, _, size, _, _ in segments:
                if kind == 1 and start <= va and va + len(expected) <= start + size:
                    pos = offset + va - start
                    if image[pos:pos + len(expected)] == expected:
                        break
            else:
                raise ValueError(f"original bytes differ at {va:#x}")
        group.set("AppElf", "eboot.bin")
        root.append(group)
    ET.ElementTree(root).write(args.output, encoding="utf-8", xml_declaration=True)


if __name__ == "__main__":
    main()
