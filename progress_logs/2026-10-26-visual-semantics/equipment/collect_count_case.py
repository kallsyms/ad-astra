#!/usr/bin/env python3
"""Bind a logical stack-count A/B/A to native selected-reference updates."""

import argparse
import hashlib
import json
from pathlib import Path

from collect_scalar_case import differences
from inspect_equip_trace import Reader, children, decode


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--case-dir", type=Path, required=True)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--schema", type=Path, required=True)
    parser.add_argument("--slot", type=int, required=True)
    parser.add_argument("--runtime-key", required=True)
    parser.add_argument("--screen", action="append", default=[])
    args = parser.parse_args()
    frozen = args.case_dir / "frozen-bap.jsonl"
    if frozen.exists():
        data = frozen.read_bytes()
    else:
        data = args.trace.read_bytes()
        data = data[:data.rfind(b"\n") + 1]
        frozen.write_bytes(data)
    definitions = json.loads(args.schema.read_text())
    receipts = [json.loads(p.read_text()) for p in sorted(args.case_dir.glob("*-receipt.json"))]
    measured = sorted((r for r in receipts if r["request"]["action"] in ("publish", "restore")), key=lambda r: r["started_unix_milli"])
    native = []
    for line in data.splitlines():
        frame = json.loads(line)
        if frame.get("id") != 123 or frame.get("direction") != "server_to_client":
            continue
        for parent_type, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
            if token != 0xEB4B8439:
                continue
            reader = Reader(body)
            fields = decode(reader, definitions, 0x80801714)
            references = fields.get(3, {}).get(1, [])
            if args.slot >= len(references):
                continue
            reference = references[args.slot].get(0, {})
            if reference.get(1) != int(args.runtime_key, 16):
                continue
            native.append({"frame_order": frame["frame_order"], "context": frame["context"], "frame_ts": frame["frame_ts"],
                           "parent_type": parent_type, "parent_key": f"{parent_key:016x}", "sequence": sequence,
                           "flags": flags, "token": f"{token:08x}", "key": f"{key:016x}",
                           "body_sha256": hashlib.sha256(body).hexdigest(), "bits_consumed": reader.position,
                           "body_bits": len(body) * 8, "encoded_fields": fields, "target_reference": reference})
    baseline = [r for r in native if r["frame_ts"] * 1000 < measured[0]["started_unix_milli"]][-1]
    publications = []
    previous = baseline
    for receipt in measured:
        found = [r for r in native if receipt["started_unix_milli"] - 5 <= r["frame_ts"] * 1000 <= receipt["finished_unix_milli"] + 5]
        if len(found) != 1:
            raise SystemExit(f"expected one selected update for {receipt['case_id']}, got {len(found)}")
        row = found[0]
        row["case_id"] = receipt["case_id"]
        row["changes_from_previous"] = differences(previous["encoded_fields"], row["encoded_fields"])
        publications.append(row)
        previous = row
    states = [json.loads((args.case_dir / n).read_text())["state"] for n in ("A.json", "B.json", "A2.json")]
    record = {"method": "Frozen native schema decode and read-only SQLite A/B/A snapshots",
              "frozen_trace": {"path": str(frozen), "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()},
              "schema_sha256": hashlib.sha256(args.schema.read_bytes()).hexdigest(),
              "requests": receipts, "baseline": baseline, "publications": publications,
              "database_changes_A_to_B": differences(states[0], states[1]),
              "complete_investment_A_equals_A2": states[0] == states[2],
              "screenshots": [{"path": p, "sha256": hashlib.sha256(Path(p).read_bytes()).hexdigest()} for p in args.screen]}
    (args.case_dir / "count-evidence.json").write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"frozen_trace": record["frozen_trace"], "database_changes": record["database_changes_A_to_B"],
                      "native_changes": [r["changes_from_previous"] for r in publications],
                      "restored": record["complete_investment_A_equals_A2"], "screenshots": record["screenshots"]}, indent=2))


if __name__ == "__main__":
    main()
