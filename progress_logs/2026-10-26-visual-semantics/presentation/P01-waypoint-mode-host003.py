"""Single read-only mode qualification on the owned warm Restoration scene."""

import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation")
BASE = ROOT / "server/visual-probe-waypoint-mode-003"
HELPER = ROOT / "server/visual-probe-rewards-003/P04-rewards-batch003.py"
PREFIX = "P01-MODE-003"
CLIENT = "d1-visual-semantics-presentation-20261026-client"


def load_helper(session):
    if hashlib.sha256(HELPER.read_bytes()).hexdigest() != "977dc5d1edce74d8115b68a9754ddd3583c72566880a0530075251caf7c17758":
        raise ValueError("existing owned-host helper changed")
    spec = importlib.util.spec_from_file_location("owned_host", HELPER)
    helper = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(helper)
    helper.BASE, helper.PREFIX, helper.SESSION = BASE, PREFIX, session
    helper.JOURNAL = BASE / "host-qualification.jsonl"
    helper.JOURNAL.open("x").close()
    return helper


def main():
    session = sys.argv[1]
    if not session.startswith("activity-"):
        raise ValueError("exact fresh activity session required")
    helper = load_helper(session)
    try:
        context = helper.request("inspect", "inspect", domain="objective", registry=0x1200A031,
                                 family=32, sensor_name="cosmo_m0_5_phase00_delta_s.obj_m0_5_o1._player_objective",
                                 field="")
        if context["session_id"] != session or context["character_key"] != "2000000011f35ec8":
            raise ValueError("wrong activity session/character")
        if context["current"]["Index"] != 56 or context["epoch"] != 0:
            raise ValueError("wrong Current/lifetime")
        with (BASE / "initial-context.json").open("x") as stream:
            json.dump(context, stream, indent=2)
        (BASE / "request.json").rename(BASE / "request.disabled-after-inspect.json")
        subprocess.run(["python3", str(BASE / "P01-mode-admission003.py")], check=True,
                       stdout=(BASE / "native-admission.stdout").open("x"),
                       stderr=(BASE / "native-admission.stderr").open("x"))
        helper.movement_checkpoint()
        helper.pad("press", "select", "--duration", "0.12")
        time.sleep(2)
        helper.screenshot("qualified-view-before")
        before = helper.pose()
        for name in ["P01-read-waypoint-mode003.py", "P05-read-summary-definition002.py", "native-admission.json"]:
            subprocess.run(["docker", "cp", str(BASE / name), CLIENT + ":/tmp/P01-mode003-" + name], check=True)
        command = ["python3", "/tmp/P01-mode003-P01-read-waypoint-mode003.py",
                   "--admission", "/tmp/P01-mode003-native-admission.json",
                   "--definition-helper", "/tmp/P01-mode003-P05-read-summary-definition002.py",
                   "--output", "/run/evidence/client/P01-MODE-003-native001.json"]
        result = json.loads(helper.docker(*command))
        helper.screenshot("qualified-view-after")
        after = helper.pose()
        identity = ["owner", "address", "uuid", "angles"]
        if (any(before[key] != after[key] for key in identity)
                or sum((a - b) ** 2 for a, b in zip(before["position"], after["position"])) > 0.05 ** 2):
            raise ValueError("ordinary player root/view changed during qualification")
        helper.record("qualification_closed", result=result, before=before, after=after,
                      field_publications=0, native_writes=0)
        with (BASE / "qualification-result.json").open("x") as stream:
            json.dump(result, stream, indent=2)
            stream.write("\n")
    except Exception as error:
        helper.record("qualification_failed", error=str(error), field_publications=0, native_writes=0)
        raise
    finally:
        try:
            helper.pad("clear", "--all")
        finally:
            stopped = helper.docker("python3", "/run/tools/rpcs3ctl.py", "stop")
            status = helper.docker("python3", "/run/tools/rpcs3ctl.py", "status")
            helper.record("owned_native_stop", result=stopped, status=status)


if __name__ == "__main__":
    main()
