#!/usr/bin/env python3
"""Recompute the closed AIObjective reference contrast from its original native samples."""
import argparse
import collections
import hashlib
import json
import math
from pathlib import Path


def pin(path):
    return dict(path=str(path), bytes=path.stat().st_size,
                sha256=hashlib.sha256(path.read_bytes()).hexdigest())


def positions(sample):
    return {row["owner"]: row["position"]
            for row in sample["member_positions"]["targets"]}


def goals(sample):
    return {row["owner"]: row for row in sample["member_goals"]}


def distance_to_bounds(position, areas):
    x, y, _ = position
    return min(math.hypot(max(area["minimum"][0] - x, 0, x - area["maximum"][0]),
                          max(area["minimum"][1] - y, 0, y - area["maximum"][1]))
               for area in areas)


def selected(sample):
    return {name: sample[name] for name in (
        "start_unix", "end_unix", "process", "guardian", "members", "authority",
        "authority_raw_hex", "cached_ref", "cached_selector", "cached_attachment",
        "selected_area_set_handle", "selected_area_set_index", "selected_area_slot",
        "assignment_matches_cached_row", "row_chains", "member_goals", "member_positions",
        "tick", "completed_buffer_sequence", "parents", "parent_entries")}


def analyze(root):
    block = root / "evidence/reference-actual083"
    result = json.loads((block / "result.json").read_text())
    source = json.loads((root / "local-tools/source001.json").read_text())
    raw = (block / "samples.jsonl").read_bytes().splitlines()
    originals = [(number, line, json.loads(line)) for number, line in enumerate(raw, 1)]
    samples = [(number, line, row) for number, line, row in originals if row.get("status") == "sample"]
    by_start = {row["start_unix"]: (number, line) for number, line, row in samples}
    baseline = samples[0][2]
    expected = dict(baseline["authority"])
    expected.pop("AIObjective")
    for _, _, row in samples:
        authority = dict(row["authority"])
        authority.pop("AIObjective")
        assert authority == expected
        assert row["process"] == baseline["process"]
        assert row["guardian"] == baseline["guardian"]
        assert row["members"] == baseline["members"]

    def original(row):
        number, line = by_start[row["start_unix"]]
        return dict(line=number, line_sha256=hashlib.sha256(line).hexdigest(), sample=selected(row))

    holds = []
    for hold in result["holds"]:
        # The caller polls faster than the sampler. Repeated observations in
        # its hold list are not additional independent native reads.
        unique = list({row["start_unix"]: row for row in hold["samples"]}.values())
        first, last = unique[0], unique[-1]
        start_positions, end_positions = positions(first), positions(last)
        assert all(row["cached_attachment"] == 4 and row["cached_selector"] == 6 for row in unique)
        movement = []
        for owner, start in start_positions.items():
            movement.append(dict(
                owner=owner, start=start, end=end_positions[owner],
                endpoint_distance_metres=math.dist(start, end_positions[owner]),
                maximum_displacement_metres=max(math.dist(start, positions(row)[owner]) for row in unique),
                maximum_adjacent_sample_jump_metres=max(
                    math.dist(positions(left)[owner], positions(right)[owner])
                    for left, right in zip(unique, unique[1:])),
                start_horizontal_B_bounds_distance=distance_to_bounds(start, next(parent["areas"] for parent in source["parents"] if parent["binding"]["index"] == 20)),
                end_horizontal_B_bounds_distance=distance_to_bounds(end_positions[owner], next(parent["areas"] for parent in source["parents"] if parent["binding"]["index"] == 20))))
        holds.append(dict(label=hold["label"], requested_seconds=hold["seconds"],
                          caller_observations=len(hold["samples"]), independent_samples=len(unique),
                          start_unix=first["start_unix"], end_unix=last["end_unix"],
                          selected_sets=dict(collections.Counter(row["selected_area_set_index"] for row in unique)),
                          cached_references=dict(collections.Counter(row["cached_ref"]["Index"] for row in unique)),
                          all_assignments_match=all(row["assignment_matches_cached_row"] for row in unique),
                          movement=movement, first=original(first), last=original(last), originals=hold["originals"]))

    transitions = []
    for write in result["writes"]:
        stamp = write["frame"]["frame_ts"]
        target = write["decoded"]["AIObjective"]["Index"]
        before = [row for _, _, row in samples if row["end_unix"] < stamp][-1]
        after = [row for _, _, row in samples if row["start_unix"] >= stamp]
        applied = next(row for row in after if row["cached_ref"]["Index"] == target
                       and row["assignment_matches_cached_row"])
        old_goals = goals(before)
        members = []
        for owner, position in positions(before).items():
            accepted = next((row for row in after
                             if goals(row)[owner]["accepted_target_pair"] != old_goals[owner]["accepted_target_pair"]), None)
            moved = next((row for row in after if math.dist(positions(row)[owner], position) > .25), None)
            members.append(dict(owner=owner, prior_accepted_pair=old_goals[owner]["accepted_target_pair"],
                                first_changed_pair=original(accepted) if accepted else None,
                                first_displacement_over_quarter_metre=original(moved) if moved else None))
        transitions.append(dict(action=write["action"], written_frame=write["frame"], decoded=write["decoded"],
                                receipt=write["receipt"], before=original(before), first_applied=original(applied),
                                first_applied_sample_start_minus_write_seconds=applied["start_unix"] - stamp,
                                first_applied_sample_end_minus_write_seconds=applied["end_unix"] - stamp,
                                members=members))
    return dict(
        status=result["status"], accepted_step=result["accepted_step"], uncertain=result["uncertain"],
        native_read_rows=len(samples), diagnostic_rows=dict(collections.Counter(row.get("status") for _, _, row in originals
                                                                            if row.get("status") != "sample")),
        process=baseline["process"], guardian=baseline["guardian"], members=baseline["members"],
        held_authority=expected, all_other_authority_members_and_process_unchanged=True,
        baseline_distances=result["baseline_distances"], fresh_pre_B_distances=result["fresh_pre_B_distances"],
        fresh_pre_B_sample_end_unix=result["fresh_pre_B_sample_end_unix"],
        holds=holds, transitions=transitions,
        original_inputs=[pin(block / name) for name in ("result.json", "samples.jsonl", "continuous.mkv", "recorder-process.json")],
        limits=["Opaque accepted target pairs are not named navigation goals or attack classes.",
                "AABB distance does not establish polygon, navmesh or safe-player applicability.",
                "Held selector6 and attachment4 with synthetic parent20 row4 does not prove selector irrelevance; that row authors selector7.",
                "Native relocation includes adjacent sample jumps over100m; continuous walking, nav-path meaning and all-five visual identity are not claimed.",
                "Caller hold polling duplicates are explicitly deduplicated for native read counts."])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    data = analyze(args.root)
    with args.output.open("x") as stream:
        json.dump(data, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(output=str(args.output), native_read_rows=data["native_read_rows"],
                          holds=[dict(label=h["label"], independent_samples=h["independent_samples"],
                                      endpoint_distances=[round(x["endpoint_distance_metres"], 3) for x in h["movement"]])
                                 for h in data["holds"]])))


if __name__ == "__main__":
    main()
