#!/usr/bin/env python3
"""Independently inspect three actual ordinary-producer Crota toggle records."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from offline_actor_record import decode_actor_record
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--records", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    assert digest(args.elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    rows = json.loads(args.records.read_text())
    assert len(rows) == 3
    decoded = []
    for index, row in enumerate(rows):
        payload = bytes.fromhex(row["payload_hex"])
        bits = Bits(payload)
        assert (bits.u(1), bits.u(1)) == (0, 1)
        generation = bits.u(31) if bits.u(1) else None
        assert generation == (1 if index == 0 else None)
        assert (bits.u(2) - 1, bits.u(3) - 1, bits.u(1)) == (0, 0, 1)
        assert (bits.u(1), bits.u(1), bits.u(1)) == (0, 0, 1)
        revision, cursor, count = bits.u(31), bits.u(6), bits.u(6)
        assert (revision, cursor, count) == (index + 1, 0, 1)
        assert (bits.u(1), bits.u(4) - 1, bits.u(2) - 1) == (1, 6, 0)
        key = native.read(bits, 0x8080079F)
        value = native.read(bits, 0x808007B3)
        assert [field["value"] for field in key if field["present"]] == [0x1702F77D, int(index != 1)]
        assert value == []
        assert (bits.u(1), bits.u(1)) == (0, 0)
        assert bits.pos == row["bits"]
        padding = len(payload) * 8 - bits.pos
        assert 0 <= padding <= 7 and bits.u(padding) == 0
        complete = decode_actor_record(row)
        assert complete["authority"]["commands"]["entries"][0]["fields"]["unknown_04"] == (index != 1)
        decoded.append(dict(phase=("A-source", "B-false", "A2-true")[index],
                            payload_sha256=hashlib.sha256(payload).hexdigest(),
                            bits=row["bits"], generation=generation,
                            outer_enabled=True, revision=revision, cursor=cursor,
                            count=count, native_toggle_body=key,
                            native_empty_value_body=value, complete_actor=complete,
                            zero_padding_bits=padding))
    result = dict(status="three_actual_ordinary_producer_records_match_native_toggle_body",
                  classification="offline source qualification; no live application or visual claim",
                  input_sha256=digest(args.records), elf_sha256=digest(args.elf),
                  decoder_sha256=digest(Path(__file__)), records=decoded,
                  source_hashes={str(path.relative_to(REPO)): digest(path)
                                 for path in (REPO / "tools/offline_actor_record.py",
                                              REPO / "tools/offline_schema_record.py",
                                              REPO / "tools/resolve_bap7b_descriptors.py")},
                  scope="Only Toggle Boolean and required fresh command revision differ; outer Enabled and allocation are held.")
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(records=len(decoded), output=str(args.output))))


if __name__ == "__main__":
    main()
