#!/usr/bin/env python3
# /// script
# requires-python = ">=3.10"
# dependencies = ["Pillow"]
# ///
"""Compare two rpcs3_timing_trial directories; generate wall-clock image pairs."""

import argparse
import json
import math
from pathlib import Path
import statistics

from PIL import Image, ImageChops, ImageDraw, ImageStat


def summarize(trial):
    samples = trial["samples"]
    if len(samples) < 2:
        raise ValueError("not enough telemetry samples")
    active = [s for s in samples if 2.25 <= s["at"] <= 2 + trial["hold"]]
    elapsed = samples[-1]["at"] - samples[0]["at"]
    labels = [s["present_label"] >> 16 for s in samples]
    # This is the game's completed-buffer sequence, not an independent optical
    # proof of unique displayed images. Pair it with camera and screenshot data.
    completed = sum((b - a) & 0xFFFF for a, b in zip(labels, labels[1:]))
    report = {"elapsed": elapsed, "completed_buffers_per_second": completed / elapsed,
              "screenshot_count": len(trial["frames"]),
              "max_sample_gap": max(b["at"] - a["at"] for a, b in zip(samples, samples[1:])),
              "max_capture_seconds": max(f["end"] - f["begin"] for f in trial["frames"]),
              "failures": trial["failures"], "patch_words": trial["identity"]["patch_words"]}
    if "ticks" in samples[0] and "ticks" in samples[-1]:
        report["ticks_per_second"] = ((samples[-1]["ticks"] - samples[0]["ticks"]) & 0xFFFFFFFF) / elapsed
    if all("flip_timebase" in s for s in samples):
        # Sampled changes are a lower bound if polling misses a flip. In
        # particular, the completed-buffer sequence can skip numbers while
        # the game only calls SetFlipImmediate every second VBlank.
        flips = sum(a["flip_timebase"] != b["flip_timebase"] for a, b in zip(samples, samples[1:]))
        report["observed_flip_requests_per_second"] = flips / elapsed
    for field in ("skipped_buffers", "vblank_callbacks"):
        if field in samples[0] and field in samples[-1]:
            report[field + "_per_second"] = ((samples[-1][field] - samples[0][field]) & 0xFFFFFFFF) / elapsed
    poses = [s for s in samples if "pose" in s]
    if poses:
        before = min(poses, key=lambda s: abs(s["at"] - 1.9))["pose"]
        after = min(poses, key=lambda s: abs(s["at"] - (2 + trial["hold"] + 0.5)))["pose"]
        report["start_pose"] = before
        report["end_pose"] = after
        report["displacement"] = math.dist(before["position"], after["position"])
        report["height_above_start_max"] = max(s["pose"]["position"][2] - before["position"][2] for s in poses)
        angles = [math.atan2(s["pose"]["forward"][1], s["pose"]["forward"][0]) for s in poses]
        report["yaw_travel_radians"] = sum(math.remainder(b - a, 2 * math.pi) for a, b in zip(angles, angles[1:]))
    if len(active) > 1 and all("pose" in s for s in active):
        changes = sum(a["pose"]["forward"] != b["pose"]["forward"] for a, b in zip(active, active[1:]))
        report["observed_camera_changes_per_second"] = changes / (active[-1]["at"] - active[0]["at"])
    heads = [s for s in samples if "player_head" in s]
    if heads:
        before = min(heads, key=lambda s: abs(s["at"] - 1.9))["player_head"]
        after = min(heads, key=lambda s: abs(s["at"] - (2 + trial["hold"] + 0.5)))["player_head"]
        report["head_displacement"] = math.dist(before, after)
        report["head_height_above_start_max"] = max(s["player_head"][2] - before[2] for s in heads)
    angles = [s["look_angles"][0] for s in samples if "look_angles" in s]
    if angles:
        report["input_yaw_travel_radians"] = sum(math.remainder(b - a, 2 * math.pi) for a, b in zip(angles, angles[1:]))
    if trial["inputs"]:
        report["input_start"] = trial["inputs"][0]["at"]
        report["input_clear"] = trial["inputs"][-1]["at"]
    return report


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("baseline", type=Path)
    parser.add_argument("candidate", type=Path)
    parser.add_argument("--output-dir", type=Path, required=True)
    args = parser.parse_args()
    trials = [json.loads((directory / "trial.json").read_text()) for directory in (args.baseline, args.candidate)]
    for field in ("action", "hold", "seconds", "interval", "sample_interval"):
        if trials[0][field] != trials[1][field]:
            raise ValueError(f"mismatched trial parameter: {field}")
    args.output_dir.mkdir(parents=True, exist_ok=False)
    configuration_changes = {}
    for section in ("Core", "Video"):
        before = trials[0]["identity"]["configuration"][section]
        after = trials[1]["identity"]["configuration"][section]
        for key in sorted(before.keys() | after.keys()):
            if before.get(key) != after.get(key):
                configuration_changes[f"{section}.{key}"] = {"baseline": before.get(key), "candidate": after.get(key)}
    report = {"action": trials[0]["action"], "baseline": summarize(trials[0]), "candidate": summarize(trials[1]),
              "configuration_changes": configuration_changes, "image_pairs": []}
    pair_targets = [1.8, 2.4, 3.0, 3.6, 4.2, 5.0]
    sheet = Image.new("RGB", (960, len(pair_targets) * 294), "#202020")
    draw = ImageDraw.Draw(sheet)
    for row, target in enumerate(pair_targets):
        images = []
        pair = {"target": target}
        for col, (directory, trial) in enumerate(zip((args.baseline, args.candidate), trials)):
            frame = min(trial["frames"], key=lambda f: abs((f["begin"] + f["end"]) / 2 - target))
            picture = Image.open(directory / frame["file"]).convert("RGB")
            images.append(picture)
            label = "baseline" if col == 0 else "candidate"
            pair[label] = frame
            sheet.paste(picture.resize((480, 270)), (480 * col, row * 294 + 24))
            draw.text((480 * col + 5, row * 294 + 5), f'{label} t={frame["begin"]:.3f}..{frame["end"]:.3f}s', fill="white")
        if images[0].size != images[1].size:
            raise ValueError("screenshot dimensions differ")
        diff = ImageChops.difference(*images)
        diff.save(args.output_dir / f"diff-{target:.1f}.png")
        pair["mean_absolute_rgb_difference"] = statistics.mean(ImageStat.Stat(diff).mean)
        report["image_pairs"].append(pair)
    sheet.save(args.output_dir / "comparison.jpg", quality=90)
    (args.output_dir / "comparison.json").write_text(json.dumps(report, indent=2) + "\n")
    # Image errors also include lighting, animation phase and starting-view
    # differences. Deliberately do not turn these measurements into a pass flag.
    print(json.dumps({key: value for key, value in report.items() if key != "image_pairs"}, indent=2))


if __name__ == "__main__":
    main()
