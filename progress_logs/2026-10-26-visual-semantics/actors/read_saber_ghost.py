#!/usr/bin/env python3
"""Read the exact SABER right scanner; no guest writes, calls or controller input."""
import argparse
import hashlib
import json
import math
from pathlib import Path
import struct
import subprocess
import sys
import time

sys.path[:0] = ["/run/tools", "/run/evidence/tools"]
from read_saber_hatch import HatchReader
from rpcs3_assist_probe import player_snapshot
from rpcs3_echo_wall_probe import bounded
from rpcs3_sensor_catalog import catalog


def real(word):
    value = struct.unpack(">f", word.to_bytes(4, "big"))[0]
    if not math.isfinite(value):
        raise RuntimeError("nonfinite scanner value")
    return value


def scanner_binding(reader, reference):
    """Existing allocation/pool guards, pinned to the scanner's source header."""
    marker, handle = reference
    if marker == 0xFFFFFFFF or handle == 0xFFFFFFFF:
        raise RuntimeError("scanner physical binding is absent")
    index, slot_index = (handle >> 13) & 0x3FF, handle & 0x1FFF
    root = bounded(reader.word(0x01896D4C), 0x14)
    base, stride = reader.word(root), reader.word(root + 0x10)
    if not 0 < stride <= 4096:
        raise RuntimeError("unsupported allocation stride")
    table = bounded(base + index * stride, 0x1C)
    metadata = bounded(reader.word(table + 0x18), 0x20)
    description, data, offset, marker_stride = [reader.word(metadata + n) for n in (0, 8, 0x18, 0x1C)]
    capacity = reader.client.read("read16", bounded(description, 0x20) + 0x1C)
    if (not 0x60000000 <= data < 0x68000000 or slot_index >= capacity
            or not 0 < marker_stride <= 1 << 20):
        raise RuntimeError("unsupported allocation metadata")
    marker_address = bounded(data + offset + slot_index * marker_stride)
    if not 0x60000000 <= marker_address <= 0x68000000 - 4 or reader.word(marker_address) != marker:
        raise RuntimeError("scanner allocation lifetime marker changed")
    tables = bounded(reader.word(bounded(reader.word(0x01896D50))))
    pool = bounded(tables + index * 64, 64)
    pool_data, pool_stride, mask = [reader.word(pool + n) for n in (0x10, 0x30, 0x34)]
    if not 0x60000000 <= pool_data < 0x68000000 or not 0 < pool_stride <= 1 << 20:
        raise RuntimeError("unsupported scanner pool")
    slot = bounded(pool_data + slot_index * pool_stride, 12)
    if not 0x60000000 <= slot <= 0x68000000 - 12:
        raise RuntimeError("scanner pool slot outside arena")
    component = (slot - (reader.word(slot + 8) & mask)) & 0xFFFFFFFF
    if (component % 16 or not 0x60000000 <= component <= 0x68000000 - 0x400
            or reader.words(component, 3) != [0x809A4805, 0x204, 0x80803139]
            or reader.word(component + 0x14) != handle):
        raise RuntimeError("scanner physical identity differs from exact source")
    return {"reference": reference, "component": component, "marker_address": marker_address,
            "resource_handle": handle, "header": reader.words(component, 3)}


