#!/usr/bin/env python3
"""Aim at the freshly guarded current Crota; ordinary A must establish sensitivity."""
import argparse
import json
import math
import os
from pathlib import Path
import struct
import subprocess
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_mission_aim import actor_aim_origin, aim_angles, read_aim_target
from rpcs3_mission_target import current_target
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient
from unit_reference001 import unit_identity

# Exact feet in every complete baseline008 native row. The target bounds are
# the complete planned positions in its successful 7+4 second camera journal.
# These establish a replay window, not a general collision or visibility test.
FIRING_FLOOR = (-645.4408569335938, 782.34521484375, -1142.8707275390625)
TARGET_BOUNDS = ((-628.107421875, -609.2036743164062),
                 (761.6238403320312, 780.5750122070312),
                 (-1134.660888671875, -1132.698974609375))


def require_floor(actor):
    if tuple(actor["position"]) != FIRING_FLOOR:
        raise RuntimeError("player drifted from the qualified firing floor")


def in_lane(position):
    # This east-facing sector contains the current clear006t original and
    # prior272 firing direction. It excludes the west pillar at yaw2.22.
    # It is a measured setup bound, not a collision ray or a semantic claim;
    # fresh ordinary A Shield zero remains required before any Toggle write.
    if len(position) != 3 or not all(math.isfinite(value) for value in position):
        return False
    origin = (FIRING_FLOOR[0], FIRING_FLOOR[1], FIRING_FLOOR[2] + 1.65)
    try:
        angles = aim_angles(origin, position, 4.8)
    except ValueError:
        return False
    return .09 <= angles[0] <= .18 and -.38 <= angles[1] <= -.30


def wait_for_window(observe, deadline, record):
    while True:
        observation = observe()
        require_floor(observation["actor"])
        record(dict(status="lane_wait", player_position=observation["actor"]["position"],
                    target_position=observation["position"], in_lane=in_lane(observation["position"])))
        if in_lane(observation["position"]):
            # A retained candidate cannot authorize later input. Re-read the
            # floor and exact target immediately before the first aim/write.
            fresh = observe()
            require_floor(fresh["actor"])
            if unit_identity(fresh["target"]) != unit_identity(observation["target"]):
                raise RuntimeError("target allocation changed at firing window")
            if in_lane(fresh["position"]):
                return fresh
        if time.monotonic() >= deadline:
            raise RuntimeError("finite current firing target not observed within bound")
        time.sleep(.05)


def observe_owned(client, args, expected_target):
    def owner_guard():
        verify_peer(28012, args.pid)
        if process_identity() != (args.pid, args.start_ticks):
            raise RuntimeError("owned native lifetime changed")
        actor, _ = player_snapshot(client, args.guardian)
        outer = client.read("read32", 0x01ABC8AC)
        if client.read("read32", outer + 0x90) != 32:
            raise RuntimeError("Crota Current32 changed")
        target = current_target(client, args.target_owner, 0x8108E476)
        if unit_identity(target) != unit_identity(expected_target):
            raise RuntimeError("target allocation changed during ordinary burst")
        require_floor(actor)
        return actor, target

    for attempt in range(2):
        try:
            actor, before = owner_guard()
            _, position = read_aim_target(client, dict(owner=before["owner"],
                                         address=before["entity"] + 0x90, definition="8108e476"))
            actor, after = owner_guard()
            # Storage may move between observations. The position and both
            # physical resolutions must still belong to one coherent bracket.
            if before != after:
                raise RuntimeError("target moved during observation")
            return dict(actor=actor, target=after, position=position)
        except RuntimeError as error:
            if str(error) != "target moved during observation" or attempt:
                raise
            # Only a read is repeated, and all full owner/source/floor guards
            # execute again. No aim or controller action used the mixed read.


def fire_when_ready(observe, wait_seconds, seconds, record, control, client):
    process = None
    try:
        observation = wait_for_window(observe, time.monotonic() + wait_seconds, record)
        deadline = time.monotonic() + seconds + .4
        while time.monotonic() < deadline:
            actor, target = observation["actor"], observation["target"]
            require_floor(actor)
            if not in_lane(observation["position"]):
                raise RuntimeError("target left current clear firing sector")
            origin = actor_aim_origin(actor)
            angles = aim_angles(origin, observation["position"], 4.8)
            writes = [("write32", actor["angles_address"] + 4 * i,
                       struct.unpack(">I", struct.pack(">f", value))[0])
                      for i, value in enumerate(angles)]
            record(dict(status="planned", player_position=actor["position"],
                        player_owner=int(os.environ["D1_CROTA_GUARDIAN"]), target_owner=target["owner"],
                        target_position=observation["position"], aim_origin=origin,
                        camera_mode=actor["camera"]["camera_mode"], angles=angles, writes=writes))
            client.write_many(writes)
            record(dict(status="applied"))
            if process is None:
                command = ["python3", control, "pad", "press", "l1", "r1", "--duration", str(seconds)]
                record(dict(status="controller", command=command))
                process = subprocess.Popen(command, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
            if process.poll() is not None:
                break
            time.sleep(.06)
            observation = observe()  # Drift stops the live burst as well.
        stdout, stderr = process.communicate(timeout=3)
        if process.returncode:
            raise RuntimeError(stderr.decode(errors="replace"))
        record(dict(status="finished"))
    except Exception as error:
        record(dict(status="failed", error=str(error)))
        raise
    finally:
        # Stop the sequence first: it must not start its primary burst after
        # this parent has released the controller following a guard refusal.
        if process is not None and process.poll() is None:
            process.terminate()
            process.wait(timeout=3)
        subprocess.run(["python3", control, "pad", "clear", "--all"],
                       check=True, capture_output=True, timeout=4)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=int, required=True)
    parser.add_argument("--target-owner", type=int, required=True)
    parser.add_argument("--seconds", type=float, default=22)
    parser.add_argument("--wait-seconds", type=float, default=12)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--dose-output", type=Path, required=True)
    args = parser.parse_args()
    if args.seconds != 22 or not 0 <= args.wait_seconds <= 30 or args.output.exists():
        raise ValueError("one fixed bounded burst, finite wait and new evidence required")
    client = PineClient(28012)
    expected_target = current_target(client, args.target_owner, 0x8108E476)
    os.environ.update(D1_CROTA_PID=str(args.pid), D1_CROTA_START=str(args.start_ticks),
                      D1_CROTA_GUARDIAN=str(args.guardian),
                      D1_CROTA_DOSE_REPORT=str(args.dose_output),
                      D1_CROTA_WEAPON_JOURNAL=str(args.output.with_suffix(".weapons.jsonl")))
    with args.output.open("x") as log:
        def record(row):
            log.write(json.dumps(dict(time=time.time(), **row)) + "\n")
            log.flush()
        fire_when_ready(lambda: observe_owned(client, args, expected_target), args.wait_seconds,
                        args.seconds, record, "/run/local-tools/fire_sequence005.py", client)


if __name__ == "__main__":
    main()
