#!/usr/bin/env python3
"""Decode original holder Filter trial F24 records using pristine native schemas."""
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
    out = args.root / "probe/holder-filter001"
    trace = args.root / "server/traces-holder-filter001/decrypted_bap.jsonl"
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
            if key[1] != 24:
                continue
            bits = Bits(bytes.fromhex(record["payload_hex"]))
            reset, present = bool(bits.u(1)), bool(bits.u(1))
            authority = reader.read(bits, 0x8080065c) if present else None
            sensed_present = bool(bits.u(1))
            assert not sensed_present
            assert bits.pos == record["bits"], (frame["frame_order"], bits.pos, record["bits"])
            row.update(reset=reset, authority_present=present, native_authority=authority,
                       authority_schema="8080065c", sense_schema="8080048a", consumed_bits=bits.pos)
            if present:
                assert field(authority, "0") == 0 and field(authority, "4") == 0x80000000
                assert field(authority, "10") == dict(selector_present=False, handle="ffffffff")
                reference = field(authority, "8")
                row["reference"] = [field(reference, "0"), field(reference, "4") - 1, field(reference, "6") - 32768]
                assert row["reference"] in ([0xf72adf7f, 33, 94], [0x811c9dc5, -1, -1])
            decoded.append(row)
        if any(item["variant"] == 24 and item["key"] == "f72adf7f" for item in stream["records"]):
            for record in stream["records"]:
                if record["variant"] == 15:
                    clocks.append(dict(frame=frame["frame_order"], sequence=stream["sequence"], record=record))

    joins, selected = [], []
    for label, expected in [("A-reference-control", [0xf72adf7f, 33, 94]), ("B-null-filter", [0x811c9dc5, -1, -1]),
                            ("C-reference-restored", [0xf72adf7f, 33, 94]), ("cleanup-authored-original", [0xf72adf7f, 33, 94])]:
        path = out / "case001" / (label + "-receipt.json")
        receipt = json.loads(path.read_text())
        row, = [item for item in decoded
                if item["sequence"] == receipt["result"]["sensor_sequence_after"]
                and abs(item["original_frame"]["frame_ts"] * 1000 - receipt["finished_unix_milli"]) < 1000]
        assert receipt["status"] == "written" and row["reference"] == expected
        assert row["record"]["payload_hex"] == receipt["result"]["retained_record_hex"]
        assert row["record"]["bits"] == receipt["result"]["retained_record_bits"] == 92
        assert not row["reset"] and not (bytes.fromhex(row["record"]["payload_hex"])[-1] & 15)
        joins.append(dict(label=label, receipt_sha256=sha(path), case_id=receipt["case_id"],
                          frame=row["original_frame"]["frame_order"], sequence=row["sequence"],
                          reference=expected, bits=92, payload_hex=row["record"]["payload_hex"]))
        selected.append(row)
    a, b, c, cleanup = [bytes.fromhex(row["record"]["payload_hex"]) for row in selected]
    changed = [bit for bit in range(92) if (a[bit // 8] ^ b[bit // 8]) & (1 << (7 - bit % 8))]
    assert a == c == cleanup and changed and all(35 <= bit < 90 for bit in changed)
    first, last = joins[0]["frame"], joins[-1]["frame"]
    intervening = [row for row in relevant if first <= row["original_frame"]["frame_order"] <= last]
    assert all(row["record"]["variant"] == 24 for row in intervening)
    assert all(item["variant"] in (15, 24) for row in selected for item in row["all_stream_records"])
    result = dict(trace=str(trace), trace_sha256=sha(trace), pristine_ELF_sha256=sha(args.elf),
                  decoder_sha256=sha(Path(__file__)), authority_schema="8080065c",
                  reference_schema="808004b1", records=decoded,
                  relevant_raw_records=relevant, measured_joins=joins, changed_measured_bits=changed,
                  measured_F33_F12_publications=0, F15_companions=clocks,
                  checks="Every original target F24 consumed exactly. Four measured92-bit records differ only in Filter reference; Targets absent and siblings held. Original bytes restore, reset=false held, sensed body absent, padding zero.",
                  limits="F33/F12 originals are retained for publication scans, not independently decoded here. Native membership and visible Shielded images are separate evidence.")
    with (out / "native-original-s05-decode.json").open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")
    print(json.dumps(dict(records=len(decoded), relevant=len(relevant), joins=joins, changed_bits=changed)))


if __name__ == "__main__":
    main()
