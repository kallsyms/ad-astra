"""Independently decode the offline compact-constructor/sender publications."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("input", type=Path)
    parser.add_argument("elf", type=Path)
    parser.add_argument("offline_tools", type=Path)
    parser.add_argument("control_tools", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    sys.path[:0] = [str(args.offline_tools), str(args.control_tools)]
    from analyze_bap7b_capture import parse_bap7b_payload
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    from verify_bubble_roundtrip import Bits

    image = ElfImageClient(args.elf, 0x10000)
    assert hashlib.sha256(image.data).hexdigest() == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(image)
    schemas = {0xE274E8AF: 0x80801810, 0x30D274D2: 0x808017FD,
               0x1D7BB8F6: 0x80801921, 0x3E3ACE74: 0x808018B7}
    cases = []

    def value(fields, *path):
        current = fields
        for index in path:
            assert current[index]["present"]
            current = current[index]["value"]
        return current

    def decode(payload):
        rows = []
        for parent in parse_bap7b_payload({}, payload):
            for child in parent.children:
                bits = Bits(child.payload)
                fields = native.read(bits, schemas[child.token])
                consumed = bits.pos
                padding = len(child.payload) * 8 - consumed
                assert 0 <= padding < 8 and bits.u(padding) == 0
                assert value(fields, 0) == child.key
                rows.append(dict(parent_type=parent.parent_type, token=f"{child.token:08x}",
                                 key=f"{child.key:016x}", native_bits=consumed,
                                 zero_padding_bits=padding, fields=fields))
        return rows

    for path in sorted(args.input.glob("*/witness.json")):
        witness = json.loads(path.read_text())
        all_rows = decode(bytes.fromhex(witness["normalConstructorHex"]))
        compact_rows = decode(bytes.fromhex(witness["preparedCompactHex"]))
        assert len(all_rows) == 4 and len(compact_rows) == 2
        assert {row["parent_type"] for row in all_rows} == {0, 2}
        assert {row["parent_type"] for row in compact_rows} == {2}
        compact, = [row for row in compact_rows if row["token"] == "e274e8af"]
        level = value(compact["fields"], 3, 0) - 0x80000000
        light = value(compact["fields"], 3, 1) - 0x80000000
        assert (level, light) == (witness["stored"]["level"], witness["stored"]["light"])
        resource, = [row for row in witness["responses"] if row["messageID"] == 0x7B]
        assert resource["requestedKind"] == 2
        assert resource["payloadHex"] == witness["preparedCompactHex"]
        assert len(witness["responses"]) == 3
        assert sorted((row["requestedKind"], row["messageID"]) for row in witness["responses"]) == [(0, 0xD), (2, 0xD), (2, 0x7B)]
        cases.append(dict(name=path.parent.name, level=level, light=light,
                          normal_rows=all_rows, compact_only_rows=compact_rows,
                          received_P0_resource_count=0, complete_queued_responses=3))
    assert len(cases) == 3
    result = dict(cases=cases, limits="Offline production constructor and queued sender; no native cache application or UI observation.")
    with args.output.open("x") as output:
        output.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(cases=len(cases), native_rows=sum(len(c["normal_rows"]) + len(c["compact_only_rows"]) for c in cases),
                          levels_lights=[(c["level"], c["light"]) for c in cases])))


if __name__ == "__main__":
    main()
