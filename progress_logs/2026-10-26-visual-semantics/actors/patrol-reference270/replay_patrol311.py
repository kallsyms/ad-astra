"""Replay only actual ordered controller and interface/cache substages."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

import read_patrol307 as reader


class CapturedReads:
    def __init__(self, rows):
        self.rows, self.used = list(rows), 0

    def read_many(self, operations):
        if self.used == len(self.rows):
            raise RuntimeError("reader requested absent captured bytes")
        row = self.rows[self.used]
        self.used += 1
        if row.get("operations") != [list(item) for item in operations] or "error" in row:
            raise RuntimeError("reader operation/address differs from actual ordered capture")
        if len(row["values"]) != len(operations):
            raise RuntimeError("incomplete captured native response")
        return row["values"]

    def read(self, operation, address):
        return self.read_many([(operation, address)])[0]


def replay(sample, binding, tools):
    if sample.get("status") != "sample" or not sample.get("qualified"):
        raise RuntimeError("actual accepted native journal required")
    sys.path.insert(0, str(Path(tools).resolve(strict=True)))
    from rpcs3_interaction_target import read_target
    resource = reader.support.load("patrol311_resource", Path(__file__).with_name("resource008.py"))
    stages = {row["label"]: row for row in sample["read_stages"]}
    results = []
    for label in ("terminal_before", "filter_before", "terminal_entity", "patrol_receiver", "terminal_after", "filter_after"):
        stage = stages[label]
        raw = sample["reads"][stage["begin"]:stage["end"]]
        memory = CapturedReads(raw)
        client = reader.support.Journal(memory)
        if label in ("terminal_entity", "patrol_receiver"):
            if label == "terminal_entity":
                entry = sample["controllers"]["terminal"]
                target = dict(key="639c0b08", variant=4, index=1, auth_schema="808007d9", sense_schema="80800387",
                              resource_address=entry["resource"], sensor_address=entry["sensor"], activity=entry["activity"])
                value = read_target(client, target, 0x80CC2FBD)
                expected = sample["target"]
            else:
                value = reader.patrol_receiver299.receiver(reader.linked061.Reader(client), sample["target"]["entity_address"],
                                                           int(sample["target"]["entity_handle"], 16))
                expected = sample["receiver"]
        else:
            name = label.split("_")[0]
            value = reader.controller(client, binding, name, resource.resolve_resource)
            expected = sample["controllers"][name]
        if value != expected or memory.used != len(raw):
            raise RuntimeError("captured substage result or complete consumption differs")
        results.append(dict(stage=label, calls=memory.used))
    return dict(status="PASS", substages=results,
                scope="Actual ordered resource/controller/entity/interface/cache decoder substages only. Process, PINE peer, full player qualification, publication and pixels are not replayed or manufactured.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("sample", "binding", "tools", "output"):
        parser.add_argument("--" + name, type=Path, required=True)
    args = parser.parse_args()
    if args.output.exists():
        raise RuntimeError("fresh replay receipt required")
    result = replay(json.loads(args.sample.read_text()), json.loads(args.binding.read_text()), args.tools)
    result.update(sample_sha256=hashlib.sha256(args.sample.read_bytes()).hexdigest(),
                  binding_sha256=hashlib.sha256(args.binding.read_bytes()).hexdigest())
    args.output.write_text(json.dumps(result, indent=2) + "\n")


if __name__ == "__main__":
    main()
