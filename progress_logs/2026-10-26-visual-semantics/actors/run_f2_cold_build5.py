#!/usr/bin/env python3
"""One bounded, journaled qualification in the worker's fresh owned scene."""
import json
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
TRACE = ROOT / "server/traces-build5-run001/decrypted_bap.jsonl"
CONTAINER = "d1-visual-semantics-actors-20261026-client"
PREFIX = "b5-f2-001"
BASE = dict(scope="activity", catalog="devils-lair", registry=0x4C63792C)


def request(suffix, **values):
    req = dict(BASE, case_id=f"{PREFIX}-{suffix}", **values)
    result = subprocess.run(["python3", str(ROOT / "tools/probe_request.py")],
                            input=json.dumps(req), text=True, capture_output=True)
    (ROOT / "probe" / (req["case_id"] + ".receipt.json")).write_text(result.stdout)
    if result.returncode:
        raise RuntimeError(result.stdout + result.stderr)
    return json.loads(result.stdout)


def native(tool, *arguments):
    return subprocess.check_output([
        "docker", "exec", "-e", "DISPLAY=:99", "-e", "XDG_CONFIG_HOME=/run/client",
        "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", CONTAINER,
        "python3", tool, *arguments], text=True)


observed = request("inspect", action="inspect", domain="actor")["result"]
assert observed["current"]["Index"] == 152
assert observed["states"].get("4c63792c:2:28") is None
parent = observed["states"]["4c63792c:1:27"]
assert parent["DesiredMemberCounts"] == [0, 0, 0, 0]
session = observed["session_id"]
parent_native = json.loads(native("/run/tools/rpcs3_squad_targets.py", "--key", "4c63792c", "--index", "27"))
assert parent_native["member_count"] == 0
(ROOT / "probe" / f"{PREFIX}-parent-native.json").write_text(json.dumps(parent_native, indent=2) + "\n")
before = json.loads(native("/run/evidence/tools/fixed_actor_snapshot.py", "--registry", "4c63792c", "--index", "28",
                           "--output", f"/run/evidence/probe/{PREFIX}-before-native.json"))
assert before["pid"] == 91231 and not before["bound"]
assert before["resource_header_words"][0] == 0x80CB929B
common = dict(expected_session_id=session, domain="squad", family=1,
              sensor_name="sq_objective_fallen01d", baseline_id=f"{PREFIX}-parent")
request("parent-capture", action="capture", **common)
routed = dict(parent, Unknown68=2, ObjectiveAttachment=0)
request("parent-route", action="setup", setup_state=routed, **common)
cold = request("cold-disabled", action="qualify_cold_actor", domain="actor", family=2,
               sensor_name="sq_objective_fallen01d__shank01", baseline_id=f"{PREFIX}-cold",
               expected_session_id=session,
               setup_state=dict(Generation=1, Enabled=False, Unknown04=0, Unknown05=0,
                                Route=None, Commands=None, Passengers=None),
               parameters=dict(current_index=152, occurrence=observed["occurrence"], epoch=observed["epoch"],
                               parent_registry=0x4C63792C, parent_sensor_name="sq_objective_fallen01d"))

sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from rpcs3_mission_route import latest_selection
from rpcs3_visual_drive import primary_activity_connection
from verify_bubble_roundtrip import read_activity_sessions
_, selected_at = latest_selection(TRACE)
connection = primary_activity_connection(read_activity_sessions(TRACE, decode_sensor_state=False), selected_at)
inspector = "/home/nickgregory/d1-visual-semantics-20261026/actors/bin/d1-sensor-inspect"
ack = None
for _ in range(5):
    time.sleep(1)
    feedback = json.loads(subprocess.check_output([
        inspector, "-input", str(TRACE), "-conn", str(connection), "-key", "4c63792c",
        "-variant", "2", "-index", "28", "-history"], text=True))
    assert not feedback["failures"]
    matching = [row for row in feedback.get("changes", [])
                if row.get("frame_ts", 0) >= cold["started_unix_milli"] / 1000
                and row["record"].get("native_fields", {}).get("0") == 1]
    if matching:
        ack = matching[-1]
        break
(ROOT / "probe" / f"{PREFIX}-generation-c06.json").write_text(json.dumps(feedback, indent=2) + "\n")
if ack is None:
    raise RuntimeError("No actual fresh native generation acknowledgement; no capture or Enabled contrast")
capture = request("baseline-capture", action="capture", domain="actor", family=2,
                  sensor_name="sq_objective_fallen01d__shank01", baseline_id=f"{PREFIX}-enabled",
                  expected_session_id=session)
print(json.dumps(dict(status="qualified_disabled_baseline", session=session, connection=connection,
                      actual_generation_ack=ack, capture=capture), indent=2))
