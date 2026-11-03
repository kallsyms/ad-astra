"""Decode only the seven S01 records emitted or selected by witness046."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def field(fields, offset):
    item = next(value for value in fields if value["offset"] == offset)
    if not item["present"]:
        raise ValueError(f"required field absent: {offset}")
    return item["value"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--input", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    from verify_bubble_roundtrip import Bits

    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    data = json.loads(args.input.read_text())
    results = []
    for group in ("emitted", "originals"):
        for record in data[group]:
            body = bytes.fromhex(record["S01_hex"])
            reader = Bits(body)
            fields = native.read(reader, 0x80800B8F)
            bits = reader.pos
            padding = len(body) * 8 - bits
            assert 0 <= padding <= 7 and reader.u(padding) == 0
            tail = field(fields, "60")
            active = field(tail, "5c8") ^ 0x8000
            descriptor = field(tail, "594")
            resolved = field(descriptor, "2") ^ 0x8000
            assert active == record["ActiveActivityIndex"]
            assert resolved == record["Descriptor"]["ResolvedIndex"]
            results.append({"group": group, "label": record["label"],
                            "bits": bits, "zero_padding_bits": padding,
                            "S01_sha256": hashlib.sha256(body).hexdigest(),
                            "ActiveActivityIndex": active,
                            "Descriptor.ResolvedIndex": resolved})
    assert len(results) == 7
    args.output.write_text(json.dumps({"status": "pass", "complete_native_S01_records": results,
                                      "scope": "Offline static native descriptor decoding; no new live native observation."}, indent=2) + "\n")


if __name__ == "__main__":
    main()
