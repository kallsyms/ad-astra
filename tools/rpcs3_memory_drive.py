#!/usr/bin/env python3
# /// script
# dependencies = ["Pillow>=10"]
# ///
"""Cross both Tower boundaries with physics relocation and one forward input per leg."""

from __future__ import annotations
import argparse
import io
import json
import math
from pathlib import Path
import re
import shutil
import subprocess
import time

from rpcs3_visual_drive import Remote
from verify_bubble_roundtrip import analyze


def inspect_npc_label(image, name, host, region=None, *, brightness=175):
    """Check a named entity label; screenshots still document model rendering."""
    command = ["tesseract", "stdin", "stdout", "--psm", "11"]
    if not shutil.which("tesseract"):
        command = [
            "ssh",
            "-o",
            "BatchMode=yes",
            "-o",
            "ConnectTimeout=5",
            host,
            "tesseract stdin stdout --psm 11",
        ]
    data = image.read_bytes()
    if region is not None:
        from PIL import Image, ImageChops, ImageOps

        im = Image.open(image)
        bounds = tuple(
            round(v * (im.width if i % 2 == 0 else im.height))
            for i, v in enumerate(region)
        )
        crop = im.convert("RGB").crop(bounds)
        # Destiny's name labels are neutral white over textured scenery.
        # Preserve those pixels before scaling; plain grayscale mixes the
        # text with blue walls and idle camera motion moves its baseline.
        red, green, blue = crop.split()
        low = ImageChops.darker(ImageChops.darker(red, green), blue)
        high = ImageChops.lighter(ImageChops.lighter(red, green), blue)
        bright = low.point(lambda value: 255 if value >= (brightness or 0) else 0)
        neutral = ImageChops.subtract(high, low).point(
            lambda value: 255 if value < 45 else 0
        )
        crop = (
            ImageOps.grayscale(crop)
            if brightness is None
            else ImageOps.invert(ImageChops.multiply(bright, neutral))
        )
        crop = crop.resize((crop.width * 6, crop.height * 6), Image.Resampling.LANCZOS)
        buffer = io.BytesIO()
        crop.save(buffer, format="PNG")
        data = buffer.getvalue()
        suffix = ".ocr.png" if brightness == 175 else f".ocr-{brightness if brightness is not None else 'gray'}.png"
        image.with_suffix(suffix).write_bytes(data)
        if command[0] == "ssh":
            command[-1] = "tesseract stdin stdout --psm 6"
        else:
            command[-1] = "6"
    result = subprocess.run(
        command, input=data, capture_output=True, timeout=25, check=True
    )
    text = result.stdout.decode(errors="replace")
    normalize = lambda value: re.sub(r"[^a-z0-9]", "", value.lower())
    expected = name.split(",", 1)[0]
    result = {
        "expected": expected,
        "text": text,
        "matched": normalize(expected) in normalize(text),
        "region": region,
    }
    if region is not None:
        result["brightness"] = brightness
        # Thresholding can damage anti-aliased letters. Try a stricter mask,
        # then the original grayscale crop; every attempt requires the exact name.
        if not result["matched"] and brightness in (175, 185):
            alternate = inspect_npc_label(
                image, name, host, region,
                brightness=185 if brightness == 175 else None,
            )
            alternate["previous_attempts"] = [result, *alternate.get("previous_attempts", [])]
            return alternate
    return result


def route_legs(route):
    legs = route["legs"]
    pairs = [(leg["from"], leg["to"]) for leg in legs]
    if len(pairs) != 2 or pairs[0][0] != 24 or pairs[0][1] not in (0, 16) or pairs[1] != pairs[0][::-1]:
        raise ValueError("route must be Plaza 24 -> North 0 or Hangar 16 -> Plaza 24")
    for leg in legs:
        if "inspection" in leg and (
            not isinstance(leg["inspection"].get("npc"), str)
            or not leg["inspection"]["npc"].strip()
        ):
            raise ValueError("inspection requires an expected NPC name")
        for pose in [leg] + ([leg["inspection"]] if "inspection" in leg else []):
            if "npc_region" in pose:
                region = pose["npc_region"]
                if (
                    len(region) != 4
                    or not all(math.isfinite(v) and 0 <= v <= 1 for v in region)
                    or region[0] >= region[2]
                    or region[1] >= region[3]
                ):
                    raise ValueError("invalid NPC label region")
            for key, length in (("position", 3), ("angles", 2)):
                if len(pose[key]) != length or not all(
                    math.isfinite(v) for v in pose[key]
                ):
                    raise ValueError(f"invalid {key}")
        if not 0 < leg["forward_seconds"] <= 8:
            raise ValueError("forward input must be between zero and eight seconds")
    return legs


