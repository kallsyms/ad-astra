#!/usr/bin/env python3
"""Finish qualification before readiness, then dispatch immediate ordinary A."""
import argparse
import json
from pathlib import Path
import subprocess
import time

from run_toggle015 import Trial, require

PROOF_KEYS = ("pid", "start_ticks", "guardian", "binary_sha256", "source_digest")


def qualify_before_wait(root, proof, qualification, run_id):
    trial = Trial(root, proof["client_container"], proof, "preflight", qualification, run_id)
    trial.deadline = time.monotonic() + 20
    try:
        trial.start_children()
        first = trial.applied(True, True, "preflight-first")
        time.sleep(1)
        second = trial.applied(True, True, "preflight-clock")
        require(second["time"] > first["time"], "advancing preflight clock required")
        ratio = ((second["native_clock"]["tick"] - first["native_clock"]["tick"])
                 / (second["time"] - first["time"]))
        require(20 <= ratio <= 40, "preflight native clock unhealthy under reader/recorder load")
        trial.qualify_sensitivity()
        trial.run(["python3", "/run/local-tools/fire_sequence004.py", "prepare",
                   "--pid", str(proof["pid"]), "--start-ticks", str(proof["start_ticks"]),
                   "--guardian", str(proof["guardian"])], cap=20)
        native = trial.wait_full_shield(True, "preflight-full")
        require(trial.recorder.poll() is None and (trial.output / "recorder.json").exists(),
                "preflight recorder did not start")
        trial.event("qualification_completed_before_readiness", clock_ratio=ratio,
                    identity=trial.identity, native_time=native["time"])
        return dict(native=native, clock_ratio=ratio,
                    proof={key: proof[key] for key in PROOF_KEYS})
    finally:
        trial.pad_clear()
        trial.stop_children()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--proof", type=Path, required=True)
    parser.add_argument("--run-id", required=True)
    args = parser.parse_args()
    require(1 <= len(args.run_id) <= 32 and args.run_id.replace("-", "").isalnum(),
            "simple unique run ID required")
    proof = json.loads(args.proof.read_text())
    qualification_path = args.root / "evidence/approved-sensitive008/qualification.json"
    qualification = json.loads(qualification_path.read_text())
    qualified = qualify_before_wait(args.root, proof, qualification, args.run_id)
    environment = json.loads((args.root / "runtime-environment001.json").read_text())
    output = args.root / "evidence" / ("readiness-" + args.run_id)
    output.mkdir(exist_ok=False)
    command = ["docker", "exec"]
    for key, value in sorted(environment.items()):
        command += ["-e", key + "=" + value]
    command += [proof["client_container"], "python3", "/run/local-tools/wait_firing_readiness002.py",
                "--pid", str(proof["pid"]), "--start-ticks", str(proof["start_ticks"]),
                "--guardian", str(proof["guardian"]), "--target-owner",
                str(qualified["native"]["pools"]["target"]["owner"]), "--seconds", "90",
                "--output", "/run/evidence/" + output.name + "/readiness.jsonl"]
    started = time.time()
    result = subprocess.run(command, capture_output=True, text=True, timeout=95)
    (output / "readiness.command.json").write_text(json.dumps(dict(
        argv=command, started=started, finished=time.time(), returncode=result.returncode,
        stdout=result.stdout, stderr=result.stderr), indent=2) + "\n")
    result.check_returncode()
    ready = json.loads((output / "readiness.jsonl").read_text().splitlines()[-1])
    require(ready["status"] == "ready", "complete readiness required")
    qualified.update(ready_time=ready["time"], ready_pools=ready["pools"])
    preflight_path = output / "qualified-handoff.json"
    preflight_path.write_text(json.dumps(qualified, indent=2) + "\n")
    # Qualification is complete. The new 100s caller creates a fresh server
    # baseline and starts A without another weapon/clock/native setup cycle.
    trial = Trial(args.root, proof["client_container"], proof, "compare", qualification,
                  args.run_id, qualified)
    trial.execute()


if __name__ == "__main__":
    main()
