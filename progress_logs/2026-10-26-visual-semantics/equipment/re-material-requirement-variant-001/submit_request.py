#!/usr/bin/env python3
"""Submit one journaled request to the private typed equipment domains."""

import argparse
import json
import re
import time
from pathlib import Path


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--case-id", required=True)
    parser.add_argument("--evidence-case", required=True)
    parser.add_argument("--session-id", required=True)
    parser.add_argument("--baseline-id", default="")
    parser.add_argument("--character-id", required=True)
    parser.add_argument("--runtime-key", required=True)
    parser.add_argument("--domain", choices=("equipment_item", "equipment_operation", "equipment_material_requirement"), required=True)
    parser.add_argument("--action", choices=("inspect", "capture", "publish", "restore", "apply_operation"), required=True)
    parser.add_argument("--field")
    parser.add_argument("--value", help="one exact JSON typed value")
    parser.add_argument("--expected-talent-sha")
    parser.add_argument("--expected-item-sha")
    args = parser.parse_args()
    for value in (args.case_id, args.evidence_case):
        if not re.fullmatch(r"[A-Za-z0-9_-]{1,128}", value):
            parser.error("case labels must be bounded safe filenames")
    parameters = {"character_id": args.character_id, "runtime_key_hex": args.runtime_key}
    if args.expected_talent_sha:
        parameters["expected_talent_sha256"] = args.expected_talent_sha
    if args.expected_item_sha:
        parameters["expected_item_sha256"] = args.expected_item_sha
    request = {"scope": "main", "domain": args.domain, "case_id": args.case_id,
               "action": args.action, "expected_session_id": args.session_id,
               "baseline_id": args.baseline_id, "parameters": parameters,
               "deadline_unix_milli": int(time.time() * 1000) + 15000}
    if args.field is not None:
        request["field"] = args.field
    if args.value is not None:
        request["value"] = json.loads(args.value)
    target = Path("/run/server/visual-probe/equipment-lock-request.json")
    receipts = Path("/run/server/visual-probe/equipment-lock-receipts.jsonl")
    evidence = Path("/run/evidence/cases") / args.evidence_case
    evidence.mkdir(parents=True, exist_ok=True)
    target.parent.mkdir(parents=True, exist_ok=True)
    before = receipts.stat().st_size if receipts.exists() else 0
    text = json.dumps(request, indent=2) + "\n"
    (evidence / (args.case_id + "-request.json")).write_text(text)
    temporary = target.with_suffix(".tmp")
    temporary.write_text(text)
    temporary.replace(target)
    deadline = time.monotonic() + 18
    while time.monotonic() < deadline:
        if receipts.exists():
            with receipts.open() as stream:
                stream.seek(before)
                for line in stream:
                    receipt = json.loads(line)
                    if receipt.get("case_id") != args.case_id or receipt.get("status") == "planned":
                        continue
                    path = evidence / (args.case_id + "-receipt.json")
                    path.write_text(json.dumps(receipt, indent=2) + "\n")
                    result = receipt.get("result") or {}
                    print(json.dumps({"case_id": args.case_id, "status": receipt.get("status"),
                        "error": receipt.get("error"), "db_committed": result.get("db_committed"),
                        "whole_inventory_write_completed": result.get("whole_inventory_write_completed"),
                        "whole_runtime_item_write_completed": result.get("whole_runtime_item_write_completed"),
                        "after_body_sha256": result.get("after_body_sha256"),
                        "before_item_sha256": result.get("before_item_sha256"),
                        "before_talent_sha256": result.get("before_talent_sha256"),
                        "after_talent_sha256": result.get("after_talent_sha256"),
                        "after": result.get("after"), "receipt": str(path)}))
                    return
        time.sleep(0.1)
    raise SystemExit("no terminal receipt; inspect current request, receipts and DB before retrying")


if __name__ == "__main__":
    main()
