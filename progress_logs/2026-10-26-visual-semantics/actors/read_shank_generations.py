#!/usr/bin/env python3
"""Read source-pinned controller generations and actor/entity bindings without writes."""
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
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--guardian", required=True, type=lambda value: int(value, 0))
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    if args.output.exists():
        raise RuntimeError("refuse existing binding observation")
    identity = process_identity()
    if identity[0] != args.pid:
        raise RuntimeError("wrong owned emulator process")
    client = PineClient(28012)

    def context():
        verify_peer(28012, args.pid)
        if (process_identity() != identity or client.status()["status"] != "running"
                or client.query_string("uuid") != UUID
                or client.query_string("id") != "NPUB31202"
                or client.query_string("game-version") != "01.24"):
            raise RuntimeError("emulator/executable lifetime changed")
        outer = client.read("read32", 0x01ABC8AC)
        if client.read("read32", outer + 0x90) != 152:
            raise RuntimeError("actual Refinery Current 152 required")
        player, owner = player_snapshot(client, args.guardian)
        return {"time": time.time(), "pid": identity[0], "starttime": identity[1],
                "guardian": owner, "current": 152, "player": player}

    roster = json.loads(Path("/run/evidence/tools/shank-controller-source-roster.json").read_text())["controllers"]
    result = {"context_before": context(), "bindings": {},
              "limit": "Bound/unbound is observed, not assumed from Enabled. Retirement is not death."}
    try:
        for index in sorted(roster, key=int):
            context()
            temporary = args.output.with_name(args.output.stem + "-" + index + ".json")
            saved = sys.argv
            try:
                sys.argv = ["fixed_actor_snapshot.py", "--registry", "4c63792c", "--index", index,
                            "--output", str(temporary)]
                with contextlib.redirect_stdout(io.StringIO()):
                    observed = runpy.run_path("/run/evidence/tools/fixed_actor_snapshot.py", run_name="__main__")["result"]
            finally:
                sys.argv = saved
            result["bindings"][index] = observed
            sensor = observed["sensor"]
            if (observed["pid"] != args.pid or observed["resource_header_words"] != roster[index]["header"]
                    or sensor["sense_schema"] != "808005d9" or sensor["auth_schema"] != "80800868"
                    or sensor["activity"] != 19 or sensor["initial_pending"] or sensor["update_pending"]):
                raise RuntimeError("source-qualified controller identity or readiness differs")
            # Native 00256ed0/00256fe4 compare/copy authority generation to
            # controller+108. Tie this read to the exact full actor handle and
            # recheck generation after the binding read; never infer death.
            resource = sensor["resource_address"]
            generation = client.read("read32", resource + 0x108)
            handle = client.read("read32", resource + 0x174)
            if handle != int(observed["bound_actor_handle"], 16):
                raise RuntimeError("actor handle changed while joining generation")
            observed["native_generation"] = generation
            observed["native_generation_source"] = "00256ed0/00256fe4 controller+0x108"
            if client.read("read32", resource + 0x108) != generation:
                raise RuntimeError("generation changed during its binding read")
            context()
        result["context_after"] = context()
        result["status"] = "observed"
    except Exception as exc:
        result["status"] = "guard_failed_no_retry"
        result["error"] = str(exc)
        raise
    finally:
        with args.output.open("x") as stream:
            json.dump(result, stream, indent=2)
            stream.write("\n")
    print(json.dumps({"status": result["status"], "bindings": {
        key: {"bound": value["bound"], "actor_handle": value["bound_actor_handle"],
              "owner": value.get("entity_owner"), "position": value.get("position")}
        for key, value in result["bindings"].items()}}))


if __name__ == "__main__":
    main()
