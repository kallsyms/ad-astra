#!/usr/bin/env python3
"""One owned P08 Restoration cue contrast; uses the existing typed publisher."""
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/environment")
EVIDENCE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/p08-sequence-001")
JOURNAL = EVIDENCE.parent / "environment-live-v3/server/probe-receipts.jsonl"
REQUEST = ROOT / "server/environment-probe-request.json"
PREPARATION = json.loads((EVIDENCE / "preparation-receipt.json").read_text())
PREFIX = (EVIDENCE / "server/probe-prefix-original.jsonl").read_bytes()
assert hashlib.sha256(PREFIX).hexdigest() == PREPARATION["journal_prefix_sha256"]
assert JOURNAL.read_bytes()[:len(PREFIX)] == PREFIX
QUALIFY_ONLY = os.environ.get("P08_QUALIFY_ONLY") == "1"
CASE_PREFIX = "ENV-P08-SEQ-001-QUAL-" if QUALIFY_ONLY else "ENV-P08-SEQ-001-"
EVENTS = EVIDENCE / "server" / (
    "cue-qualification-timeline-001.jsonl" if QUALIFY_ONLY else "cue-control-timeline-001.jsonl")
assert not EVENTS.exists()
SESSION = ""


def event(record):
    record["observed_unix"] = time.time()
    with EVENTS.open("a") as output:
        output.write(json.dumps(record) + "\n")


def request(label, action, baseline=None, marker=None):
    global SESSION
    case_id = CASE_PREFIX + label
    body = {
        "case_id": case_id,
        "action": action,
        "scope": "activity",
        "domain": "sequence",
        "catalog": "restoration",
        "expected_session_id": SESSION,
        "registry": int("0de80b0d", 16),
        "family": 5,
        "sensor_name": "seq_d_o1_s01",
        "baseline_id": baseline or "",
        "deadline_unix_milli": int(time.time() * 1000) + 5000,
    }
    if marker is not None:
        body.update(field="/Marker", value=marker)
    encoded = (json.dumps(body, indent=2) + "\n").encode()
    evidence = EVIDENCE / "server" / (case_id + ".request.json")
    with evidence.open("xb") as output:
        output.write(encoded)
    temporary = ROOT / "server" / (case_id + ".pending")
    with temporary.open("xb") as output:
        output.write(encoded)
    event({"kind": "request", "case_id": case_id, "action": action})
    os.replace(temporary, REQUEST)
    deadline = time.monotonic() + 7
    while time.monotonic() < deadline:
        data = JOURNAL.read_bytes()
        assert data[:len(PREFIX)] == PREFIX
        for line in data[len(PREFIX):].splitlines():
            try:
                receipt = json.loads(line)
            except json.JSONDecodeError:
                continue
            if receipt.get("case_id") != case_id or receipt.get("status") == "planned":
                continue
            event({"kind": "receipt", "case_id": case_id, "receipt": receipt})
            if receipt["status"] not in ("observed", "written"):
                raise RuntimeError("No retry: " + json.dumps(receipt))
            return receipt["result"]
        time.sleep(0.05)
    raise RuntimeError("No retry: actual publication receipt unavailable")


def capture(label):
    baseline = CASE_PREFIX + "BASE-" + label
    result = request("capture-" + label, "capture", baseline)
    return baseline, result["baseline"]


def publish(label, baseline, marker):
    result = request(label, "publish", baseline, marker)
    state = result["committed"]
    assert state["Marker"] == marker, state
    if marker == 255:
        assert state["StartTick"] == -1, state
    return state


try:
    inspected = request("inspect", "inspect")
    SESSION = inspected["session_id"]
    assert inspected["catalog"] == "restoration"
    assert inspected["character_key"] == "200000000ef35ec8"
    original_baseline, original = capture("original")
    if original["Marker"] != 255:
        publish("setup-stopped", original_baseline, 255)
    stopped_baseline, stopped = capture("stopped")
    assert stopped["Marker"] == 255 and stopped["StartTick"] == -1
    event({"kind": "cue-sensitivity-setup" if QUALIFY_ONLY else "measured-block-start"})
    started = publish("start0", stopped_baseline, 0)
    active_baseline, active = capture("active1")
    assert active == started
    if QUALIFY_ONLY:
        event({"kind": "qualification-started", "status": "await-native-output-review",
               "limits": "Only this same authored cue; do not enter measured block without visible sensitivity."})
        raise SystemExit(0)
    time.sleep(0.5)
    identical = publish("identical0", active_baseline, 0)
    assert identical == active, (active, identical)
    time.sleep(0.7)
    publish("stop255", active_baseline, 255)
    stopped2_baseline, stopped2 = capture("stopped2")
    time.sleep(0.5)
    restarted = publish("restart0", stopped2_baseline, 0)
    active2_baseline, active2 = capture("active2")
    assert active2 == restarted
    assert active2["StartTick"] > active["StartTick"]
    time.sleep(1.5)
    publish("cleanup255", active2_baseline, 255)
    event({"kind": "measured-block-finished", "status": "writer-operations-complete",
           "limits": "Actual native packets and audio/subtitle output require independent review."})
except Exception as error:
    event({"kind": "failed-closed", "error": str(error)})
    raise
