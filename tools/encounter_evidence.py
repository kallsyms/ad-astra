#!/usr/bin/env python3
"""Join retail requests and decoded native observations without inferring causes.

The replay's evidence field is decoded before candidate admission. A candidate's
own event dispatch is never used to establish retail quota exhaustion. Adjacent
request batches are descriptive, not automatically predecessor/successor gates.
"""
import argparse
from collections import defaultdict
import json
from pathlib import Path

from encounter_audio_evidence import controller_matches, read_json as read_audio_json
from encounter_workbench import catalog_names, positive_requests, sha256, write_json


def quota_events(reference, evidence):
    requests = [dict(row, kind="authority", order=index) for index, row in enumerate(reference["timeline"]) if row["family"] == 1]
    observations = [dict(row, kind="feedback", order=index) for index, row in enumerate(evidence) if row["family"] == 1]
    # Preserve occurrence ordering within a message; equal clocks alone do not
    # establish causality. Reference and native rows carry their actual frame.
    # Record indices restart in each BAP message. Several messages can share
    # one TCP capture frame, so sorting by record_index would reorder evidence.
    rows = sorted(requests + observations, key=lambda r: (r["time_us"], r["frame"], r["order"]))
    retained, demand, saturated, result = {}, {}, set(), []
    for row in rows:
        key, value = row["key"], row["state"]
        if row["kind"] == "authority":
            demand[key] = value
            continue
        previous = retained.get(key, {})
        generation = value.get("Generation")
        if generation is not None and generation != previous.get("generation"):
            previous = {"generation": generation}
        if row["sequence"] <= previous.get("sequence", 0):
            continue
        previous["sequence"] = row["sequence"]
        counts = value.get("ConsumedByTemplate")
        if counts is not None:
            previous["consumed"] = counts
        retained[key] = previous
        quota = demand.get(key, {})
        expected = quota.get("counts")
        qualified = (expected and all(count >= 0 for count in expected) and any(expected)
                     and previous.get("generation") is not None
                     and previous["generation"] == quota.get("generation"))
        consumed = previous.get("consumed")
        complete = bool(qualified and consumed is not None and len(consumed) >= len(expected)
                        and all(used >= wanted for used, wanted in zip(consumed, expected)))
        identity = (key, quota.get("generation"), tuple(expected or []))
        first = complete and identity not in saturated
        if first:
            saturated.add(identity)
        if counts is not None or first:
            result.append(dict(kind="quota", key=key, name=row["name"], time_us=row["time_us"],
                               frame=row["frame"], input=row["input"], sequence=row["sequence"],
                               generation=previous.get("generation"), demand_generation=quota.get("generation"),
                               requested=expected, consumed=consumed, qualified=bool(qualified),
                               first_saturation=first))
    return result


