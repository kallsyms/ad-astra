#!/usr/bin/env python3
"""Join installed Temple availability flags to native interaction consumers.

Requires the original build56578 image, Capstone and five private extracted
tags. Exports public source identities and bounded consumer proof, no payloads.
The server's active/unlit assignment remains a disclosed reconstruction.
"""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_campaign_sources import raw_tag
from roi_strike_contract import pointer, rows, u32


TORCHES = ((0x81813548, 0xCCED544A, 6241, 1499),
           (0x8181354A, 0x3DFAE873, 6242, 1500),
           (0x8181354C, 0x3EB92400, 6243, 1501))


def export(image, directory, mutations=None):
    sources = {}
    mutations = mutations or {}

    def resource(tag):
        path, blob = raw_tag(directory, tag)
        sources[f"{tag:08x}"] = dict(size=len(blob), sha256=hashlib.sha256(blob).hexdigest())
        return mutations.get(tag, blob)

    metadata = resource(0x80A5FFCD)
    flags = list(rows(metadata, 8, 0x808018B8, 8))
    mapping = resource(0x80A5FFCC)
    history = list(rows(mapping, 40, 0x8080183E, 8))
    result = []
    for index, (tag, public, runtime, slot) in enumerate(TORCHES):
        blob = resource(tag)
        root = pointer(blob, 24)
        if root != 920 or u32(blob, root - 4) != 0x8080298A:
            raise ValueError("native Temple interaction definition changed")
        if (u32(blob, root + 0x150) != public or
                u32(blob, root + 0x158) != 0x811C9DC5 or
                blob[root + 0x2D8] != 0 or
                list(rows(blob, root + 0x140, 0x808003AE, 16))):
            raise ValueError("native Temple intrinsic availability changed")
        if (struct.unpack_from("<IHH", metadata, flags[runtime]) != (public, 3, slot) or
                struct.unpack_from("<IHH", mapping, history[slot]) != (public, runtime, 0)):
            raise ValueError("native Temple character history join changed")
        result.append(dict(slot=9 + index, interaction_tag=f"{tag:08x}", root=root,
                           availability_offset=root + 0x150, public_flag=f"{public:08x}",
                           runtime_flag=runtime, scope=3, character_source_slot=slot,
                           flag_metadata_offset=flags[runtime], source_mapping_offset=history[slot],
                           activation_mode=0, intrinsic_criteria_count=0))

    functions = {}
    for address, spans in {
        0x3C5B00: [(0x3C5B6E, 0x3C5BBD)],
        0x3C5550: [(0x3C56EE, 0x3C574A)],
        0x3C67B0: [(0x3C67E2, 0x3C680B)],
        0x3C6E70: [(0x3C6ED7, 0x3C6F41)],
        0x3C6F50: [(0x3C6F95, 0x3C6FBA)],
    }.items():
        function = image.function(address)
        functions[f"{address:08x}"] = {
            key: function[key] for key in ("start", "end", "sha256")}
        functions[f"{address:08x}"]["instructions"] = [
            row for row in function["instructions"]
            if any(low <= int(row["rva"], 16) < high for low, high in spans)]
    for slot, target in ((0x19DDF00, 0x28F5940), (0x19B2A98, 0x28F5940),
                         (0x19CD720, 0x28E9640), (0x19B1EC0, 0x28E9640),
                         (0x19A3180, 0x3C6E70), (0x19A3198, 0x3C6F50),
                         (0x199C060, 0x3C67B0)):
        if image.relative.get(slot) != target:
            raise ValueError("native interaction state method registration changed")
    if (u32(image.read(0x19DDF08, 4), 0) != 0xBDF4C86A or
            u32(image.read(0x19CD728, 4), 0) != 0x14453F27):
        raise ValueError("native interaction class identity changed")
    return dict(version=1, image_sha256=image.sha256, sources=sources, torches=result,
                native_consumers=functions,
                method_tables=dict(interaction="019a3120", parent="0199bee0"),
                extracted_contract="Availability flag is checked before intrinsic criteria, external filter, distance and view; actual use remains separate.",
                reconstructed_policy="Publish known true only while this character owns Lighting Our Way and this distinct brazier lacks its native-use receipt; otherwise known false.",
                boundary="This source contract is not evidence of a native prompt, accepted use or completed quest.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--image", type=Path, required=True)
    parser.add_argument("--tags", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--validate", action="store_true")
    args = parser.parse_args()
    image = Image(args.image)
    result = export(image, args.tags)
    if args.validate:
        controls = []
        for tag, _, _, _ in TORCHES:
            _, blob = raw_tag(args.tags, tag)
            altered = bytearray(blob)
            struct.pack_into("<I", altered, 920 + 0x150, 0)
            controls.append((f"availability-{tag:08x}", {tag: bytes(altered)}))
        for tag, offset, name in ((0x80A5FFCD, result["torches"][0]["flag_metadata_offset"] + 4, "wrong-scope"),
                                  (0x80A5FFCC, result["torches"][0]["source_mapping_offset"] + 4, "wrong-runtime")):
            _, blob = raw_tag(args.tags, tag)
            altered = bytearray(blob)
            struct.pack_into("<H", altered, offset, 0)
            controls.append((name, {tag: bytes(altered)}))
        for name, mutation in controls:
            try:
                export(image, args.tags, mutation)
            except ValueError:
                continue
            raise ValueError(f"mutation accepted: {name}")
        result["rejected_mutations"] = [name for name, _ in controls]
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest())))


if __name__ == "__main__":
    main()
