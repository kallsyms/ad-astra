#!/usr/bin/env python3
"""One private MapBubble contrast; every failed operation stops the sequence."""

import argparse
import copy
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/infrastructure/lifetime-map001/runtime001/evidence")
CLIENT = "d1-visual-semantics-infrastructure-map001-client"
LIFETIME = "4786c0e0:16:3"
WIPE = "4786c0e0:34:1"


def compact(value):
    # Input is actual Go JSON, whose struct-field order is retained by json.load.
    return json.dumps(value, separators=(",", ":"), ensure_ascii=False).encode()


def sha(value):
    return hashlib.sha256(compact(value)).hexdigest()


def request(item):
    case = item["case_id"]
    if not re.fullmatch(r"[A-Za-z0-9_-]{1,100}", case):
        raise RuntimeError("unsafe case ID")
    item = copy.deepcopy(item)
    item["deadline_unix_milli"] = int(time.time() * 1000) + 10000
    archive = ROOT / "probe/requests" / (case + ".json")
    with archive.open("x") as stream:
        json.dump(item, stream, indent=2)
        stream.write("\n")
        stream.flush()
        os.fsync(stream.fileno())
    temporary = ROOT / "probe/request.new"
    temporary.write_bytes(archive.read_bytes())
    temporary.replace(ROOT / "probe/request.json")
    while time.time() * 1000 < item["deadline_unix_milli"] + 3000:
        rows = []
        for line in (ROOT / "probe/receipts.jsonl").read_text().splitlines():
            try:
                row = json.loads(line)
            except json.JSONDecodeError:
                continue
            if row.get("case_id") == case and row.get("status") != "planned":
                rows.append(row)
        if rows:
            row = rows[-1]
            (ROOT / "case001" / (case + ".json")).write_text(json.dumps(row, indent=2) + "\n")
            if row.get("status") not in ("observed", "written"):
                raise RuntimeError("terminal refusal/uncertainty: " + case)
            return row["result"]
        time.sleep(0.1)
    raise RuntimeError("no terminal receipt; preserve state and do not retry " + case)


def validate_write(result, before, desired, wipe, session):
    expected = copy.deepcopy(before)
    expected["MapBubble"] = desired
    if (result.get("session_id") != session or
            result.get("current", {}).get("Index") != 152 or
            result.get("before") != before or result.get("requested") != expected or
            result.get("committed") != expected or
            result.get("held_wipe") != wipe or result.get("held_wipe_after") != wipe or
            result.get("whole_write_confirmed") is not True or
            result.get("uncertain_result") or result.get("do_not_retry")):
        raise RuntimeError("actual writer receipt differs; no further operation")
    return expected


def observe(args, phase, expected_map, frames=4):
    output = ROOT / "case001/native"
    output.mkdir(exist_ok=True)
    command = ["docker", "exec", "-e", "DISPLAY=:99", "-e", "XDG_CONFIG_HOME=/run/client",
               "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log",
               CLIENT, "python3", "/run/evidence/tools/lifetime-map-observer001.py",
               "--pid", str(args.pid), "--guardian", str(args.guardian),
               "--start-ticks", str(args.start_ticks), "--phase", phase,
               "--expected-map", str(expected_map), "--frames", str(frames),
               "--output-root", "/run/evidence/case001/native"]
    with (ROOT / "case001" / (phase + ".log")).open("x") as stream:
        completed = subprocess.run(command, stdout=stream, stderr=subprocess.STDOUT, timeout=25)
    if completed.returncode:
        raise RuntimeError("native/image phase refused: " + phase)
    return json.loads((output / phase / "samples.json").read_text())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("qualify", "measure"))
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=int, required=True)
    parser.add_argument("--session", required=True)
    parser.add_argument("--positive-a-confirmed", action="store_true")
    args = parser.parse_args()
    common = {"scope": "activity", "domain": "lifetime_map", "expected_session_id": args.session,
              "catalog": "devils-lair", "registry": 0x4786C0E0, "family": 16,
              "sensor_name": "lifetime", "baseline_id": "MAP001-BASELINE"}
    prefix = "MAP001-QUALIFY003" if args.mode == "qualify" else "MAP001-MEASURE"
    initial = request(dict(common, action="inspect", case_id=prefix + "-INSPECT"))
    life, wipe = initial["states"][LIFETIME], initial["states"][WIPE]
    if (initial["session_id"] != args.session or initial["current"]["Index"] != 152 or
            initial["current"]["Ordinal"] != 152 or initial["current"]["Hash"] != 0x3B7EF6F6 or
            life["Phase"] != 3 or life["MapBubble"] != 19 or wipe["RespawnRestricted"] is not True):
        raise RuntimeError("fresh source baseline is not the qualified restricted Lair152")
    if args.mode == "qualify":
        images = observe(args, "qualified-A19-003", 19)
        (ROOT / "case001/qualified-baseline.json").write_text(json.dumps({
            "source": initial, "native_images": images, "process": vars(args),
            "limit": "Requires supervisor review of original positive living restriction cue before measure."
        }, indent=2) + "\n")
        print("Fresh source/native baseline saved; review original positive living cue before measure.")
        return
    if not args.positive_a_confirmed:
        raise RuntimeError("explicit supervisor review of positive A required")
    qualified = json.loads((ROOT / "case001/qualified-baseline.json").read_text())
    prior = qualified["source"]
    for field in ("session_id", "current", "epoch", "generation", "occurrence"):
        if prior[field] != initial[field]:
            raise RuntimeError("qualified admission changed: " + field)
    if prior["states"][LIFETIME] != life or prior["states"][WIPE] != wipe:
        raise RuntimeError("qualified F16/F34 changed")
    observe(args, "pre-capture-A19", 19, frames=2)
    parameters = {"expected_map": 19, "desired_map": 19,
                  "expected_lifetime_sha256": sha(life), "expected_wipe_sha256": sha(wipe),
                  "hold_milliseconds": 60000}
    captured = request(dict(common, action="capture_map", case_id="MAP001-CAPTURE", parameters=parameters))
    if captured.get("baseline") != life or captured.get("held_wipe") != wipe:
        raise RuntimeError("capture differs; no publication")
    parameters["hold_milliseconds"] = 0
    records = []
    for phase, action, target in (("A19", "publish_map", 19), ("B21", "publish_map", 21),
                                  ("A2-19", "restore_map", 19)):
        parameters.update(expected_map=life["MapBubble"], desired_map=target,
                          expected_lifetime_sha256=sha(life))
        result = request(dict(common, action=action, case_id="MAP001-" + phase, parameters=parameters))
        life = validate_write(result, life, target, wipe, args.session)
        images = observe(args, phase, target)
        records.append({"phase": phase, "result": result, "native_images": images})
    parameters.update(expected_map=19, desired_map=19, expected_lifetime_sha256=sha(life))
    released = request(dict(common, action="release_map", case_id="MAP001-RELEASE", parameters=parameters))
    if released.get("released") is not True or released.get("restored_lifetime") != prior["states"][LIFETIME]:
        raise RuntimeError("release differs; preserve original state")
    observe(args, "ordinary-after-release19", 19, frames=2)
    (ROOT / "case001/measured-result.json").write_text(json.dumps({
        "status": "originals_ready_for_independent_review", "records": records,
        "captured": captured, "released": released,
        "limit": "Living restriction applicability only. No death, travel, mission earning or other lifetime-field claim."
    }, indent=2) + "\n")
    print("A19/B21/A2-19 and release complete; original wire/native/images require independent review.")


if __name__ == "__main__":
    main()
