#!/usr/bin/env python3
"""Small owned-host Rewards batch, adapted from the qualified stats013 loop."""

import copy
import hashlib
import json
import math
from pathlib import Path
import subprocess
import sys
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
BASE = ROOT / "server/visual-probe-equipment-quantity-001"
MEDIA = ROOT / "evidence/cases/eq-results-quantity-001/trial-001/client"
CLIENT = "d1-visual-semantics-equipment-20261026-client"
SERVER_SHA = "01c17adb12864008316c57153293fe361d27581df7ca2aee71444addbe7cc670"
PREFIX = "EQ-RESULTS-QUANTITY-001"
JOURNAL = BASE / "host-batch.jsonl"
QUALIFIED = BASE / "qualified.json"
SESSION = ""


def record(kind, **data):
    row = {"kind": kind, "time_unix": time.time(), **data}
    with JOURNAL.open("a") as stream:
        stream.write(json.dumps(row) + "\n")
    print(json.dumps(row), flush=True)


def docker(*arguments):
    return subprocess.run(["docker", "exec", "-e", "DISPLAY=:99", "-e", "XDG_CONFIG_HOME=/run/client",
                           "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", CLIENT, *arguments],
                          check=True, capture_output=True, text=True).stdout


def pad(*arguments):
    docker("python3", "/run/tools/rpcs3ctl.py", "pad", *arguments)


def pose():
    script = """
import sys,json
sys.path.insert(0,'/run/tools')
from rpcs3ctl import PineClient
from rpcs3_memory import actor_snapshot,discover_actor_address
c=PineClient(28012);s=actor_snapshot(c,discover_actor_address(c))
assert s['uuid']=='PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a' and s['camera']['camera_mode']==4
print(json.dumps({'position':s['position'],'angles':s['angles'],'uuid':s['uuid'],
 'owner':c.read('read32',s['address']-0x90+0xc),'address':s['address']}))
"""
    return json.loads(docker("python3", "-c", script))


def request(suffix, action, baseline="", **extra):
    body = {"case_id": PREFIX + "-" + suffix, "action": action, "scope": "activity", "domain": "rewards",
            "expected_session_id": SESSION, "catalog": "restoration", "registry": 0x4786C0E0, "family": 15,
            "sensor_name": "scoreboard", "baseline_id": baseline, "field": "/Players/0/Rewards/0/Quantity",
            "deadline_unix_milli": int(time.time() * 1000) + 15000, **extra}
    archived = BASE / "requests" / (body["case_id"] + ".json")
    with archived.open("x") as stream:
        json.dump(body, stream)
        stream.write("\n")
    temporary = BASE / "request.json.tmp"
    temporary.write_bytes(archived.read_bytes())
    temporary.replace(BASE / "request.json")
    stop = time.monotonic() + 8
    while time.monotonic() < stop:
        receipts = BASE / "receipts.jsonl"
        rows = [json.loads(line) for line in receipts.read_text().splitlines()] if receipts.exists() else []
        found = [row for row in rows if row.get("case_id") == body["case_id"] and row["status"] != "planned"]
        if found:
            receipt = found[-1]
            if receipt["status"] not in ("written", "observed") or receipt["binary_sha256"] != SERVER_SHA:
                raise RuntimeError("request refused/uncertain; no blind retry: " + json.dumps(receipt))
            record("request_finished", case_id=body["case_id"], status=receipt["status"],
                   started_unix_milli=receipt["started_unix_milli"], finished_unix_milli=receipt["finished_unix_milli"])
            return receipt["result"]
        time.sleep(0.1)
    raise TimeoutError("request outcome uncertain; no retry: " + body["case_id"])


def screenshot(label):
    destination = MEDIA / (PREFIX + "-" + label + ".png")
    assert not destination.exists(), "Preserve original capture"
    started = time.time()
    docker("python3", "/run/tools/rpcs3ctl.py", "screenshot", "/run/evidence/cases/eq-results-quantity-001/trial-001/client/" + destination.name, "--full-screen")
    record("capture", label=label, path=str(destination), sha256=hashlib.sha256(destination.read_bytes()).hexdigest(),
           capture_started_unix=started, capture_finished_unix=time.time(), file_mtime_unix=destination.stat().st_mtime)


