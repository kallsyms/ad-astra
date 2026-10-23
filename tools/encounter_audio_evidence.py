#!/usr/bin/env python3
"""Preserve audio evidence and compare it with real mission runtime emissions.

Fingerprint offsets extrapolate reference sample zero. They are never treated
as audible onset, sequence activation or a recovered mission predicate. This
module consumes the existing matcher and actual Go runtime outputs; it does not
simulate a mission or grade a candidate's source text as executed behavior.
"""
import argparse
from collections import Counter
import copy
import gzip
import hashlib
import json
import math
from pathlib import Path


LIMITS = [
    "A supported media identity is an observed audible asset, not a server controller activation.",
    "Fingerprint support is not an audible onset interval; reference sample zero is extrapolated.",
    "Shared media, random containers and stems retain all source-qualified controller candidates.",
    "Unmatched or unsearched audio does not prove absent playback.",
    "Video clocks, packet clocks and synthetic runtime-driver clocks are separate unless independently registered.",
    "Runtime output compatibility and declared invariant checks do not prove a retail causal predicate or video timing.",
    "Sequence marker and argument scoring applies only to family5; other keyed families retain ungraded output evidence.",
]


def sha256(path):
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(block)
    return digest.hexdigest()


def read_json(path):
    if path.suffix == ".gz":
        return json.loads(gzip.decompress(path.read_bytes()))
    return json.loads(path.read_text())


def write_json(path, value):
    if path.exists():
        raise ValueError(f"refusing to overwrite {path}")
    path.parent.mkdir(parents=True, exist_ok=True)
    encoded = (json.dumps(value, indent=2) + "\n").encode()
    path.write_bytes(gzip.compress(encoded, mtime=0) if path.suffix == ".gz" else encoded)


def interval(value, label):
    if (not isinstance(value, list) or len(value) != 2
            or any(not isinstance(number, (int, float)) or not math.isfinite(number) for number in value)
            or value[1] < value[0]):
        raise ValueError(f"invalid {label} interval: {value}")
    return value


def provenance(path, kind):
    return dict(kind=kind, path=str(path), sha256=sha256(path))


def controller_identity(row):
    """Prefer a source-qualified key; names are scoped by scene when available."""
    key = row.get("controller_key") or row.get("key")
    if key:
        return ("key", key)
    name = row.get("controller_name") or row.get("name")
    if not name:
        raise ValueError("controller needs a source-qualified key or name")
    return ("name", name, row.get("scene"))


def controller_matches(binding, emitted):
    wanted, actual = controller_identity(binding), controller_identity(emitted)
    # A known source key cannot borrow identity from a matching display name.
    # Names-only drivers need a trusted keyed adapter before scoring against
    # installed source-qualified controllers.
    if wanted[0] == "key" or actual[0] == "key":
        return wanted == actual
    name = binding.get("controller_name") or binding.get("name")
    other = emitted.get("controller_name") or emitted.get("name")
    if not name or name != other:
        return False
    return bool(binding.get("scene") and emitted.get("scene")
                and binding["scene"] == emitted["scene"])


def keyed_controller_family(row):
    """Return None for names, -1 for malformed keys, or the explicit family."""
    key = row.get("controller_key") or row.get("key")
    if not key:
        return None
    if not isinstance(key, str):
        return -1
    parts = key.split(":")
    try:
        if len(parts) != 3 or not parts[0] or int(parts[0], 16) < 0 or int(parts[2]) < 0:
            return -1
        family = int(parts[1])
    except ValueError:
        return -1
    return family if 0 <= family <= 126 else -1


def sequence_controller(row):
    # Existing scene-qualified names-only inputs retain their legacy contract.
    # An explicit non-F5 key cannot borrow that contract from marker fields.
    return keyed_controller_family(row) in (None, 5)


