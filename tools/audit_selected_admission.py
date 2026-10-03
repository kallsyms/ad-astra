#!/usr/bin/env python3
"""Compare bounded admission evidence without masking unknown or optional fields.

The Go admission diagnostic reads independent captures and calls the shared
admission helpers. Companion dispatch files exercise the owned service lease,
Director selection, real dispatch, and successful transport-write observers.
"""

import argparse
import hashlib
import json
from pathlib import Path

from audit_guardian_dispatch import differences, structure


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def stream_summary(stream):
    result = dict(stream)
    if "enabled" in result:
        result["enabled_slots"] = [i for i, enabled in enumerate(result.pop("enabled")) if enabled]
    if "owners" in result:
        owners = result.pop("owners")
        result["owner_slots"] = len(owners)
        result["owners"] = [dict(slot=i, **owner) for i, owner in enumerate(owners)
                            if "owner" in owner or "generation" in owner or owner["ready"]]
    return result


def admission_comparison(before_path, after_path):
    before = {row["name"]: row for row in json.loads(before_path.read_text())}
    result = []
    for row in json.loads(after_path.read_text()):
        initial = row["reference_streams"][0]
        acquisition = row["reference_streams"][1]
        result.append(dict(
            name=row["name"], source=row["source"],
            character=row["join"]["Identity"]["CharacterKey"],
            service_token=row["join"]["ServiceToken"],
            initial_frame=initial["frame"], acquisition_frame=acquisition["frame"],
            reference_initial=stream_summary(initial["stream"]),
            before_initial=stream_summary(before[row["name"]]["generated_initial"]),
            after_initial=stream_summary(row["generated_initial"]),
            after_initial_differences=differences(initial["stream"], row["generated_initial"]),
            reference_acquisition=stream_summary(acquisition["stream"]),
            before_acquisition=stream_summary(before[row["name"]]["generated_acquisition"]),
            after_acquisition=stream_summary(row["generated_acquisition"]),
            after_acquisition_differences=differences(acquisition["stream"], row["generated_acquisition"]),
        ))
    return result


def dispatch_comparison(path):
    rows = [json.loads(line) for line in path.read_text().splitlines()]
    references = [row for row in rows if row["kind"] == "reference_output"]
    generated = [(row, message) for row in rows if row["kind"] == "output_batch" and row["stream"] == "activity"
                 for message in row["messages"] if message["id"] == 9]
    first_kind_difference = None
    for ordinal, (reference, (batch, message)) in enumerate(zip(references, generated)):
        if reference["decoded"]["selected_kind"] != message["decoded"]["selected_kind"]:
            first_kind_difference = dict(ordinal=ordinal, reference_frame=reference["frame_order"],
                                         reference_kind=reference["decoded"]["selected_kind"],
                                         generated_input=batch["input"], generated_kind=message["decoded"]["selected_kind"])
            break
    ref_streams = [row for row in references if row["decoded"]["selected_kind"] == 5]
    gen_streams = [(batch, message) for batch, message in generated if message["decoded"]["selected_kind"] == 5]
    comparisons = []
    for reference, (batch, message) in zip(ref_streams[:2], gen_streams[:2]):
        comparisons.append(dict(reference_frame=reference["frame_order"], generated_input=batch["input"],
                                reference=structure(reference), generated=structure(message),
                                raw_equal=reference["payload_hex"] == message["payload_hex"],
                                differences=differences(structure(reference), structure(message))))
    return dict(name=path.stem, audit_sha256=digest(path),
                setup=next(row for row in rows if row["kind"] == "setup"),
                inputs_executed=sum(row["kind"] == "input" for row in rows),
                errors=[row for row in rows if row["kind"] == "dispatch_error"],
                first_kind_difference=first_kind_difference, initial_streams=comparisons)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("before", type=Path)
    parser.add_argument("after", type=Path)
    parser.add_argument("--dispatch", type=Path, action="append", default=[])
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    result = dict(
        before_sha256=digest(args.before), after_sha256=digest(args.after),
        admissions=admission_comparison(args.before, args.after),
        dispatch=[dispatch_comparison(path) for path in args.dispatch],
        limitations=[
            "Direct admission uses the captured join with its actual character/token; it does not recreate the main stream.",
            "Dispatch audits independently exercise the real main/Director/lease path and record the issued token correspondence.",
            "The map summary lists enabled/nonempty owner slots; strict differences compare all 65 slots and every presence field.",
            "No clock, token, unknown scalar, payload, or record difference is normalized away.",
            "Paused story/strike/cinematic ClockReference is generated from admitted world state; running social/patrol samples and full stream parity remain unresolved.",
            "The source bootstrap epoch, complete account prelude, and later response ordering remain unresolved.",
        ],
    )
    args.output.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
