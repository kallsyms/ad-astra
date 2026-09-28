#!/usr/bin/env python3
"""Summarize cross-destination admission without normalizing wire differences.

Inputs are TestOfflineDestinationAdmissionCorpus JSONL and optional real-handler
JSONL. Direct solo initialization is not a reconstruction of occupied rooms.
"""
import argparse
import hashlib
import json
from pathlib import Path

from audit_guardian_dispatch import differences
from audit_selected_admission import dispatch_comparison, stream_summary


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def relative_source(path):
    return "captures/" + path.split("/captures/", 1)[1]


def summarize_stream(stream, initial=False):
    result = stream_summary(stream)
    records = stream.get("records", [])
    result["record_count"] = len(records)
    result["records"] = []
    for record in records:
        if "scoreboard" not in record:
            continue
        result["records"].append(record if initial else {
            key: value for key, value in record.items() if key != "scoreboard"
        })
    # Full record boundaries and fields remain in the hashed source audit.
    result["record_scope"] = "scoreboards only; raw data retains later sparse presence/reset fields"
    return result


def summarize(before, after):
    previous = {(relative_source(row["source"]), row["connection"]): row
                for row in (json.loads(line) for line in before.read_text().splitlines())}
    results = []
    for row in (json.loads(line) for line in after.read_text().splitlines()):
        source = relative_source(row["source"])
        old = previous[(source, row["connection"])]
        membership = row["reference_membership"]
        connected = membership["masks"][0] or 0
        slot_roster = [dict(slot=player["slot"], character=player["identity"]["CharacterKey"])
                       for player in membership["players"] if connected & (1 << player["slot"])]
        entry = dict(source=source, source_sha256=row["sha256"], connection=row["connection"],
                     join_frame=row["join_frame"], join_character=row["join"]["Identity"]["CharacterKey"],
                     captured_service_token=row["join"]["ServiceToken"],
                     activity_index=row["reference_global"]["ActiveActivityIndex"],
                     supported=row.get("supported", False), inferred_role=row.get("inferred_role"),
                     connected_slot_roster=slot_roster, reference_kinds=row["reference_kinds"],
                     reference_sensors=[dict(frame=item["frame"], stream=summarize_stream(item["stream"], i == 0))
                                        for i, item in enumerate(row["reference_sensors"])])
        if "generated_initial" in row:
            entry.update(comparison_scope="direct solo helper; shared historical roster is not reconstructed",
                         before_initial=summarize_stream(old["generated_initial"], True),
                         after_initial=summarize_stream(row["generated_initial"], True),
                         after_initial_differences=differences(row["reference_sensors"][0]["stream"], row["generated_initial"]),
                         after_publication=[summarize_stream(stream) for stream in row.get("generated_publication", [])])
        for key in ("generation_error", "publication_error"):
            if key in row:
                entry[key] = row[key]
        results.append(entry)
    return results


def summarize_dispatch(path):
    result = dispatch_comparison(path)
    attempted = result.pop("inputs_executed")
    result["inputs_attempted"] = attempted
    result["inputs_accepted"] = attempted - len(result["errors"])
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("before", type=Path)
    parser.add_argument("after", type=Path)
    parser.add_argument("--dispatch", type=Path, action="append", default=[])
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = dict(before_sha256=digest(args.before), after_sha256=digest(args.after),
                  admissions=summarize(args.before, args.after),
                  dispatch=[summarize_dispatch(path) for path in args.dispatch])
    args.output.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
