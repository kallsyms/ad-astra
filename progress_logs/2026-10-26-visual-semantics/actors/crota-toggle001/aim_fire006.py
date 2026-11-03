#!/usr/bin/env python3
"""One bounded sustained ordinary gun burst through the existing guarded camera helper."""
import argparse
import os
from pathlib import Path
import sys

sys.path.insert(0, "/run/tools")
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_mission_aim import camera_assist
from rpcs3_mission_target import current_target
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--start-ticks", type=int, required=True)
    parser.add_argument("--guardian", type=int, required=True)
    parser.add_argument("--target-owner", type=int, required=True)
    parser.add_argument("--seconds", type=float, default=13)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    if not 0 < args.seconds == 13 or args.output.exists():
        raise ValueError("one sustained bounded burst and new evidence required")
    client = PineClient(28012)

    def guard():
        verify_peer(28012, args.pid)
        if process_identity() != (args.pid, args.start_ticks):
            raise RuntimeError("owned native lifetime changed")
        player_snapshot(client, args.guardian)
        outer = client.read("read32", 0x01ABC8AC)
        if client.read("read32", outer + 0x90) != 32:
            raise RuntimeError("Crota Current32 changed")
        return current_target(client, args.target_owner, 0x8108E476)

    target = guard()
    # The standard helper rechecks the full entity owner before each bounded
    # camera update, and uses ordinary PS3 L1/R1 input. The independent reader
    # additionally pins the complete Crota controller/source and damage pools.
    os.environ.update(D1_CROTA_PID=str(args.pid), D1_CROTA_START=str(args.start_ticks),
                      D1_CROTA_GUARDIAN=str(args.guardian))
    camera_assist(dict(owner=target["owner"], address=target["entity"] + 0x90,
                       definition="8108e476"), 4.8, args.seconds, str(args.output),
                  control="/run/local-tools/fire_sequence003.py")
    if guard() != target:
        raise RuntimeError("target allocation changed during ordinary burst")


if __name__ == "__main__":
    main()
