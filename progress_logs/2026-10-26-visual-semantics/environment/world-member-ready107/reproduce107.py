#!/usr/bin/env python3
"""Reproduce three complete old Queen20 memberships without retaining raw data."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

import trigger107


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    assert hashlib.sha256(args.trace.read_bytes()).hexdigest() == "8d637841eed41a37b1137baf192c949a671d304781647411bcfa742002179594"
    assert hashlib.sha256(args.elf.read_bytes()).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    sys.path.insert(0, str(args.tools))
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from decode_bap_schema_bits import BitReader

    class Reader(BitReader):
        def u(self, width):
            return self.read_uint(width) if width <= 64 else (self.read_uint(width - 64) << 64) | self.read_uint(64)

    schema = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    records = []
    for frame, ready, generation, decoded in [(613, True, 5, 16), (1749, False, 6, 27), (1761, False, 6, 29)]:
        result = trigger107.collect(args.trace, 1, 0, 32, schema, Reader, frame)
        assert (result["frame_order"], result["ready"], result["generation"], result["decoded_memberships"]) == (frame, ready, generation, decoded)
        assert result["member_owner"] == 1 and result["member_group"] == 0
        assert result["requested"]["Mode"] == 0
        records.append(result)
    value = dict(status="PASS complete pristine-schema decoder and explicit partial-update reconstruction",
                 source_trace_sha256=hashlib.sha256(args.trace.read_bytes()).hexdigest(),
                 records=records, runtime=False,
                 limit="These stale historical records cannot trigger107 live reads. They preserve different generations/initial-vs-reset context and contain no native gate bracket, isolated Ready causality or Mode meaning.",
                 decoder_pins={name: hashlib.sha256((args.tools / name).read_bytes()).hexdigest()
                               for name in ("offline_schema_record.py", "decode_bap_schema_bits.py", "resolve_bap7b_descriptors.py")})
    with args.output.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")


if __name__ == "__main__":
    main()
