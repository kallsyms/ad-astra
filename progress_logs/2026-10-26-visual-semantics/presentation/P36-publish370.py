#!/usr/bin/env python3
"""One explicit F5 request using the retained P08 atomic-file/receipt route."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import time

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/sequence-arguments224-363")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--action", choices=("inspect", "capture", "publish", "restore"), required=True)
    parser.add_argument("--case", required=True)
    parser.add_argument("--session", default="")
    parser.add_argument("--baseline", default="")
    parser.add_argument("--mask", type=int, choices=(1, 2))
    parser.add_argument("--character", required=True)
    args = parser.parse_args()
    if not args.case.startswith("P36-") or not args.case.replace("-", "").isalnum():
        parser.error("unique simple P36 case ID required")
    if args.action != "inspect" and (not args.session or not args.baseline):
        parser.error("exact current session and original baseline required")
    if (args.action == "publish") != (args.mask is not None):
        parser.error("only publish takes an explicit mask")
    body = {"case_id": args.case, "action": args.action, "scope": "activity", "domain": "sequence",
            "expected_session_id": args.session, "catalog": "dark-within", "registry": 0x8bd80dbe,
            "family": 5, "sensor_name": "seq_m_cue1", "baseline_id": args.baseline,
            "deadline_unix_milli": int(time.time() * 1000) + 5000}
    if args.mask is not None:
        body.update(field="/Arguments/0", value=args.mask)
    cases = ROOT / "evidence/server/cases"
    cases.mkdir(exist_ok=True)
    encoded = (json.dumps(body, indent=2) + "\n").encode()
    evidence = cases / (args.case + ".request.json")
    with evidence.open("xb") as stream:
        stream.write(encoded)
    pending = ROOT / "server" / (args.case + ".pending")
    with pending.open("xb") as stream:
        stream.write(encoded)
    os.replace(pending, ROOT / "server/f5-request.json")
    journal = ROOT / "evidence/server/f5-receipts.jsonl"
    deadline = time.monotonic() + 8
    while time.monotonic() < deadline:
        for line in journal.read_bytes().splitlines() if journal.exists() else ():
            try:
                receipt = json.loads(line)
            except json.JSONDecodeError:
                continue
            if receipt.get("case_id") != args.case or receipt.get("status") == "planned":
                continue
            path = cases / (args.case + ".receipt.json")
            with path.open("x") as stream:
                json.dump(receipt, stream, indent=2)
                stream.write("\n")
            if receipt.get("status") not in ("observed", "written"):
                raise RuntimeError("No retry: " + receipt.get("error", receipt["status"]))
            result = receipt["result"]
            if result["catalog"] != "dark-within" or result["character_key"].lower() != args.character.lower():
                raise RuntimeError("No retry: actual catalog/character differs")
            print(json.dumps({"case": args.case, "status": receipt["status"], "session": result["session_id"],
                              "authority": result.get("committed", result.get("baseline")),
                              "receipt_sha256": hashlib.sha256(path.read_bytes()).hexdigest()}))
            return
        time.sleep(.05)
    raise RuntimeError("No retry: final writer receipt unavailable; preserve native/trace before any cleanup decision")


if __name__ == "__main__":
    main()
