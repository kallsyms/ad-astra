#!/usr/bin/env python3
"""Inspect retained PS3 1.24 compiled CUI program (80802dd5) bytes.

This decodes component records and the source/destination paths in binding
records. It does not evaluate bindings, name properties, or infer visibility.
Native layout provenance is recorded in tools/README.md and the accompanying
cui-binder source receipt. No emulator, package extraction, or memory access is
performed. The caller must establish the root asset's 80802dd5 class from its
extraction provenance; the decoded headers do not authenticate that class.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct


class ProgramError(ValueError):
    """The input falls outside the qualified compiled-program layout."""


class Program:
    def __init__(self, blob):
        self.blob = blob
        self.require_span(0, 0xA4, "program header")
        if self.u32(0) != len(blob):
            raise ProgramError("declared program length differs from input length")

    def require_span(self, offset, size, label):
        if offset < 0 or size < 0 or offset + size > len(self.blob):
            raise ProgramError(f"{label} outside declared program: {offset:#x}+{size:#x}")

    def u32(self, offset):
        self.require_span(offset, 4, "word")
        return struct.unpack_from(">I", self.blob, offset)[0]

    def array(self, field, schema, stride):
        """Resolve a count/relative array, including its typed allocation header."""
        self.require_span(field, 8, "array descriptor")
        count, relative = struct.unpack_from(">Ii", self.blob, field)
        if count == 0:
            if relative != 0:
                raise ProgramError(f"empty array at {field:#x} has nonzero relative offset")
            return None, []
        data = field + 4 + relative + 16
        self.require_span(data - 20, 20, "array header")
        self.require_span(data, count * stride, "array body")
        if self.u32(data - 20) != 0x80800184:
            raise ProgramError(f"array at {field:#x} has unqualified allocation tag")
        if self.u32(data - 16) != count:
            raise ProgramError(f"array at {field:#x} has inconsistent count")
        if self.u32(data - 12) != schema:
            raise ProgramError(f"array at {field:#x} has unexpected schema")
        return data, [data + index * stride for index in range(count)]

    def pair(self, offset):
        self.require_span(offset, 4, "property path pair")
        code, argument = struct.unpack_from(">hh", self.blob, offset)
        return {
            "offset": offset,
            "code": code,
            "argument": argument,
            # 00755204 constructs this encoding. Negative codes are retained
            # without assigning them an unsigned scope/property interpretation.
            "scope_index": code >> 9 if code >= 0 else None,
            "property_index": code & 0x1FF if code >= 0 else None,
        }

    def path(self, field, prefixes):
        self.require_span(field, 8, "binding path")
        relative = struct.unpack_from(">i", self.blob, field)[0]
        prefix_offset = field + relative if relative else None
        if prefix_offset is not None and prefix_offset not in prefixes:
            raise ProgramError(f"path at {field:#x} does not refer to a declared prefix")
        prefix = prefixes[prefix_offset] if prefix_offset is not None else []
        return {
            "offset": field,
            "prefix_offset": prefix_offset,
            "pairs": [*prefix, self.pair(field + 4)],
        }

    def inspect(self):
        child_data, child_rows = self.array(4, 0x80802CBC, 8)
        widget_data, widget_rows = self.array(0xC, 0x80802C6D, 16)
        prefix_data, prefix_rows = self.array(0x24, 0x8080313A, 8)
        binding_data, binding_rows = self.array(0x9C, 0x80802005, 32)
        prefixes = {}
        for row in prefix_rows:
            _, pairs = self.array(row, 0x808031CC, 4)
            prefixes[row] = [self.pair(pair) for pair in pairs]
        children = []
        for row in child_rows:
            tag, start, count = struct.unpack_from(">IHH", self.blob, row)
            children.append({"offset": row, "tag": f"{tag:08x}",
                             "start": start, "count": count})
        widgets = []
        for index, row in enumerate(widget_rows):
            uid, name_hash, tail = struct.unpack_from(">QII", self.blob, row)
            widgets.append({"local_index": index, "offset": row,
                            "class_uid": f"{uid:016x}",
                            "instance_name_hash": f"{name_hash:08x}",
                            "raw_tail": f"{tail:08x}"})
        bindings = []
        for index, row in enumerate(binding_rows):
            source = struct.unpack_from(">H", self.blob, row)[0]
            destination = struct.unpack_from(">H", self.blob, row + 0xC)[0]
            bindings.append({
                "index": index,
                "offset": row,
                "source_component": source,
                "destination_component": destination,
                "source_path": self.path(row + 4, prefixes),
                "destination_path": self.path(row + 0x10, prefixes),
                "raw_source_reserved": self.blob[row + 2:row + 4].hex(),
                "raw_destination_reserved": self.blob[row + 0xE:row + 0x10].hex(),
                "raw_variant_tail": self.blob[row + 0x18:row + 0x20].hex(),
            })
        return {
            "bytes": len(self.blob),
            "sha256": hashlib.sha256(self.blob).hexdigest(),
            "array_data_offsets": {"children": child_data, "widgets": widget_data,
                                   "prefixes": prefix_data, "bindings": binding_data},
            "children": children,
            "widgets": widgets,
            "path_prefixes": [{"offset": row, "pairs": pairs}
                              for row, pairs in prefixes.items()],
            "bindings": bindings,
            "limits": [
                "Root class 80802dd5 requires caller-supplied extraction provenance.",
                "Component indices remain relative to this program's native load context.",
                "Packed scope/property indices are not semantic property names.",
                "The binding variant tail, transforms and visibility are not evaluated.",
                "Decoded authoring is not proof of a loaded revision or visible output.",
            ],
        }


def inspect_program(blob):
    return Program(blob).inspect()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("program", type=Path)
    parser.add_argument("--output", type=Path)
    args = parser.parse_args()
    try:
        result = inspect_program(args.program.read_bytes())
    except (OSError, ProgramError) as error:
        parser.exit(1, f"{error}\n")
    result["input"] = str(args.program)
    encoded = json.dumps(result, indent=2) + "\n"
    if args.output:
        with args.output.open("x") as output:
            output.write(encoded)
    else:
        print(encoded, end="")


if __name__ == "__main__":
    main()
