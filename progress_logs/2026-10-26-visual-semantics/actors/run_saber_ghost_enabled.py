#!/usr/bin/env python3
"""One exact SABER prompt contrast, using the existing private typed publisher."""
import argparse
import copy
import json
from pathlib import Path
import subprocess
import sys
import time

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
CLIENT = "d1-visual-semantics-actors-20261026-client"
GHOST = {"domain": "ghost_link", "registry": 0xCB4A0B0C, "family": 63,
         "sensor_name": "goto_hiveshore_phase_reliquary.gl_hive_door_r"}
HATCH = {"domain": "device", "registry": 0x3E36929D, "family": 22,
         "sensor_name": "device_hive_shore_door"}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True)
    parser.add_argument("--guardian", required=True)
    parser.add_argument("--session", required=True)
    args = parser.parse_args()
    output = ROOT / "probe/f63-saber-enabled001"
    output.mkdir(exist_ok=False)

    def request(action, label, binding=GHOST, **extra):
        item = dict(binding, scope="activity", catalog="fallen-saber", expected_session_id=args.session,
                    action=action, case_id="F63-" + label, **extra)
        target = output / (item["case_id"] + ".json")
        with target.open("x") as stream:
            result = subprocess.run([sys.executable, str(ROOT / "tools/probe_request.py")],
                input=json.dumps(item), text=True, stdout=stream, stderr=subprocess.PIPE, timeout=28)
        if result.returncode:
            raise RuntimeError("Request uncertain/refused; inspect original receipts/wire before another write. " + result.stderr)
        receipt = json.loads(target.read_text())
        if receipt["status"] not in ("written", "observed"):
            raise RuntimeError("successful terminal receipt required")
        state = receipt["result"]
        if state["session_id"] != args.session or state["current"]["Index"] != 120:
            raise RuntimeError("owned session/Current changed")
        return state

    def tape(label, enabled, hatch_target, count):
        command = ["docker", "exec", "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log",
            "-e", "XDG_CONFIG_HOME=/run/client", CLIENT, "python3", "/run/evidence/tools/read_saber_ghost.py",
            "--pid", args.pid, "--guardian", args.guardian, "--enabled", str(enabled),
            "--hatch-target", str(hatch_target), "--frames", str(count),
            "--output", "/run/evidence/probe/f63-saber-enabled001/" + label]
        with (output / (label + ".stdout")).open("x") as stream:
            result = subprocess.run(command, stdout=stream, stderr=subprocess.STDOUT, timeout=35)
        if result.returncode:
            raise RuntimeError("native/frame guard failed; inspect state before any further write")

    initial = request("inspect", "AUTHORITY-BEFORE-001")
    ghost = initial["states"]["cb4a0b0c:63:9"]
    hatch = initial["states"]["3e36929d:22:84"]
    if ghost != {"RestartRevision": 0, "Enabled": False}:
        raise RuntimeError("exact inactive revision-zero authority required")
    if hatch != {"Channels": [{"Target": 0, "Revision": 0, "Immediate": False} for _ in range(3)]}:
        raise RuntimeError("exact untouched F22 setup required")
    tape("S-source-qualified-open", 0, 0, 1)
    baseline = "F63-HATCH-ORIGINAL"
    captured = request("capture", "HATCH-CAPTURE-001", HATCH, baseline_id=baseline)
    if captured["baseline"] != hatch:
        raise RuntimeError("F22 changed before disclosed setup")
    closed = copy.deepcopy(hatch)
    closed["Channels"][0].update(Target=1, Revision=1)
    result = request("setup", "HATCH-CLOSE-SETUP-001", HATCH,
                     baseline_id=baseline, setup_state=closed)
    if result["before"] != hatch or result["committed"] != closed:
        raise RuntimeError("closed setup differs from requested authority")
    time.sleep(3)
    tape("A-disabled", 0, 1, 4)
    ghost_baseline = "F63-GHOST-DISABLED"
    captured = request("capture", "GHOST-CAPTURE-001", baseline_id=ghost_baseline)
    if captured["baseline"] != ghost:
        raise RuntimeError("scanner authority changed before measured publication")
    enabled = dict(ghost, Enabled=True)
    result = request("publish", "GHOST-ENABLED-001", baseline_id=ghost_baseline, field="/Enabled", value=True)
    if result["before"] != ghost or result["committed"] != enabled:
        raise RuntimeError("Enabled publication differs from exact typed state")
    tape("B-enabled", 1, 1, 4)
    result = request("restore", "GHOST-RESTORED-001", baseline_id=ghost_baseline)
    if result["before"] != enabled or result["committed"] != ghost:
        raise RuntimeError("scanner restoration differs")
    tape("C-restored-disabled", 0, 1, 4)
    restored = copy.deepcopy(hatch)
    restored["Channels"][0]["Revision"] = 2
    result = request("setup", "HATCH-PHYSICAL-RESTORE-001", HATCH,
                     baseline_id=baseline, setup_state=restored)
    if result["before"] != closed or result["committed"] != restored:
        raise RuntimeError("physical endpoint restoration differs")
    time.sleep(3)
    tape("R-physical-endpoint-restored", 0, 0, 1)
    final = request("inspect", "AUTHORITY-AFTER-001")
    if final["states"]["cb4a0b0c:63:9"] != ghost or final["states"]["3e36929d:22:84"] != restored:
        raise RuntimeError("final authority restoration differs")
    with (output / "completed.json").open("x") as stream:
        json.dump({"session": args.session, "pid": args.pid, "guardian": args.guardian,
                   "ghost_restored_exactly": True, "hatch_physical_target_restored": 0,
                   "hatch_revision_advanced_to": 2, "scan_action_performed": False,
                   "limit": "Native/UI evidence still needs original-wire joining and independent review."}, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"output": str(output), "ghost_restored": True, "hatch_revision": 2}))


if __name__ == "__main__":
    main()
