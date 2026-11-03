"""Decode actual encrypted-writer test output using pristine native schemas."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import re
import sys


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("log", type=Path)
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
    reader = NativeSchemaReader(image)
    schemas = {0xE274E8AF: 0x80801810, 0x1D7BB8F6: 0x80801921, 0x3E3ACE74: 0x808018B7}
    record_count = 0

    def decode(payload):
        nonlocal record_count
        output = []
        for parent in parse_bap7b_payload({}, payload):
            for child in parent.children:
                bits = Bits(child.payload)
                fields = reader.read(bits, schemas[child.token])
                consumed = bits.pos
                padding = len(child.payload) * 8 - consumed
                assert 0 <= padding < 8 and bits.u(padding) == 0
                if fields[0]["present"]:
                    assert fields[0]["value"] == child.key
                output.append(dict(parent_type=parent.parent_type, token=f"{child.token:08x}",
                                   key=f"{child.key:016x}", body_hex=child.payload.hex(), fields=fields,
                                   native_bits=consumed, zero_padding_bits=padding))
                record_count += 1
        return output

    log = args.log.read_text()
    preparations = re.findall(r"CONTACT_FILTER_OUTPUT payload_hex=([0-9a-f]+)", log)
    preparation, = preparations
    prepared = decode(bytes.fromhex(preparation))
    assert [row["token"] for row in prepared] == ["1d7bb8f6", "3e3ace74", "e274e8af"]
    assert [row["parent_type"] for row in prepared] == [0, 2, 2]
    publications = []
    baselines = {}
    pattern = r"CONTACT_COMPACT_OUTPUT field=(\w+) stage=([\w-]+) value=(\d+) payload_hex=([0-9a-f]+) full_body_hex=([0-9a-f]+)"
    for field, stage, number, payload_hex, full_hex in re.findall(pattern, log):
        number = int(number)
        rows = decode(bytes.fromhex(payload_hex))
        assert len(rows) == 3
        link, compact, join = rows
        assert link["token"] == "3e3ace74" and compact["token"] == join["token"] == "e274e8af"
        assert compact["body_hex"] == full_hex and not join["fields"][3]["present"]
        display = compact["fields"][3]["value"]
        index = 0 if field == "level" else 1
        assert display[index]["value"] - 0x80000000 == number
        assert display[1-index]["value"] - 0x80000000 == (8 if field == "level" else 2)
        if stage == "A":
            baselines[field] = copy.deepcopy(rows)
        expected = copy.deepcopy(baselines[field])
        expected[1]["fields"][3]["value"][index]["value"] = number + 0x80000000
        for row_index in range(3):
            assert rows[row_index]["fields"] == expected[row_index]["fields"]
            if row_index != 1 or stage != "B":
                assert rows[row_index]["body_hex"] == expected[row_index]["body_hex"]
        publications.append(dict(field=field, stage=stage, value=number, rows=rows))
    assert len(publications) == 8 and set(baselines) == {"level", "light"}
    result = dict(preparation=prepared, publications=publications, complete_native_records=record_count,
                  scope="Encrypted-writer test evidence only; no live native cache, contact eligibility or visual result.")
    with args.output.open("x") as output:
        output.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps(dict(preparations=1, publications=8, native_records=record_count,
                          sole_decoded_leaf_changes=True, all_companions_held=True, exact_restores=True)))


if __name__ == "__main__":
    main()
