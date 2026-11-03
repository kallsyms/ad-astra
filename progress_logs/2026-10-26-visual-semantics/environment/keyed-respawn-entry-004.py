#!/usr/bin/env python3
"""Owned Tower ordinary movement gate followed by one read-only receiver sample."""
import importlib.util
import json
import math
from pathlib import Path
import subprocess
import time

ROOT = Path("/run/evidence/keyed-respawn-snapshot-004")
READER = ROOT / "setup/keyed-respawn-snapshot-reader-004.py"
CONTROL = ["python3", "/run/tools/rpcs3ctl.py"]


def main():
    receipt = {"started_unix": time.time(), "inputs": [], "guest_writes": 0}
    target = ROOT / "client/liveness-and-snapshot.json"
    with target.open("x") as output:
        try:
            spec = importlib.util.spec_from_file_location("keyed_receiver", READER)
            module = importlib.util.module_from_spec(spec)
            spec.loader.exec_module(module)
            client = module.PineClient(28012)
            before = module.owner_snapshot(client)
            receipt["before"] = before
            def stick(x):
                command = CONTROL + ["pad", "stick", "left", "--x", str(x),
                                     "--y", "0", "--duration", "0.2"]
                start = time.time()
                subprocess.run(command, check=True, capture_output=True, text=True, timeout=5)
                receipt["inputs"].append({"argv": command, "start": start, "end": time.time()})
                time.sleep(0.3)
            stick(0.3)
            moved = module.owner_snapshot(client)
            receipt["moved"] = moved
            if (moved["owner"] != before["owner"] or moved["process"] != before["process"]
                    or math.dist(before["actor"]["position"], moved["actor"]["position"]) < 0.03):
                raise RuntimeError("ordinary owned Tower movement did not qualify")
            receipt["movement_metres"] = math.dist(before["actor"]["position"], moved["actor"]["position"])
            stick(-0.3)
            settled = module.owner_snapshot(client)
            receipt["settled"] = settled
            if settled["owner"] != before["owner"] or settled["process"] != before["process"]:
                raise RuntimeError("owner changed after ordinary return input")
            shot = ROOT / "client/world-before-snapshot.png"
            if shot.exists():
                raise RuntimeError("preserve existing original frame")
            subprocess.run(CONTROL + ["screenshot", str(shot), "--full-screen"],
                           check=True, capture_output=True, text=True, timeout=10)
            result = subprocess.run(["python3", str(READER), "--output",
                                     str(ROOT / "client/receiver-snapshot-001.json")],
                                    check=True, capture_output=True, text=True, timeout=15)
            receipt["reader_stdout"] = result.stdout
            receipt["status"] = "complete"
        except BaseException as error:
            receipt.update(status="refused", error_type=type(error).__name__, error=str(error))
            raise
        finally:
            receipt["ended_unix"] = time.time()
            json.dump(receipt, output, indent=2)
            output.write("\n")
    print(json.dumps({key: receipt[key] for key in ("status", "movement_metres", "reader_stdout")}))


if __name__ == "__main__":
    main()