def compact_controllers(binding):
    # Full package scope/placement/subtitle provenance is retained once in
    # source_bindings; repeating it for every peak obscures the evidence.
    fields = ("key", "registry", "index", "name", "scene", "catalog", "sequence_resource",
              "component", "action_index", "action_role", "action_delay_seconds", "descriptor", "event_id",
              "secondary_event_id", "media_event_role_unresolved", "media_event_path_verified",
              "native_audio_transition", "media_event_path_provenance")
    return [{key: row[key] for key in fields if key in row} for row in binding.get("controllers", [])]


def build(bundle, matches, reviews=None, source_provenance=(), native_argument_semantics=None):
    """Join immutable source facts, matcher candidates and explicit reviews.

    matches maps recording IDs to original audio_landmark_match.py reports.
    Reviews select identity hypotheses only; they cannot set server cue times.
    """
    reviews = reviews or {}
    references = {}
    for row in bundle.get("references", []):
        name = row["reference"]
        if name in references:
            raise ValueError(f"duplicate reference in bundle: {name}")
        references[name] = row
    decisions = {}
    for row in reviews.get("decisions", []):
        key = (row["recording_id"], row["reference"], row["peak_index"])
        if key in decisions or row["status"] not in ("supported", "rejected", "unresolved"):
            raise ValueError(f"duplicate or invalid review: {key}")
        if not row.get("reason"):
            raise ValueError(f"review lacks reason: {key}")
        decisions[key] = row
    review_recordings = {row["id"]: copy.deepcopy(row) for row in reviews.get("recordings", [])}
    if len(review_recordings) != len(reviews.get("recordings", [])):
        raise ValueError("duplicate reviewed recording ID")
    events = copy.deepcopy(reviews.get("events", []))
    event_ids = set()
    for event in events:
        if event["id"] in event_ids or event["recording_id"] not in (set(matches) | set(review_recordings)):
            raise ValueError(f"duplicate event or unknown recording: {event['id']}")
        event_ids.add(event["id"])
        interval(event["interval_seconds"], "video event")
    observations, used_reviews, recordings = [], set(), []
    for recording_id, report in sorted(matches.items()):
        recording = dict(review_recordings.pop(recording_id, {}))
        recording.update(dict(id=recording_id, clock="query PCM sample zero in seconds",
            query=report["query"], query_sha256=report["query_sha256"],
            duration_seconds=report["query_duration_seconds"],
            parameters=copy.deepcopy(report["parameters"]),
            dependency_sources=copy.deepcopy(report.get("dependency_sources", {}))))
        recordings.append(recording)
        seen = set()
        for reference in report["references"]:
            name = reference["reference"]
            if name in seen:
                raise ValueError(f"duplicate matcher reference: {recording_id}/{name}")
            seen.add(name)
            binding = references.get(name, {})
            if binding.get("sha256") and binding["sha256"] != reference["sha256"]:
                raise ValueError(f"reference WAV hash mismatch: {recording_id}/{name}")
            # A zero-peak search is retained as unmatched, never discarded.
            peaks = reference.get("peaks", [])
            for peak_index, peak in enumerate(peaks or [None]):
                key = (recording_id, name, peak_index)
                review = decisions.get(key) if peak is not None else None
                if review:
                    used_reviews.add(key)
                observation = dict(id=f"audio:{recording_id}:{name}:{peak_index if peak else 'unmatched'}",
                    kind="audio_asset_observation", recording_id=recording_id,
                    reference=name, reference_sha256=reference["sha256"],
                    reference_duration_seconds=reference["duration_seconds"],
                    reference_landmarks=reference["reference_landmarks"],
                    identity_status=review["status"] if review else "candidate" if peak else "unmatched",
                    review=copy.deepcopy(review),
                    source_binding_reference=name,
                    source_binding_status=("verified_reference_waveform" if binding.get("sha256")
                                           else "unverified_reference_waveform" if binding else "no_source_binding"),
                    controller_candidates=compact_controllers(binding),
                    shuffled_time_null=copy.deepcopy(reference.get("shuffled_time_null", [])),
                    audible_onset_seconds=None, server_activation_seconds=None,
                    nearby_event_ids=[])
                if peak is not None:
                    support = interval(peak["query_support_seconds"], "query support")
                    interval(peak["reference_support_seconds"], "reference support")
                    observation["alignment"] = dict(
                        extrapolated_reference_zero_seconds=peak["offset_seconds"],
                        query_support_seconds=copy.deepcopy(support),
                        reference_support_seconds=copy.deepcopy(peak["reference_support_seconds"]),
                        offset_tolerance_seconds=report["parameters"]["hop_seconds"]
                            * report["parameters"]["offset_tolerance_frames"],
                        matcher_peak=copy.deepcopy(peak))
                    # Overlap is a context join, not a causal or onset claim.
                    observation["nearby_event_ids"] = [event["id"] for event in events
                        if event["recording_id"] == recording_id
                        and event["interval_seconds"][0] <= support[1]
                        and event["interval_seconds"][1] >= support[0]]
                observations.append(observation)
        for name, binding in references.items():
            if name not in seen:
                observations.append(dict(id=f"audio:{recording_id}:{name}:unsearched",
                    kind="audio_asset_observation", recording_id=recording_id,
                    reference=name, reference_sha256=binding.get("sha256"), identity_status="unsearched",
                    source_binding_reference=name,
                    source_binding_status="not_searched",
                    controller_candidates=compact_controllers(binding),
                    audible_onset_seconds=None, server_activation_seconds=None,
                    nearby_event_ids=[], review=None))
    if set(decisions) != used_reviews:
        raise ValueError(f"reviews refer to nonexistent matcher peaks: {sorted(set(decisions)-used_reviews)}")
    hypotheses = copy.deepcopy(reviews.get("causal_hypotheses", []))
    for hypothesis in hypotheses:
        unknown = set(hypothesis.get("evidence_ids", [])) - (event_ids | {row["id"] for row in observations})
        if unknown:
            raise ValueError(f"causal hypothesis refers to unknown evidence: {sorted(unknown)}")
    recordings.extend(review_recordings.values())
    return dict(format_version=1, activity=copy.deepcopy(bundle.get("activity", bundle.get("scope"))),
        provenance=list(source_provenance), recordings=recordings, source_bindings=copy.deepcopy(references),
        audio_observations=observations,
        events=events, causal_hypotheses=hypotheses,
        native_argument_semantics=copy.deepcopy(native_argument_semantics or []),
        source_coverage=copy.deepcopy(bundle.get("coverage", {})),
        limits=LIMITS + list(bundle.get("limits", [])))


