"""Decode complete ordinary roster publications for the maximal legal hair palette contrast."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def sha(blob):
    return hashlib.sha256(blob).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("trace", type=Path)
    parser.add_argument("elf", type=Path)
    parser.add_argument("tools", type=Path)
    parser.add_argument("--control-tools", type=Path, required=True)
    parser.add_argument("--expected", type=int, choices=(2414, 2417, 2468, 2486), required=True)
    parser.add_argument("--expected-hair1", type=int, choices=(2413, 2416, 2476, 2485), default=2413)
    parser.add_argument("--after-time", type=float, default=0,
                        help="Decode only complete publications at or after this stage's UTC timestamp")
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    sys.path[:0] = [str(args.tools), str(args.control_tools)]
    from analyze_bap7b_capture import parse_bap7b_payload
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    image = ElfImageClient(args.elf, 0x10000)
    assert sha(image.data) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(image)
    records = []
    target_cards = {}
    for line_number, line in enumerate(args.trace.read_text().splitlines(), 1):
        row = json.loads(line)
        if row.get("frame_ts", 0) < args.after_time:
            continue
        body = bytes.fromhex(row.get("payload_hex", ""))
        if not (row.get("direction") == "server_to_client" and row.get("id") == 11 and
                body[:4] == bytes.fromhex("00c800ce")):
            continue
        envelope = Bits(body)
        assert envelope.u(16) == 200 and envelope.u(16) == 0xCE and envelope.u(5) == 3
        length = envelope.u(16)
        resource = bytes(envelope.u(8) for _ in range(length))
        assert len(body) * 8 - envelope.pos == 3 and envelope.u(3) == 0
        parent, = parse_bap7b_payload(row, resource)
        assert parent.parent_type == 3 and parent.parent_key == 0x4000000007BAD13F and parent.flags == 1
        children = []
        for child in parent.children:
            schema = {0xA2AC2C74: 0x80801951, 0x7D473C17: 0x80801954}[child.token]
            bits = Bits(child.payload)
            fields = native.read(bits, schema)
            consumed = bits.pos
            padding = len(child.payload) * 8 - consumed
            assert 0 <= padding < 8 and bits.u(padding) == 0
            assert fields[0]["present"] and fields[0]["value"] == child.key
            children.append(dict(token=f"{child.token:08x}", key=f"{child.key:016x}",
                                 bytes=len(child.payload), sha256=sha(child.payload),
                                 native_bits=consumed, zero_padding_bits=padding))
            if child.token == 0x7D473C17 and child.key == 0x200000000EF35EC8:
                assert fields[1]["present"] and fields[2]["present"]
                assert [f["value"] - 128 for f in fields[1]["value"]] == [0, 0, 0]
                appearance = fields[2]["value"]
                assert all(f["present"] for f in appearance)
                assert appearance[0]["value"] - 32768 == 584
                assert appearance[1]["value"] - 128 == 1
                hair = appearance[7]["value"]
                assert len(hair) == 3 and all(len(v) == 1 and v[0]["present"] for v in hair)
                assert [v[0]["value"] - 32768 for v in hair] == [2412, args.expected_hair1, args.expected]
                target_cards[sha(child.payload)] = dict(body_hex=child.payload.hex(), fields=fields,
                                                       complete_native_bits=consumed,
                                                       zero_padding_bits=padding)
        assert len(children) == 4 and sum(c["token"] == "a2ac2c74" for c in children) == 1
        assert sum(c["token"] == "7d473c17" for c in children) == 3
        records.append(dict(original_line=line_number, frame=row["frame_order"], context=row["context"],
                            connection=row["conn_index"], time=row["frame_ts"], sequence=parent.sequence,
                            complete_envelope_bytes=len(body), resource_bytes=length, children=children))
    assert records and len(target_cards) == 1
    result = dict(expected_HairColor2=args.expected, expected_HairColor1=args.expected_hair1,
                  native_elf_sha256=sha(image.data),
                  records=records, complete_unique_target_cards=target_cards,
                  limits=["Ordinary complete generated00ce roster records only; native visible observation is separate.",
                          "No imported, selected, public, world or material-cache claim is inherited."])
    args.output.open("x").write(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(roster_records=len(records), unique_target_cards=len(target_cards),
                          expected_HairColor2=args.expected)))


if __name__ == "__main__":
    main()
