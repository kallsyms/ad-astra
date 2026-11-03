#!/usr/bin/env python3
"""Execute one prepared, bounded Body A/B/A window; no research during play."""
import argparse
import json
from pathlib import Path
import subprocess
import time

ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/actors/trial-001")
CLIENT = "d1-visual-semantics-actors-20261026-client"
PREFIX = ["docker", "exec", "-e", "DISPLAY=:99", "-e",
          "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log", "-e",
          "XDG_CONFIG_HOME=/run/client", CLIENT, "python3"]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--guardian", required=True)
    parser.add_argument("--session", required=True)
    args = parser.parse_args()
    output = ROOT / "probe/b6b-body-window001"
    output.mkdir(parents=True, exist_ok=False)
    trace = ROOT / "server/traces-build6-refinery-shanks001/decrypted_bap.jsonl"

    def run(command, label):
        print(label, flush=True)
        with (output / (label + ".stdout")).open("x") as stream:
            subprocess.run(command, stdout=stream, stderr=subprocess.STDOUT, check=True, timeout=65)

    def request(action, case, baseline):
        value = {"case_id": case, "action": action, "scope": "activity", "domain": "objective",
                 "expected_session_id": args.session, "catalog": "devils-lair", "registry": 0x3C3EC728,
                 "family": 32, "sensor_name": "phase02.po_repel_fallen01", "baseline_id": baseline}
        if action == "prepare_encounter":
            value["parameters"] = {"fixture": "refinery_shanks_1c"}
        result = subprocess.run(["python3", str(ROOT / "tools/probe_request.py")],
            input=json.dumps(value), text=True, capture_output=True, check=True, timeout=28)
        with (output / (case + ".json")).open("x") as stream:
            stream.write(result.stdout)
        receipt = json.loads(result.stdout)
        if receipt["status"] not in ("observed", "written"):
            raise RuntimeError("qualified request did not complete")
        if action == "prepare_encounter" and not receipt["result"]["game_snapshot_unchanged"]:
            raise RuntimeError("prepared source effect changed the original game snapshot")

    run(["python3", str(ROOT / "tools/route_local_docker.py"), "replay",
        str(ROOT / "tools/f1-observation-central-floor.json"), "--host", "a3950x", "--container", CLIENT,
        "--display", ":99", "--control", "/run/tools/rpcs3ctl.py", "--trace", str(trace),
        "--output-dir", str(ROOT / "routes/b6b-central-floor001")], "central-floor")
    # Purposeful ordinary input before the measured block. No Shanks are
    # prepared yet. The native player and ammo receipts are retained separately.
    run(PREFIX + ["/run/tools/rpcs3ctl.py", "pad", "press", "r1", "--duration", "0.2"], "fire-preparation")
    run(PREFIX + ["/run/tools/rpcs3ctl.py", "pad", "stick", "left", "--x", "0.3", "--y", "0", "--duration", "0.25"], "move-preparation")
    run(PREFIX + ["/run/tools/rpcs3ctl.py", "memory", "actor"], "player-after-input")
    run(PREFIX + ["/run/tools/rpcs3_weapon_ammo.py", "--pid", "131231"], "ammo-after-input")
    request("capture", "B6B-FIXTURE-ANCHOR-CAPTURE-001", "B6B-fixture-anchor-001")
    request("prepare_encounter", "B6B-SHANKS-PREPARE-001", "B6B-fixture-anchor-001")
    time.sleep(3)
    guest = "/run/evidence/probe/b6b-body-window001"
    cohort = PREFIX + ["/run/evidence/tools/shank_body_cohort.py"]
    common = ["--pid", "131231", "--guardian", args.guardian]
    run(cohort + ["inspect", *common, "--output-dir", guest + "/original"], "inspect-original")
    original = json.loads((output / "original/manifest.json").read_text())
    owner = original["targets"]["28"]["binding"]["entity_owner"]
    run(["python3", str(ROOT / "tools/aim_local_docker.py"), "--host", "a3950x", "--container", CLIENT,
        "--control", "/run/tools/rpcs3ctl.py", "--trace", str(trace), "--selector", "08d0e0f7df0f1087ba8ba80f",
        "--bubble", "152", "--owner", str(int(owner, 16)), "--definition", "80cd0482", "--height", "0.4",
        "--fire-seconds", "0", "--output-dir", str(ROOT / "aim/b6b-body-window001")], "aim-original")
    time.sleep(2)
    tape = ["python3", str(ROOT / "tools/actor_visual_tape.py"), *common, "--expected-owner", "0x" + owner]
    run(tape + ["--output-dir", str(output / "A-full")], "tape-original")
    run(cohort + ["lower", *common, "--baseline", guest + "/original/manifest.json",
        "--output-dir", guest + "/B-half"], "lower-body")
    time.sleep(2)
    run(tape + ["--output-dir", str(output / "B-half-tape")], "tape-half")
    run(cohort + ["restore", *common, "--baseline", guest + "/B-half/manifest.json",
        "--output-dir", guest + "/A-restored"], "restore-body")
    time.sleep(2)
    run(tape + ["--output-dir", str(output / "A-restored-tape")], "tape-restored")
    with (output / "completed.json").open("x") as stream:
        json.dump({"status": "completed_for_review", "guardian": args.guardian, "session": args.session,
                   "selected_owner": owner, "scope": "Eight same-archetype Body fractions only; no isolated actor-ID bar claim.",
                   "finished": time.time()}, stream, indent=2)
    print("Body A/B/A complete; no further controller action scheduled.", flush=True)


if __name__ == "__main__":
    main()
