#!/usr/bin/env python3
# /// script
# requires-python = ">=3.10"
# dependencies = ["Pillow", "PyYAML", "mss; sys_platform == 'linux'"]
# ///
"""Wall-clock pad, screenshot and read-only timing trial on a dedicated RPCS3 display."""

from __future__ import annotations

import argparse
import json
import math
import os
from pathlib import Path
import struct
import sys
import threading
import time

from rpcs3ctl import PineClient, pad_button_mask, screenshot, rpcs3_config_path
from rpcs3_memory import pose_snapshot, floats


def wait_until(deadline, stop):
    return stop.wait(max(0, deadline - time.monotonic()))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--action", choices=["idle", "walk", "look", "jump", "cursor"], required=True)
    parser.add_argument("--hold", type=float, default=2.0)
    parser.add_argument("--seconds", type=float, default=8.0)
    parser.add_argument("--interval", type=float, default=0.2)
    parser.add_argument("--sample-interval", type=float, default=0.01)
    args = parser.parse_args()
    if not (0 < args.hold <= 10 and 2 + args.hold < args.seconds <= 60 and 0.05 <= args.interval <= 1):
        parser.error("require 0 < hold <= 10, 2 + hold < seconds <= 60, interval 0.05..1")
    if not 0.005 <= args.sample_interval <= 0.2:
        parser.error("sample interval must be 0.005..0.2 seconds")
    args.output_dir.mkdir(parents=True, exist_ok=False)
    client = PineClient(timeout=2)
    identity = client.snapshot()
    if identity.get("id") != "NPUB31202" or identity.get("game-version") != "01.24" or client.status()["status"] != "running":
        raise RuntimeError("expected running Destiny NPUB31202 01.24")
    # Copy only timing/render configuration; never RPCN credentials or console IDs.
    import yaml
    config = yaml.safe_load(rpcs3_config_path().read_text())
    if any(config["Core"].get(name) != "Recompiler (LLVM)" for name in ("PPU Decoder", "SPU Decoder")):
        raise RuntimeError("timing comparisons require both PPU and SPU LLVM")
    identity["configuration"] = {section: config[section] for section in ("Core", "Video")}
    identity["patch_words"] = dict(zip(
        ("minimum_hi", "minimum_lo", "fixed_tick_override", "presentation_mode", "buffer_age"),
        client.read_many([("read32", 0x2BB3E4), ("read32", 0x2BB3F0), ("read8", 0x1899A1C),
                          ("read32", 0x189B330), ("read32", 0x189B350)])))
    words = identity["patch_words"]
    if (words["minimum_hi"], words["minimum_lo"]) not in (
        (0x3C6041AD, 0x60697777), (0x3C6040A0, 0x60690000)
    ) or words["fixed_tick_override"] not in (0, 1):
        raise RuntimeError("unsupported timing instructions; refusing this build")
    client.d1_pad_clear()
    stop = threading.Event()
    start = time.monotonic() + 1
    inputs, samples, frames, failures = [], [], [], []
    grabber = None
    if sys.platform == "linux":
        if not os.environ.get("DISPLAY"):
            raise RuntimeError("run on the dedicated RPCS3 DISPLAY")
        import mss
        grabber = mss.MSS()

    def controller():
        pad = PineClient(timeout=2)
        state = {"walk": {"ly": 0}, "look": {"rx": 200},
                 "cursor": {"lx": 200}, "jump": {"buttons": pad_button_mask(["cross"])},
                 "idle": {}}[args.action]
        hold = 0.12 if args.action == "jump" else args.hold
        try:
            if wait_until(start + 2, stop):
                return
            # Refresh a short TTL so cancellation or process failure releases input.
            deadline = start + 2 + hold
            while time.monotonic() < deadline and not stop.is_set():
                before = time.monotonic() - start
                pad.d1_pad_set(**state, ttl_ms=200)
                inputs.append({"at": before, "ack": time.monotonic() - start, "state": state})
                stop.wait(min(0.05, max(0, deadline - time.monotonic())))
        except Exception as exc:
            failures.append({"worker": "controller", "error": str(exc)})
            stop.set()
        finally:
            pad.d1_pad_clear()
            inputs.append({"at": time.monotonic() - start, "clear": True})

    def telemetry():
        reader = PineClient(timeout=2)
        tick = 0
        try:
            while not wait_until(start + tick * args.sample_interval, stop):
                at = time.monotonic() - start
                if at > args.seconds:
                    break
                clock, config, label, flip_time, skipped, vblanks = reader.read_many([
                    ("read32", 0x1AB6710), ("read32", 0x1AB675C), ("read32", 0x189B33C),
                    ("read64", 0x189B348), ("read32", 0x189B32C), ("read32", 0x189B338)])
                row = {"at": at, "target": tick * args.sample_interval, "present_label": label,
                       "flip_timebase": flip_time, "skipped_buffers": skipped,
                       "vblank_callbacks": vblanks}
                if 0x10000 <= clock <= 0xDFFFFFF0:
                    rate, step, count = reader.read_many([("read32", clock + n) for n in (4, 8, 12)])
                    row.update(tick_rate=rate, tick_seconds=struct.unpack(">f", struct.pack(">I", step))[0], ticks=count)
                if tick == 0 and 0x10000 <= config <= 0xDFFFFF80:
                    row["scheduler_words"] = reader.read_many([("read32", config + n) for n in range(0, 0x48, 4)])
                try:
                    row["pose"] = pose_snapshot(reader)
                    if row["pose"]["camera_mode"] in (0, 4):
                        player = row["pose"]["address"] - 0x460
                        row["player_head"] = floats(reader, player + 0xC, 3)
                        look = reader.read("read32", 0x1B294C4)
                        if 0x30000000 <= look < 0x40000000:
                            row["look_angles"] = floats(reader, look + 0x38, 2)
                except RuntimeError as exc:
                    row["pose_unavailable"] = str(exc)
                row["end"] = time.monotonic() - start
                samples.append(row)
                tick = max(tick + 1, math.ceil((time.monotonic() - start) / args.sample_interval))
        except Exception as exc:
            failures.append({"worker": "telemetry", "error": str(exc)})
            stop.set()

    threads = [threading.Thread(target=controller), threading.Thread(target=telemetry)]
    try:
        for thread in threads:
            thread.start()
        index = 0
        while not wait_until(start + index * args.interval, stop):
            at = time.monotonic() - start
            if at > args.seconds:
                break
            name = f"frame-{index:04d}.png"
            if grabber is None:
                screenshot(args.output_dir / name, full_screen=True)
            else:
                from PIL import Image
                shot = grabber.grab(grabber.monitors[0])
                # A persistent X11 connection avoids ImageMagick import's
                # roughly one-second capture latency in the headless runtime.
                Image.frombytes("RGB", shot.size, shot.bgra, "raw", "BGRX").save(
                    args.output_dir / name, compress_level=1)
            frames.append({"file": name, "target": index * args.interval, "begin": at,
                           "end": time.monotonic() - start})
            # Do not conceal missed deadlines by taking a burst of late screenshots.
            index = max(index + 1, math.ceil((time.monotonic() - start) / args.interval))
    except BaseException as exc:
        failures.append({"worker": "capture", "error": str(exc)})
        raise
    finally:
        stop.set()
        for thread in threads:
            thread.join()
        client.d1_pad_clear()
        if grabber is not None:
            grabber.close()
        report = {"identity": identity, "action": args.action, "hold": args.hold,
                  "seconds": args.seconds, "interval": args.interval,
                  "sample_interval": args.sample_interval, "inputs": inputs,
                  "samples": samples, "frames": frames, "failures": failures}
        (args.output_dir / "trial.json").write_text(json.dumps(report, indent=2) + "\n")
    if failures:
        raise RuntimeError(f"trial failed: {failures}")
    print(json.dumps({"output": str(args.output_dir), "frames": len(frames), "samples": len(samples)}))


if __name__ == "__main__":
    main()
