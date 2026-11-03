#!/usr/bin/env python3
"""Submit one bounded request to the owned private lock fixture."""

import argparse
import datetime
import json
import re
import time
from pathlib import Path


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--case-id", required=True)
    parser.add_argument("--evidence-case", default="eq-lock-001")
    parser.add_argument("--session-id", required=True)
    parser.add_argument("--baseline-id", required=True)
    parser.add_argument("--character-id", required=True)
    parser.add_argument("--runtime-key", required=True)
    parser.add_argument("--action", choices=("inspect", "capture", "publish", "restore"), required=True)
    parser.add_argument("--locked", choices=("true", "false"))
    args = parser.parse_args()
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,128}", args.evidence_case):
        parser.error("evidence case must be a bounded safe filename")
    if (args.action == "publish") != (args.locked is not None):
        parser.error("only publish requires --locked")
    request = {
        "scope": "main", "domain": "equipment_lock", "case_id": args.case_id,
        "action": args.action, "expected_session_id": args.session_id,
        "baseline_id": args.baseline_id,
        "parameters": {"character_id": args.character_id, "runtime_key_hex": args.runtime_key},
        "deadline_unix_milli": int(time.time() * 1000) + 15000,
    }
    if args.action == "publish":
        request.update(field="/Locked", value=args.locked == "true")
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
                    if receipt.get("case_id") == args.case_id and receipt.get("status") != "planned":
                        (evidence / (args.case_id + "-receipt.json")).write_text(json.dumps(receipt, indent=2) + "\n")
                        print(json.dumps(receipt))
                        return
        time.sleep(0.1)
    raise SystemExit("no terminal receipt; inspect current request, receipts and DB before retrying")


if __name__ == "__main__":
    main()
