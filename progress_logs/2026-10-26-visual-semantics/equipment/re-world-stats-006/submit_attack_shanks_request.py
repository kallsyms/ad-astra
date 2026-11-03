"""Submit only the reviewed capture/encounter setup to the owned private ticker."""

import argparse
import hashlib
import json
from pathlib import Path
import re
import time

from prepare_attack_lair_trial_002 import CASE, ROOT, EXTRA


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("capture", "prepare_encounter"))
    parser.add_argument("--session-id", required=True)
    args = parser.parse_args()
    if not re.fullmatch(r"activity-[0-9a-f-]{36}", args.session_id):
        parser.error("exact owned activity-session ID required")
    active = json.loads((CASE / "active-inputs.json").read_text())
    phase = active["phase"]
    out = CASE / ("phase-" + phase)
    phase_request = ROOT / "server/visual-probe/equipment-attack-phase.json"
    if hashlib.sha256(phase_request.read_bytes()).hexdigest() != active["request_sha256"]:
        raise RuntimeError("immutable phase request changed")
    target = out / ("target-request-" + args.action + ".json")
    if target.exists():
        raise RuntimeError("this action already submitted; no publication replay")
    if args.action == "capture":
        if EXTRA.exists():
            raise RuntimeError("prior target request exists")
    else:
        prior = out / "target-request-capture.json"
        if not EXTRA.exists() or EXTRA.read_bytes() != prior.read_bytes():
            raise RuntimeError("capture request changed or is unavailable")
        receipt = json.loads((out / "target-receipt-capture.json").read_text())
        if receipt["status"] != "observed":
            raise RuntimeError("capture is not qualified")
    request = dict(case_id="attack-shanks-" + phase + "-" + args.action,
                   action=args.action, scope="activity", domain="objective",
                   expected_session_id=args.session_id, catalog="devils-lair",
                   registry=0x3C3EC728, family=32, sensor_name="phase02.po_repel_fallen01",
                   baseline_id="attack-shanks-" + phase,
                   deadline_unix_milli=int(time.time() * 1000) + 20000)
    if args.action == "prepare_encounter":
        request["parameters"] = {"fixture": "refinery_shanks_1c"}
    raw = (json.dumps(request, indent=2) + "\n").encode()
    with target.open("xb") as stream:
        stream.write(raw)
    temporary = EXTRA.with_name(EXTRA.name + ".new-attack")
    with temporary.open("xb") as stream:
        stream.write(raw)
    temporary.replace(EXTRA)
    digest = hashlib.sha256(raw).hexdigest()
    journal = CASE.parent / "shanks-publications.jsonl"
    deadline = time.monotonic() + 25
    while time.monotonic() < deadline:
        if journal.exists():
            records = [json.loads(line) for line in journal.read_text().splitlines()]
            matches = [row for row in records if row.get("case_id") == request["case_id"]
                       and row.get("request_sha256") == digest
                       and row.get("status") not in ("planned",)]
            if matches:
                receipt = matches[-1]
                with (out / ("target-receipt-" + args.action + ".json")).open("x") as stream:
                    stream.write(json.dumps(receipt, indent=2) + "\n")
                expected = "observed" if args.action == "capture" else "written"
                if receipt["status"] != expected:
                    raise RuntimeError("target preparation refused: " + receipt.get("error", "unknown"))
                if args.action == "prepare_encounter" and not receipt["result"]["game_snapshot_unchanged"]:
                    raise RuntimeError("preparation changed the game snapshot")
                print(json.dumps(dict(status=receipt["status"], case_id=request["case_id"],
                                      receipt=str(out / ("target-receipt-" + args.action + ".json"))), indent=2))
                return
        time.sleep(0.1)
    raise RuntimeError("no qualified preparation receipt before deadline; no replay")


if __name__ == "__main__":
    main()
