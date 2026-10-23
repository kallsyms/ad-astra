#!/usr/bin/env python3
"""Evaluate a candidate binary against real inputs and declared action controls.

No model grades its own output. Input deletion/time movement are labelled
counterfactuals, not extra retail recordings. This tool never deploys a server.
"""
import argparse
import copy
import json
from pathlib import Path
import subprocess

from analyze_collection_trial import incident
from encounter_audio_evidence import evaluate as audio_feedback, read_json as read_audio_json
from encounter_evidence import build, quota_events
from encounter_replay_checks import SHIFT_US, relative_outputs
from encounter_workbench import catalog_names, compare, positive_requests, render, sha256, write_json


def action_inputs(request):
    return [row for row in request["inputs"] if row.get("kind") == 18
            and incident(bytes.fromhex(row["schema_hex"]))["events"] == [2805]]


def controls(request):
    actions = action_inputs(request)
    if len(actions) != 1:
        raise ValueError("action-control prototype requires exactly one target-bearing interaction")
    action_id = actions[0]["id"]
    variants = {"baseline": copy.deepcopy(request), "reopen": dict(request, reopen_every_input=True)}
    duplicate = copy.deepcopy(request)
    duplicate["inputs"] = [entry for row in request["inputs"]
                           for entry in [row, dict(row, id=row["id"] + "/duplicate")]]
    variants["duplicate"] = duplicate
    shifted = copy.deepcopy(request)
    shifted["origin_us"] += SHIFT_US
    for row in shifted["inputs"]:
        row["time_us"] += SHIFT_US
    variants["clock-shift"] = shifted
    variants["without-action"] = dict(request, inputs=[row for row in request["inputs"] if row["id"] != action_id])
    for name, timestamp in [("early-action", request["origin_us"] + 1),
                            ("late-action", actions[0]["time_us"] + 30_000_000)]:
        variant = copy.deepcopy(request)
        for row in variant["inputs"]:
            if row["id"] == action_id:
                row["time_us"] = timestamp
        # A stable sort retains BAP message/record order for equal clocks.
        variant["inputs"].sort(key=lambda row: row["time_us"])
        variants[name] = variant
    return variants


def assess(request, results, dependent):
    origin = request["origin_us"]
    normal = relative_outputs(results["baseline"], origin)
    checks = []
    for name, offset in [("duplicate", 0), ("reopen", 0), ("clock-shift", SHIFT_US)]:
        checks.append(dict(id=name, passed=relative_outputs(results[name], origin + offset) == normal))
    actions = results["baseline"].get("incidents", [])
    supported = [row for row in actions if row.get("kind") == "interaction"]
    checks.append(dict(id="recorded_action_admitted", passed=bool(supported) and all(
        row["status"] == "admitted" and row.get("mission_state_changed") for row in supported),
        basis="The candidate must admit the actual owned recorded action and react; this does not establish physical execution."))
    for variant in ["without-action", "early-action"]:
        requested = positive_requests_from_result(results[variant], origin)
        violations = sorted(set(requested) & set(dependent))
        checks.append(dict(id=variant, passed=not violations, violations=violations,
                           basis="Declared post-interaction dependency; not proof every such squad is action-gated in retail."))
    late = results["late-action"]
    late_actions = [row for row in late.get("incidents", []) if row.get("kind") == "interaction" and row["status"] == "admitted"]
    releases = positive_requests_from_result(late, origin)
    follows = bool(late_actions) and all(name in releases and min(releases[name]) >= late_actions[0]["time_us"] for name in dependent)
    checks.append(dict(id="late-action", passed=follows,
                       basis="Moving only the interaction must move its declared dependent release; raw payloads are unchanged."))
    for name, result in results.items():
        if not name.startswith("without-quota-"):
            continue
        admitted = any(row.get("kind") == "interaction" and row["status"] == "admitted"
                       for row in result.get("incidents", []))
        releases = positive_requests_from_result(result, origin)
        violations = sorted(set(releases) & set(dependent))
        checks.append(dict(id=name, passed=not admitted and not violations, violations=violations,
                           basis="Remove the original packet first establishing one declared required quota; the gate must remain inadmissible."))
    return dict(checks=checks, all_declared_checks_pass=all(check["passed"] for check in checks),
                limits=["Early/late action streams are explicit counterfactuals, not physically validated alternative playthroughs.",
                        "VM reopen retains the admitted core; it is not a transport reconnect, scene reset or checkpoint wipe.",
                        "Dependent names are declared hypotheses; passing these controls does not prove their retail causality."])


def positive_requests_from_result(result, origin):
    from encounter_workbench import candidate_timeline
    result_by_name = {}
    for rows in positive_requests(candidate_timeline(result), origin).values():
        for row in rows:
            result_by_name.setdefault(row["name"], []).append(row["time_us"])
    return result_by_name


