#!/usr/bin/env python3
"""Compact opt-in BAP bootstrap audit output; never supplies serving state."""

import argparse
import collections
import hashlib
import json
from pathlib import Path


def relative_source(path):
    return "captures/" + path.split("/captures/", 1)[1]


def resource_shapes(messages):
    result = []
    for message in messages:
        for parent in message.get("parents", []):
            children = collections.Counter()
            for child in parent["children"]:
                fields = ",".join(map(str, child.get("present_fields", [])))
                children[f'{child["token"]} fields[{fields}]'] += 1
            result.append({
                "type": parent["type"], "key": parent["key"],
                "flags": parent["flags"], "sequence": parent["sequence"],
                "children": dict(children),
            })
    return result


def corpus_report(paths):
    counts = collections.Counter()
    children = collections.Counter()
    runs, differences, schema_errors, selections = [], [], [], set()
    for path in paths:
        with path.open() as stream:
            for line in stream:
                row = json.loads(line)
                if "counts" in row:
                    row["source"] = relative_source(row["source"])
                    runs.append(row)
                    continue
                label = f'{row["id"]:04x}/{row.get("token", "")}'
                counts[label] += 1
                if row.get("selection"):
                    selections.add(tuple(row["selection"].values()))
                if row.get("bytes_equal") is False or "error" in row:
                    row["source"] = relative_source(row["source"])
                    differences.append(row)
                for parent in row.get("parents", []):
                    for child in parent["children"]:
                        state = "tombstone" if child["tombstone"] else "decoded"
                        children[f'{child["token"]}/{state}'] += 1
                        if child.get("error") or child.get("zero_padding") is False:
                            schema_errors.append({"source": relative_source(row["source"]), "frame": row["frame"], "child": child})
    return {"runs": runs, "message_counts": dict(counts),
            "distinct_selection_pairs": sorted(selections), "differences": differences,
            "child_schema_counts": dict(children), "child_schema_errors": schema_errors}


def handler_report(path):
    requests = []
    with path.open() as stream:
        for line in stream:
            row = json.loads(line)
            generated = row.get("generated", row.get("messages", []))
            reference = row.get("reference_until_next_client_input", [])
            requests.append({
                "frame": row["request_frame"], "frame_index": row.get("request_frame_index"),
                "request_id": row.get("request_id"), "request_context": row["request_context"],
                "request_prefix": row.get("request_hex", "")[:4],
                "error": row.get("error"),
                "generated_ids": [m["id"] for m in generated],
                "reference_window_ids": [m["id"] for m in reference],
                "generated_resources": resource_shapes(generated),
                "reference_window_resources": resource_shapes(reference),
            })
    return {"artifact": path.name, "sha256": hashlib.sha256(path.read_bytes()).hexdigest(), "requests": requests}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--corpus", type=Path, nargs="+", required=True)
    parser.add_argument("--handlers", type=Path, nargs="*", default=[])
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    report = corpus_report(args.corpus)
    report["scope"] = (
        "Static generated-field comparison with explicitly declared reference clocks/identities/sequences; "
        "Director uses client requests. Resource checks are codec/schema coverage only. "
        "Handler reference windows end at the next client packet, which may precede an outstanding response; "
        "they are not an assumed causal mapping or client-acceptance proof."
    )
    report["handlers"] = [handler_report(path) for path in args.handlers]
    args.output.write_text(json.dumps(report, indent=2) + "\n")


if __name__ == "__main__":
    main()
