#!/usr/bin/env python3
"""Capture-grounded, offline encounter comparison. No inferred spawn/death events.

Extraction never reads a mission script. Replay uses encounter-replay's actual
mission VM and projection. The HTML is a review aid, not a gameplay validator.
"""
import argparse
from collections import Counter, defaultdict
import gzip
import hashlib
import json
from pathlib import Path

from analyze_story_sensors import sensor_records
from capture_presentation_timeline import observations, sequence_authority
from offline_actor_record import schema_fields
from verify_bubble_roundtrip import Bits


def sha256(path):
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(block)
    return digest.hexdigest()


def write_json(path, value):
    path.write_text(json.dumps(value, indent=2) + "\n")


def squad_authority(record, previous):
    """Decode native fields, retaining sparse demand; validate the whole record."""
    reader = Bits(bytes.fromhex(record["payload_hex"]))
    reset, present = bool(reader.u(1)), bool(reader.u(1))
    state = {} if reset else dict(previous or {})
    if present:
        fields = schema_fields(reader, 0x8080071e)
        if fields[3]["present"]:
            count, values = fields[3]["value"]
            if count["value"] != len(values["value"]):
                raise ValueError("squad demand array extent")
            state["counts"] = [entry["value"] - 0x8000 for entry in values["value"]]
        if fields[5]["present"]:
            state["generation"] = fields[5]["value"]
    if reader.u(1):
        reader.u(1)  # Native sensed wrapper flag; intent remains unknown.
        reader.u(1)  # Sensed reset, independent of authority reset.
        if reader.u(1):
            schema_fields(reader, 0x80800357)
        reader.u(32)  # Sensed sequence.
    if reader.pos != record["bits"]:
        raise ValueError(f"squad extent {reader.pos} != {record['bits']}")
    return state


def catalog_names(path):
    names = {}
    if not path.exists() and path.suffix != ".gz":
        gz_path = path.with_suffix(path.suffix + ".gz")
        if gz_path.exists():
            path = gz_path
    if path.suffix == ".gz":
        with gzip.open(path, "rt", encoding="utf-8") as handle:
            data = json.load(handle)
    else:
        data = json.loads(path.read_text())
    for scene in data["scenario"]["scenes"]:
        for sensor in scene["sensors"]:
            key = f"{sensor['key']}:{sensor['variant']}:{sensor['index']}"
            name = sensor["name"]
            if key in names and names[key] != name:
                raise ValueError(f"ambiguous catalog identity {key}")
            names[key] = name
    return names


