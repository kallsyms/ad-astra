"""Activate an unused B/A2 clone only from the exactly restored closed leg."""

import argparse
import hashlib
import json
import os
from pathlib import Path

from prepare_attack_lair_trial_005 import CASE, ROOT
import prepare_attack_trial_shanks as trial


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("leg", choices=("B", "A2"))
    args = parser.parse_args()
    if os.geteuid() != 0:
        raise RuntimeError("qualified root host orchestration required")
    trial.require_originals()
    if (ROOT / "server/visual-probe/equipment-attack-shanks-request.json").exists():
        raise RuntimeError("target setup request remains active")
    qualification = CASE / "phase-A/calibration-qualified.json"
    if digest(qualification) != "dd0ad1f161503f31f36ac3287af2eca0093741a29dcf97b9e0e2a37791687907":
        raise RuntimeError("the exact independently reviewed A qualification changed")
    active_path, restored_path = CASE / "active-inputs.json", CASE / "restoration-receipt.json"
    active = json.loads(active_path.read_text())
    prior = "A" if args.leg == "B" else "B"
    if active["phase"] != prior:
        raise RuntimeError("closed predecessor leg differs")
    restored = json.loads(restored_path.read_text())
    if restored["original_hashes"] != trial.BASELINE or restored["immutable_source_sha256"] != trial.SOURCE_SHA:
        raise RuntimeError("restoration receipt does not match exact baseline")
    if active != json.loads((CASE / ("phase-" + prior) / "activation-receipt.json").read_text()):
        raise RuntimeError("closed activation receipt differs")
    # These are current orchestration records, not original native trace data.
    # Preserve both exact records inside their closed phase before advancing.
    for source, name in ((active_path, "closed-active-inputs.json"),
                         (restored_path, "restoration-receipt.json")):
        destination = CASE / ("phase-" + prior) / name
        with destination.open("xb") as stream:
            stream.write(source.read_bytes())
        if digest(destination) != digest(source):
            raise RuntimeError("closed metadata preservation failed")
    active_path.unlink()
    restored_path.unlink()
    trial.activate(args.leg)


if __name__ == "__main__":
    main()
