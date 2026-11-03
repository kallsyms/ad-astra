#!/usr/bin/env python3
"""One prepared world-readiness, independent-admission and Results-setup command."""

import hashlib
import json
from pathlib import Path
import subprocess
import time

BASE = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/server/visual-probe-primary-002")
CLIENT = "d1-visual-semantics-presentation-20261026-client"
until = time.monotonic() + 180
while True:
    reply = subprocess.run(["docker", "exec", "-e", "XDG_CONFIG_HOME=/run/client",
                            "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", CLIENT,
                            "python3", "/run/tools/rpcs3ctl.py", "memory", "actor"], capture_output=True, text=True)
    if reply.returncode == 0 and json.loads(reply.stdout)["camera"]["camera_mode"] == 4:
        with (BASE / "world-ready-pose.json").open("x") as stream:
            stream.write(reply.stdout)
        break
    if time.monotonic() >= until:
        raise RuntimeError("No qualified first-person world in bounded wait")
    time.sleep(0.5)
body = {"case_id": "P05-PRIMARY-002-fresh-bootstrap", "action": "inspect", "scope": "activity", "domain": "scoreboard",
        "expected_session_id": "", "catalog": "restoration", "registry": 0x4786C0E0, "family": 15,
        "sensor_name": "scoreboard", "deadline_unix_milli": int(time.time() * 1000) + 20000}
archive = BASE / "requests" / (body["case_id"] + ".json")
with archive.open("x") as stream:
    stream.write(json.dumps(body) + "\n")
temporary = BASE / "request.json.tmp"
temporary.write_bytes(archive.read_bytes())
temporary.replace(BASE / "request.json")
until = time.monotonic() + 22
while True:
    receipt_path = BASE / "receipts.jsonl"
    rows = [json.loads(line) for line in receipt_path.read_text().splitlines()] if receipt_path.exists() else []
    matches = [row for row in rows if row.get("case_id") == body["case_id"] and row["status"] != "planned"]
    if matches:
        receipt = matches[-1]
        assert receipt["status"] == "observed" and receipt["binary_sha256"] == "125a7850d9f784f1d51c857be6950e83d2ef0aac3795a4ab4ec621e4c7982928"
        context = receipt["result"]
        with (BASE / "initial-context.json").open("x") as stream:
            stream.write(json.dumps(context, indent=2) + "\n")
        print(json.dumps({"stage": "fresh_context", "session_id": context["session_id"], "current": context["current"],
                          "epoch": context["epoch"], "occurrence": context["occurrence"], "character_key": context["character_key"]}), flush=True)
        break
    if time.monotonic() >= until:
        raise RuntimeError("Read-only bootstrap context unavailable; no field request")
    time.sleep(0.1)
subprocess.run(["python3", str(BASE / "P05-read-admission002.py")], check=True)
subprocess.run(["docker", "exec", "-e", "XDG_CONFIG_HOME=/run/client",
                "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", CLIENT,
                "python3", "/run/server/visual-probe-primary-002/P05-read-summary-definition002.py",
                "--admission", "/run/server/visual-probe-primary-002/native-admission.json",
                "--output", "/run/server/visual-probe-primary-002/definition-playing.json",
                "--expected-phase", "3"], check=True)
subprocess.run(["python3", str(BASE / "P05-primary-summary-batch002.py"), context["session_id"], "setup"], check=True)
print(json.dumps({"stage": "A_ready_for_original_visual_review", "setup_script_sha256": hashlib.sha256(Path(__file__).read_bytes()).hexdigest()}))
