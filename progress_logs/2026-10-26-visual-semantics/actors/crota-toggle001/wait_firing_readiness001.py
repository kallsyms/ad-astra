#!/usr/bin/env python3
"""Read-only patrol readiness before the separately bounded comparison."""
import argparse
import json
from pathlib import Path
import time

from aim_fire008 import FIRING_FLOOR, PineClient, current_target, observe_owned

# All13 planned samples in the first second of successful baseline008.
# Requiring the same increasing XY direction avoids selecting its return leg.
EARLY_BOUNDS = ((-628.107421875, -626.639404296875),
                (761.6238403320312, 763.0477905273438),
                (-1134.660888671875, -1134.635986328125))


def early_lane(position):
    return len(position) == 3 and all(low <= value <= high
                                     for value, (low, high) in zip(position, EARLY_BOUNDS))


def wait_ready(observe, seconds, record):
    deadline = time.monotonic() + seconds
    previous = None
    while True:
        current = observe()
        if tuple(current["actor"]["position"]) != FIRING_FLOOR:
            raise RuntimeError("player drifted from the qualified firing floor")
        position = current["position"]
        record(dict(status="readiness_observation", player_position=current["actor"]["position"],
                    target_position=position, target=current["target"]))
        if previous is not None:
            if previous["target"] != current["target"]:
                raise RuntimeError("target allocation changed during readiness")
            before = previous["position"]
            if (early_lane(before) and early_lane(position)
                    and position[0] > before[0] and position[1] > before[1]):
                record(dict(status="ready", target_position=position, previous_position=before))
                return
        if time.monotonic() >= deadline:
            raise RuntimeError("early firing lane not observed within readiness bound")
        previous = current
        time.sleep(.05)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=int, required=True)
    parser.add_argument("--target-owner", type=int, required=True)
    parser.add_argument("--seconds", type=float, default=90)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if not 0 < args.seconds <= 90:
        raise ValueError("read-only readiness must be bounded to 90 seconds")
    client = PineClient(28012)
    target = current_target(client, args.target_owner, 0x8108E476)
    with args.output.open("x") as log:
        def record(row):
            log.write(json.dumps(dict(time=time.time(), **row)) + "\n")
            log.flush()
        try:
            wait_ready(lambda: observe_owned(client, args, target), args.seconds, record)
        except Exception as error:
            record(dict(status="failed", error=str(error)))
            raise


if __name__ == "__main__":
    main()
