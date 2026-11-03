#!/usr/bin/env python3
"""Bind one scalar A/B/A to recorded requests, native bodies and DB snapshots."""

import argparse
import hashlib
import json
from pathlib import Path

from inspect_equip_trace import Reader, children, decode


def differences(left, right, path=""):
    if type(left) is not type(right):
        return [{"path": path, "before": left, "after": right}]
    if isinstance(left, dict):
        result = []
        for key in sorted(left.keys() | right.keys(), key=str):
            result.extend(differences(left.get(key), right.get(key), path + "/" + str(key)))
        return result
    if isinstance(left, list):
        if len(left) != len(right):
            return [{"path": path, "before": left, "after": right}]
        result = []
        for index, (a, b) in enumerate(zip(left, right)):
            result.extend(differences(a, b, path + "/" + str(index)))
        return result
    return [] if left == right else [{"path": path, "before": left, "after": right}]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--case-dir", type=Path, required=True)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--schema", type=Path, required=True)
    parser.add_argument("--runtime-key", required=True)
    parser.add_argument("--screen", action="append", default=[])
    args = parser.parse_args()
    receipts = [json.loads(path.read_text()) for path in sorted(args.case_dir.glob("*-receipt.json"))]
    measured = [r for r in receipts if r["request"]["action"] in ("publish", "restore") and r.get("status") == "written"]
    schema = json.loads(args.schema.read_text())
    key = int(args.runtime_key, 16)
    native = []
    for line in args.trace.open():
        frame = json.loads(line)
        if frame.get("id") != 123 or frame.get("direction") != "server_to_client":
            continue
        for parent_type, parent_key, sequence, flags, token, resource_key, body in children(bytes.fromhex(frame["payload_hex"])):
            if token != 0x0EB6AC38 or resource_key != key:
                continue
            reader = Reader(body)
            fields = decode(reader, schema, 0x80801732)
            if not all(i in fields.get(2, {}) for i in (0, 1, 2)):
                continue
            native.append({"frame_order": frame["frame_order"], "context": frame["context"], "frame_ts": frame["frame_ts"],
                "parent_type": parent_type, "parent_key": f"{parent_key:016x}", "sequence": sequence, "flags": flags,
                "token": f"{token:08x}", "key": f"{key:016x}", "body_sha256": hashlib.sha256(body).hexdigest(),
                "bits_consumed": reader.position, "body_bits": len(body) * 8, "encoded_fields": fields,
                "levels": {"base": fields[2][0] - 0x80000000, "required": fields[2][1] - 0x80000000, "quality": fields[2][2] - 0x8000}})
    first_start = min(r["started_unix_milli"] for r in measured)
    baseline = [r for r in native if r["frame_ts"] * 1000 < first_start]
    if not baseline:
        raise SystemExit("no independent native baseline item body")
    baseline = baseline[-1]
    publications = []
    previous = baseline
    for receipt in measured:
        found = [r for r in native if receipt["started_unix_milli"] - 5 <= r["frame_ts"] * 1000 <= receipt["finished_unix_milli"] + 5]
        if len(found) != 1:
            raise SystemExit(f"expected one exact target publication for {receipt['case_id']}, got {len(found)}")
        body = found[0]
        body["case_id"] = receipt["case_id"]
        body["encoded_changes_from_previous"] = differences(previous["encoded_fields"], body["encoded_fields"])
        publications.append(body)
        previous = body
    states = [json.loads((args.case_dir / filename).read_text()) for filename in ("A.json", "B.json", "A2.json")]
    target_talents = []
    for state in states:
        row = next(r for r in state["state"]["item_talent_state"] if r["item_id"] == args.runtime_key)
        target_talents.append(json.loads(row["state_json"]))
    record = {"method": "independent offline native schema decode plus exact current-run request/publication/DB A-B-A binding",
        "schema_sha256": hashlib.sha256(args.schema.read_bytes()).hexdigest(), "trace_sha256_at_collection": hashlib.sha256(args.trace.read_bytes()).hexdigest(),
        "requests": receipts, "native_baseline": baseline, "native_publications": publications,
        "talent_input_changes_A_to_B": differences(target_talents[0], target_talents[1]),
        "complete_investment_A_equals_A2": states[0]["state"] == states[2]["state"],
        "character_light_A_B_A2": [s["state"]["characters"][0]["light"] for s in states],
        "screenshots": [{"path": path, "sha256": hashlib.sha256(Path(path).read_bytes()).hexdigest()} for path in args.screen],
        "limits": ["Screenshots require independent visual interpretation; decoder alone cannot prove a display meaning",
                   "Encoded native values retain biases; displayed Attack and gameplay units are not inferred from storage widths"]}
    (args.case_dir / "scalar-evidence.json").write_text(json.dumps(record, indent=2) + "\n")
    print(json.dumps({"case_dir": str(args.case_dir), "input_changes": record["talent_input_changes_A_to_B"],
        "native_changes": [r["encoded_changes_from_previous"] for r in publications], "restored": record["complete_investment_A_equals_A2"]}))


if __name__ == "__main__":
    main()
