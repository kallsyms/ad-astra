#!/usr/bin/env python3
"""Run all finite caller CLI modes with modeled acknowledgements and native reads."""
import argparse
import base64
import json
import os
from pathlib import Path
import runpy
import subprocess
import sys
import time

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("mode", choices=("bootstrap", "setup", "statistics", "cleanup"))
args = parser.parse_args()
assert os.environ.get("P15_OFFLINE_CLI_MOCK") == "1", "Never load the mock in a live client"
ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/results-team001")
EVIDENCE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/results-team001/runtime007")
BASE = EVIDENCE / "probe"
MODEL = Path("/run/preflight/caller-model007.json")
real_replace, real_run = Path.replace, subprocess.run
state = json.loads(MODEL.read_text())


def save():
    MODEL.write_text(json.dumps(state) + "\n")


def request_replace(path, destination):
    output = real_replace(path, destination)
    if str(destination) != str(BASE / "request.json"):
        return output
    request = json.loads(output.read_text())
    assert request["catalog"] == "pvp_anomaly" and request["registry"] == 0xC2DACAF7
    assert request["scope"] == "activity" and request["case_id"].startswith("P15-ANOMALY-007-")
    domain, action = request["domain"], request["action"]
    assert domain in ("scoreboard", "lifetime")
    result = {"session_id": "activity-offline007", "catalog": "pvp_anomaly",
              "character_key": "2000000021f35ec8", "current": {"Index": 0, "Ordinal": 0, "Unknown00": 1},
              "epoch": 0, "generation": 1, "occurrence": 0}
    if action == "capture":
        value = {"Players": [{"CharacterKey": 0x2000000021F35EC8}], "Teams": state["teams"]} if domain == "scoreboard" else {"Phase": state["phase"]}
        state[request["baseline_id"]] = value
        result["baseline"] = value
    elif action == "setup":
        if domain == "scoreboard":
            state["teams"] = request["setup_state"]["Teams"]
        else:
            state["phase"] = request["setup_state"]["Phase"]
    elif action == "restore":
        value = state[request["baseline_id"]]
        if domain == "scoreboard":
            state["teams"] = value["Teams"]
        else:
            state["phase"] = value["Phase"]
    elif action == "publish":
        assert request["field"] == "/Teams/0/Statistics/0"
        state["teams"][0]["Statistics"][0] = request["value"]
    else:
        assert action == "inspect"
    save()
    now = int(time.time() * 1000)
    receipt = {"case_id": request["case_id"], "status": "observed" if action in ("inspect", "capture") else "written",
               "binary_sha256": "fdb0d4ec1b62361b333fe281a9eea757ddadcf49be88f6b4b4c950c8dda85acd",
               "started_unix_milli": now, "finished_unix_milli": now, "result": result}
    with (BASE / "receipts.jsonl").open("a") as stream:
        stream.write(json.dumps(receipt) + "\n")
    return output


def transport(command, *arguments, **options):
    if command[:2] == ["python3", str(ROOT / "P15-read-admission007.py")]:
        admission = {"checks_passed": True, "C03": {"character_key": "2000000021f35ec8"},
                     "current": {"Index": 0}, "epoch": 0, "generation": 1}
        (BASE / "admission001.json").write_text(json.dumps(admission) + "\n")
        return subprocess.CompletedProcess(command, 0, "modeled original-admission join\n", "")
    assert command[:2] == ["docker", "exec"]
    argv = command[command.index("d1-presentation-anomaly007-client") + 1:]
    if argv[:2] == ["python3", "/run/local-tools/P15-read-anomaly007.py"]:
        phase = argv[argv.index("--phase") + 1]
        output = argv[argv.index("--output") + 1]
        return real_run(["python3", "/run/local-tools/P15-cli-reader-preflight007.py", "qualified",
                         "--state", str(MODEL), "--phase", phase, "--output", output], *arguments, **options)
    assert argv[0] == "python3"
    if argv[1] == "-c":
        return subprocess.CompletedProcess(command, 0, "424242\n", "")
    assert argv[1] == "/run/tools/rpcs3ctl.py"
    if argv[2] == "status":
        return subprocess.CompletedProcess(command, 0, json.dumps({"tracked_pid": 4242}), "")
    if argv[2] == "screenshot":
        Path(argv[3]).write_bytes(base64.b64decode("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aV7sAAAAASUVORK5CYII="))
    else:
        assert argv[2] == "pad" and argv[3] in ("press", "clear")
    return subprocess.CompletedProcess(command, 0, "modeled ordinary control\n", "")


Path.replace, subprocess.run, time.sleep = request_replace, transport, lambda seconds: None
sys.argv = [str(ROOT / "P15-anomaly-batch007.py"), args.mode]
runpy.run_path(sys.argv[0], run_name="__main__")
