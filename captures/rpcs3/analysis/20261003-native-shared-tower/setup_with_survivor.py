#!/usr/bin/env python3
"""Deterministic menu inputs with OCR checkpoints, ending at a live Tower spawn."""

from __future__ import annotations
import argparse
import json
import re
from pathlib import Path
import subprocess
import time

import sys
sys.path.insert(0, str(Path("tools").resolve()))
from rpcs3_visual_drive import Remote
from verify_bubble_roundtrip import analyze


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--host", default="a7950x")
    ap.add_argument("--container", required=True)
    ap.add_argument("--control", default="/run/tools/rpcs3ctl.py")
    ap.add_argument("--display", default=":99")
    ap.add_argument(
        "--from-screen", choices=["title", "character", "orbit"], default="title"
    )
    ap.add_argument("--trace", required=True, type=Path)
    ap.add_argument("--output-dir", required=True, type=Path)
    ap.add_argument("--stop-at-orbit", action="store_true", help="finish before choosing a destination")
    ap.add_argument("--survivor", required=True)
    args = ap.parse_args()
    out = args.output_dir
    out.mkdir(parents=True, exist_ok=False)
    remote = Remote(args.host, args.container, args.control, args.display)
    survivor = Remote(args.host, args.survivor, args.control, args.display)
    last_pulse = time.monotonic()

    def idle(seconds):
        nonlocal last_pulse
        end = time.monotonic() + seconds
        while time.monotonic() < end:
            time.sleep(min(5, max(0, end - time.monotonic())))
            if time.monotonic() - last_pulse < 30:
                continue
            pose = json.loads(survivor.ctl("memory", "pose").stdout)
            if pose["camera_mode"] != 0:
                raise RuntimeError("survivor lost playable Tower camera; stop setup for review")
            # One process owns both controllers sequentially. No background
            # input thread, memory writes or inputs during another action.
            survivor.ctl("pad", "stick", "left", "--x", 0, "--y", -.5, "--duration", .2)
            survivor.ctl("pad", "stick", "left", "--x", 0, "--y", .5, "--duration", .2)
            survivor.ctl("pad", "press", "dpad_up", "--duration", .2)
            with (out / "survivor-inputs.jsonl").open("a") as journal:
                journal.write(json.dumps({"time": time.time(), "container": args.survivor,
                    "camera": pose["camera_mode"], "actions": "forward.2/back.2/wave.2"}) + "\n")
            last_pulse = time.monotonic()

    start = time.time()
    events = []

    def checkpoint(name, words):
        deadline = time.monotonic() + (8 if name == "character-hover" else 180)
        signup_declined = False
        while time.monotonic() < deadline:
            image = out / f"{name}.png"
            remote.shot(image)
            # The calibrated menu flow uses a 1280x720 display. Isolate the
            # orbit button: full-screen OCR often splits its letters across
            # ship/planet edges behind the translucent panel.
            ocr_command = "tesseract stdin stdout --psm 11"
            if name == "orbit":
                ocr_command = (
                    "convert png:- -crop 220x42+115+524 -resize 300% png:- "
                    "| tesseract stdin stdout --psm 7"
                )
            text = (
                subprocess.run(
                    [
                        "ssh",
                        "-o",
                        "BatchMode=yes",
                        "-o",
                        "ConnectTimeout=5",
                        args.host,
                        ocr_command,
                    ],
                    input=image.read_bytes(),
                    capture_output=True,
                    check=True,
                    timeout=25,
                )
                .stdout.decode(errors="replace")
                .lower()
            )
            # A single centered card can lose its small class label in full-frame
            # OCR. Read the roster region at higher resolution before timing out.
            if name == "character" and "titan" not in text:
                roster = subprocess.run(
                    ["ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=5", args.host,
                     "convert png:- -crop 540x370+720+180 -resize 300% png:- | tesseract stdin stdout --psm 11"],
                    input=image.read_bytes(), capture_output=True, check=True, timeout=25,
                ).stdout.decode(errors="replace").lower()
                text += "\n" + roster
            normalized = re.sub(r"[^a-z0-9]", "", text)
            if (name == "character" and not signup_declined
                    and "joinandconquer" in normalized and "notnow" in normalized):
                events.append({"optional_prompt": "signup", "time": time.time(), "text": text})
                print(json.dumps(events[-1]), flush=True)
                press("circle", 0.2)
                signup_declined = True
                idle(2)
                continue
            if all(re.sub(r"[^a-z0-9]", "", word.lower()) in normalized for word in words):
                events.append({"checkpoint": name, "time": time.time(), "text": text})
                print(json.dumps(events[-1]), flush=True)
                return text
            idle(3)
        raise RuntimeError(f"{name} checkpoint timed out; inspect saved image")

    def press(button, duration):
        remote.ctl("pad", "press", button, "--duration", duration)
        events.append({"button": button, "duration": duration, "time": time.time()})

    def stick(x, y, duration):
        remote.ctl("pad", "stick", "left", "--x", x, "--y", y, "--duration", duration)
        events.append({"stick": [x, y], "duration": duration, "time": time.time()})

    status, error = "failed", None
    try:
        # start --wait-pine can expose metadata while the emulator still
        # reports shutdown; wait for the game before sending any pad input.
        deadline = time.monotonic() + 90
        while time.monotonic() < deadline:
            try:
                if (
                    json.loads(remote.ctl("pine", "status").stdout)["status"]
                    == "running"
                ):
                    break
            except subprocess.SubprocessError:
                pass
            idle(1)
        else:
            raise RuntimeError("RPCS3 did not start running")
        remote.ctl("pad", "clear", "--all")
        if args.from_screen == "title":
            checkpoint("title", ["press", "play"])
            press("cross", 0.7)
        if args.from_screen != "orbit":
            # The database roster may contain only the seeded Titan.
            roster_text = checkpoint("character", ["titan"])
            if "warlock" not in roster_text and "hunter" not in roster_text:
                # The database's single card is centered lower than the old
                # three-card capture; select it from the initial cursor.
                stick(0.85, -0.2, 0.7)
                # Prior guest observation established a shortfall at x698;
                # this ordinary correction reached the actual card hover.
                stick(1, -0.3, 0.25)
                checkpoint("character-hover", ["select character", "log in"])
            else:
                # Original three-card layout.
                stick(0.85, -0.45, 1.2)
                stick(0, 0.45, 0.35)
            idle(0.25)
            press("cross", 0.3)
            idle(0.25)
            press("cross", 0.3)
        checkpoint("orbit", ["set destination"])
        if args.stop_at_orbit:
            status = "in_orbit"
        else:
            # Same inputs as orbit_launch_tower_headless_probe.d1script.
            press("cross", 0.15)
            idle(2)
            stick(-1, 0.43, 2.2)
            stick(0.45, -0.8, 0.38)
            press("cross", 0.75)
            idle(3)
            press("cross", 0.75)
            idle(3)
            stick(1, 0.45, 1)
            idle(0.5)
            # The Launch outline becomes bright only while the controller
            # cursor is over it. Correct the timed diagonal on the dedicated
            # 1280x720 display before pressing Cross.
            for attempt in range(9):
                remote.shot(out / "launch.png")
                probe = remote.command([
                    "python3", "-c",
                    "from PIL import Image; "
                    "im=Image.open('/run/shots/driver.png').convert('RGB'); "
                    "print(max(sum(min(im.getpixel((x,y)))>150 "
                    "for x in range(905,1145)) for y in range(505,565)))",
                ], stdout=subprocess.PIPE, stderr=subprocess.PIPE)
                if int(probe.stdout) > 180:
                    # The outline lights while the cursor still overlaps the
                    # upper edge; move its center inside the clickable area.
                    stick(0, 1, 0.2)
                    press("cross", 0.5)
                    break
                stick(1, 0.45, 0.12)
            else:
                raise RuntimeError("controller cursor did not highlight Tower Launch")
            idle(15)
            press("cross", 1.2)
            deadline = time.monotonic() + 180
            while time.monotonic() < deadline:
                proof = analyze(args.trace)
                live = any(
                    c["transitions"]
                    and c["transitions"][-1]["index"] == 24
                    and c["transitions"][-1]["time"] >= start
                    and time.time() - c["last_client"] < 15
                    and not any(
                        e["client"] and e["kind"] == 0x0E and e["time"] >= start
                        for e in c["events"]
                    )
                    for c in proof["sessions"].values()
                )
                pose = json.loads(remote.ctl("memory", "pose").stdout)
                if live and pose["camera_mode"] == 0:
                    remote.shot(out / "tower-spawn.png")
                    status = "in_world"
                    break
                idle(3)
            if status != "in_world":
                remote.shot(out / "world-timeout.png")
                raise RuntimeError("fresh Tower following camera did not become active")
    except (Exception, KeyboardInterrupt) as exc:
        error = str(exc)
    finally:
        try:
            remote.ctl("pad", "clear", "--all")
        except Exception as exc:
            error = error or str(exc)
        result = {
            "status": status,
            "error": error,
            "started_at": start,
            "elapsed": time.time() - start,
            "events": events,
        }
        (out / "summary.json").write_text(json.dumps(result, indent=2) + "\n")
        print(json.dumps({"status": status, "error": error}), flush=True)
    return 0 if status in ("in_world", "in_orbit") and not error else 1


if __name__ == "__main__":
    raise SystemExit(main())
