#!/usr/bin/env python3
"""Bracket the existing F2 reader with exact owned player/current/source guards."""
import argparse
import contextlib
import io
import json
from pathlib import Path
import runpy
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient

UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--guardian", type=lambda s: int(s, 0), required=True)
    parser.add_argument("--expected-owner", type=lambda s: int(s, 0))
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    client = PineClient(28012)
    identity = process_identity()
    if identity[0] != args.pid:
        raise RuntimeError("wrong owned emulator")

    def context():
        verify_peer(28012, args.pid)
        if (process_identity() != identity or client.query_string("uuid") != UUID
                or client.status()["status"] != "running"):
            raise RuntimeError("emulator lifetime changed")
        outer = client.read("read32", 0x01ABC8AC)
        if client.read("read32", outer + 0x90) != 152:
            raise RuntimeError("actual Refinery Current152 required")
        actor, owner = player_snapshot(client, args.guardian)
        return {"timestamp": time.time(), "current": 152, "guardian": owner, "player": actor}

    before = context()
    raw = args.output.with_suffix(".raw.json")
    saved_argv = sys.argv
    try:
        sys.argv = ["fixed_actor_snapshot.py", "--registry", "4c63792c", "--index", "28", "--output", str(raw)]
        with contextlib.redirect_stdout(io.StringIO()):
            state = runpy.run_path("/run/evidence/tools/fixed_actor_snapshot.py", run_name="__main__")["result"]
    finally:
        sys.argv = saved_argv
    after = context()
    if (state["pid"] != args.pid or state["resource_header_words"] != [0x80CB929B, 0xA64, 0x80800904]
            or state["sensor"]["activity"] != 19 or state["sensor"]["update_pending"]):
        raise RuntimeError("source-pinned current F2 controller differs or has a pending update")
    if args.expected_owner is not None and state.get("entity_owner") != f"{args.expected_owner:08x}":
        raise RuntimeError("fixed actor entity owner differs from expected lifetime")
    result = {"qualified": True, "writes": 0, "inputs_sent": 0, "before": before,
              "native": state, "after": after, "raw_observation": str(raw)}
    with args.output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps(result))


if __name__ == "__main__":
    main()
