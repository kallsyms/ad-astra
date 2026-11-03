#!/usr/bin/env python3
"""Send one fixed008 request through the existing private file ticker."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import time

ROOT = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/personal-respawn-key-008")
REQUEST = Path("/home/nickgregory/d1-visual-semantics-20261026/environment/server/environment-probe-request.json")
PREFIX = "ENV-NORMAL-RESPAWN008"
BINARY = "3a1a1170ad1eb71df70f9c67c42ea1f491e4b9d969007bbb398802837fd948b1"


def build(label, inspection=None, now=None):
    now = time.time() if now is None else now
    request = {"case_id": PREFIX + "-" + label, "scope": "activity", "catalog": "restoration",
               "deadline_unix_milli": int((now + 12) * 1000)}
    if label == "inspect":
        request.update(action="inspect", domain="lifetime")
        return request
    if not inspection or inspection.get("character_key") != "200000000ef35ec8" or \
            inspection.get("catalog") != "restoration" or inspection.get("current", {}).get("Index") != 56:
        raise RuntimeError("fresh inspected primary/session/character/current required")
    request.update(domain="personal_respawn", expected_session_id=inspection["session_id"], baseline_id=PREFIX)
    if not request["expected_session_id"]:
        raise RuntimeError("empty inspected session")
    if label == "capture":
        request["action"] = "capture"
        return request
    request["field"] = "/Variables/1f8692de/Real"
    if label == "setup3":
        request.update(action="setup", value=3)
    elif label in ("A1-control3", "A2-3"):
        request.update(action="publish", value=3)
    elif label == "B7":
        request.update(action="publish", value=7)
    elif label == "cleanup-original":
        request["action"] = "restore"
    else:
        raise RuntimeError("unknown private008 request")
    return request


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("label", choices=("inspect", "capture", "setup3", "A1-control3", "B7", "A2-3", "cleanup-original"))
    args = parser.parse_args()
    archive = ROOT / "server/requests" / (args.label + ".json")
    receipt_path = archive.with_suffix(".receipt.json")
    if archive.exists() or receipt_path.exists():
        raise RuntimeError("request/receipt ID already exists; no retry")
    inspection = None
    if args.label != "inspect":
        original = json.loads((ROOT / "server/requests/inspect.receipt.json").read_text())
        if original["status"] != "observed" or original["binary_sha256"] != BINARY:
            raise RuntimeError("inspection does not belong to this private binary")
        inspection = original["result"]
    prefix = json.loads((ROOT / "setup/probe-journal-prefix.json").read_text())
    journal = Path(prefix["path"])
    before = journal.read_bytes() if journal.exists() else b""
    if hashlib.sha256(before[:prefix["start_offset"]]).hexdigest() != prefix["sha256"]:
        raise RuntimeError("frozen journal prefix changed")
    if REQUEST.exists():
        active = REQUEST.read_bytes()
        if not any(path.read_bytes() == active for path in (ROOT / "server/requests").glob("*.json")
                   if not path.name.endswith(".receipt.json")):
            raise RuntimeError("active request is foreign to this batch")
    request = build(args.label, inspection)
    blob = (json.dumps(request, indent=2) + "\n").encode()
    digest = hashlib.sha256(blob).hexdigest()
    with archive.open("xb") as output:
        output.write(blob)
    temporary = REQUEST.with_name(REQUEST.name + ".pending-" + args.label)
    with temporary.open("xb") as output:
        output.write(blob)
        output.flush()
        os.fsync(output.fileno())
    os.replace(temporary, REQUEST)
    deadline = time.monotonic() + 15
    while time.monotonic() < deadline:
        suffix = journal.read_bytes()[prefix["start_offset"]:] if journal.exists() else b""
        for line in suffix.splitlines():
            try:
                record = json.loads(line)
            except json.JSONDecodeError:
                continue
            if record.get("case_id") != request["case_id"] or record.get("status") == "planned":
                continue
            if record.get("request_sha256") != digest or record.get("binary_sha256") != BINARY:
                raise RuntimeError("receipt does not own exact request/binary")
            with receipt_path.open("x") as output:
                json.dump(record, output, indent=2)
                output.write("\n")
            expected = "observed" if args.label in ("inspect", "capture") else "written"
            if record["status"] != expected:
                raise RuntimeError("request refused or publication uncertain; see immutable receipt")
            if expected == "written" and record["result"].get("whole_write_committed") is not True:
                raise RuntimeError("missing acknowledged full write")
            print(json.dumps({"case_id": request["case_id"], "status": record["status"],
                              "result": record["result"], "receipt": str(receipt_path)}), flush=True)
            return
        time.sleep(0.1)
    raise RuntimeError("receipt deadline; publication may be uncertain, no retry")


if __name__ == "__main__":
    main()
