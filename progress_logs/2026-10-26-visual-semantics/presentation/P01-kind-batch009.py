#!/usr/bin/env python3
"""One Kind9/3/9 contrast over the existing Target001 host helpers."""

import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation")
BASE = ROOT / "server/visual-probe-waypoint-kind-009"
TARGET_BATCH = ROOT / "server/visual-probe-target-001/P01-target-batch001.py"
TARGET_BATCH_SHA = "3e118494f5f34afce3d78070e5d528a09c3f910adef78c3d8b467cb37475c8b4"
PREFIX = "P01-KIND-009"
FIELD = "/Waypoints/0/Kind"
BASELINE = PREFIX + "-original"
QUALIFIED = BASE / "qualified.json"

assert hashlib.sha256(TARGET_BATCH.read_bytes()).hexdigest() == TARGET_BATCH_SHA
spec = importlib.util.spec_from_file_location("qualified_target_host", TARGET_BATCH)
target = importlib.util.module_from_spec(spec)
spec.loader.exec_module(target)


def load_helper(session):
    target.BASE = BASE
    target.PREFIX = PREFIX
    target.FIELD = FIELD
    target.BASELINE = BASELINE
    target.QUALIFIED = QUALIFIED
    return target.load_helper(session)


def native(helper, label, kind):
    output = f"/tmp/{PREFIX}-{label}-native.json"
    command = ["docker", "exec", "-e", "XDG_CONFIG_HOME=/run/client", "-e",
               "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", helper.CLIENT,
               "python3", "/tmp/P01-read-waypoint-kind009.py", "--admission",
               "/tmp/P01-kind009-admission.json", "--definition-helper",
               "/tmp/P05-kind009-definition-helper.py", "--expected-kind", str(kind),
               "--output", output]
    started = time.time()
    result = subprocess.run(command, capture_output=True, text=True, timeout=30)
    helper.record("native_reader_return", label=label, expected_kind=kind,
                  started_unix=started, finished_unix=time.time(), returncode=result.returncode,
                  stdout_tail=result.stdout[-2000:], stderr_tail=result.stderr[-4000:])
    if result.returncode:
        raise RuntimeError(f"Kind reader {label} refused: {result.stderr[-2000:]}")
    destination = BASE / (PREFIX + "-" + label + "-native.json")
    assert not destination.exists()
    subprocess.run(["docker", "cp", helper.CLIENT + ":" + output, str(destination)], check=True,
                   capture_output=True, text=True, timeout=10)
    data = json.loads(destination.read_text())
    assert data["before"]["waypoint_kind"] == data["after"]["waypoint_kind"] == kind
    helper.record("native_reader_original", label=label, path=str(destination),
                  sha256=hashlib.sha256(destination.read_bytes()).hexdigest())
    return data


def setup(helper):
    target.setup(helper)
    native(helper, "A-kind9", 9)


def measure(helper):
    qualified = json.loads(QUALIFIED.read_text())
    assert qualified["session"] == helper.SESSION
    before = json.loads((BASE / "fixed-pose.json").read_text())
    target.same_view(before, helper.pose())
    published = False
    restore_attempted = False
    try:
        treatment = target.request(helper, "B-kind3", "publish", BASELINE, value=3)
        published = True
        assert treatment["committed"]["Waypoints"][0]["Kind"] == 3
        time.sleep(2)
        native(helper, "B-kind3", 3)
        helper.screenshot("B-kind3")
        restore_attempted = True
        restored = target.request(helper, "A2-captured-kind9", "restore", BASELINE)
        assert restored["committed"]["Waypoints"][0]["Kind"] == 9
        time.sleep(3)
        native(helper, "A2-kind9", 9)
        helper.screenshot("A2-captured-kind9")
        after = helper.pose()
        target.same_view(before, after)
        helper.record("measurement_closed", before=before, after=after,
                      scope="Kind9/3/9 only; original S05 and pixels require independent review")
    finally:
        if published and not restore_attempted:
            target.request(helper, "safety-captured-restore", "restore", BASELINE)
        helper.pad("clear", "--all")


def main():
    session, mode = sys.argv[1:]
    assert session.startswith("activity-") and mode in {"setup", "measure"}
    helper = load_helper(session)
    try:
        {"setup": setup, "measure": measure}[mode](helper)
    except Exception as error:
        helper.record("stage_failed", mode=mode, error=str(error),
                      rule="No blind retry of refused/uncertain publication")
        raise


if __name__ == "__main__":
    main()
