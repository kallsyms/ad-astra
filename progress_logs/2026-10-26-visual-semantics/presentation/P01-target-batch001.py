#!/usr/bin/env python3
"""One Target contrast using the qualified owned-host request/input helpers."""
import hashlib
import importlib.util
import json
from pathlib import Path
import sys
import time

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation")
BASE = ROOT / "server/visual-probe-target-001"
HELPER = ROOT / "server/visual-probe-rewards-003/P04-rewards-batch003.py"
HELPER_SHA = "977dc5d1edce74d8115b68a9754ddd3583c72566880a0530075251caf7c17758"
PREFIX = "P01-TARGET-001"
FIELD = "/Waypoints/0/Target"
TARGET_A = {"Registry": 0x1200A031, "Family": 44, "Index": 42}
TARGET_NULL = {"Registry": 0x811C9DC5, "Family": -1, "Index": -1}
BASELINE = PREFIX + "-original"
QUALIFIED = BASE / "qualified.json"


def load_helper(session):
    assert hashlib.sha256(HELPER.read_bytes()).hexdigest() == HELPER_SHA
    spec = importlib.util.spec_from_file_location("qualified_rewards_helper", HELPER)
    helper = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(helper)
    helper.BASE = BASE
    helper.PREFIX = PREFIX
    helper.JOURNAL = BASE / "host-batch.jsonl"
    helper.SESSION = session
    return helper


def request(helper, suffix, action, baseline="", **extra):
    return helper.request(suffix, action, baseline, domain="objective", registry=0x1200A031,
                          family=32, sensor_name="cosmo_m0_5_phase00_delta_s.obj_m0_5_o1._player_objective",
                          field=FIELD, **extra)


def same_view(before, after):
    assert before["owner"] == after["owner"] and before["address"] == after["address"]
    assert before["uuid"] == after["uuid"] and before["angles"] == after["angles"]
    assert sum((a-b)**2 for a, b in zip(before["position"], after["position"])) < 0.05**2


def setup(helper):
    assert not QUALIFIED.exists()
    helper.JOURNAL.open("x").close()
    context = request(helper, "inspect", "inspect")
    assert context["session_id"] == helper.SESSION and context["catalog"] == "restoration"
    assert context["character_key"] == "2000000011f35ec8"
    assert context["current"]["Index"] == 56 and context["epoch"] == 0
    helper.movement_checkpoint()
    captured = request(helper, "capture", "capture", BASELINE)
    state = captured["baseline"]
    first = state["Waypoints"][0]
    assert state["Phase"] == 3 and first["Kind"] == 9
    assert first["Target"] == TARGET_A and first["MapBubble"] == 7
    assert first["Source"] == TARGET_NULL
    assert all(point["Kind"] == 0 for point in state["Waypoints"][1:])
    with QUALIFIED.open("x") as stream:
        json.dump({"session": helper.SESSION, "captured": captured}, stream)
    helper.pad("press", "select", "--duration", "0.12")
    time.sleep(2)
    helper.screenshot("A-original")
    pose = helper.pose()
    with (BASE / "fixed-pose.json").open("x") as stream:
        json.dump(pose, stream)
    helper.record("positive_pixel_gate_pending", required="Actual opening white diamond in held NavMode view",
                  baseline=BASELINE, pose=pose)


def measure(helper):
    qualified = json.loads(QUALIFIED.read_text())
    assert qualified["session"] == helper.SESSION
    before = json.loads((BASE / "fixed-pose.json").read_text())
    same_view(before, helper.pose())
    published = False
    restore_attempted = False
    try:
        B = request(helper, "B-native-null", "publish", BASELINE, value=TARGET_NULL)
        published = True
        assert B["committed"]["Waypoints"][0]["Target"] == TARGET_NULL
        time.sleep(2)
        helper.screenshot("B-native-null")
        restore_attempted = True
        A2 = request(helper, "A2-captured-restore", "restore", BASELINE)
        assert A2["committed"]["Waypoints"][0]["Target"] == TARGET_A
        time.sleep(3)
        helper.screenshot("A2-captured-restore")
        after = helper.pose()
        same_view(before, after)
        helper.record("measurement_closed", before=before, after=after,
                      scope="Target only; original S05 and pixels require independent review")
    finally:
        if published and not restore_attempted:
            request(helper, "safety-captured-restore", "restore", BASELINE)
        helper.pad("clear", "--all")


def main():
    session, mode = sys.argv[1:]
    assert session.startswith("activity-") and mode in {"setup", "measure"}
    helper = load_helper(session)
    try:
        {"setup": setup, "measure": measure}[mode](helper)
    except Exception as error:
        helper.record("stage_failed", mode=mode, error=str(error), rule="No blind retry of refused/uncertain publication")
        raise


if __name__ == "__main__":
    main()
