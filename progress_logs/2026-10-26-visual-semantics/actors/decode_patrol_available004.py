#!/usr/bin/env python3
"""Decode complete original Steppes terminal records with pristine native schemas."""
import copy
import hashlib
import json
from pathlib import Path
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

ROOT = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
OUT = ROOT / "probe/patrol-available004"
ELF = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf")


def dynamic(value, handle):
    found = []
    if isinstance(value, dict):
        if value.get("handle") == handle:
            found.append(value["fields"])
        for child in value.values():
            found.extend(dynamic(child, handle))
    elif isinstance(value, list):
        for child in value:
            found.extend(dynamic(child, handle))
    return found


def normalized(value):
    value = copy.deepcopy(value)
    argument, = dynamic(value, "80802ba1")
    field, = [field for field in argument if field["offset"] == "0"]
    field["value"] = 0
    return value


def main():
    trace = ROOT / "server/traces-patrol-available004/decrypted_bap.jsonl"
    sha = lambda path: hashlib.sha256(path.read_bytes()).hexdigest()
    assert sha(ELF) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    reader = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
    decoded = []
    for line in trace.read_text().splitlines():
        frame = json.loads(line)
        if frame.get("kind") != "bap_frame" or frame.get("direction") != "server_to_client" or frame["id"] != 9:
            continue
        packet = bytes.fromhex(frame["payload_hex"])
        if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        stream = sensor_records(packet[17:], True)
        for record in stream["records"]:
            if (record["key"], record["variant"], record["index"]) != ("639c0b08", 4, 1):
                continue
            bits = Bits(bytes.fromhex(record["payload_hex"]))
            reset, present = bool(bits.u(1)), bool(bits.u(1))
            fields = reader.read(bits, 0x808007D9) if present else None
            sensed = bool(bits.u(1))
            sense = reader.read(bits, 0x80800387) if sensed else None
            assert bits.pos == record["bits"]
            item = dict(original_frame=frame, sequence=stream["sequence"], epoch=stream["epoch"],
                        all_stream_records=[{k: r[k] for k in ("key", "variant", "index", "bits")} for r in stream["records"]],
                        record=record, reset=reset, authority_present=present, sensed_present=sensed,
                        native_authority=fields, native_sense=sense, consumed_bits=bits.pos)
            if present:
                argument, = dynamic(fields, "80802ba1")
                available, = [field for field in argument if field["offset"] == "0"]
                assert available["present"]
                item["available"] = bool(available["value"])
            decoded.append(item)
    joins = []
    for name, wanted in (("N-true-publish", True), ("B-false-publish", False), ("C-restored-restore", True)):
        path = OUT / "case001" / ("PAV004-" + name + ".json")
        receipt = json.loads(path.read_text())
        matches = [row for row in decoded if row["sequence"] == receipt["result"]["sensor_sequence_after"]
                   and abs(row["original_frame"]["frame_ts"] * 1000 - receipt["finished_unix_milli"]) < 1000]
        row, = matches
        assert receipt["status"] == "written" and row["available"] is wanted
        assert row["consumed_bits"] == 759 and not row["sensed_present"]
        joins.append(dict(case_id=receipt["case_id"], receipt_path=str(path.relative_to(ROOT)),
                          receipt_sha256=sha(path), frame=row["original_frame"]["frame_order"],
                          sequence=row["sequence"], available=row["available"]))
    selected = [next(row for row in decoded if row["original_frame"]["frame_order"] == join["frame"]) for join in joins]
    assert normalized(selected[0]["native_authority"]) == normalized(selected[1]["native_authority"]) == normalized(selected[2]["native_authority"])
    assert selected[0]["record"]["payload_hex"] == selected[2]["record"]["payload_hex"]
    first, second = (bytes.fromhex(row["record"]["payload_hex"]) for row in selected[:2])
    assert sum((a ^ b).bit_count() for a, b in zip(first, second)) == 1
    result = dict(trace=str(trace), trace_sha256=sha(trace), pristine_ELF_sha256=sha(ELF),
                  authority_schema="808007d9", patrol_argument_schema="80802ba1", target="639c0b08:4:1",
                  records=decoded, measured_joins=joins,
                  checks="Complete original records consumed. Each measured record is759bits, sensed absent; N/B differ in exactly one bit at Available, and restore payload equals control. Full decoded authorities otherwise match.",
                  limit="Wire/codec qualification; visible marker response and ownership/pose are separate original evidence.")
    path = OUT / "native-original-s05-decode.json"
    with path.open("x") as out:
        json.dump(result, out, indent=2)
        out.write("\n")
    print(json.dumps(dict(records=len(decoded), joins=joins, path=str(path))))


if __name__ == "__main__":
    main()
