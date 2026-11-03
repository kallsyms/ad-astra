#!/usr/bin/env python3
"""Prepare six-field native-quantitative controls; no publisher or PINE code."""
import argparse
import copy
import json
import math
from pathlib import Path

MAX_REVISION = (1 << 31) - 1


def prepare(fields, applied):
    if set(fields) != {"field" + str(index) for index in range(9)} or len(applied) != 3:
        raise ValueError("explicit complete9-field authority and3-channel native baseline required")
    for channel in range(3):
        offset = channel * 3
        revision, immediate, target = [fields["field" + str(offset + index)] for index in range(3)]
        actual = applied[channel]
        revision_limit = MAX_REVISION - 5 if channel < 2 else MAX_REVISION
        immediate_limit = MAX_REVISION - 1 if channel < 2 else MAX_REVISION
        if (type(revision) is not int or type(immediate) is not int
                or not 0 <= revision <= revision_limit or not 0 <= immediate <= immediate_limit
                or not isinstance(target, (int, float)) or isinstance(target, bool)
                or not math.isfinite(target) or target not in (0, 1)):
            raise ValueError("supported settled endpoint and positive signed-counter headroom required")
        if actual != dict(revision=revision, immediate_revision=immediate,
                          current=target, target=target):
            raise ValueError("received/applied counters and settled native endpoint differ")
    incoming = copy.deepcopy(fields)
    retained = copy.deepcopy(applied)
    result = []
    for channel in (0, 1):
        rkey, ikey, tkey = ["field" + str(channel * 3 + index) for index in range(3)]
        revision, immediate, original = incoming[rkey], incoming[ikey], incoming[tkey]
        opposite = 1 - original
        phases = [
            ("same-target-new-revision", {rkey: revision + 1}, original, original, immediate),
            ("equal-revision-opposite-target", {tkey: opposite}, original, original, immediate),
            ("revision-only-admit-normal", {rkey: revision + 2}, opposite, None, immediate),
            ("normal-return", {rkey: revision + 3, tkey: original}, original, None, immediate),
            ("matched-immediate", {rkey: revision + 4, ikey: immediate + 1, tkey: opposite},
             opposite, opposite, immediate + 1),
            ("restore-target-with-stale-incoming-immediate", {rkey: revision + 5, ikey: immediate, tkey: original},
             original, None, immediate + 1),
        ]
        for name, patch, expected_target, first_current, expected_immediate in phases:
            previous = copy.deepcopy(incoming)
            incoming.update(patch)
            admitted = name != "equal-revision-opposite-target"
            if admitted:
                retained[channel]["revision"] = incoming[rkey]
                retained[channel]["target"] = expected_target
                retained[channel]["immediate_revision"] = expected_immediate
            # Settled current is an expectation for the future observation;
            # normal-phase first current is deliberately not synthesized.
            retained[channel]["current"] = expected_target
            result.append(dict(channel=channel, phase=name, fields=copy.deepcopy(incoming),
                               changed_fields=[key for key in incoming if incoming[key] != previous[key]],
                               expected_applied=copy.deepcopy(retained),
                               expected_first_applied_current=first_current,
                               requires_intermediate_sample=name == "revision-only-admit-normal",
                               expected_settled_current=expected_target))
    return dict(status="planned values only; no native result or runtime authorization",
                baseline=copy.deepcopy(fields), phases=result,
                limit="Use only fresh source-qualified state. Earlier channel triples stay fixed during channel1. Incoming Immediate is restored stale; applied positive counters intentionally remain advanced. No pixel/callback/animation meaning is inferred.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--baseline", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    value = json.loads(args.baseline.read_text())
    result = prepare(value["fields"], value["applied"])
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")


if __name__ == "__main__":
    main()
