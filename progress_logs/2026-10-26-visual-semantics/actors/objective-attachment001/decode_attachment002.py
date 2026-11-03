#!/usr/bin/env python3
"""Actual S05 native decode with explicit left/right-aligned hash domains."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[4] / "tools"))
from analyze_story_sensors import frames, sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def one(fields, offset):
    found = [f for f in fields if f["offset"] == offset]
    assert len(found) == 1 and found[0]["present"], offset
    return found[0]["value"]


def decode(record, native):
    raw = bytes.fromhex(record["payload_hex"])
    reader = Bits(raw)
    reset, present = bool(reader.u(1)), bool(reader.u(1))
    authority = native.read(reader, 0x8080071E) if present else None
    sensed_wrapper = bool(reader.u(1))
    sensed = None
    if sensed_wrapper:
        flags = [reader.u(1), reader.u(1)]
        sensed = dict(flags=flags, fields=native.read(reader, 0x80800357) if reader.u(1) else None,
                      sequence=reader.u(32))
    assert reader.pos == record["bits"], (reader.pos, record["bits"])
    padding = len(raw) * 8 - reader.pos
    assert 0 <= padding <= 7 and reader.u(padding) == 0
    return dict(reset_authority=reset, authority_present=present, authority=authority,
                sensed_wrapper_present=sensed_wrapper, sensed=sensed,
                record_bits=record["bits"], zero_padding_bits=padding)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("trace", "receipts", "elf", "output"):
        parser.add_argument("--" + name, type=Path, required=True)
    args = parser.parse_args()
    elf_sha = hashlib.sha256(args.elf.read_bytes()).hexdigest()
    assert elf_sha == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    records = []
    objective_records = []
    for connection, row in frames(args.trace):
        if row["id"] != 9 or row["direction"] != "server_to_client":
            continue
        packet = bytes.fromhex(row["payload_hex"])
        if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        stream = sensor_records(packet[17:], True)
        for record in stream["records"]:
            if (record["key"], record["variant"], record["index"]) == ("4c63792c", 3, 22):
                objective_records.append(dict(frame_order=row["frame_order"], frame_ts=row["frame_ts"],
                                              connection=connection, record=record))
            if (record["key"], record["variant"], record["index"]) == ("4c63792c", 1, 24):
                # The legacy framing parser hashes the right-aligned integer,
                # while its payload_hex is MSB-aligned with low zero padding.
                # Preserve that historical representation under an exact label.
                record = dict(record)
                payload = bytes.fromhex(record["payload_hex"])
                padding = len(payload) * 8 - record["bits"]
                assert 0 <= padding <= 7
                right_aligned = (int.from_bytes(payload, "big") >> padding).to_bytes(len(payload), "big")
                assert hashlib.sha256(right_aligned).hexdigest() == record["sha256"]
                record["legacy_right_aligned_integer_sha256"] = record.pop("sha256")
                record["sha256"] = hashlib.sha256(payload).hexdigest()
                record["sha256_domain"] = "bytes.fromhex(payload_hex): MSB-aligned record with low zero padding"
                record["padding_bits"] = padding
                records.append(dict(connection=connection, frame_order=row["frame_order"],
                                    frame_ts=row["frame_ts"], context=row["context"],
                                    epoch=stream["epoch"], sequence=stream["sequence"], record=record))
    joined = []
    for label, expected in [("B-detached", -1), ("A2-row4", 4)]:
        receipt = json.loads((args.receipts / (label + ".receipt.json")).read_text())
        assert receipt["status"] == "written"
        result = receipt["result"]
        matches = [r for r in records if r["epoch"] == result["epoch"]
                   and r["sequence"] == result["sensor_sequence_after"]
                   and r["record"]["payload_hex"] == result["committed_record_hex"]
                   and r["record"]["bits"] == result["committed_record_bits"]]
        assert len(matches) == 1, (label, len(matches))
        original = matches[0]
        decoded = decode(original["record"], native)
        assert not decoded["reset_authority"] and decoded["authority_present"]
        assert not decoded["sensed_wrapper_present"]
        fields = decoded["authority"]
        ref = one(fields, "0")
        assert (one(ref, "0"), one(ref, "4") - 1, one(ref, "6") - 0x8000) == (0x4C63792C, 3, 22)
        assert one(fields, "68") - 1 == 6 and one(fields, "6c") - 1 == expected
        assert one(fields, "44") == 1 and one(fields, "48") == 933577933
        joined.append(dict(label=label, encoded_attachment=one(fields, "6c"), attachment=expected,
                           request_sha256=receipt["request_sha256"], binary_sha256=receipt["binary_sha256"],
                           source_digest=receipt["source_digest"],
                           actual_publication={k:v for k,v in original.items() if k != "record"},
                           actual_record=original["record"], complete_native_decode=decoded))
    controlled = []
    for row in joined:
        fields = copy.deepcopy(row["complete_native_decode"])
        for field in fields["authority"]:
            if field["offset"] == "6c":
                field["value"] = "sole controlled attachment"
        controlled.append(fields)
    assert controlled[0] == controlled[1], "uncontrolled native record field/presence differs"
    native_records = [bytes.fromhex(r["actual_record"]["payload_hex"]) for r in joined]
    flips = [bit for bit in range(joined[0]["actual_record"]["bits"])
             if ((native_records[0][bit // 8] ^ native_records[1][bit // 8]) >> (7 - bit % 8)) & 1]
    capture = json.loads((args.receipts / "capture.receipt.json").read_text())
    events = [json.loads(line) for line in (args.receipts / "events.jsonl").read_text().splitlines()]
    first = capture["started_unix_milli"] / 1000
    last = next(e["end_unix"] for e in events if e.get("kind") == "original" and e.get("label") == "A2-row4")
    objective_window = [row for row in objective_records if first <= row["frame_ts"] <= last]
    output = dict(status="complete_actual_S05_native_record_join", elf_sha256=elf_sha,
                  target="4c63792c:1:24", source_id="sym_fba8a5afbb74f212805840cd",
                  corrects_derived_hash_labels_in="wire-native001.json; original inputs are unchanged",
                  actual_records=joined, changed_bit_indices=flips,
                  complete_records_equal_except_attachment=True,
                  objective_reference=dict(registry="4c63792c", family=3, index=22,
                                           authored_name="obj_refinery_objective"),
                  objective_S05_records_during_comparison=objective_window,
                  objective_comparison_wall_bracket=[first, last],
                  limits=["Sparse earlier normal A is qualified independently through the native binding and captured source baseline.",
                          "This decode establishes the two actual complete B/A2 inputs; no visible AI effect follows from encoding.",
                          "No outer service-token bytes or private trace rows are exported."])
    args.output.write_text(json.dumps(output, indent=2) + "\n")
    print(json.dumps(dict(status=output["status"], changed_bits=flips,
                         frames=[r["actual_publication"]["frame_order"] for r in joined])))


if __name__ == "__main__":
    main()
