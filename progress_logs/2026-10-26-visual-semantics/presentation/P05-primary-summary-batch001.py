#!/usr/bin/env python3
"""One labelled Primary Weapon Kills contrast using the existing Results helper."""

import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import sys
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation")
BASE = ROOT / "server/visual-probe-primary-001"
HELPER = ROOT / "server/visual-probe-rewards-003/P04-rewards-batch003.py"
HELPER_SHA = "977dc5d1edce74d8115b68a9754ddd3583c72566880a0530075251caf7c17758"
PREFIX = "P05-PRIMARY-001"
STAT_PREFIX = "P03-STATS-012-slot10-" + PREFIX
STAT_FIELD = "/Players/0/Statistics/10"


def load_helper():
    assert hashlib.sha256(HELPER.read_bytes()).hexdigest() == HELPER_SHA
    spec = importlib.util.spec_from_file_location("qualified_rewards_helper", HELPER)
    helper = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(helper)
    helper.BASE = BASE
    helper.PREFIX = PREFIX
    helper.JOURNAL = BASE / "host-batch.jsonl"
    helper.QUALIFIED = BASE / "qualified.json"
    return helper


def request(helper, suffix, action, baseline="", **extra):
    options = {"domain": "scoreboard", "field": STAT_FIELD, **extra}
    return helper.request(suffix, action, baseline, **options)


def reentry(helper, label):
    fixture = json.loads(helper.QUALIFIED.read_text())["fixture"]
    helper.life_request(label + "-playing", "restore")
    time.sleep(2)
    helper.life_request(label + "-results", "setup", setup_state=fixture)
    time.sleep(3)
    # Fresh Results opens Advancement in this qualified lifetime; L1 selects
    # Mission Summary. The original frame qualifies the current page.
    helper.pad("press", "l1", "--duration", "0.12")
    time.sleep(6)
    helper.record("ordinary_page_selection", label=label,
                  sequence=["Playing", "Results", "L1 Mission Summary"])
    helper.screenshot(label + "-MissionSummary")
    # Return to Advancement before the next re-entry, keeping phasewise page
    # navigation equal after the original Summary frame.
    helper.pad("press", "r1", "--duration", "0.12")
    time.sleep(1)
    helper.record("ordinary_page_return", label=label, sequence=["R1 Advancement"])


def setup(helper):
    assert not helper.QUALIFIED.exists()
    helper.JOURNAL.open("x").close()
    gate = json.loads((BASE / "native-admission.json").read_text())
    assert gate["expected_session_id"] == helper.SESSION and gate["checks_passed"]
    context = request(helper, "world-inspect", "inspect")
    assert context["current"] == gate["current"]
    assert context["epoch"] == gate["epoch"] and context["occurrence"] == gate["occurrence"]
    assert context["character_key"] == "2000000011f35ec8"
    assert context["current"]["Index"] == 56 and context["epoch"] == 0
    helper.movement_checkpoint()
    helper.life_request("life-capture", "capture")
    fixture = {"Phase": 7, "Unknown01": 0, "Unknown02": False, "PhaseIndex": 3,
               "PhaseHash": 2166136261, "MapBubble": -1,
               "Parameters": [{"Key": 0x6620573F, "Value": {"Boolean": True}}],
               "SpawnOverrideSlice": -1, "SpawnPointName": 2166136261,
               "Unknown4D8": -1,
               "Source": {"Registry": 2166136261, "Family": -1, "Index": -1},
               "Unknown4E4": 2166136261}
    with helper.QUALIFIED.open("x") as stream:
        json.dump({"session": helper.SESSION, "fixture": fixture, "context": context,
                   "native_admission": gate}, stream)
    helper.life_request("results-setup", "setup", setup_state=fixture,
                        case_id="P04-REWARDS-003-results-setup")
    original = request(helper, "scoreboard-original", "capture", PREFIX + "-original")
    controls = copy.deepcopy(original["baseline"])
    assert len(controls["Players"]) == 1
    assert controls["Players"][0]["CharacterKey"] == 0x2000000011F35EC8
    vector = [0.0] * 23
    for slot, value in {0: 8, 4: .25, 10: 6, 11: .75, 18: 2, 20: 1, 22: 1}.items():
        vector[slot] = value
    controls["Players"][0]["Statistics"] = vector
    request(helper, "control-setup", "setup", PREFIX + "-original", setup_state=controls)
    reentry(helper, "A")
    request(helper, "control-capture", "capture", PREFIX + "-control")
    helper.record("label_gate_pending", required="Current Mission Summary, Primary Weapon Kills6")


def measure(helper):
    gate = json.loads((BASE / "label-gate.json").read_text())
    assert gate["session"] == helper.SESSION
    assert gate["visible_heading"] == "MISSION SUMMARY"
    assert gate["visible_label"] == "PRIMARY WEAPON KILLS" and gate["visible_value"] == 6
    assert gate["original_sha256"] == hashlib.sha256(Path(gate["original"]).read_bytes()).hexdigest()
    for label, value in [("B", 3), ("A2", 6)]:
        request(helper, label, "publish", PREFIX + "-control", value=value,
                case_id=STAT_PREFIX + "-" + label)
        reentry(helper, label)
    helper.record("measurement_closed", scope="Only slot10; native/full-image review required")


def cleanup(helper):
    request(helper, "cleanup-original", "restore", PREFIX + "-original")
    helper.life_request("cleanup-playing", "restore")
    helper.record("explicit_cleanup", scope="Original captured scoreboard and Playing lifetime restored")


def main():
    session, mode = sys.argv[1:]
    assert session.startswith("activity-") and mode in {"setup", "measure", "cleanup"}
    helper = load_helper()
    helper.SESSION = session
    try:
        {"setup": setup, "measure": measure, "cleanup": cleanup}[mode](helper)
    except Exception as error:
        helper.record("stage_failed", mode=mode, error=str(error), rule="No uncertain-send retry")
        raise
    finally:
        helper.pad("clear", "--all")


if __name__ == "__main__":
    main()
