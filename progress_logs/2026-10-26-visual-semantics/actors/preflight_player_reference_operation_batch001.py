#!/usr/bin/env python3
"""Reuse the existing continuous/failure rehearsal with actual Operation JSON."""
import copy
import functools
import hashlib
import json

import preflight_player_reference_batch001 as common


def main():
    path = common.HERE / "player-reference-operation-actual-api-json001.json"
    common.api = json.loads(path.read_text())["rows"]
    common.metadata = {key: common.api[0]["result"][key] for key in common.batch.IDENTITY}
    # The common rehearsal's internal state names null/owned mean A/B. Here
    # both states retain the same owned reference; only Operation differs.
    common.snapshots = {
        "original": copy.deepcopy(common.api[0]["result"]["captured_original"]),
        "null": copy.deepcopy(common.api[1]["result"]["before"]),
        "owned": copy.deepcopy(common.api[3]["result"]["before"]),
    }
    common.states = {"original": common.api[4]["result"]["committed"],
                     "null": common.api[1]["result"]["committed"],
                     "owned": common.api[2]["result"]["committed"]}
    common.batch.execute = functools.partial(common.batch.execute, operation_trial=True)
    cases = [common.run("actual-operation-json-delayed-success")]
    for failure in ("pose-after-B", "owner-after-B", "permanent-B-pending", "uncertain-B", "uncertain-cleanup"):
        cases.append(common.run(failure, failure))
    result = dict(status="passed", cases=cases, actual_json_sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
                  batch_sha256=hashlib.sha256((common.HERE / "run_lair_player_reference.py").read_bytes()).hexdigest(),
                  limit="Offline actual-writer JSON and existing continuous/finally helper only; no runtime or visible result.")
    output = common.HERE / "player-reference-operation-batch-preflight002.json"
    with output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(dict(cases=len(cases), output=str(output))))


if __name__ == "__main__":
    main()