def wait_actor_after_arrival(remote, timeout=15):
    """Read only: a bubble report can precede replacement of the camera owner."""
    deadline = time.monotonic() + timeout
    while True:
        try:
            return json.loads(remote.ctl("memory", "actor").stdout)
        except subprocess.CalledProcessError as exc:
            detail = (exc.stderr or b"").decode(errors="replace").strip()
            if detail != "error: transform does not match the following camera owner" or time.monotonic() >= deadline:
                raise
            time.sleep(.5)


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("route", type=Path, help="JSON containing measured boundary poses")
    ap.add_argument("--host", default="a7950x")
    ap.add_argument("--container", required=True)
    ap.add_argument("--control", default="/run/tools/rpcs3ctl.py")
    ap.add_argument("--display", default=":99")
    ap.add_argument("--trace", type=Path, required=True)
    ap.add_argument("--output-dir", type=Path, required=True)
    ap.add_argument("--physics-component", default="auto")
    ap.add_argument("--review-npc-images", action="store_true",
                    help="record OCR misses for manual image review instead of aborting the protocol trial")
    args = ap.parse_args()
    legs = route_legs(json.loads(args.route.read_text()))
    out = args.output_dir
    out.mkdir(parents=True, exist_ok=False)
    remote = Remote(args.host, args.container, args.control, args.display)
    start = time.time()
    result = {
        "status": "incomplete",
        "started_at": start,
        "route": str(args.route),
        "npc_images_require_review": True,
        "legs": [],
    }
    initial = analyze(args.trace)
    candidates = [
        (key, c)
        for key, c in initial["sessions"].items()
        if c["transitions"] and time.time() - c["last_client"] < 15
    ]
    if not candidates:
        raise RuntimeError("finish deterministic Tower setup first")
    connection, _ = max(candidates, key=lambda pair: pair[1]["last_client"])
    result["connection"] = connection

    def current():
        status = json.loads(remote.ctl("pine", "status").stdout)
        if status["status"] != "running":
            raise RuntimeError("emulator is not running")
        session = analyze(args.trace)["sessions"][connection]
        if time.time() - session["last_client"] > 15:
            raise RuntimeError("Tower connection no longer has fresh client traffic")
        if any(
            e["client"] and e["kind"] == 0x0E and e["time"] >= start
            for e in session["events"]
        ):
            raise RuntimeError("client sent an activity leave")
        return session["transitions"][-1]["index"]

    def relocate(index, phase, pose, before, record):
        remote_evidence = (
            f"/run/shots/memory-drive-{int(start * 1000)}-{index}-{phase}.json"
        )
        print(json.dumps({"leg": index, "phase": phase, **pose}), flush=True)
        try:
            remote.ctl(
                "memory",
                "actor",
                "--physics-component",
                args.physics_component,
                "--expect",
                *before["position"],
                "--position",
                *pose["position"],
                "--expect-angles",
                *before["angles"],
                "--angles",
                *pose["angles"],
                "--output",
                remote_evidence,
            )
        finally:
            try:
                with (out / f"{index}-{phase}-relocation.json").open("wb") as f:
                    remote.command(["cat", remote_evidence], stdout=f)
            except Exception as exc:
                record["evidence_copy_error"] = str(exc)

    try:
        remote.ctl("pad", "clear", "--all")
        for index, leg in enumerate(legs):
            if current() != leg["from"]:
                raise RuntimeError("wrong starting bubble for route leg")
            before = json.loads(remote.ctl("memory", "actor").stdout)
            remote.shot(out / f"{index}-before.png")
            record = {"before": before, "waypoint": leg, "forward_inputs": 0}
            result["legs"].append(record)
            relocate(index, "boundary", leg, before, record)
            remote.shot(out / f"{index}-at-boundary.png")
            if current() != leg["from"]:
                raise RuntimeError(
                    "relocation itself crossed; waypoint must remain outside the boundary"
                )
            remote.ctl(
                "pad",
                "stick",
                "left",
                "--x",
                0,
                "--y",
                -1,
                "--duration",
                leg["forward_seconds"],
            )
            record["forward_inputs"] = 1
            deadline = time.monotonic() + 30
            while current() != leg["to"]:
                if time.monotonic() >= deadline:
                    raise RuntimeError(
                        "single forward input did not cross the boundary"
                    )
                time.sleep(1)
            record["arrival"] = time.time()
            remote.shot(out / f"{index}-arrival.png")
            if "inspection" in leg:
                before = wait_actor_after_arrival(remote)
                relocate(index, "inspection", leg["inspection"], before, record)
                if current() != leg["to"]:
                    raise RuntimeError("NPC inspection waypoint left the destination")
                remote.shot(out / f"{index}-npc.png")
            # State 2 can require leaving the overlap corridor. Inspect deeper
            # in the destination first; the actor helper validates the live body
            # before any relocation. Then require the completion report.
            deadline = time.monotonic() + 30
            while True:
                if current() != leg["to"]:
                    raise RuntimeError("left destination before loading completed")
                session = analyze(args.trace)["sessions"][connection]
                crossed_at = session["transitions"][-1]["time"]
                if any(
                    e["time"] >= crossed_at and e.get("authority", {}).get("state") == 2
                    for e in session["events"]
                ):
                    break
                if time.monotonic() >= deadline:
                    raise RuntimeError("destination did not report load completion")
                time.sleep(1)
            record["load_completed"] = time.time()
            print(
                json.dumps({"leg": index, "phase": "dwell", "bubble": leg["to"]}),
                flush=True,
            )
            deadline = time.monotonic() + 60
            while time.monotonic() < deadline:
                if current() != leg["to"]:
                    raise RuntimeError("left destination during dwell")
                time.sleep(min(2, max(0, deadline - time.monotonic())))
            remote.shot(out / f"{index}-dwell-complete.png")
            record["dwell_completed"] = time.time()
            if "inspection" in leg:
                record["npc_label"] = inspect_npc_label(
                    out / f"{index}-dwell-complete.png",
                    leg["inspection"]["npc"],
                    args.host,
                    leg["inspection"].get("npc_region"),
                )
                if not record["npc_label"]["matched"] and not args.review_npc_images:
                    raise RuntimeError("OCR did not recognize the expected destination NPC name; review screenshot")
        if current() != legs[-1]["to"]:
            raise RuntimeError("left final destination during NPC verification")
        result["status"] = "protocol_passed"
    except (Exception, KeyboardInterrupt) as exc:
        detail = (
            exc.stderr.decode(errors="replace").strip()
            if isinstance(exc, subprocess.CalledProcessError) and exc.stderr
            else str(exc)
        )
        result.update(status="failed", error=detail)
        print(json.dumps({"error": str(exc)}), flush=True)
        try:
            remote.shot(out / "failure.png")
            result["failure_screenshot"] = "failure.png"
        except Exception as capture_error:
            result["failure_screenshot_error"] = str(capture_error)
    finally:
        try:
            remote.ctl("pad", "clear", "--all")
        except Exception as exc:
            result["cleanup_error"] = str(exc)
            if result["status"] == "protocol_passed":
                result["status"] = "cleanup_failed"
        proof = analyze(args.trace, since=start, via=legs[0]["to"])
        (out / "protocol.json").write_text(json.dumps(proof, indent=2) + "\n")
        result["protocol_verified"] = proof["passed"]
        if not proof["passed"] and result["status"] == "protocol_passed":
            result["status"] = "unverified"
        result["elapsed"] = time.time() - start
        (out / "summary.json").write_text(json.dumps(result, indent=2) + "\n")
    return 0 if result["status"] == "protocol_passed" else 1


if __name__ == "__main__":
    raise SystemExit(main())