class ScannerReader:
    def __init__(self, pid, guardian):
        self.hatch = HatchReader(pid, guardian)
        self.pid, self.guardian = pid, guardian

    def sample(self, hatch_target, allowed_revisions=None):
        h = self.hatch
        h.context()
        rows = [e for e in catalog(h.client)["sensors"]
                if (e["key"], e["variant"], e["index"]) == ("cb4a0b0c", 63, 9)]
        if len(rows) != 1:
            raise RuntimeError("one exact right scanner required")
        entry = rows[0]
        if (entry["activity"] != 15 or entry["sense_schema"] != "8080315e"
                or entry["auth_schema"] != "808030cc"):
            raise RuntimeError("scanner schema/map differs")
        pending = bool(entry["initial_pending"] or entry["update_pending"])
        if pending and allowed_revisions is None:
            raise RuntimeError("scanner logical update pending")
        r, client = h.reader, h.client
        resource, sensor = entry["resource_address"], entry["sensor_address"]
        header = [0x80CC24F5, 0x1A8, 0x808031F0]
        identity = [0xCB4A0B0C, 0x3F000009, 0x8080315E, 0x808030CC]
        if r.words(resource, 3) != header or r.words(sensor, 4) != identity:
            raise RuntimeError("source-pinned scanner controller differs")
        sensor_handle = r.word(resource + 0x104)
        reference = r.words(resource + 0x154, 2)
        binding = scanner_binding(r, reference)
        physical = binding["component"]
        compact_before = r.words(physical + 0x184, 4)
        logical = {"revision": r.word(resource + 0x140), "enabled": client.read("read8", resource + 0x144),
                   "scanning": client.read("read8", resource + 0x148),
                   "progress": real(r.word(resource + 0x14C)), "sensed_revision": r.word(resource + 0x150)}
        state = {"revision": r.word(physical + 0x188), "enabled": client.read("read8", physical + 0x88),
                 "scanning": client.read("read8", physical + 0x18D), "progress": real(r.word(physical + 0x190)),
                 "duration": real(r.word(physical + 0x184)), "owner": r.word(physical + 0x1C)}
        if allowed_revisions is None:
            if (logical != {"revision": 0, "enabled": logical["enabled"], "scanning": 0, "progress": 0.0, "sensed_revision": 0}
                    or logical["enabled"] not in (0, 1) or state["enabled"] not in (0, 1)
                    or state["revision"] != 0 or state["scanning"] != 0
                    or state["progress"] != 0 or not 0 < state["duration"] <= 3600):
                raise RuntimeError("exact revision-zero, inactive scanner prerequisite differs")
        elif (any(logical[n] not in allowed_revisions for n in ("revision", "sensed_revision"))
              or state["revision"] not in allowed_revisions
              or any(obj[n] not in (0, 1) for obj, n in ((logical, "enabled"), (logical, "scanning"), (state, "enabled"), (state, "scanning")))
              or not 0 < state["duration"] <= 3600 or not 0 <= state["progress"] <= state["duration"] + 1
              or not 0 <= logical["progress"] <= 2):
            raise RuntimeError("scanner outside the declared revision/progress domain")
        compact_after = r.words(physical + 0x184, 4)
        coherent = not pending and compact_before == compact_after
        hatch = h.sample()
        if (hatch["physical"]["owner"] != state["owner"] or state["owner"] in (self.guardian, 0xFFFFFFFF)
                or hatch["physical"]["motion_current"] != hatch_target
                or hatch["physical"]["motion_target"] != hatch_target):
            raise RuntimeError("scanner/hatch owner or held physical endpoint differs")
        player, owner = player_snapshot(client, self.guardian)
        if (r.words(resource, 3) != header or r.words(sensor, 4) != identity
                or r.word(resource + 0x104) != sensor_handle or r.words(resource + 0x154, 2) != reference
                or scanner_binding(r, reference) != binding or r.word(physical + 0x1C) != state["owner"]):
            raise RuntimeError("scanner binding changed during sample")
        h.context()
        return {"time": time.time(), "process": list(h.identity), "guardian": owner, "player": player,
                "current": 120, "entry": entry, "binding": binding, "logical": logical,
                "physical": state, "hatch": hatch, "compact_before": compact_before,
                "compact_after": compact_after, "coherent": coherent,
                "writes": 0, "inputs_sent": 0}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--pid", type=int, required=True)
    parser.add_argument("--guardian", type=int, required=True)
    parser.add_argument("--enabled", type=int, choices=(0, 1), required=True)
    parser.add_argument("--hatch-target", type=int, choices=(0, 1), required=True)
    parser.add_argument("--frames", type=int, choices=(1, 4), default=4)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    args.output.mkdir(exist_ok=False)
    reader = ScannerReader(args.pid, args.guardian)
    deadline = time.monotonic() + 3
    while True:
        ready = reader.sample(args.hatch_target)
        if ready["logical"]["enabled"] == ready["physical"]["enabled"] == args.enabled:
            break
        if time.monotonic() >= deadline:
            raise RuntimeError("published Enabled did not reach both native states")
        time.sleep(0.1)
    signature = {key: ready[key] for key in ("process", "guardian", "player", "entry", "binding")}
    signature["physical_owner"] = ready["physical"]["owner"]
    signature["duration"] = ready["physical"]["duration"]
    guard_path = args.output.parent / "guard-baseline.json"
    if not guard_path.exists():
        with guard_path.open("x") as stream:
            json.dump(signature, stream, indent=2)
            stream.write("\n")
    if json.loads(guard_path.read_text()) != signature:
        raise RuntimeError("player pose or scanner binding changed between phases")

    def check_held(sample):
        actual = {key: sample[key] for key in ("process", "guardian", "player", "entry", "binding")}
        actual["physical_owner"] = sample["physical"]["owner"]
        actual["duration"] = sample["physical"]["duration"]
        if actual != signature:
            raise RuntimeError("player pose or scanner binding changed during original frame")

    samples = []
    for index in range(args.frames):
        before = reader.sample(args.hatch_target)
        check_held(before)
        if before["logical"]["enabled"] != args.enabled or before["physical"]["enabled"] != args.enabled:
            raise RuntimeError("Enabled drift before original frame")
        path = args.output / f"{index:02d}.png"
        subprocess.run([sys.executable, "/run/tools/rpcs3ctl.py", "screenshot", str(path), "--full-screen"],
                       check=True, stdout=subprocess.DEVNULL)
        after = reader.sample(args.hatch_target)
        check_held(after)
        if after["logical"]["enabled"] != args.enabled or after["physical"]["enabled"] != args.enabled:
            raise RuntimeError("Enabled drift after original frame")
        samples.append({"image": path.name, "sha256": hashlib.sha256(path.read_bytes()).hexdigest(),
                        "before": before, "after": after})
        (args.output / "samples.json").write_text(json.dumps(samples, indent=2) + "\n")
        print(json.dumps({"frame": index, "enabled": args.enabled, "revision": 0}), flush=True)
        time.sleep(0.25)


if __name__ == "__main__":
    main()