def runtime_emissions(candidate):
    """Accept actual Go replay observations or a declared real-runtime driver."""
    result = copy.deepcopy(candidate.get("presentation_emissions") or [])
    for row in candidate.get("observations", []):
        if row.get("family") != 5:
            continue
        state = row["state"]
        result.append(dict(controller_key=row["key"], controller_name=row.get("name"),
            marker=state.get("Marker", state.get("marker")),
            arguments=state.get("Arguments", state.get("arguments", [])),
            time_us=row.get("time_us"), input=row.get("input"), source="actual Go encounter replay"))
    return result


def argument_media_findings(ledger, observation, emissions, selection_contexts):
    """Apply source-derived necessary conditions without recovering a cue time.

    An excluded bit rules out a NEW selection by that update. Retained/queued
    playback can still explain the audible media unless an independent event
    anchors this exact selection occurrence and its native eligibility/state.
    """
    media_id = ledger.get("source_bindings", {}).get(observation["reference"], {}).get("media_id")
    semantics = ledger.get("native_argument_semantics", [])
    if isinstance(semantics, dict):
        semantics = [semantics]
    results = []
    event_ids = {row["id"] for row in ledger.get("events", [])}
    for rules in semantics:
        if not sequence_controller(dict(key=rules["controller"])):
            continue
        choices = [choice for choice in rules.get("choices", []) if media_id in choice.get("media_ids", [])]
        for emission_index, emission in enumerate(emissions):
            if (emission.get("marker") is None or emission["marker"] == 255 or not choices
                    or not controller_matches(dict(key=rules["controller"], name=rules.get("controller_name")), emission)):
                continue
            args = emission.get("arguments") or []
            argument_index = rules["argument_index"]
            mask = args[argument_index] if len(args) > argument_index else None
            bits = [choice["allowed_bit"] for choice in choices]
            contexts = [row for row in selection_contexts
                if row.get("observation_id") == observation["id"] and row.get("emission_index") == emission_index
                and row.get("controller_key") == rules["controller"]]
            context = contexts[0] if len(contexts) == 1 else None
            anchored = bool(context and context.get("selection_occurrence_evidence_ids")
                and set(context["selection_occurrence_evidence_ids"]) <= event_ids)
            required_state = rules.get("requires_game_sync_state", {})
            state_known = bool(context and required_state and context.get("game_sync_states", {}).get(
                required_state["group_id"]) == required_state["value_id"])
            eligible = context.get("eligible_allowed_bits") if context else None
            valid_mask = isinstance(mask, int) and not isinstance(mask, bool) and mask >= 0
            absent = valid_mask and not any(mask & bit for bit in bits)
            selected = max((bit for bit in eligible if valid_mask and mask & bit), default=None) if eligible is not None else None
            if absent:
                status, reason = "violated", "This update cannot newly select the observed media's source choice because its allowed bit is absent."
            elif anchored and state_known and eligible is not None and valid_mask:
                status = "compatible" if selected in bits else "violated"
                reason = "Compare the highest independently eligible allowed bit at the anchored selection occurrence."
            else:
                status, reason = "unknown", "Allowed media bit alone does not establish native eligibility, required Wwise State or this selection occurrence."
            results.append(dict(controller_key=rules["controller"], emission_index=emission_index,
                candidate_arguments=copy.deepcopy(args), mask=mask, media_id=media_id,
                choice_candidates=copy.deepcopy(choices), status=status, scope="new_selection_only",
                audible_occurrence_compatibility=status if anchored and state_known and eligible is not None else "unknown",
                selection_occurrence_independently_anchored=anchored, reason=reason,
                requires_game_sync_state=copy.deepcopy(required_state),
                native_eligibility_predicate=rules.get("native_eligibility_predicate"),
                trusted_selection_context=copy.deepcopy(context), grading_contract=rules.get("grading_contract"),
                provenance=rules.get("provenance"), limits=rules.get("limits", [])))
    return results


