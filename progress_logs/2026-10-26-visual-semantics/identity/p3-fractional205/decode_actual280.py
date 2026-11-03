"""Independently decode complete captured C00ce roster responses."""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
from analyze_bap7b_capture import parse_bap7b_payload
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


class Bits(BitReader):
    def u(self, width):
        return self.read_uint(width)


def differences(a, b, path=()):
    assert type(a) is type(b)
    if isinstance(a, dict):
        assert a.keys() == b.keys()
        return [p for key in a for p in differences(a[key], b[key], path + (key,))]
    if isinstance(a, list):
        assert len(a) == len(b)
        return [p for i, (x, y) in enumerate(zip(a, b)) for p in differences(x, y, path + (i,))]
    return [path] if a != b else []


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("inputs", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    elf_hash = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert elf_hash == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    cards, account_bodies, raw, results = [], [], [], []
    for phase, wanted in (("A", 20.0), ("B", 17.25), ("A2", 20.0)):
        source = args.inputs / (phase + ".json")
        row = json.loads(source.read_text())
        assert row["phase"] == phase
        payload = bytes.fromhex(row["payload_hex"])
        raw.append(payload)
        bits = Bits(payload)
        assert bits.u(16) == 200 and bits.u(16) == 0xCE and bits.u(5) == 3
        length = bits.u(16)
        embedded = bytes(bits.u(8) for _ in range(length))
        assert bits.remaining() == 3 and bits.u(3) == 0
        parents = parse_bap7b_payload({"id": 123}, embedded)
        assert len(parents) == 1
        parent = parents[0]
        assert parent.parent_type == 3 and parent.parent_key == 0x4000000007BAD13F
        assert len(parent.children) == 2
        records = []
        for child in parent.children:
            schema = {0xA2AC2C74: 0x80801951, 0x7D473C17: 0x80801954}[child.token]
            bits = Bits(child.payload)
            fields = native.read(bits, schema)
            consumed, padding = bits.nbit, bits.remaining()
            assert 0 <= padding < 8 and bits.u(padding) == 0
            records.append({"key": f"{child.key:016x}", "token": f"{child.token:08x}",
                            "schema": f"{schema:08x}", "bytes": len(child.payload),
                            "sha256": hashlib.sha256(child.payload).hexdigest(),
                            "consumed_bits": consumed, "zero_padding_bits": padding})
            if schema == 0x80801951:
                account_bodies.append(child.payload)
                continue
            assert child.key == 0x200000000EF35EC8
            assert fields[0]["value"] == child.key and fields[4]["present"]
            build = fields[4]["value"]
            assert build[0]["present"] and build[0]["value"] - 0x80000000 == 20
            floats = [struct.unpack(">f", build[i]["value"].to_bytes(4, "big"))[0] for i in (1, 2, 3)]
            assert floats == [wanted, 20.0, 1.0]
            cards.append(fields)
        results.append({"phase": phase, "input_sha256": hashlib.sha256(source.read_bytes()).hexdigest(),
                        "response_bytes": len(payload), "records": records,
                        "integer_level": 20, "floats_field1_2_3": [wanted, 20.0, 1.0]})
    delta = differences(cards[0], cards[1])
    assert delta == [(4, "value", 1, "value")]
    assert cards[0] == cards[2] and raw[0] == raw[2]
    assert account_bodies[0] == account_bodies[1] == account_bodies[2]
    changed_bits = [i for i in range(len(raw[0]) * 8)
                    if ((raw[0][i // 8] ^ raw[1][i // 8]) >> (7 - i % 8)) & 1]
    assert len(changed_bits) == 3
    result = {"status": "PASS complete_native_C00ce_bodies", "ELF_sha256": elf_hash,
              "ELF_address_delta": 0x10000, "phases": results,
              "sole_card_leaf_delta": delta, "whole_response_changed_bits": changed_bits,
              "A_equals_A2_full_response": True, "account_child_identical": True,
              "limits": ["Captured complete responses from three separate native client lifetimes; screenshot result is assessed separately.",
                         "Exact20/1 identity/appearance fixture; complete account and card bodies held except the one fractional float.",
                         "P3 recipient only. Audited World field/copy, XP bar and F12 feedback remain separate."]}
    assert not args.output.exists()
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"sha256": hashlib.sha256(args.output.read_bytes()).hexdigest(),
                      "bodies": 6, "delta": delta, "changed_bits": changed_bits}))


if __name__ == "__main__":
    main()
