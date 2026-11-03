#!/usr/bin/env python3
"""Bounded read-only cold Tower clock/receiver/seed and original-view capture."""
import argparse
import importlib.util
import json
from pathlib import Path
import subprocess
import sys
import time

sys.path.insert(0, "/run/tools")
import rpcs3_memory as memory
from rpcs3ctl import PineClient


def load_module(name, path):
    specification = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(specification)
    specification.loader.exec_module(module)
    return module


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--leg", choices=("A1", "B", "A2"), required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--expected-seed", type=int)
    args = parser.parse_args()
    assert (args.leg == "A1") == (args.expected_seed is None), "B/A2 require A1's measured seed"
    assert args.output_dir.is_dir()
    target = 1793116054 if args.leg == "B" else 1793114254
    clock = load_module("qualified_clock", "/run/worldtime-tower-readonly-sampler-001.py")
    native = load_module("qualified_native", "/run/bin/native-clock-observer.py")
    client = PineClient(28012)
    assert client.query_string("uuid") == clock.UUID
    lifetime, actor = memory.relocation_lifetime(client)
    first_clock, first_seed = None, None
    start = time.monotonic()
    with (args.output_dir / "clock-native-views.jsonl").open("x") as output:
        def emit(row):
            output.write(json.dumps(row) + "\n")
            output.flush()
        try:
            for relative in (0, 5, 10):
                time.sleep(max(0, start + relative - time.monotonic()))
                before = time.time()
                _, checked_actor = memory.relocation_lifetime(client, expected=lifetime)
                assert checked_actor == actor
                observed = clock.clock_sample(client)
                assert observed["period_seconds"] == 7200 and observed["paused"] == 0
                assert observed["context_vtable"] == clock.CONTEXT_VTABLE
                assert observed["opaque_context_selector"] == 0x80CA0AFA
                receiver = native.observe()
                selected = [x for x in receiver["receivers"] if x["global_valid"] and x["active_activity_index"] == 1]
                assert selected and all(x["worldserver_time_raw_u64"] == target for x in selected), "actual Tower receiver differs"
                members = [x for x in receiver["controllers"] if x.get("member8_valid") and x.get("activity_index") == 1]
                seeds = {x["current_random_seed_u32"] for x in members}
                assert len(seeds) == 1, "current Tower seed missing/ambiguous"
                seed = next(iter(seeds))
                if args.expected_seed is not None:
                    assert seed == args.expected_seed, "current native seed differs from A1"
                if first_seed is None:
                    first_seed = seed
                assert seed == first_seed, "current native seed changed"
                _, checked_actor = memory.relocation_lifetime(client, expected=lifetime)
                assert checked_actor == actor
                pose = memory.actor_snapshot(client, actor)
                image_path = args.output_dir / ("view-%02ds.png" % relative)
                assert not image_path.exists()
                image_started = time.time()
                capture = subprocess.run([sys.executable, "/run/tools/rpcs3ctl.py", "screenshot",
                                          str(image_path), "--full-screen"],
                                         check=True, capture_output=True, text=True, timeout=10)
                image_finished = time.time()
                _, checked_actor = memory.relocation_lifetime(client, expected=lifetime)
                assert checked_actor == actor
                after_pose = memory.actor_snapshot(client, actor)
                assert pose["address"] == after_pose["address"] and pose["angles"] == after_pose["angles"], "actor/view angle changed"
                for field in ("address", "director", "player_index", "camera_mode"):
                    assert pose["camera"][field] == after_pose["camera"][field], "camera ownership changed"
                assert pose["camera"]["camera_mode"] == 0, "unexpected camera mode"
                row = {"kind": "sample", "leg": args.leg, "target_relative_seconds": relative,
                       "started_unix": before, "finished_unix": time.time(),
                       "lifetime": lifetime, "actor_root": actor, "pose": pose, "pose_after_image": after_pose,
                       "clock": observed, "native_receiver_and_clocks": receiver,
                       "current_seed": seed, "source_target": target,
                       "original_image": str(image_path), "image_started_unix": image_started,
                       "image_finished_unix": image_finished, "capture_stdout": capture.stdout,
                       "no_guest_writes": True, "no_controller_inputs": True}
                if first_clock is None:
                    first_clock = observed
                else:
                    assert observed["clock_storage"] == first_clock["clock_storage"]
                    delta = observed["game_seconds_native_f32_formula"] - first_clock["game_seconds_native_f32_formula"]
                    predicted = (first_clock["phase"] + delta / 7200) % 1
                    row["predicted_phase_from_first"] = predicted
                    row["wrapped_prediction_error"] = ((observed["phase"] - predicted + .5) % 1) - .5
                emit(row)
            emit({"kind": "complete", "leg": args.leg, "samples": 3,
                  "current_seed": first_seed, "no_guest_writes": True, "no_controller_inputs": True})
        except Exception as error:
            emit({"kind": "refused", "leg": args.leg, "unix": time.time(), "error": str(error),
                  "no_guest_writes": True, "no_controller_inputs": True})
            raise


if __name__ == "__main__":
    main()