def evaluate(ledger, candidate, controller_coverage=(), selection_contexts=()):
    """Grade dimensions separately without inventing a clock registration.

    controller_coverage is supplied by the trusted evaluator, never inferred
    from a candidate's failure to emit. Candidate-provided coverage is excluded.
    """
    emissions = runtime_emissions(candidate)
    coverage = [dict(key=row) if isinstance(row, str) and keyed_controller_family(dict(key=row)) != -1
                else dict(name=row) if isinstance(row, str) else row
                for row in controller_coverage]
    findings, counts = [], Counter()
    for observation in ledger["audio_observations"]:
        status = observation["identity_status"]
        bindings = observation["controller_candidates"]
        potential = [dict(row, potential_controller_keys=[binding.get("key") for binding in bindings
                       if controller_matches(binding, row)])
                      for row in emissions if (row.get("marker") is not None or not sequence_controller(row))
                      and any(controller_matches(binding, row) for binding in bindings)]
        source_verified = observation.get("source_binding_status") == "verified_reference_waveform"

        def role_verified(binding):
            return (binding.get("media_event_path_verified") is True
                    and not binding.get("media_event_role_unresolved")
                    and binding.get("native_audio_transition") in ("start", "stop")
                    and bool(binding.get("media_event_path_provenance")))

        compatible = [row for row in potential if source_verified and sequence_controller(row)
            and row.get("marker") is not None and any(
            sequence_controller(binding) and role_verified(binding) and controller_matches(binding, row)
            and (binding["native_audio_transition"] == "stop") == (row["marker"] == 255)
            for binding in bindings)]
        all_roles_verified = bool(bindings) and all(role_verified(binding) for binding in bindings)
        fully_covered = bool(bindings) and all(any(controller_matches(binding, row) for row in coverage)
                                              for binding in bindings)
        if status != "supported":
            output_status = "not_scored_identity_unresolved"
        elif not source_verified:
            output_status = "unknown_unverified_source_binding"
        elif not bindings:
            output_status = "unknown_source_binding"
        elif compatible:
            output_status = "compatible_controller_emitted"
        elif any(not sequence_controller(binding) for binding in bindings):
            output_status = "unknown_runtime_controller_semantics"
        elif potential and not all_roles_verified:
            output_status = "possible_binding_emitted_unresolved_action_role"
        elif fully_covered and all_roles_verified:
            output_status = "missing_compatible_controller_output"
        elif fully_covered:
            output_status = "unknown_audio_action_role"
        else:
            output_status = "unknown_runtime_coverage"
        counts[output_status] += 1
        findings.append(dict(observation_id=observation["id"], recording_id=observation["recording_id"],
            reference=observation["reference"], audible_asset_identity=dict(status=status,
                reference_sha256=observation.get("reference_sha256"), review=observation.get("review"),
                package_source_verification=observation.get("source_binding_status", "unverified_reference_waveform")),
            controller_output=dict(status=output_status, candidates=copy.deepcopy(bindings),
                ambiguous=len(bindings) > 1, compatible_emissions=compatible,
                potential_binding_emissions=potential,
                all_media_event_roles_verified=all_roles_verified,
                all_candidates_in_declared_runtime_coverage=fully_covered),
            timing=dict(status="unregistered_clocks", query_support_seconds=observation.get("alignment", {}).get("query_support_seconds"),
                audible_onset_seconds=None, controller_activation_comparison=None),
            argument_media_compatibility=(argument_media_findings(ledger, observation, emissions, selection_contexts)
                                          if status == "supported" and observation.get("source_binding_status") == "verified_reference_waveform" else []),
            causal_predicate=dict(status="unresolved", basis="Audio identity and compatible runtime output do not establish which gameplay predicate caused playback.")))
    return dict(format_version=1, runtime_kind=candidate.get("runtime_kind",
                "unclassified_runtime_driver" if "presentation_emissions" in candidate else "actual_go_encounter_replay"),
        audible_asset_evaluation_status=("reviewed_supported_observations_only" if any(
            row["identity_status"] == "supported" for row in ledger["audio_observations"])
            else "not_evaluated_no_supported_audio"),
        audio_identity_counts=dict(Counter(row["identity_status"] for row in ledger["audio_observations"])),
        controller_output_counts=dict(counts), findings=findings,
        causal_hypotheses=copy.deepcopy(ledger.get("causal_hypotheses", [])),
        declared_invariant_checks=copy.deepcopy(candidate.get("causal_checks", candidate.get("checks", []))),
        controller_coverage=copy.deepcopy(coverage),
        timing_status="No video-to-capture or video-to-driver clock registration supplied; no timing score computed.",
        limits=ledger["limits"])


