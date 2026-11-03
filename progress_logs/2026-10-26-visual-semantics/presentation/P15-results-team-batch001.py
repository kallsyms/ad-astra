#!/usr/bin/env python3
"""Finite Team Results contrasts using the retained typed Results request helper."""

import argparse
import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import subprocess
import time


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/results-team001")
EVIDENCE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/results-team001/runtime001")
BASE = EVIDENCE / "probe"
PREFIX = "P15-RESULTS-TEAM001"
CLIENT = "d1-presentation-results-team001-client"
ENV = {"DISPLAY": ":99", "XDG_CONFIG_HOME": "/run/client",
       "RPCS3_RUNTIME_LOG": "/run/client/rpcs3/RPCS3.log",
       "QT_QPA_PLATFORM_PLUGIN_PATH": "/usr/plugins/platforms", "PYTHONPATH": "/run/tools:/run/local-tools"}


def docker(*arguments):
    command = ["docker", "exec"]
    for key, value in ENV.items():
        command.extend(["-e", key + "=" + value])
    return subprocess.run([*command, CLIENT, *arguments], check=True, capture_output=True, text=True).stdout


def load_helper():
    path = ROOT / "P04-rewards-batch003.py"
    assert hashlib.sha256(path.read_bytes()).hexdigest() == "977dc5d1edce74d8115b68a9754ddd3583c72566880a0530075251caf7c17758"
    spec = importlib.util.spec_from_file_location("retained_results_helper", path)
    helper = importlib.util.module_from_spec(spec); spec.loader.exec_module(helper)
    helper.BASE, helper.MEDIA, helper.CLIENT = BASE, EVIDENCE / "client", CLIENT
    helper.PREFIX, helper.JOURNAL, helper.QUALIFIED = PREFIX, BASE / "host-batch.jsonl", BASE / "qualified.json"
    helper.SERVER_SHA = "01c751d96d90d5bd254f7b0d4b3eb574f87dd7c0735b60e6d93a9803092230c4"
    helper.docker = docker
    helper.SESSION = json.loads((BASE / "initial-context.json").read_text())["session_id"] if (BASE / "initial-context.json").exists() else ""
    def pad(*arguments):
        before = time.time()
        result = docker("python3", "/run/tools/rpcs3ctl.py", "pad", *arguments)
        row = {"started_unix": before, "finished_unix": time.time(), "arguments": arguments, "result": result}
        with (EVIDENCE / "control/controller-actions001.jsonl").open("a") as stream:
            stream.write(json.dumps(row) + "\n")
    helper.pad = pad
    return helper


def board_request(helper, suffix, action, baseline="", **extra):
    return helper.request(suffix, action, baseline, **{"domain": "scoreboard", "field": "", **extra})


def native(helper, label, phase, expected=None, predecessors=()):
    binding = json.loads((BASE / "subject001.json").read_text())
    stop = time.monotonic() + 5
    serial = 0
    while True:
        serial += 1
        name = f"{label}-{serial:02d}.json"
        arguments = ["python3", "/run/local-tools/P15-read-results-team001.py", "--pid", str(binding["pid"]),
                     "--start-ticks", str(binding["start_ticks"]), "--guardian", str(binding["guardian"]),
                     "--character", "2000000021f35ec8", "--phase", str(phase),
                     "--output", "/run/evidence/native/" + name]
        try:
            docker(*arguments)
        except subprocess.CalledProcessError as error:
            (EVIDENCE / "native" / (name + ".failure.txt")).write_text(error.stderr)
            if "native lifetime phase differs from this leg" not in error.stderr:
                raise
            helper.record("native_phase_pending", label=label, attempt=serial, error=error.stderr[-600:])
        else:
            row = json.loads((EVIDENCE / "native" / name).read_text())
            if expected is None or row["teams"] == expected:
                helper.record("native_qualified", label=label, path="native/" + name, phase=phase,
                              teams=row["teams"], native_ticks=row["native_ticks_after"])
                return row
            if row["teams"] not in predecessors:
                raise RuntimeError("unexpected native value; refuse further publication: " + json.dumps(row["teams"]))
            helper.record("native_acknowledged_apply_pending", label=label, path="native/" + name, teams=row["teams"])
        if time.monotonic() >= stop:
            raise TimeoutError("native application remained pending; no write retry")
        time.sleep(.2)


def reentry(helper, label, teams, page_l1):
    fixture = json.loads(helper.QUALIFIED.read_text())["fixture"]
    helper.life_request(label + "-playing", "restore")
    native(helper, label + "-playing", 3, teams)
    time.sleep(1)
    helper.life_request(label + "-results", "setup", setup_state=fixture)
    native(helper, label + "-results", 7, teams)
    time.sleep(3)
    if page_l1:
        helper.pad("press", "l1", "--duration", "0.12")
        time.sleep(2)
    native(helper, label + "-visible", 7, teams)
    helper.screenshot(label)


def bootstrap(helper):
    helper.JOURNAL.open("x").close()
    context = board_request(helper, "bootstrap-inspect", "inspect")
    assert context["catalog"] == "restoration" and context["character_key"] == "2000000021f35ec8"
    assert context["current"]["Index"] == 56 and context["epoch"] == 0
    with (BASE / "initial-context.json").open("x") as stream:
        stream.write(json.dumps(context, indent=2) + "\n")
    helper.SESSION = context["session_id"]
    subprocess.run(["python3", str(ROOT / "P15-read-admission001.py")], check=True)
    native(helper, "original-playing", 3)
    helper.screenshot("original-Playing")
    helper.record("bootstrap_qualified", session_id=helper.SESSION)