def extract(args):
    names = catalog_names(args.catalog)
    retained, timeline, inputs, failures = {}, [], [], []
    coverage = Counter()
    cutoff_time = None
    rows = observations(args.input, args.first, args.last, [args.connection])
    for row in rows:
        if row["frame_order"] == args.cutoff:
            cutoff_time = row["timestamp_us"]
        payload = bytes.fromhex(row["payload_hex"])
        if row["id"] not in (8, 9) or len(payload) < 17:
            continue
        kind = int.from_bytes(payload[9:13], "big")
        coverage[f"{'client' if row['id'] == 8 else 'server'}_{kind:02x}"] += 1
        expected = 17 + int.from_bytes(payload[13:17], "big") + (4 if row["id"] == 8 else 0)
        if len(payload) != expected:
            failures.append(dict(frame=row["frame_order"], error="selected envelope extent"))
            continue
        ident = f"c{args.connection}:f{row['frame_order']}:o{row.get('frame_offset', 0)}"
        input_kinds = (6, 18) if args.include_incidents else (6,)
        if row["id"] == 8 and kind in input_kinds and row["frame_order"] >= args.cutoff:
            entry = dict(id=ident, frame=row["frame_order"], time_us=row["timestamp_us"], schema_hex=payload[21:].hex())
            if args.include_incidents:
                entry["kind"] = kind
            inputs.append(entry)
        if row["id"] != 9 or kind != 5:
            continue
        try:
            stream = sensor_records(payload[17:], include_payload=True)
            for index, record in enumerate(stream["records"]):
                family = record["variant"]
                if family not in (1, 5) or (family == 1 and record["key"] != args.registry):
                    continue
                key = f"{record['key']}:{family}:{record['index']}"
                # Connection and native load epoch fence sparse authority.
                scope = (stream.get("epoch"), key)
                previous = retained.get(scope)
                if family == 1:
                    state = squad_authority(record, previous)
                else:
                    _, state = sequence_authority(record)
                    if state is None:
                        continue
                if state == previous:
                    continue
                retained[scope] = state
                timeline.append(dict(id=f"{ident}:r{index}", frame=row["frame_order"],
                    time_us=row["timestamp_us"], epoch=stream["epoch"], key=key, family=family,
                    name=names.get(key, key), state=state,
                    observation="first_observed_state" if previous is None else "authority_change",
                    record=record))
        except (ValueError, IndexError, KeyError) as error:
            failures.append(dict(frame=row["frame_order"], error=str(error)))
    if cutoff_time is None or not inputs:
        raise ValueError("cutoff frame or subsequent C06 inputs missing")
    if failures:
        raise ValueError(f"refusing partial reference: {failures[:5]}")
    args.out.mkdir(parents=True, exist_ok=True)
    reference = dict(format_version=1, scope="retail authority observations, not visible births or audible onset",
        source=dict(path=str(args.input), sha256=sha256(args.input), connection=args.connection,
                    first=args.first, last=args.last, catalog_sha256=sha256(args.catalog)),
        origin_us=cutoff_time, timeline=timeline, coverage=coverage, decode_failures=failures)
    if args.original_pcap:
        reference["source"]["original_pcap"] = dict(path=str(args.original_pcap), sha256=sha256(args.original_pcap))
    write_json(args.out / "retail.json", reference)
    # This explicit prototype premise starts after the fixed-actor opening. It
    # is not an inferred proof of every prior trigger or a full mission replay.
    request = dict(activity_hash=0x53ad8480, activity_type=0x648999f4, scene_index=72,
        origin_us=cutoff_time,
        cutoff_evidence=f"Retail c{args.connection} frame {args.cutoff} requests wave 2. Earlier mission state is a stated cutoff premise; opening is not replayed.",
        cutoff=dict(phase="ambush-2", scene="gatehouse", needsRestore=True, sceneToRestore="gatehouse",
                    rubiconReached=True, mesaReached=True, towerScanned=True,
                    gatehouseReached=True, wallReached=True, clearedAmbushes={"1": True}),
        inputs=[row for row in inputs if row["time_us"] >= cutoff_time])
    if args.include_incidents:
        request["character_key_hex"] = args.character_key_hex
        request["cutoff_evidence"] += f" Character ownership {args.character_key_hex} is an explicit capture-derived premise; transport/session admission is not replayed."
    write_json(args.out / "replay.json", request)
    print(json.dumps(dict(observations=len(timeline), input_packets=len(request["inputs"]), output=str(args.out))))


def candidate_timeline(candidate):
    retained, timeline = {}, []
    for row in candidate.get("observations") or []:
        state = row["state"]
        if row["family"] == 1:
            value = dict(counts=state.get("DesiredMemberCounts"), generation=state.get("Generation"))
        else:
            value = dict(marker=state["Marker"], arguments=state.get("Arguments") or [])
            source = state.get("Source")
            if source is not None:
                value["source"] = dict(registry=f"{source['Registry']:08x}", family=source["Family"], index=source["Index"])
        previous = retained.get(row["key"])
        retained[row["key"]] = value
        if previous != value:
            timeline.append(dict(row, state=value, observation="candidate_intent"))
    return timeline


def positive_requests(timeline, origin):
    """A changed positive demand is a request, never an observed enemy birth."""
    result = defaultdict(list)
    for row in timeline:
        if row["family"] != 1 or row["time_us"] < origin:
            continue
        counts = row["state"].get("counts")
        if counts is not None and any(count > 0 for count in counts):
            result[row["key"]].append(row)
    return result


def request_ordering(expected_by_key, actual_by_key):
    """Compare observed strict precedence; equal-time packets imply no order."""
    anchors = [(key, index, row) for key, rows in expected_by_key.items()
               for index, row in enumerate(rows)
               if row["observation"] != "first_observed_state"]
    findings, totals = [], Counter()
    for first_key, first_index, first in anchors:
        for second_key, second_index, second in anchors:
            if first["time_us"] >= second["time_us"]:
                continue
            first_actual = actual_by_key.get(first_key, [])
            second_actual = actual_by_key.get(second_key, [])
            if first_index >= len(first_actual) or second_index >= len(second_actual):
                status = "unresolved_missing_request"
            else:
                delta = second_actual[second_index]["time_us"] - first_actual[first_index]["time_us"]
                status = "preserved" if delta > 0 else "collapsed" if delta == 0 else "reversed"
            totals[status] += 1
            findings.append(dict(before=first["name"], after=second["name"], status=status,
                                 before_occurrence=first_index, after_occurrence=second_index))
    return dict(totals=totals, findings=findings,
                scope="Observed request precedence in this recording, not a recovered prerequisite predicate.")


