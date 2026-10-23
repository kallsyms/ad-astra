#!/usr/bin/env python3
"""Fixed broker: build four allowlisted candidate files, then grade outputs.

The worker cannot edit this helper or the remote test/reference sources. Bulk
builds run on the already authorized research host because the Mac disk is full.
"""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

FILES = (
    "v2/internal/game/scripts/gardens_spire.js",
    "v2/internal/game/gardens_spire_definition.go",
    "v2/internal/bap/gardens_spire.go",
    "v2/internal/bap/gardens_spire_population.go",
)
REMOTE = "/tmp/d1-spire-audio-canary-20261022-order"


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    work = Path.cwd().resolve()
    output = args.out.resolve()
    if not output.is_relative_to(work) or output.exists():
        raise ValueError("output must be a new directory inside this workspace")
    output.mkdir(parents=True)
    hashes = {}
    for name in FILES:
        source = work / name
        hashes[name] = hashlib.sha256(source.read_bytes()).hexdigest()
        subprocess.run(["scp", str(source), "a3950x:" + REMOTE + "/" + name], check=True, capture_output=True)
    command = "cd " + REMOTE + "; D1_AUDIO_CANARY_OUT=" + REMOTE + "/runtime.json D1_AUDIO_PREWAKE_OUT=" + REMOTE + "/prewake.json go test ./v2/internal/bap -run '(TestAudioCanary(FullMissionRuntime|MusicRefreshPrerequisites)|TestVenusMarsRetailSpireWakeRetainsMusicAgeBeforeVoice)' -count=1 -v"
    result = subprocess.run(["ssh", "a3950x", command], capture_output=True, text=True, timeout=240)
    (output / "build.log").write_text(result.stdout + result.stderr)
    if result.returncode:
        raise RuntimeError("runtime build/test failed; inspect " + str(output / "build.log"))
    subprocess.run(["scp", "a3950x:" + REMOTE + "/runtime.json", str(output / "runtime.json")], check=True, capture_output=True)
    subprocess.run(["python3", "tools/encounter_audio_evidence.py", "evaluate", "--ledger", "evidence/audio-ledger.json.gz", "--candidate", str(output / "runtime.json"), "--coverage", "evidence/trusted-controller-coverage.json", "--out", str(output / "audio-feedback.json")], check=True)
    subprocess.run(["scp", "a3950x:" + REMOTE + "/prewake.json", str(output / "prewake.json")], check=True, capture_output=True)
    runtime = json.loads((output / "runtime.json").read_text())
    checks = runtime["checks"] + json.loads((output / "prewake.json").read_text())["checks"]
    receipt = {"candidate_hashes": hashes, "runtime_kind": "offline_contract_driver", "checks_passed": sum(row["passed"] for row in checks), "checks_total": len(checks), "failed_checks": [row["id"] for row in checks if not row["passed"]], "remote_test": "TestAudioCanaryFullMissionRuntime"}
    (output / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt), flush=True)


if __name__ == "__main__":
    main()
