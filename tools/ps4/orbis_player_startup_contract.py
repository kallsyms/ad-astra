#!/usr/bin/env python3
"""Export the read-only build56578 player assignment/Started consumer proof."""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from orbis_ownership_contract import Image
from roi_strike_collectible_layout import native_type_index


FUNCTIONS = {
    0x409710: ("authority", "25bc2e6511a8bf9f3936d1e2fb66a7b5288948ead639cb35e9759cfdff52346b",
               [(0x40973F, 0x409746), (0x4097C5, 0x4097D6)]),
    0x4098E0: ("getter", "1d8941e60fa2f4d487d641ed58347a3805134b1228cd7854e45a2ef9afbd626a",
               [(0x409BF0, 0x409C25), (0x409CCE, 0x409D09), (0x409E19, 0x409E20)]),
    0x90F180: ("initialization", "102f8ac3a34abd65f8dcb34583ce5f6eadac858efc30e992e134ea8ff6febbd4",
               [(0x90F6ED, 0x90F6F9), (0x90F712, 0x90F717)]),
    0x9111C0: ("configuration", "61260ccbbe5347ca0712e89b4f5006ff9949278ff49647b036e3fe7759050c95",
               [(0x91131A, 0x911321), (0x9113CC, 0x9113CF), (0x911487, 0x91148F)]),
}


def export(image):
    index = native_type_index(image.blob)
    functions = {}
    for address, (name, digest, spans) in FUNCTIONS.items():
        function = image.function(address)
        if function["sha256"] != digest:
            raise ValueError(f"unsupported {name} function fingerprint")
        functions[name] = {key: function[key] for key in ("start", "end", "sha256")}
        functions[name]["instructions"] = [
            row for row in function["instructions"]
            if any(low <= int(row["rva"], 16) < high for low, high in spans)]
    method_table = []
    for slot, expected in [(0x19A35E0, 0x409420), (0x19A35F8, 0x409710), (0x19A3610, 0x4098E0)]:
        if image.relative.get(slot) != expected:
            raise ValueError("unexpected native player method relocation")
        method_table.append(dict(slot=f"{slot:08x}", function=f"{expected:08x}",
                                 method_hash=f"{struct.unpack('<I', image.read(slot + 16, 4))[0]:08x}"))
    handles = []
    for schema, got, registry in [(0x808022A5, 0x19B2AD8, 0x19CD398),
                                  (0x80802C30, 0x19B2AE0, 0x19DD438)]:
        row = index[schema]
        guid = struct.unpack("<I", image.read(registry, 4))[0]
        if guid != int(row["guid"], 16) or image.relative.get(registry - 8) != image.relative.get(got):
            raise ValueError("native player wire schema/consumer handle mismatch")
        handles.append(dict(**row, consumer_got=f"{got:08x}", registry_guid_rva=f"{registry:08x}",
                            runtime_handle=f"{image.relative[got]:08x}"))
    return dict(
        image_sha256=image.sha256, build="Orbis56578", scope="Read-only source consumer; no guest writes.",
        method_table=method_table, schema_handles=handles, functions=functions,
        conclusions=[
            "Getter4098e0 sign-extends the local player's byte+738 into sensed runtime+2c8.",
            "Authority409710 copies120bytes into runtime+218; the compared authority word+250 is offset38 in that state.",
            "Started at runtime+299 requires equality of authority+250 and sensed+2c8, plus a separate77b920 prerequisite.",
            "Initialization sets player+738 to-1; configuration9111c0 later writes the source configuration+90 value there.",
            "Therefore-1 is a baseline, not an unconditional assignment for every native activity."],
        limits="Assignment enum and77b920 prerequisite remain unnamed. Echoing an admitted observation cannot itself prove Started or a playable body.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--image", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = export(Image(args.image))
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(output=str(args.output), sha256=hashlib.sha256(args.output.read_bytes()).hexdigest())))


if __name__ == "__main__":
    main()