def pending_demand(timeline, candidate):
    """Explain positive demand still present at cutoff without declaring a trap."""
    latest = {row["key"]: row for row in timeline if row["family"] == 1}
    squads = candidate["final_state"].get("squads", {})
    pending = []
    for key, row in sorted(latest.items()):
        counts = row["state"].get("counts")
        if not counts or not any(count > 0 for count in counts):
            continue
        witness = squads.get(row["name"], {})
        generation = row["state"].get("generation")
        current = (generation is not None and generation == witness.get("generation")
                   and generation == witness.get("authorityGeneration"))
        consumed = witness.get("consumedByTemplate") if current else None
        shortfall = None
        if consumed is not None and len(consumed) == len(counts):
            shortfall = [max(0, count - used) for count, used in zip(counts, consumed)]
        pending.append(dict(key=key, name=row["name"], requested=counts,
                            generation=generation, current_generation_feedback=current,
                            consumed=consumed, shortfall=shortfall))
    return dict(squads=pending,
                scope="Retained positive demand at the end of this bounded replay; not proof of a live deadlock. Missing binding-name joins remain unknown.")


def presentation_comparison(reference, actual, origin):
    expected, observed = defaultdict(list), defaultdict(list)
    for timeline, groups in [(reference, expected), (actual, observed)]:
        for row in timeline:
            if row["family"] == 5 and row["time_us"] >= origin:
                groups[row["key"]].append(row)
    findings, totals = [], Counter()
    for key in sorted(expected.keys() | observed.keys()):
        left, right = expected[key], observed[key]
        for index in range(max(len(left), len(right))):
            wanted = left[index] if index < len(left) else None
            got = right[index] if index < len(right) else None
            status = "missing_change" if got is None else "unobserved_change" if wanted is None else "matched_state"
            if wanted and got:
                if (wanted["state"]["marker"], wanted["state"].get("arguments") or []) != (got["state"]["marker"], got["state"].get("arguments") or []):
                    status = "different_state"
            totals[status] += 1
            censored = wanted and wanted["observation"] == "first_observed_state"
            imposed = got and got.get("input") == "cutoff-restore"
            findings.append(dict(key=key, name=(wanted or got)["name"], occurrence=index, status=status,
                                 expected=wanted, candidate=got,
                                 source_status=("unmeasured" if not wanted or not got or "source" not in got["state"]
                                                else "matched_reference" if wanted["state"].get("source") == got["state"]["source"]
                                                else "different_reference"),
                                 timing_status="censored" if censored else "imposed_cutoff" if imposed else "observed_change",
                                 request_time_delta_ms=(got["time_us"]-wanted["time_us"])/1000 if wanted and got and not censored and not imposed else None))
    return dict(totals=totals, findings=findings,
                scope="F5 marker/argument changes with a separate context-reference comparison; native tick age, context-source semantics, audio content and audible onset are ungraded.")


