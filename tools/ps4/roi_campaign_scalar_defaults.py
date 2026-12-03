#!/usr/bin/env python3
"""Qualify the fresh56578 profile scalar default without reading a saved profile.

The native resource reset clears its decoded extent, then applies the installed
typed default program. Export every resulting write interval and require that
none intersects the native1024 scalar array. Existing resources/saves are outside
this fresh-constructor contract.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct

if __package__:
    from .roi_strike_collectible_layout import native_type_index
else:
    from roi_strike_collectible_layout import native_type_index


def rva_for_file(image, offset):
    matches = [base + offset - file_offset for base, size, file_offset in image.loads
               if file_offset <= offset < file_offset + size]
    if len(matches) != 1:
        raise ValueError("type descriptor lacks a unique loaded image mapping")
    return matches[0]


def default_writes(program):
    writes = []

    def number(at):
        if at < 0 or at + 8 > len(program):
            raise ValueError("default program value exceeds its extent")
        return struct.unpack_from("<Q", program, at)[0]

    def next_tag(at, end):
        at = (at + 3) & ~3
        while at + 4 <= end:
            tag = struct.unpack_from("<I", program, at)[0]
            if tag:
                return at + 4, tag
            at += 4
        raise ValueError("default program has no next typed operation")

    def visit(at, target=0, depth=0):
        end = at + number(at)
        if depth > 16 or end > len(program) or end < at + 8:
            raise ValueError("invalid nested default program extent")
        cursor = at + 8
        while cursor < end:
            cursor, tag = next_tag(cursor, end)
            if tag == 0x80800073:
                length, offset = number(cursor), number(cursor + 8)
                if cursor + 16 + length > end:
                    raise ValueError("copy default exceeds its program")
                writes.append(dict(offset=target + offset, bytes=length))
                cursor += 16 + length
            elif tag == 0x80800074:
                offset, count, stride = number(cursor), number(cursor + 8), number(cursor + 16)
                cursor, nested = next_tag(cursor + 24, end)
                if nested != 0x80800072 or not 0 < count <= 1024:
                    raise ValueError("unsupported nested default initializer")
                for index in range(count):
                    child_end = visit(cursor, target + offset + index * stride, depth + 1)
                cursor = child_end
            else:
                raise ValueError(f"unqualified default operation {tag:08x}")
        if cursor != end:
            raise ValueError("default initializer did not consume its exact extent")
        return end

    if visit(0) != len(program):
        raise ValueError("trailing default program bytes")
    return writes


def export(image, schemas):
    index = native_type_index(image.blob)
    profile_type = index[0x80801714]
    array_type = index[0x80805BC7]
    profile_rva = rva_for_file(image, profile_type["descriptor_offset"])
    array_rva = rva_for_file(image, array_type["descriptor_offset"])
    profile, array = schemas[0x80801714], schemas[0x80805BC7]
    field = profile["fields"][12]
    if (profile_type["guid"] != "b60fd2f9" or array_type["guid"] != "e1330aa5" or
            profile["anchor"] != profile_rva + 80 or array["anchor"] != array_rva + 80 or
            field["offset"] != 0x5DC0 or field["child_tag"] != 0x80805BC7 or
            array["array_capacity"] != 1024 or array["array_strides"][:2] != [4, 4] or
            array["fields"][0]["kind"] != 5):
        raise ValueError("fresh selected-profile/scalar layout differs")
    # Native2c8840 uses these exact flags before its generic default traversal.
    array_flags = struct.unpack("<H", image.read(array_rva + 28, 2))[0]
    array_runtime_flags = struct.unpack("<I", image.read(array_rva + 32, 4))[0]
    if array_flags & 0x78 or array_runtime_flags & 0xC08070:
        raise ValueError("scalar array gained nontrivial constructor defaults")
    program_field = profile_rva + 64
    program_rva = program_field + struct.unpack("<q", image.read(program_field, 8))[0]
    program_size = struct.unpack("<Q", image.read(program_rva, 8))[0]
    if not 8 <= program_size <= 65536:
        raise ValueError("unbounded profile default program")
    program = image.read(program_rva, program_size)
    writes = default_writes(program)
    start, end = field["offset"], field["offset"] + array["struct_size"]
    if any(row["offset"] < 0 or row["offset"] + row["bytes"] > profile["struct_size"] or
           row["offset"] < end and row["offset"] + row["bytes"] > start for row in writes):
        raise ValueError("profile defaults overlap or exceed the scalar array")
    functions = {}
    for address in (0x56CC40, 0x2CA4A0, 0x2C8840, 0xE6730, 0xE6980, 0xEA4B0, 0xEA560):
        function = image.function(address)
        functions[function["start"]] = dict(end=function["end"], sha256=function["sha256"])
    # The generic initializer's imported class IDs are bound through their GUID
    # registration entries, independently of the apparent tags in the program.
    initializers = []
    for source, slot, guid in ((0x80800073, 0x1996080, "c6463e83"),
                               (0x80800074, 0x1996078, "47a1c7de"),
                               (0x80800072, 0x1996098, "6aa3c9dc")):
        if index[source]["guid"] != guid:
            raise ValueError("initializer class GUID changed")
        target = image.relative[slot]
        registrations = [at for at, pointer in image.relative.items() if pointer == target and
                         image.read(at + 8, 4).hex() == struct.pack("<I", int(guid, 16)).hex()]
        if len(registrations) != 1:
            raise ValueError("initializer class has no unique GUID registration")
        initializers.append(dict(tag=f"{source:08x}", guid=guid, imported_slot=f"{slot:08x}",
                                 runtime_global=f"{target:08x}", registration=f"{registrations[0]:08x}"))
    return dict(version=1, build="56578.17.04.12.1251.evil", executable_sha256=hashlib.sha256(image.blob).hexdigest(),
                functions=functions, profile_class=profile_type, scalar_array_class=array_type,
                profile_rva=f"{profile_rva:08x}", decoded_size=profile["struct_size"], scalar_field=12,
                scalar_offset=start, scalar_entries=array["array_capacity"], scalar_bytes=array["struct_size"],
                scalar_array_flags=array_flags, scalar_array_runtime_flags=array_runtime_flags,
                default_program=dict(rva=f"{program_rva:08x}", bytes=program_size,
                                     sha256=hashlib.sha256(program).hexdigest(), write_count=len(writes), writes=writes),
                initializer_classes=initializers, overlaps_scalar_array=False, fresh_scalar_value=0,
                wire="Optional profile field12 contains a complete fixed1024 signed32 array with mandatory scalar elements; no per-element sparse publication is defined.",
                scope="Fresh native resource reset only. Existing native vectors must be preserved; imported/unknown absent profiles are not authorized by this constructor proof.")


def main():
    if __package__:
        from .orbis_ownership_contract import Image
    else:
        from orbis_ownership_contract import Image

    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--image", type=Path, required=True)
    parser.add_argument("--schemas", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    schemas = {row["tag"]: row for row in json.loads(args.schemas.read_text())}
    result = export(Image(args.image), schemas)
    result["wire_metadata_sha256"] = hashlib.sha256(args.schemas.read_bytes()).hexdigest()
    args.output.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
