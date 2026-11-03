"""Fresh guarded camera aim followed immediately by one ordinary R1 pulse."""

import argparse
import json
from pathlib import Path
import struct
import subprocess
import time

from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_memory import actor_snapshot, discover_actor_address
from rpcs3_mission_aim import actor_aim_origin, aim_angles, read_aim_target
from rpcs3_mission_target import current_target
from rpcs3_transition_state import UUID, verify_peer
from rpcs3ctl import PineClient


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for name in ("pid", "guardian", "target"):
        parser.add_argument("--" + name, required=True, type=int)
    parser.add_argument("--baseline", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    baseline = json.loads(args.baseline.read_text())
    selected = baseline["targets"]["28"]
    if (baseline["status"] != "qualified_read_only" or baseline["pid"] != args.pid
            or baseline["guardian"] != args.guardian or selected["owner"] != args.target
            or selected["received_generation"] != 1
            or any(selected["body"]["fractions"][i] != 1 for i in (0, 2))
            or not 10 <= baseline["selected_geometry"]["distance_m"] <= 18):
        raise RuntimeError("fresh full-Body exact F2:28 baseline and range required")
    if args.output.exists():
        raise RuntimeError("refuse an existing aim/fire receipt")
    identity = process_identity()
    verify_peer(28012, args.pid)
    if identity[0] != args.pid:
        raise RuntimeError("owned emulator PID differs")
    client = PineClient(28012)
    if client.query_string("uuid") != UUID or client.status()["status"] != "running":
        raise RuntimeError("supported running executable required")
    outer = client.read("read32", 0x01ABC8AC)
    if client.read("read32", outer + 0x90) != 152:
        raise RuntimeError("Refinery Current152 required")
    player_snapshot(client, args.guardian)
    bound = current_target(client, args.target, 0x80CD0482)
    target = dict(owner=args.target, definition="80cd0482",
                  address=bound["entity"] + 0x90, target_kind="npc")
    actor = actor_snapshot(client, discover_actor_address(client))
    if actor["camera"]["camera_mode"] != 4:
        raise RuntimeError("first-person camera required")
    owner, position = read_aim_target(client, target)
    angles = aim_angles(actor_aim_origin(actor), position, 0.4, "npc")
    writes = [("write32", actor["angles_address"] + 4 * i,
               struct.unpack(">I", struct.pack(">f", value))[0])
              for i, value in enumerate(angles)]
    expected = [value for _, _, value in writes] + [args.target, args.guardian]
    result = dict(pid=args.pid, process=identity, guardian=args.guardian,
                  target=bound, target_position=position, height=0.4,
                  camera_writes=writes, shot_pulses_submitted=0,
                  limit="Camera and ordinary controller input only; no hit claim.")
    with args.output.open("x") as stream:
        try:
            if owner != args.target or process_identity() != identity:
                raise RuntimeError("target or process changed before aim")
            result["aim_started_at"] = time.time()
            client.write_many(writes)
            readback = client.read_many(
                [("read32", address) for _, address, _ in writes]
                + [("read32", bound["entity"] + 12),
                   ("read32", actor["address"] - 0x90 + 12)])
            if readback != expected:
                raise RuntimeError("camera or full ownership readback changed before fire")
            # No screenshot or post-aim scan intervenes. The standard control
            # tool submits exactly the same bounded ordinary R1 as attempt015.
            result["shot_pulses_submitted"] = 1
            result["fire_requested_at"] = time.time()
            subprocess.run(["python3", "/run/tools/rpcs3ctl.py", "pad", "press",
                            "r1", "--duration", "0.04"], check=True,
                           capture_output=True, timeout=5)
            verify_peer(28012, args.pid)
            if process_identity() != identity or current_target(client, args.target, 0x80CD0482) != bound:
                raise RuntimeError("process or target changed after ordinary pulse")
            player_snapshot(client, args.guardian)
            result["status"] = "one_ordinary_pulse_needs_native_and_original_review"
        except Exception as error:
            result.update(status="refused_no_retry", error=str(error))
            raise
        finally:
            result["finished"] = time.time()
            json.dump(result, stream, indent=2)
            stream.write("\n")


if __name__ == "__main__":
    main()
