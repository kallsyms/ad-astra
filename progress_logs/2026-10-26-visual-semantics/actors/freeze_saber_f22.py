#!/usr/bin/env python3
"""Freeze original S05 witnesses from the owned trial; no live controls."""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_story_sensors import frames, sensor_records
from verify_bubble_roundtrip import Bits

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")


def digest(blob):
    return hashlib.sha256(blob).hexdigest()


def save(path, value):
    with path.open("x") as stream:
        json.dump(value, stream, indent=2)
        stream.write("\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--label", required=True)
    args = parser.parse_args()
    output = ROOT / "bundles" / args.label
    output.mkdir(parents=True, exist_ok=False)
    receipts = [json.loads(line) for line in (ROOT / "probe/receipts.jsonl").read_text().splitlines()]
    source = ROOT / "server/traces-saber-f22-run001/decrypted_bap.jsonl"
    blob = source.read_bytes()
    blob = blob[:blob.rfind(b"\n") + 1]
    snapshot = output / "trace-snapshot.jsonl"
    snapshot.write_bytes(blob)
    rows = []
    for connection, row in frames(snapshot):
        if row["id"] != 9 or row["direction"] != "server_to_client":
            continue
        packet = bytes.fromhex(row["payload_hex"])
        if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
            continue
        selected = sensor_records(packet[17:], True)
        for record in selected["records"]:
            if (record["key"], record["variant"], record["index"]) != ("3e36929d", 22, 84):
                continue
            reader = Bits(bytes.fromhex(record["payload_hex"]))
            reset, present = bool(reader.u(1)), bool(reader.u(1))
            channels = None
            if present:
                channels = []
                for channel in range(3):
                    bits = reader.u(32)
                    value = struct.unpack(">f", bits.to_bytes(4, "big"))[0]
                    channels.append(dict(channel=channel, target=value,
                        target_bits=f"{bits:08x}", revision=reader.u(16)-32768,
                        immediate=bool(reader.u(1))))
            rows.append(dict(connection=connection, original_frame=row,
                epoch=selected["epoch"], sensor_sequence=selected["sequence"],
                record=record, reset=reset, decoded_channels=channels,
                packet_sha256=digest(packet), selected_response_body_hex=packet[17:].hex()))
    save(output / "original-s05.json", rows)
    joined = []
    for receipt in receipts:
        if not receipt.get("case_id", "").startswith("SABER-F22-") or receipt.get("status") != "written":
            continue
        result = receipt["result"]
        expected = bytes.fromhex(result["committed_record_hex"])
        def same_authority(actual_hex):
            actual = bytes.fromhex(actual_hex)
            # Ordinary projection requests a controller reset. The journal's
            # retained-state reconstruction deliberately uses record(false).
            # Preserve the actual reset bit; require every other bit equal.
            return (len(actual) == len(expected) and actual[1:] == expected[1:]
                    and actual[0] & 0x7F == expected[0] & 0x7F)
        matches = [row for row in rows if row["epoch"] == result["epoch"]
            and row["sensor_sequence"] == result["sensor_sequence_after"]
            and row["record"]["bits"] == result["committed_record_bits"]
            and same_authority(row["record"]["payload_hex"])]
        if len(matches) != 1:
            raise RuntimeError(f"one original actual S05 required: {receipt['case_id']}: {len(matches)}")
        joined.append(dict(case_id=receipt["case_id"], receipt=receipt, original=matches[0],
            receipt_reencode_reset=False, actual_reset=matches[0]["reset"],
            authority_and_sense_presence_bits_equal=True))
    save(output / "joined-publications.json", joined)
    save(output / "manifest.json", dict(source_trace=str(source),
        source_trace_complete_line_snapshot_sha256=digest(blob), snapshot_bytes=len(blob),
        snapshot_is_live_prefix=True, original_record_count=len(rows),
        actual_publication_joins=len(joined), case_ids=[row["case_id"] for row in joined],
        records_are_original_not_reencoded=True,
        scope="Actual F22 publications only; native/pixel semantics are reviewed separately."))
    print(json.dumps({"output": str(output), "joined": len(joined)}))


if __name__ == "__main__":
    main()
