#!/usr/bin/env python3
"""Verify RSX output bytes independently of the guest's own counters."""
import argparse
import json
from pathlib import Path
import struct

RECTS = [(0, 0, 192, 96), (192, 0, 192, 48), (192, 48, 128, 64),
         (320, 48, 128, 64), (384, 0, 96, 48), (0, 128, 192, 96),
         (192, 128, 128, 64)]


def paint(pixels, stride, rect, color):
    x, y, w, h = rect
    for row in range(y, y + h):
        pixels[row * stride + x:row * stride + x + w] = [color] * w


def check(path, expected):
    raw = path.read_bytes()
    if len(raw) != len(expected) * 4:
        raise ValueError(f"{path}: expected {len(expected) * 4} bytes, got {len(raw)}")
    actual = struct.unpack(f">{len(expected)}I", raw)
    bad = [i for i, (a, e) in enumerate(zip(actual, expected)) if a != e]
    return {"file": path.name, "pixels": len(expected), "mismatches": len(bad),
            "first_mismatches": [{"index": i, "actual": f"{actual[i]:08x}",
                                   "expected": f"{expected[i]:08x}"} for i in bad[:8]]}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    args = parser.parse_args()
    results = []
    for case in range(3):
        width = 128 if case else 64
        expected = [0xff000059 | ((x * 3 & 255) << 16) | ((y * 5 & 255) << 8)
                    for y in range(64) for x in range(width)]
        if case == 2:
            paint(expected, width, (0, 0, 64, 16), 0xff20c070)
        paint(expected, width, (32 if case else 0, 8, 64, 32), 0xff20c070)
        results.append(check(args.directory / f"rsx_blit_pitch_case{case}.argb", expected))
    expected = [0xff354759] * (512 * 256)
    for n, rect in enumerate(RECTS):
        paint(expected, 512, rect, 0xff000000 | ((n + 1) * 0x10203))
    results.append(check(args.directory / "rsx_blit_pitch_atlas.argb", expected))
    print(json.dumps({"passed": all(r["mismatches"] == 0 for r in results),
                      "results": results}, indent=2))
    return int(any(r["mismatches"] for r in results))


if __name__ == "__main__":
    raise SystemExit(main())
