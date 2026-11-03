"""Replay actual ordered controller/prop substages; no synthetic missing values."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

import read_source284 as reader


class CapturedReads:
    def __init__(self, rows):
        self.rows = list(rows)
        self.used = 0

    def read_many(self, operations):
        if self.used == len(self.rows):
            raise RuntimeError("reader requested absent captured bytes")
        row = self.rows[self.used]
        self.used += 1
        if row.get("operations") != [list(item) for item in operations] or "error" in row:
            raise RuntimeError("reader operation/address differs from ordered capture")
        values = row["values"]
        if len(values) != len(operations):
            raise RuntimeError("capture has incomplete native results")
        return values

    def read(self, operation, address):
        return self.read_many([(operation, address)])[0]


def replay(sample, binding, tools):
    if not sample.get("qualified") or sample.get("status") != "sample":
        raise RuntimeError("only an actual accepted journal can be a positive replay fixture")
    sys.path.insert(0, str(Path(tools).resolve(strict=True)))
    from rpcs3_interaction_target import read_target
    resource = reader.load("source286_resource", Path(__file__).with_name("resource008.py"))
    stages = {row["label"]: row for row in sample["read_stages"]}
    results = []
    for label in ("controller_before_0", "controller_before_1", "glyph", "chalice",
                  "controller_after_0", "controller_after_1"):
        if label not in stages:
            if label == "chalice" and sample["chalice"] is None:
                continue
            raise RuntimeError("required captured substage missing")
        stage = stages[label]
        raw = sample["reads"][stage["begin"]:stage["end"]]
        memory = CapturedReads(raw)
        journal = reader.Journal(memory)
        if label.startswith("controller_"):
            index = int(label[-1])
            actual = reader.controller(journal, binding["declared"], index, resource.resolve_resource)
            expected = sample["controllers"][str(index)]
        else:
            index = 0 if label == "glyph" else 1
            actual = reader.target(journal, sample["controllers"][str(index)], read_target)
            expected = sample[label]
        if actual != expected or memory.used != len(raw):
            raise RuntimeError("actual captured substage result or full read consumption differs")
        results.append(dict(stage=label, calls=memory.used))
    return dict(status="PASS", substages=results,
                scope="Actual ordered controller/resource/full-entity decoder substages only; no replay of process, PINE peer, owned player lifetime, publication, pixels or full live qualification.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--sample", type=Path, required=True)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        raise RuntimeError("fresh replay receipt required")
    result = replay(json.loads(args.sample.read_text()), json.loads(args.binding.read_text()), args.tools)
    result.update(input_sha256=hashlib.sha256(args.sample.read_bytes()).hexdigest(),
                  binding_sha256=hashlib.sha256(args.binding.read_bytes()).hexdigest())
    args.output.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