def build(reference, candidate, names, audio_ledger=None):
    events = quota_events(reference, candidate.get("evidence", []))
    batches = defaultdict(list)
    for rows in positive_requests(reference["timeline"], reference["origin_us"]).values():
        for row in rows:
            event = {key: row[key] for key in ("time_us", "frame", "key", "name", "state", "observation")}
            event["kind"] = "retail_request"
            events.append(event)
            batches[row["time_us"]].append(event)
    for row in reference["timeline"]:
        if row["family"] == 5 and row["time_us"] >= reference["origin_us"]:
            events.append(dict(kind="presentation_state", **{k: row[k] for k in ("time_us", "frame", "key", "name", "state", "observation")}))
    for row in candidate.get("evidence", []):
        if row["family"] == 4:
            events.append(dict(row, kind="object_feedback", name=names.get(row["key"], row["key"])))
    for row in candidate.get("incidents", []):
        event = dict(row)
        # Admission is candidate-dependent and stays labelled. Native payload
        # identity/position/classification precede that decision.
        event["kind"] = "incident"
        event["incident_kind"] = row.get("kind", "unresolved")
        event["candidate_admission"] = event.pop("status")
        event["candidate_phase"] = event.pop("phase")
        events.append(event)
    events.sort(key=lambda row: (row["time_us"], row["frame"]))
    for index, row in enumerate(events):
        row["id"] = f"e{index:03d}"
        row["relative_seconds"] = (row["time_us"] - reference["origin_us"]) / 1e6
    transitions = []
    times = sorted(batches)
    for start, finish in zip(times, times[1:]):
        previous = batches[start]
        saturation = []
        for request in previous:
            matches = [event for event in events if event["kind"] == "quota"
                       and event["key"] == request["key"] and event["first_saturation"]
                       and event["generation"] == request["state"].get("generation")
                       and event["requested"] == request["state"].get("counts")
                       and start <= event["time_us"] < finish]
            saturation.append(matches[0] if matches else None)
        exhausted = max(event["time_us"] for event in saturation) if all(saturation) else None
        transitions.append(dict(previous_requests=[event["name"] for event in previous],
                                next_requests=[event["name"] for event in batches[finish]],
                                saturation_evidence=[event["id"] if event else None for event in saturation],
                                full_quota_time_us=exhausted, next_request_time_us=finish,
                                residual_seconds=(finish-exhausted)/1e6 if exhausted is not None else None,
                                intervening=[event["id"] for event in events
                                             if (exhausted if exhausted is not None else start) < event["time_us"] < finish]))
    report = dict(format_version=1, origin_us=reference["origin_us"], events=events, transitions=transitions,
                limits=["Adjacent request batches do not establish a causal prerequisite.",
                        "Intervening events are selected decoded ledger features, not every packet or input; an empty list does not prove inactivity.",
                        "Quota saturation is not an actor-death witness.",
                        "Combat observations have not been joined to squad lifetimes.",
                        "Object feedback and presentation state do not prove visible animation or audible playback.",
                        "Candidate admission status is separate from the observed retail action.",
                        "This fixture assumes one admitted scene; resets/reconnections need a new scope."])
    if audio_ledger is not None:
        # Keep each recording clock separate. A controller identity joins the
        # ledgers without inventing a video-to-capture time transformation.
        report["audio"] = audio_ledger
        report["audio_controller_links"] = [dict(
            audio_observation_id=observation["id"],
            packet_event_ids=[event["id"] for event in events
                if event["kind"] == "presentation_state"
                and any(controller_matches(binding, event)
                        for binding in observation["controller_candidates"])],
            relationship="controller source identity only; clocks unregistered")
            for observation in audio_ledger["audio_observations"]]
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    assemble = commands.add_parser("build")
    assemble.add_argument("--reference", type=Path, required=True)
    assemble.add_argument("--candidate", type=Path, required=True)
    assemble.add_argument("--catalog", type=Path, required=True)
    assemble.add_argument("--out", type=Path, required=True)
    assemble.add_argument("--audio-ledger", type=Path, help="immutable audio/video ledger; its recording clocks stay separate")
    query = commands.add_parser("query")
    query.add_argument("--ledger", type=Path, required=True)
    query.add_argument("--start", type=float, required=True, help="relative seconds, inclusive")
    query.add_argument("--end", type=float, required=True, help="relative seconds, inclusive")
    query.add_argument("--kind", action="append", default=[])
    args = parser.parse_args()
    if args.command == "build":
        report = build(json.loads(args.reference.read_text()), json.loads(args.candidate.read_text()), catalog_names(args.catalog),
                       read_audio_json(args.audio_ledger) if args.audio_ledger else None)
        report["source_sha256"] = {name: sha256(getattr(args, name)) for name in ("reference", "candidate", "catalog")}
        if args.audio_ledger:
            report["source_sha256"]["audio_ledger"] = sha256(args.audio_ledger)
        write_json(args.out, report)
        print(json.dumps(report["transitions"]))
    else:
        if args.end < args.start:
            parser.error("end must not precede start")
        report = json.loads(args.ledger.read_text())
        events = [event for event in report["events"] if args.start <= event["relative_seconds"] <= args.end
                  and (not args.kind or event["kind"] in args.kind)]
        print(json.dumps(dict(events=events, limits=report["limits"]), indent=2))


if __name__ == "__main__":
    main()