def setup(helper, page_l1):
    assert json.loads((BASE / "admission001.json").read_text())["checks_passed"]
    before = native(helper, "pre-setup-playing", 3)
    assert before["teams"] == [{"Team": 0, "Statistics": []}]
    original = board_request(helper, "board-original-capture", "capture", PREFIX + "-board-original")["baseline"]
    helper.life_request("life-capture", "capture")
    state = copy.deepcopy(original)
    assert len(state["Players"]) == 1 and state["Players"][0]["CharacterKey"] == 0x2000000021F35EC8
    state["Teams"] = [{"Team": 0, "Statistics": [1200, 20, 10]}]
    fixture = {"Phase": 7, "Unknown01": 0, "Unknown02": False, "PhaseIndex": 3, "PhaseHash": 2166136261,
               "MapBubble": -1, "Parameters": [{"Key": 0x6620573F, "Value": {"Boolean": True}}],
               "SpawnOverrideSlice": -1, "SpawnPointName": 2166136261, "Unknown4D8": -1,
               "Source": {"Registry": 2166136261, "Family": -1, "Index": -1}, "Unknown4E4": 2166136261}
    with helper.QUALIFIED.open("x") as stream:
        stream.write(json.dumps({"fixture": fixture, "session": helper.SESSION, "original_board": original,
                                 "setup_board": state, "page_l1": page_l1}, indent=2) + "\n")
    board_request(helper, "team-fixture-setup", "setup", PREFIX + "-board-original", setup_state=state)
    native(helper, "A-setup-playing", 3, state["Teams"], (before["teams"],))
    helper.life_request("results-setup", "setup", setup_state=fixture)
    native(helper, "A-first-results", 7, state["Teams"])
    time.sleep(4)
    helper.screenshot("A-initial-Results")
    if page_l1:
        helper.pad("press", "l1", "--duration", "0.12"); time.sleep(2)
    native(helper, "A-visible", 7, state["Teams"])
    helper.screenshot("A-Score1200-Team0")
    board_request(helper, "A-stat-capture", "capture", PREFIX + "-stat-A")
    helper.record("A_ready", requirement="Actual original Team/Score sensitivity must be viewed before measure; packets alone do not qualify.")


def statistics(helper, page_l1):
    a = [{"Team": 0, "Statistics": [1200, 20, 10]}]
    b = [{"Team": 0, "Statistics": [600, 20, 10]}]
    native(helper, "stat-pre-B", 7, a)
    board_request(helper, "stat-B", "publish", PREFIX + "-stat-A", field="/Teams/0/Statistics/0", value=600)
    native(helper, "stat-B-applied", 7, b, (a,))
    reentry(helper, "stat-B-Score600", b, page_l1)
    board_request(helper, "stat-A2", "publish", PREFIX + "-stat-A", field="/Teams/0/Statistics/0", value=1200)
    native(helper, "stat-A2-applied", 7, a, (b,))
    reentry(helper, "stat-A2-Score1200", a, page_l1)


def team(helper, page_l1):
    a = [{"Team": 0, "Statistics": [1200, 20, 10]}]
    b = [{"Team": 1, "Statistics": [1200, 20, 10]}]
    native(helper, "team-A", 7, a); helper.screenshot("team-A-0")
    board_request(helper, "team-A-capture", "capture", PREFIX + "-team-A")
    board_request(helper, "team-B", "publish", PREFIX + "-team-A", field="/Teams/0/Team", value=1)
    native(helper, "team-B-applied", 7, b, (a,))
    reentry(helper, "team-B-1", b, page_l1)
    board_request(helper, "team-A2", "publish", PREFIX + "-team-A", field="/Teams/0/Team", value=0)
    native(helper, "team-A2-applied", 7, a, (b,))
    reentry(helper, "team-A2-0", a, page_l1)


def cleanup(helper):
    original = json.loads(helper.QUALIFIED.read_text())["original_board"]
    native(helper, "cleanup-before", 7, [{"Team": 0, "Statistics": [1200, 20, 10]}])
    board_request(helper, "cleanup-board", "restore", PREFIX + "-board-original")
    native(helper, "cleanup-board", 7, original["Teams"], ([{"Team": 0, "Statistics": [1200, 20, 10]}],))
    helper.life_request("cleanup-playing", "restore")
    native(helper, "cleanup-playing", 3, original["Teams"])
    helper.screenshot("cleanup-Playing")
    helper.record("display_fixture_cleaned", scope="Original scoreboard/lifetime republished through typed projector; live world clock retained, no mission completion/rewards.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("bootstrap", "setup", "statistics", "team", "cleanup"))
    parser.add_argument("--page-l1", action="store_true")
    args = parser.parse_args()
    helper = load_helper()
    try:
        if args.mode == "bootstrap": bootstrap(helper)
        elif args.mode == "setup": setup(helper, args.page_l1)
        elif args.mode == "statistics": statistics(helper, args.page_l1)
        elif args.mode == "team": team(helper, args.page_l1)
        else: cleanup(helper)
    except Exception as error:
        helper.record("stage_failed", mode=args.mode, error=str(error), policy="No uncertain write retry; preserve source-qualified native process/evidence.")
        raise
    finally:
        helper.pad("clear", "--all")


if __name__ == "__main__":
    main()
