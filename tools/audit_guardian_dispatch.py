#!/usr/bin/env python3
"""Report strict, ordered differences from the opt-in Go offline dispatch audit.

This does not feed reference server state into the generator. It compares the
emitted sequence and the decoded fields available in the audit, without dropping
unknown fields. Input windows describe observed ordering, not proven causality.
"""
import argparse
import hashlib
import json
from pathlib import Path

from analyze_story_sensors import sensor_records
from offline_actor_record import decode_actor_record


def differences(reference, generated, path="$"):
    if type(reference) is not type(generated):
        return [dict(path=path, reference=reference, generated=generated)]
    if isinstance(reference, dict):
        result = []
        for key in sorted(reference.keys() | generated.keys()):
            if key not in reference or key not in generated:
                result.append(dict(path=f"{path}.{key}", reference_present=key in reference,
                                   generated_present=key in generated))
            else:
                result.extend(differences(reference[key], generated[key], f"{path}.{key}"))
        return result
    if isinstance(reference, list):
        result = []
        if len(reference) != len(generated):
            result.append(dict(path=f"{path}.length", reference=len(reference), generated=len(generated)))
        for index, (left, right) in enumerate(zip(reference, generated)):
            result.extend(differences(left, right, f"{path}[{index}]"))
        for index in range(min(len(reference), len(generated)), max(len(reference), len(generated))):
            result.append(dict(path=f"{path}[{index}]", reference_present=index < len(reference),
                               generated_present=index < len(generated),
                               reference=reference[index] if index < len(reference) else None,
                               generated=generated[index] if index < len(generated) else None))
        return result
    return [] if reference == generated else [dict(path=path, reference=reference, generated=generated)]


def structure(row):
    result = dict(row["decoded"])
    payload = bytes.fromhex(row["payload_hex"])
    result["body_bytes"] = len(payload) - 17
    if result.get("selected_kind") == 5:
        try:
            result["sensor_stream"] = sensor_records(payload[17:], include_payload=True)
            for record in result["sensor_stream"]["records"]:
                if (record["key"], record["variant"], record["index"]) == ("9243dffb", 2, 5):
                    try:
                        record["actor"] = decode_actor_record(record)
                    except (ValueError, KeyError) as error:
                        record["actor_decode_error"] = str(error)
        except ValueError as error:
            result["sensor_decode_error"] = str(error)
    return result


def first_drop(references, batches, inputs, rows):
    def deployment(message):
        if message["decoded"].get("selected_kind") != 5:
            return None
        decoded = structure(message)
        for record in decoded.get("sensor_stream", {}).get("records", []):
            passengers = record.get("actor", {}).get("authority", {}).get("passengers", {})
            if passengers.get("cohort_generation") == 1 and passengers.get("squads") == [dict(key="9243dffb", family=1, index=14)]:
                return decoded
        return None

    reference = next(((row, decoded) for row in references if (decoded := deployment(row))), None)
    generated = next(((batch, message, decoded) for batch in batches for message in batch["messages"]
                      if message["id"] == 9 and (decoded := deployment(message))), None)
    if reference is None or generated is None:
        return dict(reference_found=reference is not None, generated_found=generated is not None)
    ref, ref_decoded = reference
    batch, _, gen_decoded = generated
    source = next(row for row in inputs if row["input"] == batch["input"])
    previous = [row for row in rows if row["kind"] == "projector_state" and
                (row["input"] < batch["input"] or row["input"] == batch["input"] and row["phase"] == "before_dispatch")]
    following = [row for row in rows if row["kind"] == "projector_state" and
                 row["input"] == batch["input"] and row["phase"] == "after_dispatch"]
    return dict(reference_frame=ref["frame_order"], reference_timestamp=ref["timestamp"],
                reference=ref_decoded, generated_input=source, generated_batch=batch["batch"],
                generated_elapsed_ns=batch["elapsed_ns"], generated_actor_message=gen_decoded,
                generated_batch_messages=[structure(message) for message in batch["messages"] if message["id"] == 9],
                preceding_projector_state=previous[-1] if previous else None,
                following_projector_state=following[-1] if following else None,
                reference_since_trigger=[dict(frame=row["frame_order"], timestamp=row["timestamp"], decoded=structure(row))
                                         for row in references if source["timestamp"] <= row["timestamp"] <= ref["timestamp"]],
                reference_prior_actor_messages=[dict(frame=row["frame_order"], timestamp=row["timestamp"],
                    records=[record for record in structure(row).get("sensor_stream", {}).get("records", [])
                             if (record["key"], record["variant"], record["index"]) == ("9243dffb", 2, 5)])
                    for row in references if row["frame_order"] < ref["frame_order"] and
                    any((record["key"], record["variant"], record["index"]) == ("9243dffb", 2, 5)
                        for record in structure(row).get("sensor_stream", {}).get("records", []))],
                interpretation="Captured inputs are counterfactual stimuli after the first divergence; this is not a closed-loop client simulation or troop-spawn proof.")


