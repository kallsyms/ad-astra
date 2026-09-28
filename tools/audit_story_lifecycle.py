#!/usr/bin/env python3
"""Reconstruct retail control state across every preceding S05 delta.

Compare it with a current adapter's emitted reset/re-entry snapshots. No retail
state is supplied to generation. Missing constructor values remain unknown;
this tool does not normalize them to captured values.
"""
import argparse
import copy
import hashlib
import json
from pathlib import Path

from analyze_story_sensors import frames, sensor_records
from audit_guardian_dispatch import differences
from audit_mission_scenes import decoded, key
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from analyze_bap7b_capture import parse_bap7b_payload


TARGETS = {"4786c0e0:16:3", *(f"ff4a0c1a:32:{index}" for index in (0, 3, 6, 9))}
MILESTONES = {"setup": 44769, "ready": 45091, "arrive": 46312,
              "ghost-start": 46312, "ghost-activate": 46312, "ghost-sense": 46423,
              "hive": 46849, "wizard": 51481, "countdown": 53386,
              "completion-retry": 53386}


def merge(old, update):
    if isinstance(update, dict) and "present" in update:
        if not update["present"]:
            return copy.deepcopy(old) if old is not None else copy.deepcopy(update)
        result = copy.deepcopy(update)
        result["value"] = merge(old.get("value") if isinstance(old, dict) else None, update["value"])
        return result
    if isinstance(update, list):
        # Target objective waypoints are fixed10; counted parameter lists use
        # the explicit transmitted count. No inactive-tail regrowth is modeled.
        previous = old if isinstance(old, list) else []
        return [merge(previous[index] if index < len(previous) else None, value)
                for index, value in enumerate(update)]
    return copy.deepcopy(update)


def consume(state, record, native):
    value = decoded(record, native)
    identity = key(record)
    if value["authority_reset"]:
        state[identity] = None  # native constructor, not a captured baseline
    if value["authority_present"]:
        state[identity] = merge(state.get(identity), value["authority"])
    return value


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("generated", type=Path)
    parser.add_argument("capture", type=Path)
    parser.add_argument("--elf", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    state, history, checkpoints = {}, [], {}
    wanted = sorted(set(MILESTONES.values()))
    for connection, row in frames(args.capture):
        if connection != 9 or row["id"] != 9:
            continue
        order = row["frame_order"]
        while wanted and wanted[0] < order:
            checkpoints[wanted.pop(0)] = copy.deepcopy(state)
        if order > max(MILESTONES.values()):
            break
        payload = bytes.fromhex(row["payload_hex"])
        if int.from_bytes(payload[9:13], "big") != 5:
            continue
        for record in sensor_records(payload[17:], True)["records"]:
            if key(record) not in TARGETS:
                continue
            before = copy.deepcopy(state.get(key(record)))
            wire = consume(state, record, native)
            history.append(dict(frame=order, key=key(record), bits=record["bits"], sha256=record["sha256"],
                                reset=wire["authority_reset"], authority_present=wire["authority_present"],
                                changes=differences(before, state.get(key(record)))))
    for remaining in wanted:
        checkpoints[remaining] = copy.deepcopy(state)
    comparisons = []
    source_rows = [json.loads(line) for line in args.generated.read_text().splitlines()]
    setup = next(row for row in source_rows if row["kind"] == "setup")
    resource_publications = []
    for row in source_rows:
        if row["kind"] != "output" or row["stream"] != "main":
            continue
        for message in row["messages"]:
            if message["id"] != 0x7b:
                continue
            for parent in parse_bap7b_payload({}, bytes.fromhex(message["payload_hex"])):
                if parent.parent_key != int(setup["account_key"], 16):
                    raise ValueError("queued resource publication uses another account parent")
                children = []
                for child in parent.children:
                    if child.token == 0xeb4b8439 and child.key != int(setup["character_key"], 16):
                        raise ValueError("queued selected-character child uses another character")
                    children.append(dict(token=f"{child.token:08x}", key=f"{child.key:016x}", bytes=len(child.payload)))
                resource_publications.append(dict(stage=row["stage"], type=parent.parent_type,
                                                  parent=f"{parent.parent_key:016x}", children=children))
    for row in source_rows:
        if row["kind"] != "snapshot":
            continue
        generated, records = {}, []
        for record in sensor_records(bytes.fromhex(row["reentry_hex"]), True)["records"]:
            if key(record) in TARGETS:
                wire = consume(generated, record, native)
                records.append(dict(key=key(record), bits=record["bits"], sha256=record["sha256"], reset=wire["authority_reset"]))
        reference = checkpoints[MILESTONES[row["stage"]]]
        comparisons.append(dict(stage=row["stage"], reference_frame=MILESTONES[row["stage"]],
                                generated_records=records, persisted_state=row["state"]["state"],
                                award_found=row["award_found"], award=row["award"], progressions=row["progressions"],
                                reference=reference, generated=generated,
                                differences=differences(reference, generated)))
    result = dict(capture_sha256=hashlib.sha256(args.capture.read_bytes()).hexdigest(),
                  generated_sha256=hashlib.sha256(args.generated.read_bytes()).hexdigest(),
                  setup=setup, resource_publications=resource_publications, retail_transitions=history, comparisons=comparisons,
                  limits=["Single independent retail story run; other derivatives are not independent.",
                          "Domain-event inputs exercise the real durable adapter/projector, not full wire admission/readiness.",
                          "Authority absent on native reset is unknown constructor state, not silently copied from retail.",
                          "Array shrink/regrow outside the fixed waypoint and parameter shapes is not modeled."])
    args.output.write_text(json.dumps(result, indent=2)+"\n")
    for row in comparisons:
        print(row["stage"], "differences", len(row["differences"]), "phase", row["persisted_state"].get("phase"), "award", row["award_found"])


if __name__ == "__main__":
    main()
