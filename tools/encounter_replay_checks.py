#!/usr/bin/env python3
"""Generate and assess bounded replay controls without synthesizing gameplay.

Withholding removes complete recorded packets, so collateral records are also
absent. It tests a declared dependency hypothesis, not retail counterfactuals.
"""
import argparse
import copy
import json
from pathlib import Path

from encounter_workbench import candidate_timeline, positive_requests, sha256, write_json


SHIFT_US = 123456000000


def prepare(request, history, sensor):
    registry, family, index = sensor.split(":")
    identity = dict(key=int(registry, 16), variant=int(family), index=int(index))
    frames = {row["frame_order"] for row in history["changes"] if row["record"]["sensor"] == identity}
    shift = copy.deepcopy(request)
    shift["origin_us"] += SHIFT_US
    for row in shift["inputs"]:
        row["time_us"] += SHIFT_US
    duplicate = copy.deepcopy(request)
    duplicate["inputs"] = []
    for row in request["inputs"]:
        duplicate["inputs"].extend([row, dict(row, id=row["id"] + "/duplicate-probe")])
    withheld = [row for row in request["inputs"] if row["frame"] in frames]
    if not withheld:
        raise ValueError("withheld sensor has no matching input packets")
    variants = dict(baseline=request, **{
        "clock-shift": shift, "duplicate": duplicate,
        "reopen": dict(request, reopen_every_input=True),
        "no-feedback": dict(request, inputs=[]),
        "withheld": dict(request, inputs=[row for row in request["inputs"] if row["frame"] not in frames])})
    provenance = dict(shift_us=SHIFT_US, withheld_sensor=sensor,
                      removed_packet_ids=[row["id"] for row in withheld],
                      packet_counts={name: len(value["inputs"]) for name, value in variants.items()},
                      limits=["Complete packets are withheld, including collateral records.",
                              "No timer ticks, deaths, or other gameplay events are synthesized."])
    return variants, provenance


def relative_outputs(result, origin):
    result = copy.deepcopy(result)
    for row in result["observations"] or []:
        row["time_us"] -= origin
    for row in result["commands"] or []:
        row["time_us"] -= origin
        for key in ("issued_at_unix_milli", "deadline_unix_milli"):
            if row["command"].get(key):
                row["command"][key] -= origin // 1000
    return dict(observations=result["observations"], commands=result["commands"],
                final_state=result["final_state"])


def assess(request, reference, variants, forbidden):
    baseline, duplicate, shift = (variants[name] for name in ("baseline", "duplicate", "clock-shift"))
    origin = request["origin_us"]
    normal = relative_outputs(baseline, origin)
    checks = [dict(id="duplicate_packets", passed=normal == relative_outputs(duplicate, origin),
                   basis="Same packet received twice should not change commands or state."),
              dict(id="durable_vm_reopen", passed=normal == relative_outputs(variants["reopen"], origin),
                   basis="Reopen the real mission VM after every input; retain the admitted core. This does not test transport reconnect or checkpoint reset."),
              dict(id="absolute_clock_shift", passed=normal == relative_outputs(shift, origin + SHIFT_US),
                   basis="Declared encounter should not depend on a particular Unix epoch. State timestamps are not silently normalized.")]
    initial = positive_requests(reference["timeline"], origin)
    allowed = {key for key, rows in initial.items() if rows[0]["time_us"] == origin}
    no_feedback = variants["no-feedback"]
    observed = positive_requests(candidate_timeline(no_feedback), origin)
    checks.append(dict(id="no_feedback", passed=(set(observed) <= allowed and
                       no_feedback["final_state"].get("phase") == request["cutoff"]["phase"] and
                       not no_feedback["final_state"].get("completed")),
                       unexpected_requests=sorted(set(observed) - allowed),
                       basis="Cutoff demand is grounded in retail; no new objective or later demand without further inputs in this zero-duration probe."))
    withheld = variants["withheld"]
    requests = [row for rows in positive_requests(candidate_timeline(withheld), origin).values() for row in rows]
    violations = sorted({row["name"] for row in requests} & set(forbidden))
    checks.append(dict(id="withheld_prerequisite", passed=not violations, violations=violations,
                       forbidden=forbidden, basis="Declared candidate hypothesis only: withheld prerequisite must block these requests. This is not an independently proven retail predicate."))
    return dict(checks=checks, all_declared_checks_pass=all(row["passed"] for row in checks),
                scope="Behavioral controls, not additional retail recordings or full gameplay validation.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    prepare_parser = commands.add_parser("prepare")
    prepare_parser.add_argument("--input", type=Path, required=True)
    prepare_parser.add_argument("--sensor-history", type=Path, required=True)
    prepare_parser.add_argument("--withhold-sensor", required=True)
    prepare_parser.add_argument("--out", type=Path, required=True)
    assess_parser = commands.add_parser("assess")
    assess_parser.add_argument("--input", type=Path, required=True)
    assess_parser.add_argument("--reference", type=Path, required=True)
    assess_parser.add_argument("--results", type=Path, required=True)
    assess_parser.add_argument("--forbid-withheld", action="append", required=True)
    assess_parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    request = json.loads(args.input.read_text())
    if args.command == "prepare":
        history = json.loads(args.sensor_history.read_text())
        if history.get("failures"):
            raise ValueError("sensor history contains decode failures")
        variants, provenance = prepare(request, history, args.withhold_sensor)
        args.out.mkdir(parents=True, exist_ok=True)
        for name, value in variants.items():
            write_json(args.out / (name + ".json"), value)
        provenance["input_sha256"] = sha256(args.input)
        provenance["sensor_history_sha256"] = sha256(args.sensor_history)
        write_json(args.out / "provenance.json", provenance)
    else:
        reference = json.loads(args.reference.read_text())
        names = ("baseline", "duplicate", "clock-shift", "no-feedback", "withheld", "reopen")
        variants = {name: json.loads((args.results / (name + ".json")).read_text()) for name in names}
        report = assess(request, reference, variants, args.forbid_withheld)
        report["result_sha256"] = {name: sha256(args.results / (name + ".json")) for name in names}
        write_json(args.out, report)
        print(json.dumps(report["checks"]))


if __name__ == "__main__":
    main()