def audit(path):
    rows = [json.loads(line) for line in path.read_text().splitlines()]
    references = [row for row in rows if row["kind"] == "reference_output"]
    batches = [row for row in rows if row["kind"] == "output_batch" and row["stream"] == "activity"]
    emitted = [(batch, message) for batch in batches for message in batch["messages"] if message["id"] == 9]
    inputs = [row for row in rows if row["kind"] == "input"]
    setup = next(row for row in rows if row["kind"] == "setup")
    first = None
    for index, (reference, (batch, generated)) in enumerate(zip(references, emitted)):
        fields = differences(structure(reference), structure(generated))
        context_equal = reference["context"] == generated["context"]
        raw_equal = reference["payload_hex"] == generated["payload_hex"]
        if fields or not context_equal or not raw_equal:
            first = dict(output_ordinal=index, reference_frame=reference["frame_order"],
                         generated_batch=batch["batch"], generated_input=batch["input"],
                         raw_equal=raw_equal, context_equal=context_equal,
                         reference_context=reference["context"], generated_context=generated["context"], differences=fields)
            for difference in fields:
                if difference["path"] in ("$.service_token", "$.state.Join.ServiceToken"):
                    difference["classification"] = "Explicit captured-to-issued owned service lease correspondence"
                elif difference["path"].startswith("$.state.HostTag["):
                    difference["classification"] = "Current host identity from SelectedAccountHostState.Name; default ad-astra. Reference tag remains visible."
                else:
                    difference["classification"] = "Unexplained; prerequisite state or generator behavior requires investigation"
            break
    matching_prefix = []
    first_kind_difference = None
    for index, (reference, (batch, generated)) in enumerate(zip(references, emitted)):
        if reference["decoded"].get("selected_kind") != generated["decoded"].get("selected_kind"):
            first_kind_difference = dict(ordinal=index, reference_frame=reference["frame_order"],
                                         reference_kind=reference["decoded"].get("selected_kind"),
                                         generated_input=batch["input"], generated_kind=generated["decoded"].get("selected_kind"))
            break
        matching_prefix.append(dict(ordinal=index, reference_frame=reference["frame_order"],
                                    generated_input=batch["input"], selected_kind=reference["decoded"].get("selected_kind"),
                                    differences=differences(structure(reference), structure(generated))))
    return dict(audit_sha256=hashlib.sha256(path.read_bytes()).hexdigest(), setup=setup,
                inputs_executed=len(inputs), generated_batches=len(batches),
                generated_output_kinds=[message["decoded"].get("selected_kind") for _, message in emitted],
                reference_prefix_kinds=[row["decoded"].get("selected_kind") for row in references[:len(emitted)]],
                first_difference=first,
                matching_kind_prefix=matching_prefix, first_kind_difference=first_kind_difference,
                first_drop=first_drop(references, batches, inputs, rows),
                errors=[row for row in rows if row["kind"] == "dispatch_error"],
                limitations=["Raw equality is reported without normalization.",
                             "Captured plaintext does not retain server enqueue batch boundaries; packet boundaries/order remain comparable.",
                             "Cross-stream scheduling order is not compared.",
                             "Captured main character selection, Director selection, selected-account inputs and successful transport-write observers run; other main/world inputs remain unreconstructed.",
                             "Fresh starter profile and bootstrap timestamps remain explicitly unreconstructed inputs."])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("audit", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = audit(args.audit)
    args.output.write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: result[key] for key in ("inputs_executed", "generated_batches", "first_difference")}))


if __name__ == "__main__":
    main()