def compare(reference, candidate):
    origin = reference["origin_us"]
    actual = candidate_timeline(candidate)
    expected_by_key = positive_requests(reference["timeline"], origin)
    actual_by_key = positive_requests(actual, origin)
    findings, totals = [], Counter()
    for key in sorted(expected_by_key.keys() | actual_by_key.keys()):
        expected, observed = expected_by_key[key], actual_by_key[key]
        for occurrence in range(max(len(expected), len(observed))):
            left = expected[occurrence] if occurrence < len(expected) else None
            right = observed[occurrence] if occurrence < len(observed) else None
            status = "matched_counts" if left and right else "missing_request" if left else "unobserved_request"
            if left and right and left["state"]["counts"] != right["state"]["counts"]:
                status = "different_counts"
            totals[status] += 1
            timing = "unmatched"
            if left and right:
                timing = "censored" if left["observation"] == "first_observed_state" else "observed_change"
                if right["input"] == "cutoff-restore":
                    timing = "imposed_cutoff"
            findings.append(dict(key=key, name=(left or right)["name"], occurrence=occurrence,
                status=status, expected=left, candidate=right,
                timing_status=timing,
                request_time_delta_ms=(right["time_us"]-left["time_us"])/1000 if timing == "observed_change" else None))
    actions = [row for row in candidate.get("incidents", []) if row.get("kind") == "interaction"]
    return dict(format_version=3, origin_us=origin, totals=totals, findings=findings,
        presentation=presentation_comparison(reference["timeline"], actual, origin),
        recorded_actions=dict(observations=actions, totals=Counter(row["status"] for row in actions),
                              scope="Original captured interactions checked against candidate controller admission; changed state is not full physical execution."),
        ordering=request_ordering(expected_by_key, actual_by_key),
        pending_demand=pending_demand(actual, candidate),
        unverified_dimensions=["retail activation predicate", "actual actor births and deaths",
                               "timer semantics", "audible VO/music onset",
                               "physical reachability", "transport/checkpoint recovery",
                               "whole-mission completion"],
        candidate_final_state=candidate["final_state"], candidate_coverage=candidate["coverage"],
        candidate_script_hash=candidate["script_hash"],
        limits=["Count comparison is per-controller occurrence in this one recording; no scalar gameplay score.",
                "First-observed state is censored; it does not establish an activation time.",
                "Cutoff restoration time is imposed. Timing deltas are descriptive, not inferred timers.",
                "Only F1 feedback and explicitly supported owned C12 interactions are dispatched. Unsupported inputs, physical feasibility and full mission completion remain unverified.",
                "F5 marker/argument changes are compared; VO/music onset, context-source semantics and native tick age are not scored.",
                "Reference demand is not fed to candidate logic. Divergent candidate demand can reject later retail feedback.",
                "Quota consumption can include failed placements and non-death retirement. A cleared quota or zero replay kill counter establishes no actor-death claim.",
                "Unobserved requests are absent in this bounded recording, not proven impossible in every playthrough.",
                "Video A/B clocks remain independent; no camera or cross-recording timing alignment is assumed."],
        retail_timeline=reference["timeline"], candidate_timeline=actual,
        candidate_commands=candidate.get("commands", []), candidate_inputs=candidate.get("inputs", []))


def render(report, output):
    template = Path(__file__).with_name("encounter_workbench.html").read_text()
    payload = json.dumps(report).replace("<", "\\u003c").replace("\u2028", "\\u2028").replace("\u2029", "\\u2029")
    output.write_text(template.replace("__REPORT_JSON__", payload))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    extract_parser = commands.add_parser("extract-spire", help="fixed ordinary Iron Line prototype scope")
    extract_parser.add_argument("--input", type=Path, required=True)
    extract_parser.add_argument("--original-pcap", type=Path)
    extract_parser.add_argument("--catalog", type=Path, default=Path("v2/internal/bap/content/gardens-spire_sensor_catalog.json.gz"))
    extract_parser.add_argument("--connection", type=int, default=24)
    extract_parser.add_argument("--registry", default="db9e22b4")
    extract_parser.add_argument("--first", type=int, default=56734)
    extract_parser.add_argument("--cutoff", type=int, default=57203)
    extract_parser.add_argument("--last", type=int, default=58265)
    extract_parser.add_argument("--out", type=Path, required=True)
    extract_parser.add_argument("--include-incidents", action="store_true", help="retain all original C12 inputs alongside C06")
    extract_parser.add_argument("--character-key-hex", help="explicit capture-derived character ownership premise for incident admission")
    score_parser = commands.add_parser("compare")
    score_parser.add_argument("--reference", type=Path, required=True)
    score_parser.add_argument("--candidate", type=Path, required=True)
    score_parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    if args.command == "extract-spire":
        if args.include_incidents:
            try:
                if len(args.character_key_hex or "") != 16 or int(args.character_key_hex, 16) == 0:
                    raise ValueError()
            except (ValueError, TypeError):
                parser.error("--include-incidents requires a nonzero 16-digit --character-key-hex")
        extract(args)
    else:
        report = compare(json.loads(args.reference.read_text()), json.loads(args.candidate.read_text()))
        report["input_sha256"] = dict(reference=sha256(args.reference), candidate=sha256(args.candidate))
        args.out.mkdir(parents=True, exist_ok=True)
        write_json(args.out / "comparison.json", report)
        render(report, args.out / "index.html")
        print(json.dumps(report["totals"]))


if __name__ == "__main__":
    main()
