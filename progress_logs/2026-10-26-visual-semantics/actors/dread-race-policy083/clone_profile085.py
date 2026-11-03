#!/usr/bin/env python3
"""Clone only the explicitly handed-back stopped row4 effective profile/cache."""

import hashlib
import json
import os
import shutil
import subprocess
import time
from pathlib import Path


DONOR = "3554a1053080d62779c38c59aa220956cf09ef82f2a2babcfb565a65dfbce460"
ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/dread-race-policy083")
RAM = Path("/dev/shm/d1-dread-policy083-254")
SOURCE_RAM = Path("/dev/shm/d1-public-inspect495/observer")
PROFILE_LOGS = {"RPCS3.log", "RPCS3.log.gz"}


def inventory(root):
    result = {}
    for path in sorted(root.rglob("*")):
        if root == SOURCE_RAM / "client/rpcs3" and path.parent == root and path.name in PROFILE_LOGS:
            continue
        key = str(path.relative_to(root))
        if path.is_symlink():
            result[key] = {"symlink": os.readlink(path)}
        elif path.is_file():
            result[key] = {"bytes": path.stat().st_size,
                           "sha256": hashlib.sha256(path.read_bytes()).hexdigest()}
    return result


def overlaps(a, b):
    return a == b or a in b.parents or b in a.parents


def main():
    donor = json.loads(subprocess.check_output(["docker", "inspect", DONOR]))[0]
    assert donor["Id"] == DONOR and not donor["State"]["Running"]
    assert donor["State"]["Pid"] == 0 and not donor["State"]["OOMKilled"]
    mounts = {row["Destination"]: Path(row["Source"]) for row in donor["Mounts"]}
    assert mounts["/run/client"] == SOURCE_RAM / "client"
    mappings = [
        (SOURCE_RAM / "client/rpcs3", RAM / "client/rpcs3"),
        (mounts["/run/client/rpcs3/cache"], RAM / "client/rpcs3/cache"),
        (mounts["/run/client/rpcs3/dev_hdd1"], RAM / "client/rpcs3/dev_hdd1"),
        (mounts["/root/.cache/rpcs3"], RAM / "cache/client"),
        (mounts["/root/.cache/nvidia"], RAM / "cache/nvidia"),
    ]
    running = subprocess.check_output(["docker", "ps", "-q"], text=True).split()
    for cid in running:
        active = json.loads(subprocess.check_output(["docker", "inspect", cid]))[0]
        for mount in active["Mounts"]:
            if not mount["RW"]:
                continue
            path = Path(mount["Source"]).resolve()
            assert not any(overlaps(path, source.resolve()) for source, _ in mappings), (cid, path)
    assert not RAM.exists(), "private clone path already exists"
    ROOT.joinpath("evidence").mkdir(parents=True, exist_ok=True)
    before = {str(source): inventory(source) for source, _ in mappings}
    copied = []
    for index, (source, destination) in enumerate(mappings):
        destination.parent.mkdir(parents=True, exist_ok=True)
        if destination.exists():
            assert index in {1, 2} and RAM in destination.parents
            shutil.rmtree(destination)  # Only the new clone's overlaid mount stub.
        def ignore(directory, names):
            if source == SOURCE_RAM / "client/rpcs3" and Path(directory) == source:
                return PROFILE_LOGS.intersection(names)
            return set()
        shutil.copytree(source, destination, symlinks=True, ignore=ignore)
        assert before[str(source)] == inventory(source) == inventory(destination)
        copied.append({"source": str(source), "destination": str(destination),
                       "entries": len(before[str(source)]),
                       "bytes": sum(row.get("bytes", 0) for row in before[str(source)].values())})
    # Re-read all source mappings after every overlay has completed.
    assert all(before[str(source)] == inventory(source) for source, _ in mappings)
    (ROOT / "donor-inspect085.private.json").write_text(json.dumps(donor, indent=2) + "\n")
    private = {"donor": DONOR, "time": time.time(), "mappings": copied,
               "source_before": before, "all_source_after_equal": True,
               "no_active_rw_source_overlap": True, "runtime_started": False,
               "excluded_profile_logs_only": sorted(PROFILE_LOGS)}
    receipt = ROOT / "evidence/profile-clone085.private.json"
    with receipt.open("x") as stream:
        json.dump(private, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"receipt": str(receipt), "sha256": hashlib.sha256(receipt.read_bytes()).hexdigest(),
                      "mappings": copied, "runtime_started": False}))


if __name__ == "__main__":
    main()
