#!/usr/bin/env python3
"""Decode original Inside trial F33 records using pristine native schemas."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def field(fields, offset):
    value, = [item for item in fields if item["offset"] == offset]
    assert value["present"]
    return value["value"]


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("root", "tools", "elf"):
        parser.add_argument("--" + name, required=True, type=Path)
    args = parser.parse_args()
    sys.path.insert(0, str(args.tools))
    from analyze_story_sensors import sensor_records
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    assert sha(args.elf) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    out = args.root / "probe/volume-inside004"
    trace = args.root / "server/traces-volume-inside004/decrypted_bap.jsonl"
    reader = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    targets = {("f72adf7f", 33, 94), ("f72adf7f", 24, 54), ("24c67333", 12, 4)}
    decoded, relevant, clocks = [], [], []
    for line in trace.read_text().splitlines():
        frame = json.loads(line)
        if (frame.get("kind"), frame.get("direction"), frame.get("id")) != (
                "bap_frame", "server_to_client", 9):
            continue
        packet = bytes.fromhex(frame["payload_hex"])
        if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        stream = sensor_records(packet[17:], True)
        for record in stream["records"]:
            key = record["key"], record["variant"], record["index"]
            if key not in targets:
                continue
            row = dict(original_frame=frame, sequence=stream["sequence"], epoch=stream["epoch"],
                       record=record, all_stream_records=stream["records"])
            relevant.append(row)
            if key[1] != 33:
                continue
            bits = Bits(bytes.fromhex(record["payload_hex"]))
            reset, present = bool(bits.u(1)), bool(bits.u(1))
            authority = reader.read(bits, 0x80800750) if present else None
            assert bits.pos == record["bits"], (frame["frame_order"], bits.pos, record["bits"])
            row.update(reset=reset, authority_present=present, native_authority=authority,
                       authority_schema="80800750", sense_schema=None, consumed_bits=bits.pos)
            if present:
                vector = field(authority, "0")
                entries = [field(item, "30") for item in field(vector, "10")]
                assert field(vector, "0") == len(entries) == 2
                player, volume = entries
                assert player["handle"] == "808008f2" and field(player["fields"], "0") == 1
                assert volume["handle"] == "8080046e" and field(volume["fields"], "0") == 2
                reference = field(volume["fields"], "4")
                assert [field(reference, offset) for offset in ("0", "4", "6")] == [0x446CBBEE, 59, 32775]
                row["inside"] = bool(field(volume["fields"], "1"))
            decoded.append(row)
        if any(item["variant"] == 33 and item["key"] == "f72adf7f" for item in stream["records"]):
            for record in stream["records"]:
                if record["variant"] == 15:
                    clocks.append(dict(frame=frame["frame_order"], sequence=stream["sequence"], record=record))

    joins, selected = [], []
    for label, expected in [("A-false-control", False), ("B-true", True),
                            ("C-false-restored", False), ("cleanup-authored-original", False)]:
        path = out / "case004" / (label + "-receipt.json")
        receipt = json.loads(path.read_text())
        row, = [item for item in decoded
                if item["sequence"] == receipt["result"]["sensor_sequence_after"]
                and abs(item["original_frame"]["frame_ts"] * 1000 - receipt["finished_unix_milli"]) < 1000]
        assert receipt["status"] == "written" and row["inside"] == expected
        assert row["record"]["payload_hex"] == receipt["result"]["retained_record_hex"]
        assert row["record"]["bits"] == receipt["result"]["retained_record_bits"] == 132
        assert row["reset"] and not (bytes.fromhex(row["record"]["payload_hex"])[-1] & 15)
        joins.append(dict(label=label, receipt_sha256=sha(path), case_id=receipt["case_id"],
                          frame=row["original_frame"]["frame_order"], sequence=row["sequence"],
                          inside=expected, bits=132, payload_hex=row["record"]["payload_hex"]))
        selected.append(row)
    a, b, c, cleanup = [bytes.fromhex(row["record"]["payload_hex"]) for row in selected]
    changed = [bit for bit in range(132) if (a[bit // 8] ^ b[bit // 8]) & (1 << (7 - bit % 8))]
    assert a == c == cleanup and changed == [76]
    first, last = joins[0]["frame"], joins[-1]["frame"]
    intervening = [row for row in relevant if first <= row["original_frame"]["frame_order"] <= last]
    assert all(row["record"]["variant"] == 33 for row in intervening)
    assert all(item["variant"] in (15, 33) for row in selected for item in row["all_stream_records"])
    result = dict(trace=str(trace), trace_sha256=sha(trace), pristine_ELF_sha256=sha(args.elf),
                  decoder_sha256=sha(Path(__file__)), authority_schema="80800750",
                  predicate_schemas=["808008f2", "8080046e"], records=decoded,
                  relevant_raw_records=relevant, measured_joins=joins, changed_measured_bits=changed,
                  measured_F24_F12_publications=0, F15_companions=clocks,
                  checks="Every original target F33 record consumed exactly. Four measured full records retain both predicates and the exact F58 reference; only Inside bit76 changes. Full original bytes restore, reset=true held, no sensed schema, padding zero.",
                  limits="F24/F12 originals are retained for publication scans, not independently decoded here. Native membership and visible Shielded images are separate evidence.")
    with (out / "native-original-s05-decode.json").open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(records=len(decoded), relevant=len(relevant), joins=joins, changed_bits=changed)))


if __name__ == "__main__":
    main()
