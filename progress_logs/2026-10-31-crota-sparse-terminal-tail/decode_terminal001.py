#!/usr/bin/env python3
"""Independently decode the complete captured terminal C15 via pristine schemas."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO / "tools"))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--fixture", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    assert not args.output.exists()
    assert digest(args.elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    fixture = json.loads(args.fixture.read_text())
    row = next(item for item in fixture["records"] if item["frame"] == 1965)
    body = bytes.fromhex(row["inner_hex"])
    assert len(body) == 14 and hashlib.sha256(body).hexdigest() == row["inner_sha256"]
    bits = Bits(body)
    assert bits.u(1) == 1
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    fields = native.read(bits, 0x80800C56)
    assert [item["present"] for item in fields] == [False, True, False, False]
    world = fields[1]["value"]
    assert [item["present"] for item in world] == [True, False, True, True, False]
    reference = world[0]["value"]
    assert [item["value"] for item in reference[:5]] == [0, 0x811C9DC5, 0x7FFFFFFF, 1, 1]
    assert [item["present"] for item in reference[5:]] == [False, False]
    assert world[2]["value"] == world[3]["value"] == 0
    assert bits.pos == 106 and bits.u(6) == 0
    result = dict(status="complete_native_descriptor_decode_matches_inert_sparse_primary_withdrawal",
                  fixture_sha256=digest(args.fixture), elf_sha256=digest(args.elf),
                  source_trace_sha256=fixture["source_sha256"], frame=1965,
                  body_sha256=hashlib.sha256(body).hexdigest(), body_bytes=len(body),
                  consumed_bits=106, zero_padding_bits=6, native_fields=fields,
                  interpreted=dict(Current=dict(Ordinal=-1, Hash="811c9dc5", Index=-1, Kind=0, Mode=0,
                                                Extra=None, Peer=None), Requested=None, Flags=0, OtherFlags=0,
                                   State=None, Identity=False, Reset=False, SliceTransition=False),
                  limits="Packet shape only. The ordinary leave precedes this packet; no Toggle visual behavior or exact inactivity threshold is inferred.")
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(frame=1965, complete=True, output=str(args.output))))


if __name__ == "__main__":
    main()