def quota_controls(request, reference, baseline, required):
    action = action_inputs(request)[0]
    quota = quota_events(reference, baseline.get("evidence", []))
    variants, plan = {}, {}
    for index, name in enumerate(required):
        matches = [row for row in quota if row["name"] == name and row["first_saturation"]
                   and row["time_us"] < action["time_us"]]
        if len(matches) != 1:
            raise ValueError(f"expected one independently decoded pre-action quota saturation for {name}")
        event = matches[0]
        label = f"without-quota-{index}"
        variants[label] = dict(request, inputs=[row for row in request["inputs"] if row["id"] != event["input"]])
        plan[label] = dict(squad=name, removed_input=event["input"], frame=event["frame"],
                           limit="Whole BAP C06 message removed, including collateral records; other messages in the TCP frame remain.")
    return variants, plan


def evaluate(binary, request, reference, catalog, output, dependent, timeout, required=(),
             audio_ledger_path=None, audio_coverage_path=None):
    if output.exists():
        raise ValueError("refusing to overwrite a previous evaluation")
    output.mkdir(parents=True)
    variants = controls(request)
    results = {}

    def run(name, variant):
        input_path, result_path = output / (name + "-input.json"), output / (name + ".json")
        write_json(input_path, variant)
        with result_path.open("w") as stream:
            subprocess.run([str(binary.resolve()), "-input", str(input_path.resolve())], stdout=stream,
                           check=True, timeout=timeout)
        results[name] = json.loads(result_path.read_text())

    run("baseline", variants.pop("baseline"))
    quota_variants, plan = quota_controls(request, reference, results["baseline"], required)
    variants.update(quota_variants)
    write_json(output / "control-plan.json", plan)
    for name, variant in variants.items():
        run(name, variant)
    report = compare(reference, results["baseline"])
    audio = read_audio_json(audio_ledger_path) if audio_ledger_path else None
    ledger = build(reference, results["baseline"], catalog_names(catalog), audio)
    write_json(output / "ledger.json", ledger)
    checks = assess(request, results, dependent)
    checks["quota_probe_plan"] = plan
    write_json(output / "checks.json", checks)
    report["controls"] = checks
    write_json(output / "comparison.json", report)
    render(report, output / "index.html")
    feedback = dict(counts=report["totals"], ordering=report["ordering"]["totals"],
                    presentation=report["presentation"],
                    recorded_actions=report["recorded_actions"], phase=report["candidate_final_state"].get("phase"),
                    requests=[dict(name=row["name"], status=row["status"], timing_status=row["timing_status"],
                                   request_time_delta_ms=row["request_time_delta_ms"]) for row in report["findings"]],
                    controls=checks, transitions=ledger["transitions"], unverified=report["unverified_dimensions"])
    if audio is not None:
        coverage = json.loads(audio_coverage_path.read_text()) if audio_coverage_path else []
        feedback["audio"] = audio_feedback(audio, results["baseline"], coverage)
        feedback["audio"]["provenance"] = dict(ledger_sha256=sha256(audio_ledger_path),
            coverage_sha256=sha256(audio_coverage_path) if audio_coverage_path else None)
    write_json(output / "feedback.json", feedback)
    write_json(output / "provenance.json", dict(binary_sha256=sha256(binary), catalog_sha256=sha256(catalog),
        files={path.name: sha256(path) for path in sorted(output.glob("*.json"))},
        note="Input clocks/deletions are synthetic controls; baseline raw C06/C12 payloads remain unchanged."))
    return feedback


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, required=True)
    parser.add_argument("--input", type=Path, required=True)
    parser.add_argument("--reference", type=Path, required=True)
    parser.add_argument("--catalog", type=Path, required=True)
    parser.add_argument("--out", type=Path, required=True)
    parser.add_argument("--dependent", action="append", required=True)
    parser.add_argument("--require-quota", action="append", default=[], help="declared squad quota required before the recorded action; each gets a separate original-message deletion probe")
    parser.add_argument("--timeout", type=int, default=60)
    parser.add_argument("--audio-ledger", type=Path, help="source-pinned audio observations and controller candidates")
    parser.add_argument("--audio-coverage", type=Path, help="trusted JSON controller watch scope; absent output is unknown outside this scope")
    args = parser.parse_args()
    feedback = evaluate(args.binary, json.loads(args.input.read_text()), json.loads(args.reference.read_text()),
                        args.catalog, args.out, args.dependent, args.timeout, args.require_quota,
                        args.audio_ledger, args.audio_coverage)
    print(json.dumps(dict(counts=feedback["counts"], phase=feedback["phase"], checks=feedback["controls"]["checks"])))


if __name__ == "__main__":
    main()
