#!/usr/bin/env python3
"""Inspect retained actor/squad authority in an actual-handler offline audit.

This is an opt-in differential report, not a server-state fixture. It preserves
whole S05 record inventories and the raw target records. Constructor defaults
which were not transmitted stay missing; they are not silently normalized.
"""
import argparse
import copy
import hashlib
import json
from pathlib import Path

from audit_guardian_dispatch import differences, structure

ACTOR = ("9243dffb", 2, 5)
SQUAD = ("9243dffb", 1, 14)


def merge_fields(old, update):
    """Merge presence-gated schema fields, preserving explicitly sent zero."""
    result = copy.deepcopy(old)
    for key, value in update.items():
        if isinstance(value, dict) and isinstance(result.get(key), dict):
            result[key] = merge_fields(result[key], value)
        else:
            result[key] = copy.deepcopy(value)
    return result


def merge_actor(old, update):
    result = merge_fields(old, update)
    if "commands" in update:
        entries = update["commands"]["entries"]
        previous = old.get("commands", {}).get("entries", [])
        result["commands"]["entries"] = [
            copy.deepcopy(entry if entry is not None else
                          previous[index] if index < len(previous) else None)
            for index, entry in enumerate(entries)
        ]
    return result


def timeline(messages):
    retained = {}
    events = []
    for location, message in messages:
        if message["decoded"].get("selected_kind") != 5:
            continue
        decoded = structure(message)
        stream = decoded.get("sensor_stream", {})
        targets = []
        for record in stream.get("records", []):
            key = (record["key"], record["variant"], record["index"])
            if key not in (ACTOR, SQUAD):
                continue
            name = "actor" if key == ACTOR else "squad"
            if key == ACTOR:
                value = record["actor"]
                authority = value.get("authority", {})
            else:
                value = decoded.get("state", {}).get("9243dffb:1:14", {})
                authority = value.get("fields", {})
            if not value.get("authority_present"):
                continue
            old = {} if value["authority_reset"] else retained.get(name, {})
            current = merge_actor(old, authority) if name == "actor" else merge_fields(old, authority)
            retained[name] = current
            targets.append(dict(name=name, record=record, wire=value,
                                changes=differences(old, current)))
        if targets:
            events.append(dict(**location, context=message["context"],
                               payload_sha256=hashlib.sha256(bytes.fromhex(message["payload_hex"])).hexdigest(),
                               stream={key: value for key, value in stream.items() if key != "records"},
                               records=[{key: record[key] for key in ("key", "variant", "index", "bits", "sha256")}
                                        for record in stream["records"]],
                               targets=targets, retained=copy.deepcopy(retained)))
    return events


def checkpoints(events):
    result = {}
    for event in events:
        state = event["retained"]
        actor = state.get("actor", {})
        commands = actor.get("commands", {})
        passengers = actor.get("passengers", {})
        counts = state.get("squad", {}).get("3", {}).get("children", {}).get("1", {}).get("children", {})
        demand = [counts.get(str(index), {}).get("value") for index in range(2)]
        if passengers.get("cohort_generation") == 1:
            if passengers.get("squads") and demand == [32771, 32769]:
                result.setdefault("loaded", event)
            if (not passengers.get("squads") and commands.get("revision") == 2
                    and state.get("squad", {}).get("16", {}).get("value") == 3):
                result.setdefault("unloaded", event)
    return result


def audit(path):
    rows = [json.loads(line) for line in path.read_text().splitlines()]
    references = [(dict(frame=row["frame_order"], timestamp=row["timestamp"]), row)
                  for row in rows if row["kind"] == "reference_output"]
    generated = [(dict(batch=row["batch"], input=row["input"], elapsed_ns=row["elapsed_ns"], message_index=index), message)
                 for row in rows if row["kind"] == "output_batch" and row["stream"] == "activity"
                 for index, message in enumerate(row["messages"]) if message["id"] == 9]
    reference_events, generated_events = timeline(references), timeline(generated)
    left, right = checkpoints(reference_events), checkpoints(generated_events)
    comparisons = {}
    for name in sorted(left.keys() | right.keys()):
        if name in left and name in right:
            comparisons[name] = dict(reference=left[name], generated=right[name],
                                     differences=differences(left[name]["retained"], right[name]["retained"]))
        else:
            comparisons[name] = dict(reference_found=name in left, generated_found=name in right)
    return dict(audit_sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                setup=next(row for row in rows if row["kind"] == "setup"),
                reference_events=reference_events, generated_events=generated_events,
                checkpoints=comparisons,
                limits=["Unknown constructor defaults remain missing, even where retail explicitly publishes them.",
                        "Missing optional command entries retain their previous slot; vector count bounds active entries.",
                        "This report reconstructs active command slots; inactive storage across shrink/regrow is covered by separate behavior regressions.",
                        "A command revision is not an authority reset.",
                        "Final retained values do not establish equal record grouping or callback timing.",
                        "Counterfactual captured input does not prove live gameplay acceptance."])


def compact_report(result):
    result = copy.deepcopy(result)
    for name in ("reference_events", "generated_events"):
        result[name] = [event for event in result[name]
                        if any(target["changes"] or target["wire"]["authority_reset"]
                               for target in event["targets"])]
        for event in result[name]:
            del event["retained"]
    result["limits"].append("Compact timeline omits unchanged authority publications; full audit hash identifies the complete stream.")
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("audit", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--compact", action="store_true", help="retain changed publications and checkpoint state")
    args = parser.parse_args()
    result = audit(args.audit)
    if args.compact:
        result = compact_report(result)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({name: value.get("differences", value) for name, value in result["checkpoints"].items()}))


if __name__ == "__main__":
    main()