def movement_checkpoint():
    before = pose()
    anchor = [47.2226, -738.7314, 10.2712]
    assert math.dist(before["position"], anchor) < 3, "Outside qualified starting floor"
    pad("stick", "left", "--x", "0.65", "--y", "0", "--duration", "0.60")
    time.sleep(0.25)
    moved = pose()
    assert moved["owner"] == before["owner"] and 0.5 <= math.dist(before["position"], moved["position"]) <= 2.5
    assert abs(moved["position"][2] - before["position"][2]) < 0.75
    pad("stick", "left", "--x", "-0.65", "--y", "0", "--duration", "0.60")
    time.sleep(0.6)
    settled = pose()
    assert settled["owner"] == before["owner"] and math.dist(settled["position"], anchor) < 3
    record("observed_walk", before=before, moved=moved, settled=settled,
           displacement_metres=math.dist(before["position"], moved["position"]))


def life_request(suffix, action, **extra):
    return request(suffix, action, PREFIX + "-life-original", domain="lifetime", family=16,
                   sensor_name="lifetime", field="", **extra)


def reentry(label):
    fixture = json.loads(QUALIFIED.read_text())["fixture"]
    life_request(label + "-playing", "restore")
    time.sleep(2)
    screenshot(label + "-Playing")
    life_request(label + "-results", "setup", setup_state=fixture)
    time.sleep(3)
    screenshot(label + "-Results")


def setup():
    assert not QUALIFIED.exists(), "Preserve existing qualified context"
    gate = json.loads((BASE / "native-admission.json").read_text())
    assert gate["expected_session_id"] == SESSION and gate["checks_passed"]
    context = request("world-inspect", "inspect", domain="scoreboard")
    assert context["current"] == gate["current"] and context["epoch"] == gate["epoch"] and context["occurrence"] == gate["occurrence"]
    assert context["character_key"] == "200000000ef35ec8" and context["current"]["Index"] == 56 and context["epoch"] == 0
    movement_checkpoint()
    life_request("life-capture", "capture")
    fixture = {"Phase": 7, "Unknown01": 0, "Unknown02": False, "PhaseIndex": 3, "PhaseHash": 2166136261,
               "MapBubble": -1, "Parameters": [{"Key": 0x6620573F, "Value": {"Boolean": True}}],
               "SpawnOverrideSlice": -1, "SpawnPointName": 2166136261, "Unknown4D8": -1,
               "Source": {"Registry": 2166136261, "Family": -1, "Index": -1}, "Unknown4E4": 2166136261}
    with QUALIFIED.open("x") as stream:
        json.dump({"session": SESSION, "fixture": fixture, "context": context, "native_admission": gate}, stream)
    life_request("results-setup", "setup", setup_state=fixture)
    time.sleep(5)
    request("reward-empty-capture", "capture", PREFIX + "-empty-original")
    request("reward-qualification", "setup", PREFIX + "-empty-original")
    reentry("A")
    time.sleep(3)
    screenshot("A-settled")
    request("reward-owned-capture", "capture", PREFIX + "-owned-baseline")
    record("qualification_pending", requirement="Current original A must visibly show the sole Weapon Parts tile with outer count 2 before measure mode")


def measure():
    qualified = json.loads(QUALIFIED.read_text())
    assert qualified["session"] == SESSION
    visible = json.loads((BASE / "A-visible-quantity.json").read_text())
    original = MEDIA / (PREFIX + "-A-settled.png")
    assert visible["quantity"] == 2 and visible["image_sha256"] == hashlib.sha256(original.read_bytes()).hexdigest()
    assert visible["item_key"] == "60000019d457b32f", "Original A count qualification differs"
    request("B-quantity3", "publish", PREFIX + "-owned-baseline")
    reentry("B")
    time.sleep(3)
    screenshot("B-settled")
    request("A2-restore", "restore", PREFIX + "-owned-baseline")
    reentry("A2")
    time.sleep(3)
    screenshot("A2-settled")
    record("measurement_closed", scope="Original F15/F16, screenshots, clocks and unchanged durable ledger still require review")


def cleanup():
    request("cleanup-empty", "clear", PREFIX + "-owned-baseline")
    life_request("cleanup-playing", "restore")
    record("explicit_fixture_cleanup", scope="HUD vector emptied and original captured Playing lifetime restored; no durable grant")


def main():
    global SESSION
    SESSION, mode = sys.argv[1:]
    assert SESSION.startswith("activity-") and mode in {"setup", "measure", "cleanup"}
    if mode == "setup":
        JOURNAL.open("x").close()
    try:
        {"setup": setup, "measure": measure, "cleanup": cleanup}[mode]()
    except Exception as error:
        record("stage_failed", mode=mode, error=str(error), rule="Preserve evidence; no uncertain-send retry")
        raise
    finally:
        pad("clear", "--all")


if __name__ == "__main__":
    main()
