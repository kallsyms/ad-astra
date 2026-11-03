#!/usr/bin/env python3
"""Actual retained-database positive and refusal controls for migrate083."""

import argparse
import importlib.util
import json
import tempfile
from pathlib import Path


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", required=True)
    parser.add_argument("--later-working-db", required=True)
    parser.add_argument("--replay", required=True)
    parser.add_argument("--output", required=True)
    args = parser.parse_args()
    spec = importlib.util.spec_from_file_location("migration083", Path(__file__).with_name("migrate083.py"))
    migration = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(migration)
    results = []
    with tempfile.TemporaryDirectory(prefix="dread-migration083-") as temporary:
        root = Path(temporary)
        for name, source, replay in [
            ("later_actual_working_revision245_refuses", args.later_working_db, args.replay),
            ("changed_earned_beacon_refuses", args.source, root / "changed-replay.json"),
        ]:
            if name == "changed_earned_beacon_refuses":
                changed = json.loads(Path(args.replay).read_text())
                changed["reconstructed"]["state"]["beacons"][0] = False
                Path(replay).write_text(json.dumps(changed))
            destination, receipt = root / (name + ".sqlite"), root / (name + ".json")
            try:
                migration.migrate(source, replay, destination, receipt)
            except AssertionError as error:
                assert not destination.exists() and not receipt.exists()
                results.append({"control": name, "passed": True, "refusal": str(error)})
            else:
                raise AssertionError("accepted invalid control " + name)
        positive = migration.migrate(args.source, args.replay, root / "positive.sqlite", root / "positive.json")
        assert positive["all_other_tables_equal"]
        assert positive["original_67_events_byte_equal"] and positive["original_25_receipts_equal"]
        results.append({"control": "actual_revision67_current_reducer_migration_holds_56_other_tables", "passed": True,
                        "fixture_sha256": positive["fixture_database"]["sha256"]})
    result = {"scope": "Three actual-input offline migration controls; no live/native actions.", "controls": results}
    with Path(args.output).open("x") as output:
        json.dump(result, output, indent=2)
        output.write("\n")


if __name__ == "__main__":
    main()
