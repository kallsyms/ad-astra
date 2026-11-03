#!/usr/bin/env python3
"""Exercise the real caller/helper/reader CLIs with explicitly modeled receipts."""

import argparse
import base64
import copy
import json
import os
from pathlib import Path
import runpy
import subprocess
import sys
import time

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("mode", choices=("bootstrap", "compare", "cleanup"))
args = parser.parse_args()
assert os.environ.get("P15_OFFLINE_CLI_MOCK") == "1", "Mock is forbidden in a live client"
ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/entry-team001")
EVIDENCE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/presentation/entry-team001/runtime001/attempt002")
BASE = EVIDENCE / "probe"
MODEL = Path("/run/preflight/caller-model002.json")
real_replace, real_run = Path.replace, subprocess.run
state = json.loads(MODEL.read_text())


def request_replace(path, destination):
    output = real_replace(path, destination)
    if str(destination) != str(BASE / "request.json"):
        return output
    request = json.loads(output.read_text())
    assert request["catalog"] == "pvp_anomaly" and request["registry"] == 0xC2DACAF7
    assert request["scope"] == "activity" and request["case_id"].startswith("P17-ENTRY-002-")
    assert request["domain"] == "scoreboard" and request["family"] == 15
    action = request["action"]
    result = {"session_id": "activity-offline-P17", "catalog": "pvp_anomaly",
              "character_key": "2000000021f35ec8", "current": {"Index": 0, "Ordinal": 0, "Unknown00": 1},
              "epoch": 0, "generation": 1, "occurrence": 1}
    if action == "capture":
        board = {"Players": [{"CharacterKey": 0x2000000021F35EC8}],
                 "Teams": state["teams"], "Unknown4438": state["entries"]}
        state[request["baseline_id"]] = copy.deepcopy(board)
        result["baseline"] = board
    elif action == "setup":
        state["entries"] = copy.deepcopy(request["setup_state"]["Unknown4438"])
    elif action == "restore":
        state["entries"] = copy.deepcopy(state[request["baseline_id"]]["Unknown4438"])
    elif action == "publish":
        assert request["field"] == "/Unknown4438/0/Team" and request["value"] in (16, 17)
        state["entries"][0]["Team"] = request["value"]
    else:
        assert action == "inspect"
    state["hud"] = []
    if state["entries"]:
        team = state["entries"][0]["Team"]
        state["hud"] = [{"content_key": 0x1D2FD708, "argument_key": 0,
                         "message_key": 0x9F7635D3 if team == 16 else 0xF03AB45A,
                         "perspective": 2 if team == 16 else 3}]
    MODEL.write_text(json.dumps(state) + "\n")
    now = int(time.time() * 1000)
    receipt = {"case_id": request["case_id"], "status": "observed" if action in ("inspect", "capture") else "written",
               "binary_sha256": "b44cb25e2117b59629787c5f0102fbad53b32dc23a150cf5b5d3a78fb4683b5a",
               "started_unix_milli": now, "finished_unix_milli": now, "result": result}
    with (BASE / "receipts.jsonl").open("a") as stream:
        stream.write(json.dumps(receipt) + "\n")
    return output


def transport(command, *arguments, **options):
    if command[:2] == ["python3", str(ROOT / "P17-read-admission002.py")]:
        admission = {"checks_passed": True, "C03": {"character_key": "2000000021f35ec8"},
                     "current": {"Index": 0}, "epoch": 0, "generation": 1}
        (BASE / "admission001.json").write_text(json.dumps(admission) + "\n")
        return subprocess.CompletedProcess(command, 0, "modeled admission join\n", "")
    assert command[:2] == ["docker", "exec"]
    argv = command[command.index("d1-presentation-entry001-client") + 1:]
    if argv[:2] == ["python3", "/run/local-tools/P17-read-entry-team001.py"]:
        output = argv[argv.index("--output") + 1]
        return real_run(["python3", "/run/local-tools/P17-cli-reader-preflight002.py", "qualified",
                         "--state", str(MODEL), "--phase", "3", "--admission", argv[argv.index("--admission") + 1], "--output", output], *arguments, **options)
    assert argv[0] == "python3"
    if argv[1] == "-c":
        return subprocess.CompletedProcess(command, 0, "424242\n", "")
    assert argv[1] == "/run/tools/rpcs3ctl.py"
    if argv[2] == "status":
        return subprocess.CompletedProcess(command, 0, json.dumps({"tracked_pid": 4242}), "")
    if argv[2] == "screenshot":
        Path(argv[3]).write_bytes(base64.b64decode("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aV7sAAAAASUVORK5CYII="))
    else:
        assert argv[2:] == ["pad", "clear", "--all"]
    return subprocess.CompletedProcess(command, 0, "modeled control\n", "")


Path.replace, subprocess.run, time.sleep = request_replace, transport, lambda seconds: None
sys.argv = [str(ROOT / "P17-entry-team-batch002.py"), args.mode]
runpy.run_path(sys.argv[0], run_name="__main__")
