#!/usr/bin/env python3
"""Verify actual Inside writer frames against pristine native descriptors."""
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
    log = args.root / "focused-tests001.log"
    text = log.read_text()
    assert "\nPASS\n" in text and "--- FAIL:" not in text
    rows = [json.loads(line.split("VOLUME_INSIDE_ACTUAL_JSON ", 1)[1])
            for line in text.splitlines() if "VOLUME_INSIDE_ACTUAL_JSON " in line]
    assert len(rows) == 4
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    decoded, payloads = [], []
    for row, expected in zip(rows, [False, True, False, False]):
        stream = sensor_records(bytes.fromhex(row["body_hex"]), True)
        target, = [item for item in stream["records"]
                   if (item["key"], item["variant"], item["index"]) == ("f72adf7f", 33, 94)]
        assert all(item["variant"] in (33, 15) for item in stream["records"])
        raw = bytes.fromhex(target["payload_hex"])
        assert target["bits"] == 132 and raw[-1] & 15 == 0
        bits = Bits(raw)
        assert (bits.u(1), bits.u(1)) == (1, 1)
        authority = reader.read(bits, 0x80800750)
        assert bits.pos == 132
        vector = field(authority, "0")
        entries = [field(entry, "30") for entry in field(vector, "10")]
        assert field(vector, "0") == len(entries) == 2
        player, volume = entries
        assert player["handle"] == "808008f2" and field(player["fields"], "0") == 1
        assert volume["handle"] == "8080046e" and field(volume["fields"], "0") == 2
        assert bool(field(volume["fields"], "1")) is expected
        reference = field(volume["fields"], "4")
        assert [field(reference, "0"), field(reference, "4") - 1,
                field(reference, "6") - 32768] == [0x446CBBEE, 58, 7]
        assert row["result"]["retained_record_hex"] == target["payload_hex"]
        assert all(key in row["result"] for key in
                   ("session_id", "catalog", "activity", "generation", "occurrence", "epoch", "current", "character_key"))
        decoded.append(dict(case_id=row["case_id"], stream=stream, authority=authority, inside=expected))
        payloads.append(raw)
    assert payloads[0] == payloads[2] == payloads[3]
    changed = [bit for bit in range(132)
               if (payloads[0][bit // 8] ^ payloads[1][bit // 8]) & (1 << (7 - bit % 8))]
    assert changed == [76]
    result = dict(status="passed", records=decoded, changed_bits=changed, bits=132,
                  reset=True, sensed_schema=None, full_authored_restore=True,
                  log_sha256=sha(log), pristine_ELF_sha256=sha(args.elf),
                  decoder_sha256=sha(Path(__file__)),
                  scope="Four actual ordinary writer records, fixed Player Include0, Volume Exclude1 and446cbbee:58:7; sole Inside bit76. No live/visual acceptance.")
    for name, data in [("native-actual-writer001.json", result), ("actual-api-json001.json", dict(rows=rows))]:
        with (args.root / name).open("x") as output:
            json.dump(data, output, indent=2)
            output.write("\n")
    print(json.dumps(dict(records=4, changed_bits=changed, inside=[item["inside"] for item in decoded])))


if __name__ == "__main__":
    main()
