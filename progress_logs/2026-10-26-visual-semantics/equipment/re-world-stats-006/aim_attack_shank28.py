"""Aim once at the already qualified F2:28 owner; never fire or retarget."""

import argparse
import json
from pathlib import Path

from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_mission_aim import camera_assist, read_aim_target
from rpcs3_mission_target import current_target
from rpcs3_transition_state import UUID, verify_peer
from rpcs3ctl import PineClient


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--guardian", required=True, type=int)
    parser.add_argument("--target", required=True, type=int)
    parser.add_argument("--baseline", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    baseline = json.loads(args.baseline.read_text())
    selected = baseline["targets"]["28"]
    if (baseline["status"] != "qualified_read_only" or baseline["pid"] != args.pid
            or baseline["guardian"] != args.guardian or selected["owner"] != args.target
            or selected["received_generation"] != 1):
        raise RuntimeError("exact qualified F2:28 baseline required")
    if args.output.exists() or args.output.with_suffix(".camera.jsonl").exists():
        raise RuntimeError("refuse an existing aim receipt")
    identity = process_identity()
    verify_peer(28012, args.pid)
    if identity[0] != args.pid:
        raise RuntimeError("owned emulator PID differs")
    client = PineClient(28012)
    player_snapshot(client, args.guardian)
    if client.query_string("uuid") != UUID:
        raise RuntimeError("exact supported executable required")
    outer = client.read("read32", 0x01ABC8AC)
    if client.read("read32", outer + 0x90) != 152:
        raise RuntimeError("Refinery Current 152 required")
    bound = current_target(client, args.target, 0x80CD0482)
    target = dict(owner=args.target, definition="80cd0482",
                  address=bound["entity"] + 0x90, target_kind="npc")
    owner, position = read_aim_target(client, target)
    if owner != args.target:
        raise RuntimeError("target lifetime differs")
    # The unchanged standard helper writes only the guarded local camera and
    # uses ordinary neutral cleanup. Zero duration cannot submit a fire action.
    control = str(Path(__file__).with_name("attack_route_control_v2.py"))
    journal = args.output.with_suffix(".camera.jsonl")
    camera_assist(target, 0.4, 0, journal, control)
    player_snapshot(client, args.guardian)
    after = current_target(client, args.target, 0x80CD0482)
    verify_peer(28012, args.pid)
    if process_identity() != identity or after != bound:
        raise RuntimeError("player or target allocation changed during aim")
    with args.output.open("x") as stream:
        json.dump(dict(status="aim_only_no_fire", pid=args.pid, guardian=args.guardian,
                       target=bound, target_position=position, height=0.4,
                       camera_journal=str(journal)), stream, indent=2)
        stream.write("\n")


if __name__ == "__main__":
    main()
