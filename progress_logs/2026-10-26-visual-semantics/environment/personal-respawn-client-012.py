#!/usr/bin/env python3
"""Cold012 read-only qualification/observation; screenshots send no controller input."""

import argparse
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3ctl import PineClient

ROOT = Path("/run/evidence/personal-respawn-cold012-LEG")


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def write_new(path, value):
    path.relative_to(ROOT)
    with path.open("x") as output:
        json.dump(value, output, indent=2)
        output.write("\n")


def observe(client, counter, effective, mirror_reader, binding, args):
    args.output.relative_to(ROOT)
    args.screens.relative_to(ROOT)
    args.screens.mkdir()
    captures = []
    names = set()
    first_positive = None
    ready_at = None
    deadline = time.monotonic() + args.seconds

    def capture(name):
        if name in names:
            return
        names.add(name)
        image = args.screens / (name + ".png")
        argv = [sys.executable, "/run/tools/rpcs3ctl.py", "screenshot", str(image), "--full-screen"]
        log = (args.screens / (name + ".log")).open("x")
        process = subprocess.Popen(argv, stdout=log, stderr=subprocess.STDOUT)
        captures.append((process, log, {"name": name, "start_unix": time.time(), "argv": argv}))

    try:
        with args.output.open("x") as output:
            while True:
                try:
                    row = counter.sample(client, binding)
                    mapping = effective.snapshot(client, binding, counter.stable_subject, args.expected)
                    mirror = mirror_reader.snapshot(client, binding, counter.stable_subject, args.expected)
                    if mirror["siblings_sha256"] != args.mirror_siblings_sha or mirror["variable_state_hash"] != args.variable_hash:
                        raise RuntimeError("current S01 mirror changed after the pre-death gate")
                    row["current_s01_mirror"] = mirror
                    if mapping["siblings_sha256"] != args.siblings_sha:
                        raise RuntimeError("another effective map entry changed")
                    row["effective_map"] = mapping
                    output.write(json.dumps(row) + "\n")
                    output.flush()
                    ticks = row["player_words"]["30"]
                    dead = row["player_words"]["644"] == 0xFFFFFFFF
                    camera = row["camera"]["camera_mode"]
                    if ticks > 0x7FFFFFFF:
                        raise RuntimeError("personal counter is outside the positive tick domain")
                    if ticks > 0 and first_positive is None:
                        first_positive = row
                        print(json.dumps({"event": "first_positive", "ticks": ticks,
                                          "time": row["end_unix"]}), flush=True)
                    if dead and camera == 1 and ticks > 0:
                        capture("first-dead-camera")
                        if ticks <= args.expected * row["clock"]["hz"] / 2:
                            capture("later-countdown")
                    if first_positive is not None and dead and ticks == 0 and camera == 1:
                        capture("ready")
                        if ready_at is None:
                            ready_at = time.monotonic()
                        if time.monotonic() - ready_at >= 2:
                            break
                    if time.monotonic() >= deadline:
                        raise RuntimeError("bounded ordinary-death observation expired")
                    time.sleep(0.1)
                except Exception as error:
                    output.write(json.dumps({"time_unix": time.time(), "exception_type": type(error).__name__,
                                             "representation": repr(error)}) + "\n")
                    output.flush()
                    raise
    finally:
        receipts = []
        for process, log, receipt in captures:
            try:
                receipt["returncode"] = process.wait(timeout=15)
            finally:
                log.close()
            receipt["end_wait_unix"] = time.time()
            receipts.append(receipt)
        write_new(args.screens / "capture-receipts.json", receipts)
    print(json.dumps({"event": "ready_closed", "first_positive_ticks": first_positive["player_words"]["30"],
                      "first_positive_bracket": [first_positive["start_unix"], first_positive["end_unix"]],
                      "screens": str(args.screens), "memory_writes": 0, "controller_inputs": 0}), flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("prepare", "effective", "observe"))
    parser.add_argument("--counter-reader", type=Path, required=True)
    parser.add_argument("--owner-reader", type=Path)
    parser.add_argument("--effective-reader", type=Path, required=True)
    parser.add_argument("--binding", type=Path, required=True)
    parser.add_argument("--output", type=Path)
    parser.add_argument("--expected", type=int, choices=(3, 5, 7), required=True)
    parser.add_argument("--siblings-sha")
    parser.add_argument("--mirror-siblings-sha")
    parser.add_argument("--variable-hash", type=int)
    parser.add_argument("--mirror-reader", type=Path, required=True)
    parser.add_argument("--screens", type=Path)
    parser.add_argument("--seconds", type=float, default=210)
    args = parser.parse_args()
    if not 0 < args.seconds <= 210:
        parser.error("observation budget is(0,210]")
    counter = load("counter", args.counter_reader)
    effective = load("effective", args.effective_reader)
    mirror_reader = load("mirror", args.mirror_reader)
    client = PineClient(28012)
    if args.mode == "prepare":
        if args.owner_reader is None:
            parser.error("prepare requires the unchanged full owner reader")
        binding = counter.prepare(client, args.owner_reader, 56)
        write_new(args.binding, binding)
    else:
        binding = json.loads(args.binding.read_text())
    if args.mode == "observe":
        if args.expected == 5 or args.screens is None or args.output is None or not args.siblings_sha or not args.mirror_siblings_sha or args.variable_hash is None:
            parser.error("observe requires a prepared3/7 leg, samples, screenshots and held sibling hash")
        observe(client, counter, effective, mirror_reader, binding, args)
        return
    if args.output is None:
        parser.error("qualification requires a fresh output")
    anchors = [0x01897C80, 0x01ACC25C, 0x01ACC260, 0x01ACC268,
               0x01ACBE74, 0x01ACBE78, 0x01ACBE7C, 0x01ACBE80]
    raw = {f"{address:08x}": client.read("read32", address) for address in anchors}
    try:
        result = effective.snapshot(client, binding, counter.stable_subject, args.expected)
        mirror = mirror_reader.snapshot(client, binding, counter.stable_subject, args.expected)
    except Exception as error:
        write_new(args.output, {"status": "refused", "raw_fixed_anchor_words": raw,
                               "exception_type": type(error).__name__, "representation": repr(error)})
        raise
    write_new(args.output, {"status": "qualified", "raw_fixed_anchor_words": raw, "effective": result, "current_s01_mirror": mirror})
    print(json.dumps({"status": "qualified", "normal_seconds": result["normal_seconds"],
                      "siblings_sha256": result["siblings_sha256"], "map_count": result["count"], "mirror_siblings_sha256": mirror["siblings_sha256"],
                      "variable_state_hash": mirror["variable_state_hash"]}), flush=True)


if __name__ == "__main__":
    main()
