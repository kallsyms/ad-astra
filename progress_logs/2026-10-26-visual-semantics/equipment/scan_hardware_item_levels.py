#!/usr/bin/env python3
"""Read hardware runtime-item level tuples without copying capture bodies."""

import argparse
import collections
import hashlib
import json
from pathlib import Path

from inspect_equip_trace import Reader, children, decode


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--capture-root", type=Path, required=True)
    parser.add_argument("--schema", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    schema = json.loads(args.schema.read_text())
    inputs = []
    tuples = {}
    errors = collections.Counter()
    for source in sorted(args.capture_root.glob("*/decrypted/decrypted_bap.jsonl")):
        digest = hashlib.sha256()
        file_errors = 0
        rows = 0
        for line_number, raw in enumerate(source.open("rb"), 1):
            digest.update(raw)
            frame = json.loads(raw)
            if frame.get("id") != 123 or frame.get("direction") != "server_to_client":
                continue
            try:
                resources = list(children(bytes.fromhex(frame["payload_hex"])))
            except (ValueError, KeyError) as error:
                errors[type(error).__name__ + ":resource"] += 1
                file_errors += 1
                continue
            for _, _, _, _, token, key, body in resources:
                if token != 0x0EB6AC38:
                    continue
                try:
                    fields = decode(Reader(body), schema, 0x80801732)
                    levels = fields.get(2, {})
                    if not all(i in levels for i in (0, 1, 2)) or 3 not in fields:
                        continue
                    base = levels[0] - 0x80000000
                    required = levels[1] - 0x80000000
                    quality = levels[2] - 0x8000
                    identity = (fields[3], base, required, quality)
                    rows += 1
                    record = tuples.setdefault(identity, {"raw_kind": fields[3], "base_item_level": base,
                        "required_level": required, "quality_level": quality, "occurrences": 0, "examples": []})
                    record["occurrences"] += 1
                    if len(record["examples"]) < 3:
                        record["examples"].append({"source": str(source), "line": line_number,
                            "frame_order": frame.get("frame_order"), "context": frame.get("context"),
                            "key": f"{key:016x}", "body_sha256": hashlib.sha256(body).hexdigest()})
                except (ValueError, KeyError, IndexError) as error:
                    errors[type(error).__name__ + ":runtime_item"] += 1
                    file_errors += 1
        inputs.append({"file": str(source), "sha256": digest.hexdigest(), "bytes": source.stat().st_size,
                       "complete_level_tuples": rows, "decode_errors": file_errors})
    output = {"method": "read-only full hardware-path capture scan; complete same-body kind/base/required/quality only",
              "schema_sha256": hashlib.sha256(args.schema.read_bytes()).hexdigest(), "inputs": inputs,
              "decode_errors": dict(errors), "tuples": [value for _, value in sorted(tuples.items())],
              "limits": ["Observed hardware tuples establish association/domain examples, not global bounds or independent Attack causality",
                         "Sparse rows missing any level or compact kind are excluded explicitly; no kind borrowing from another frame"]}
    args.output.write_text(json.dumps(output, indent=2) + "\n")
    print(json.dumps({"inputs": len(inputs), "tuples": len(tuples), "rows": sum(x["complete_level_tuples"] for x in inputs),
                      "errors": dict(errors), "base_levels": sorted({x[1] for x in tuples}),
                      "required_levels": sorted({x[2] for x in tuples}), "quality_levels": sorted({x[3] for x in tuples})}))


if __name__ == "__main__":
    main()
