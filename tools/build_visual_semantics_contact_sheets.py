#!/usr/bin/env python3
"""Create deterministic full-frame review sheets from hash-qualified images.

The plan supplies original image SHA256s. A missing/mismatched source aborts
before any sheet is written; originals are never modified. Output is only a
lossy review aid. Pixel/color analysis must use the preserved original images.
"""
from __future__ import annotations

import argparse
import datetime
import hashlib
import io
import json
import math
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont


def wrap(draw, text, font, width):
    lines, current = [], ""
    for word in text.split():
        candidate = (current + " " + word).strip()
        if current and draw.textlength(candidate, font=font) > width:
            lines.append(current)
            current = word
        else:
            current = candidate
    if current:
        lines.append(current)
    return lines


def build(plan, output):
    output.mkdir(parents=True, exist_ok=False)
    font_path = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    font = ImageFont.truetype(font_path, 18)
    title_font = ImageFont.truetype(font_path, 22)
    qualified = {}
    # Qualify every planned original before rendering any positive illustration.
    for sheet in plan["sheets"]:
        for source in sheet["images"]:
            path = source["read_path"]
            data = Path(path).read_bytes()
            actual = hashlib.sha256(data).hexdigest()
            if actual != source["sha256"]:
                raise ValueError(f"Original hash mismatch: {path}; expected {source['sha256']}, actual {actual}")
            picture = Image.open(io.BytesIO(data))
            picture.load()
            qualified[path] = (picture.convert("RGB"), len(data), data)
    originals = output / "originals"
    originals.mkdir()
    snapshots = {}
    for path, (_, _, data) in qualified.items():
        snapshot = originals / (hashlib.sha256(data).hexdigest() + Path(path).suffix)
        if not snapshot.exists():
            snapshot.write_bytes(data)
        snapshots[path] = str(snapshot.relative_to(output))
    rendered = []
    for sheet in plan["sheets"]:
        columns, cell_width = sheet.get("columns", 3), sheet.get("cell_width", 640)
        rows = math.ceil(len(sheet["images"]) / columns)
        cell_height = max(round(qualified[source["read_path"]][0].height * cell_width /
                                qualified[source["read_path"]][0].width) for source in sheet["images"])
        width, label_height, title_height = columns * cell_width, 56, 72
        scratch = Image.new("RGB", (1, 1))
        scratch_draw = ImageDraw.Draw(scratch)
        footer = wrap(scratch_draw, sheet["limits"], font, width - 24)
        footer_height = 14 + 24 * len(footer)
        canvas = Image.new("RGB", (width, title_height + rows * (cell_height + label_height) + footer_height), "#15191f")
        draw = ImageDraw.Draw(canvas)
        draw.text((12, 8), sheet["title"], font=title_font, fill="white")
        draw.text((12, 39), "Full frames; resized only. Source hashes and accepted scope: visual-review-artifacts.json", font=font, fill="#ced5df")
        source_records = []
        for index, source in enumerate(sheet["images"]):
            original, original_bytes, _ = qualified[source["read_path"]]
            scaled = original.copy()
            scaled.thumbnail((cell_width, cell_height), Image.Resampling.LANCZOS)
            x = (index % columns) * cell_width
            y = title_height + (index // columns) * (cell_height + label_height)
            canvas.paste(scaled, (x + (cell_width - scaled.width) // 2, y + (cell_height - scaled.height) // 2))
            label_lines = wrap(draw, source["label"], font, cell_width - 16)
            if len(label_lines) > 2:
                raise ValueError("Label exceeds two lines: " + source["label"])
            for line, label in enumerate(label_lines):
                draw.text((x + 8, y + cell_height + 3 + line * 23), label, font=font, fill="white")
            source_records.append({**source, "original_bytes": original_bytes,
                                   "original_dimensions": list(original.size), "resized_dimensions": list(scaled.size),
                                   "immutable_package_snapshot": snapshots[source["read_path"]],
                                   "hash_verification": "exact match before image decode"})
        footer_y = title_height + rows * (cell_height + label_height) + 6
        for index, line in enumerate(footer):
            draw.text((12, footer_y + index * 24), line, font=font, fill="#ced5df")
        rendered.append((sheet, canvas, source_records))
    # Keep the entire package bounded without selecting crops or hiding frames.
    quality = 80
    while True:
        encoded = []
        for sheet, canvas, sources in rendered:
            buffer = io.BytesIO()
            canvas.save(buffer, "JPEG", quality=quality, optimize=True, subsampling=0)
            encoded.append((sheet, canvas, sources, buffer.getvalue()))
        if sum(len(data) for _, _, _, data in encoded) <= plan.get("maximum_total_bytes", 950000):
            break
        quality -= 5
        if quality < 45:
            raise ValueError("Package cannot fit byte budget while preserving planned frames")
    artifacts = []
    for sheet, canvas, sources, data in encoded:
        destination = output / sheet["filename"]
        destination.write_bytes(data)
        artifacts.append({"path": sheet["filename"], "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest(),
                          "dimensions": list(canvas.size), "root_review_ids": sheet["root_review_ids"],
                          "sources": sources, "accepted_scope_limits": sheet["limits"],
                          "transform": {"resize": "Pillow LANCZOS; preserve aspect ratio; full original frame",
                                        "crop": None, "color_adjustment": None, "rgb_conversion": True,
                                        "labels": "Outside original image bounds", "jpeg_quality": quality,
                                        "jpeg_subsampling": 0, "jpeg_optimize": True}})
    receipt = {"generated_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
               "tool_sha256": hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
               "plan_sha256": hashlib.sha256(json.dumps(plan, sort_keys=True).encode()).hexdigest(),
               "artifacts": artifacts, "total_image_bytes": sum(row["bytes"] for row in artifacts),
               "missing_supporting_evidence": plan.get("missing_supporting_evidence", []),
               "limits": ["Downscaled JPEGs are review aids; originals remain the evidence for pixel/color analysis.",
                          "Screenshots alone do not establish field semantics; root reviews retain wire/state/control evidence.",
                          "No original image or active log was modified or copied over."]}
    (output / "visual-review-artifacts.json").write_text(json.dumps(receipt, indent=2) + "\n")
    return receipt


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--plan", type=Path, required=True)
    parser.add_argument("--output-dir", type=Path, required=True)
    args = parser.parse_args()
    receipt = build(json.loads(args.plan.read_text()), args.output_dir)
    print(json.dumps({"artifacts": len(receipt["artifacts"]), "total_image_bytes": receipt["total_image_bytes"]}))


if __name__ == "__main__":
    main()
