#!/usr/bin/env python3
"""Decode the actual new-domain writer and compare independent native vectors."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def field(fields, offset):
    row, = [item for item in fields if item["offset"] == offset]
    assert row["present"]
    return row["value"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tools", required=True, type=Path)
    parser.add_argument("--elf", required=True, type=Path)
    parser.add_argument("--root", required=True, type=Path)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    sha = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
    assert sha(args.elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    log = args.root / "focused-tests002.log"
    text = log.read_text()
    assert "\nPASS\n" in text and "--- FAIL:" not in text
    rows = [json.loads(line.split("PLAYER_REFERENCE_OPERATION_ACTUAL_JSON ", 1)[1])
            for line in text.splitlines() if "PLAYER_REFERENCE_OPERATION_ACTUAL_JSON " in line]
    assert len(rows) == 5
    vectors = json.loads((args.root / "player-reference-operation-native-fixtures001.json").read_text())
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    decoded = []
    for index, row in enumerate(rows):
        stream = sensor_records(bytes.fromhex(row["body_hex"]), True)
        target, = [item for item in stream["records"] if (item["key"], item["variant"], item["index"]) == ("4c63792c", 33, 67)]
        assert all(item["variant"] in (33, 15) for item in stream["records"])
        assert target["payload_hex"] == row["result"]["retained_record_hex"]
        bits = Bits(bytes.fromhex(target["payload_hex"]))
        assert (bits.u(1), bits.u(1)) == (1, 1)
        authority = reader.read(bits, 0x80800750)
        assert bits.pos == target["bits"]
        vector = field(authority, "0")
        entries = [field(entry, "30") for entry in field(vector, "10")]
        assert field(vector, "0") == len(entries) == (1 if index == 4 else 2)
        assert entries[0]["handle"] == "80800952"
        assert field(entries[0]["fields"], "0") == 1 and field(entries[0]["fields"], "4") == 0x1C450A3D
        operation = None
        if index < 4:
            assert entries[1]["handle"] == "808005f2"
            operation = field(entries[1]["fields"], "0") - 1
            reference = field(entries[1]["fields"], "4")
            assert [field(reference, "0"), field(reference, "4") - 1, field(reference, "6") - 32768] == [0x4786C0E0, 12, 5]
            expected = vectors["expected_operation_vectors"][index]
            assert target["payload_hex"] == expected["payload_hex"] and target["bits"] == expected["bits"]
        else:
            assert target["payload_hex"] == "c7010012a48e22851e80" and target["bits"] == 73
        decoded.append(dict(case_id=row["case_id"], stream=stream, native_authority=authority, operation=operation))
    assert [item["operation"] for item in decoded] == [0, 0, 1, 0, None]
    a, b, c = [bytes.fromhex(rows[index]["result"]["retained_record_hex"]) for index in (1, 2, 3)]
    changes = [bit for bit in range(163) if ((a[bit // 8] ^ b[bit // 8]) >> (7 - bit % 8)) & 1]
    assert changes == [106, 107] and a == c
    result = dict(status="passed", records=decoded, changed_bits=changes, ELF_sha256=sha(args.elf),
                  log_sha256=sha(log), decoder_sha256=sha(Path(__file__)),
                  checks="Five actual queued-writer records consume exactly. Only Operation bits106/107 change; fixed owned reference and Hash remain. Full authored cleanup is exact.",
                  limit="Offline actual writer/native decode only; no new visible result.")
    for name, value in [("native-actual-writer001.json", result), ("actual-api-json001.json", dict(rows=rows))]:
        with (args.root / name).open("x") as output:
            json.dump(value, output, indent=2)
            output.write("\n")
    print(json.dumps(dict(records=5, changed_bits=changes, operation=[item["operation"] for item in decoded])))


if __name__ == "__main__":
    main()
