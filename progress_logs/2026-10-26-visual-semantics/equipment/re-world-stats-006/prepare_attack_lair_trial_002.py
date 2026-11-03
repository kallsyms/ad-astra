"""Fresh history-71 baseline using the reviewed existing launch/restore checks."""
import argparse
import json
from pathlib import Path
import prepare_attack_trial_shanks as trial

trial.CASE = trial.CASE / "lair-baseline-002"
trial.NATIVE += "/lair-baseline-002"
trial.STAGING = trial.ROOT / "evidence/attack-runtime-staging-002"
trial.SOURCE = trial.ROOT / "evidence/attack-lair-baseline-002/server.sqlite"
trial.SOURCE_SHA = "a1d4f6f8c46a679a55ced1456831ebcfd252e8885290f94a1316102263f6efcf"
ROOT, CASE, SOURCE, SOURCE_SHA, SERVER_SHA = trial.ROOT, trial.CASE, trial.SOURCE, trial.SOURCE_SHA, trial.SERVER_SHA
require_held_item = trial.require_held_item
EXTRA = ROOT / "server/visual-probe/equipment-attack-shanks-request.json"

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("prepare", "verify", "restore", "activate"))
    parser.add_argument("--phase", choices=("A", "B", "A2"), default="A")
    args = parser.parse_args()
    if args.action == "prepare":
        if EXTRA.exists():
            raise RuntimeError("unrelated target-setup request already exists")
        receipt = json.loads((SOURCE.parent / "receipt.json").read_text())
        if receipt["baseline_db_sha256"] != SOURCE_SHA or not receipt["all_other_tables_held"]:
            raise RuntimeError("source-qualified preparation receipt differs")
        trial.prepare()
    elif args.action == "activate":
        if EXTRA.exists():
            raise RuntimeError("close and remove the prior target-setup request before next phase")
        trial.activate(args.phase)
    elif args.action == "restore":
        trial.stopped()
        if EXTRA.exists():
            phase = json.loads((CASE / "active-inputs.json").read_text())["phase"]
            saved = CASE / ("phase-" + phase) / "target-request-prepare_encounter.json"
            if not saved.exists():
                saved = CASE / ("phase-" + phase) / "target-request-capture.json"
            if not saved.exists() or trial.sha(EXTRA) != trial.sha(saved):
                raise RuntimeError("refuse unexpected target-setup request on closure")
            EXTRA.unlink()
        trial.restore()
    else:
        trial.verify()

if __name__ == "__main__":
    main()
