#!/usr/bin/env python3
"""Freeze typed publication receipts and exact native dye-field contrasts."""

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
    parser.add_argument("--publication", action="append", required=True)
    parser.add_argument("--screen", action="append", required=True)
    args = parser.parse_args()
    frozen = args.case_dir / "frozen-bap.jsonl"
    if not frozen.exists():
        data = args.trace.read_bytes()
        frozen.write_bytes(data[:data.rfind(b"\n") + 1])
    data = frozen.read_bytes()
    definitions = json.loads(args.schema.read_text())
    frames = [json.loads(line) for line in data.splitlines()]
    publications = []
    for name in args.publication:
        receipt = json.loads((args.case_dir / (name + "-receipt.json")).read_text())
        if receipt["status"] != "written" or not receipt["result"]["whole_inventory_write_completed"]:
            raise SystemExit("only successfully completed typed publications may qualify")
        found = []
        for frame in frames:
            if frame.get("id") != 123 or frame.get("direction") != "server_to_client":
                continue
            if not receipt["started_unix_milli"] - 5 <= frame["frame_ts"] * 1000 <= receipt["finished_unix_milli"] + 5:
                continue
            for parent_type, parent_key, sequence, flags, token, key, body in children(bytes.fromhex(frame["payload_hex"])):
                if token != 0x30D274D2 or not body:
                    continue
                reader = Reader(body)
                fields = decode(reader, definitions, 0x808017FD)
                found.append({"frame_order": frame["frame_order"], "context": frame["context"],
                    "parent_type": parent_type, "parent_key": f"{parent_key:016x}", "sequence": sequence,
                    "flags": flags, "token": f"{token:08x}", "key": f"{key:016x}",
                    "body_sha256": hashlib.sha256(body).hexdigest(), "encoded_fields": fields})
        if len(found) != 1:
            raise SystemExit("one exact native world publication required per receipt")
        row = found[0]
        row["case_id"] = name
        row["receipt"] = receipt
        if publications:
            row["changes_from_previous"] = differences(publications[-1]["encoded_fields"], row["encoded_fields"])
        publications.append(row)
    baseline = json.loads((args.case_dir / "dye-baseline.json").read_text())
    record = {"method": "Exact successful typed-write intervals joined to original native world bodies; rejected requests are retained separately and never qualify",
        "frozen_trace": {"path": str(frozen), "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest()},
        "schema_sha256": hashlib.sha256(args.schema.read_bytes()).hexdigest(), "publications": publications,
        "native_A_equals_restored_original": publications[0]["body_sha256"] == publications[-1]["body_sha256"],
        "original_override_restored_to_absent": baseline["current_json"] is None and baseline["original_json"] is None,
        "screenshots": [{"path": p, "sha256": hashlib.sha256(Path(p).read_bytes()).hexdigest()} for p in args.screen]}
    (args.case_dir / "dye-evidence.json").write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps({k:v for k,v in record.items() if k != "publications"} | {"publications": [{k:v for k,v in r.items() if k not in ("receipt", "encoded_fields")} for r in publications]}, indent=2))


if __name__ == "__main__":
    main()
