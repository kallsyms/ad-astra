"""One approved MapBubble contrast using the existing typed F32 projector."""

import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation")
BASE = ROOT / "server/visual-probe-waypoint-map-004"
HELPER = ROOT / "server/visual-probe-rewards-003/P04-rewards-batch003.py"
PREFIX = "P01-MAP-004"
FIELD = "/Waypoints/0/MapBubble"
BASELINE = PREFIX + "-original"
QUALIFIED = BASE / "qualified.json"
CLIENT = "d1-visual-semantics-presentation-20261026-client"
TARGET = {"Registry": 0x1200A031, "Family": 44, "Index": 42}
NULL = {"Registry": 0x811C9DC5, "Family": -1, "Index": -1}


def load_helper(session):
    assert hashlib.sha256(HELPER.read_bytes()).hexdigest() == "977dc5d1edce74d8115b68a9754ddd3583c72566880a0530075251caf7c17758"
    spec = importlib.util.spec_from_file_location("qualified_host", HELPER)
    helper = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(helper)
    helper.BASE, helper.PREFIX, helper.SESSION = BASE, PREFIX, session
    helper.JOURNAL = BASE / "host-batch.jsonl"
    return helper


def request(helper, suffix, action, baseline="", **extra):
    return helper.request(suffix, action, baseline, domain="objective", registry=0x1200A031,
                          family=32, sensor_name="cosmo_m0_5_phase00_delta_s.obj_m0_5_o1._player_objective",
                          field=FIELD, **extra)


def same_view(before, after):
    assert all(before[key] == after[key] for key in ["owner", "address", "uuid", "angles"])
    assert sum((a - b) ** 2 for a, b in zip(before["position"], after["position"])) < 0.05 ** 2


def prepare_native_admission(helper, context):
    with (BASE / "initial-context.json").open("x") as stream:
        json.dump(context, stream, indent=2)
    subprocess.run(["python3", str(BASE / "P01-map-admission004.py")], check=True,
                   stdout=(BASE / "native-admission.stdout").open("x"),
                   stderr=(BASE / "native-admission.stderr").open("x"))
    for name in ["P01-read-waypoint-map004.py", "P05-read-summary-definition002.py", "native-admission.json"]:
        subprocess.run(["docker", "cp", str(BASE / name), CLIENT + ":/tmp/P01-map004-" + name], check=True)


def native_snapshot(helper, label, expected_map):
    path = "/run/evidence/client/" + PREFIX + "-" + label + "-native.json"
    started = time.time()
    result = json.loads(helper.docker(
        "python3", "/tmp/P01-map004-P01-read-waypoint-map004.py",
        "--admission", "/tmp/P01-map004-native-admission.json",
        "--definition-helper", "/tmp/P01-map004-P05-read-summary-definition002.py",
        "--expected-map", str(expected_map), "--output", path))
    helper.record("native_snapshot", label=label, expected_map=expected_map, path=path,
                  started_unix=started, finished_unix=time.time(), result=result)
    return result


def setup(helper):
    assert not QUALIFIED.exists()
    helper.JOURNAL.open("x").close()
    context = request(helper, "inspect", "inspect")
    assert context["session_id"] == helper.SESSION and context["catalog"] == "restoration"
    assert context["character_key"] == "2000000011f35ec8"
    assert context["current"]["Index"] == 56 and context["epoch"] == 0
    prepare_native_admission(helper, context)
    helper.movement_checkpoint()
    captured = request(helper, "capture", "capture", BASELINE)
    state = captured["baseline"]
    first = state["Waypoints"][0]
    assert state["Phase"] == 3 and first["Kind"] == 9 and first["MapBubble"] == 7
    assert first["Target"] == TARGET and first["Source"] == NULL
    assert all(point["Kind"] == 0 for point in state["Waypoints"][1:])
    helper.pad("press", "select", "--duration", "0.12")
    time.sleep(2)
    helper.screenshot("A-original")
    native = native_snapshot(helper, "A-original", 7)
    current = native["after"]
    assert current["effective_mode_raw"] == 0 and current["map_or_source_match"] == 1
    assert current["candidate_flag"] == 1 and current["kind9_candidate_flag"] == 1
    assert len(current["registrations"]) == len(current["candidates"]) == len(current["ui_records"]) == 1
    assert current["this_registration_selected"]
    pose = helper.pose()
    with QUALIFIED.open("x") as stream:
        json.dump({"session": helper.SESSION, "captured": captured, "native_A": native, "pose": pose}, stream)
    helper.record("positive_pixel_gate_pending", required="Actual white diamond in the qualified held NavMode view",
                  baseline=BASELINE, pose=pose)


def measure(helper):
    qualified = json.loads(QUALIFIED.read_text())
    assert qualified["session"] == helper.SESSION
    before = qualified["pose"]
    same_view(before, helper.pose())
    published = False
    restore_attempted = False
    try:
        result = request(helper, "B-map13", "publish", BASELINE, value=13)
        published = True
        assert result["committed"]["Waypoints"][0]["MapBubble"] == 13
        time.sleep(2)
        native_snapshot(helper, "B-map13", 13)
        helper.screenshot("B-map13")
        restore_attempted = True
        restored = request(helper, "A2-captured-map7", "restore", BASELINE)
        assert restored["committed"]["Waypoints"][0]["MapBubble"] == 7
        assert restored["committed"]["Waypoints"][0]["Target"] == TARGET
        time.sleep(3)
        native_snapshot(helper, "A2-captured-map7", 7)
        helper.screenshot("A2-captured-map7")
        after = helper.pose()
        same_view(before, after)
        helper.record("measurement_closed", before=before, after=after,
                      scope="MapBubble only; exact native/wire/UI review is independent")
    finally:
        try:
            if published and not restore_attempted:
                request(helper, "safety-captured-map7", "restore", BASELINE)
        finally:
            helper.pad("clear", "--all")


def main():
    session, mode = sys.argv[1:]
    assert session.startswith("activity-") and mode in {"setup", "measure"}
    helper = load_helper(session)
    failed = False
    try:
        {"setup": setup, "measure": measure}[mode](helper)
    except Exception as error:
        failed = True
        helper.record("stage_failed", mode=mode, error=str(error), rule="No blind retry after refused/uncertain write")
        raise
    finally:
        if mode == "measure" or failed:
            stopped = helper.docker("python3", "/run/tools/rpcs3ctl.py", "stop")
            status = helper.docker("python3", "/run/tools/rpcs3ctl.py", "status")
            helper.record("owned_native_stop", result=stopped, status=status)


if __name__ == "__main__":
    main()