def query(ledger, recording=None, start=None, end=None, controller=None, reference=None):
    """Return review evidence on its original recording clock, including frames."""
    if (start is None) != (end is None) or (start is not None and end < start):
        raise ValueError("a query window needs start and end in increasing order")

    def in_window(bounds):
        return start is None or (bounds is not None and bounds[0] <= end and bounds[1] >= start)

    observations = [row for row in ledger["audio_observations"]
        if (recording is None or row["recording_id"] == recording)
        and (reference is None or row["reference"] == reference)
        and (controller is None or any(controller in (candidate.get("key"), candidate.get("name"))
             for candidate in row["controller_candidates"]))
        and in_window(row.get("alignment", {}).get("query_support_seconds"))]
    events = [row for row in ledger.get("events", [])
        if (recording is None or row["recording_id"] == recording)
        and in_window(row.get("interval_seconds"))]
    selected_bindings = {name: binding for name, binding in ledger.get("source_bindings", {}).items()
        if (reference is None or name == reference) and (controller is None or any(
            controller in (row.get("key"), row.get("name")) for row in binding.get("controllers", [])))}
    if start is not None or recording is not None:
        names = {row["reference"] for row in observations}
        selected_bindings = {name: binding for name, binding in selected_bindings.items() if name in names}
    return dict(audio_observations=observations, events=events, source_bindings=selected_bindings,
                native_argument_semantics=ledger.get("native_argument_semantics", []),
                causal_hypotheses=ledger.get("causal_hypotheses", []), limits=ledger["limits"])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    commands = parser.add_subparsers(dest="command", required=True)
    assemble = commands.add_parser("build", help="join package bindings, matcher results and analyst reviews")
    assemble.add_argument("--bundle", type=Path, required=True)
    assemble.add_argument("--matches", action="append", default=[], metavar="RECORDING_ID=PATH",
                          help="repeat per recording; omitting audio leaves its presence/timing ungraded")
    assemble.add_argument("--reviews", type=Path)
    assemble.add_argument("--semantics", type=Path, help="independently source-qualified native argument/media constraints")
    assemble.add_argument("--out", type=Path, required=True)
    score = commands.add_parser("evaluate", help="evaluate actual runtime presentation emissions, including without capture replay")
    score.add_argument("--ledger", type=Path, required=True)
    score.add_argument("--candidate", type=Path, required=True)
    score.add_argument("--coverage", type=Path, help="trusted JSON list of covered controller keys/names/scene objects")
    score.add_argument("--selection-context", type=Path, help="trusted independently anchored native eligibility/state observations, never candidate claims")
    score.add_argument("--out", type=Path, required=True)
    inspect = commands.add_parser("query", help="inspect an asset/controller or recording-clock window, retaining video/spatial event metadata")
    inspect.add_argument("--ledger", type=Path, required=True)
    inspect.add_argument("--recording")
    inspect.add_argument("--start", type=float)
    inspect.add_argument("--end", type=float)
    inspect.add_argument("--controller")
    inspect.add_argument("--reference")
    args = parser.parse_args()
    try:
        if args.command == "build":
            paths = {}
            for item in args.matches:
                recording, separator, name = item.partition("=")
                if not separator or not recording or recording in paths:
                    raise ValueError("--matches must use unique RECORDING_ID=PATH values")
                paths[recording] = Path(name)
            sources = [provenance(args.bundle, "package_audio_bundle")]
            sources += [dict(provenance(path, "audio_landmark_match"), recording_id=key) for key, path in paths.items()]
            if args.reviews:
                sources.append(provenance(args.reviews, "identity_review_and_video_events"))
            if args.semantics:
                sources.append(provenance(args.semantics, "native_argument_media_semantics"))
            result = build(read_json(args.bundle), {key: read_json(path) for key, path in paths.items()},
                           read_json(args.reviews) if args.reviews else None, sources,
                           read_json(args.semantics) if args.semantics else None)
        elif args.command == "evaluate":
            result = evaluate(read_json(args.ledger), read_json(args.candidate),
                              read_json(args.coverage) if args.coverage else [],
                              read_json(args.selection_context) if args.selection_context else [])
            result["provenance"] = [provenance(args.ledger, "immutable_audio_ledger"),
                                    provenance(args.candidate, "actual_runtime_output")]
            if args.coverage:
                result["provenance"].append(provenance(args.coverage, "trusted_runtime_coverage"))
            if args.selection_context:
                result["provenance"].append(provenance(args.selection_context, "trusted_selection_context"))
        else:
            print(json.dumps(query(read_json(args.ledger), args.recording, args.start, args.end,
                                   args.controller, args.reference), indent=2))
            return
        write_json(args.out, result)
        print(json.dumps(dict(out=str(args.out), observations=len(result.get("audio_observations", [])),
                             controller_output_counts=result.get("controller_output_counts"))))
    except (ValueError, KeyError, OSError) as error:
        parser.exit(2, f"error: {error}\n")


if __name__ == "__main__":
    main()
