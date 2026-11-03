#!/usr/bin/env python3
"""Freeze completed, manually observed cases; this performs no live controls."""

import hashlib
import json
import shutil
from pathlib import Path


ROOT = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/identity/trial-001")
TRACE = ROOT / "server/roster-probe-traces/decrypted_bap.jsonl"
SPECS = [
    ("HairIndex", "hair-index", 16, 8, [0, 1, 0], [51, 144, 171],
     ["skin-probe-A2", "hair-probe-B1", "hair-probe-A2"], "observed_geometry",
     "Bare scalp changes to a mohawk and returns to bare scalp; hair material color is not part of this claim."),
    ("Face", "face", 0, 16, [584, 585, 584], [171, 180, 201],
     ["hair-probe-A2", "face-probe-B1-later", "face-probe-A2"], "observed_geometry",
     "The head/face mesh changes and returns; ordinary idle animation changes view angle between frames."),
    ("FeatureIndex", "feature-index", 24, 8, [0, 1, 0], [201, 214, 223],
     ["face-probe-A2", "feature-probe-B1", "feature-probe-A2"], "inconclusive_context_or_sensitivity",
     "No clear visible change in this Human masculine context; no unused-field or naming conclusion."),
    ("DecalIndex", "decal-index", 32, 8, [0, 1, 0], [223, 228, 297],
     ["feature-probe-A2", "decal-probe-B1", "decal-probe-A2"], "observed_geometry_or_pattern",
     "A dark forehead marking appears and disappears; color is held at2322."),
    ("LipColor", "lip-color", 56, 16, [2367, 2368, 2367], [297, 302, 313],
     ["decal-probe-A2", "lip-probe-B1", "lip-probe-A2"], "observed_palette",
     "The lip/mouth region changes to a much paler color and returns; surrounding skin is held fixed."),
    ("EyeColor", "eye-color", 72, 16, [2187, 2188, 2187], [313, 318, 339],
     ["lip-probe-A2", "eye-probe-B1", "eye-probe-A2"], "inconclusive_context_or_sensitivity",
     "The iris occupies too few original pixels for a qualified color judgment; no no-effect conclusion."),
    ("HairColor[0]", "hair-color-0", 88, 16, [2412, 2415, 2412], [344, 355, 382],
     ["hair-color-fixture-A1", "haircolor0-probe-B1", "haircolor0-probe-A2"], "observed_palette",
     "With HairIndex1 held, the mohawk changes from pale to orange/red and returns to pale."),
    ("HairColor[1]", "hair-color-1", 104, 16, [2413, 2416, 2413], [382, 387, 398],
     ["haircolor0-probe-A2", "haircolor1-probe-B1", "haircolor1-probe-A2"], "inconclusive_context_or_sensitivity",
     "No clear visible change for this Human masculine hair style1; channel sensitivity is unqualified."),
    ("HairColor[2]", "hair-color-2", 120, 16, [2414, 2417, 2414], [398, 403, 436],
     ["haircolor1-probe-A2", "haircolor2-probe-B1", "haircolor2-probe-A2"], "inconclusive_context_or_sensitivity",
     "No clear visible change for this Human masculine hair style1; channel sensitivity is unqualified."),
    ("DecalColor", "decal-color", 184, 16, [2322, 2323, 2322], [444, 459, 468],
     ["decal-color-fixture-A1", "decalcolor-probe-B1", "decalcolor-probe-A2"], "observed_palette",
     "With DecalIndex1 held, the forehead marking changes from dark to pale and returns to dark."),
]


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    cards = {row["frame"]: row for row in json.loads((ROOT / "human-appearance-original-cards.json").read_text())}
    lines, headers = {}, []
    for line in TRACE.read_bytes().splitlines(keepends=True):
        record = json.loads(line)
        if record.get("kind") == "bap_connection":
            headers.append(line)
        elif record.get("kind") == "bap_frame":
            lines[record["frame_order"]] = line
    receipts = []
    for field, slug, offset, width, values, frames, images, outcome, observation in SPECS:
        selected = [cards[frame] for frame in frames]
        bodies = [bytes.fromhex(row["body_hex"]) for row in selected]
        assert bodies[0] == bodies[2] and len(bodies[0]) == len(bodies[1])
        changed = [bit for bit in range(len(bodies[0]) * 8)
                   if (bodies[0][bit // 8] ^ bodies[1][bit // 8]) & (1 << (7 - bit % 8))]
        assert changed and all(94 + offset <= bit < 94 + offset + width for bit in changed)
        bias = 128 if width == 8 else 32768
        for row, expected in zip(selected, values):
            number = int.from_bytes(bytes.fromhex(row["appearance_hex"]), "big")
            assert ((number >> (240 - offset - width)) & ((1 << width) - 1)) - bias == expected
        out = ROOT / "cases" / ("human-" + slug + "-001")
        out.mkdir(parents=True, exist_ok=False)
        (out / "original-native-frames.jsonl").write_bytes(b"".join(headers + [lines[frame] for frame in frames]))
        (out / "original-cards.json").write_text(json.dumps(selected, indent=2) + "\n")
        for image in images:
            shutil.copyfile(ROOT / "client" / (image + ".png"), out / (image + ".png"))
        receipt = {"case_id": "identity.appearance." + field, "status": outcome + "_pending_root_review",
                   "field": field, "appearance_bit_offset": offset, "width": width, "values": values,
                   "frames": frames, "changed_full_card_bits": changed, "full_card_restore_exact": True,
                   "observation": observation, "snapshot_path": str(out), "images": [image + ".png" for image in images],
                   "held": "Exact full-card bytes outside this leaf; same owned Human masculine Titan2/Light8/helmet1/gear/profile/runtime/clean roster/cursor. Hair style1 is fixed only for hair-color cases; marking1 only for decal-color.",
                   "limits": ["This single native roster consumer only; import/API/peer paths are not automatically promoted.",
                              "Normal native idle animation continues. No interpolated image is original evidence.",
                              "Fixture is disclosed unearned preparation; no mission or reward claim."]}
        (out / "receipt.json").write_text(json.dumps(receipt, indent=2) + "\n")
        manifest = {"case_id": receipt["case_id"], "completed_boundary_frame": frames[-1],
                    "files": {p.name: sha(p) for p in sorted(out.iterdir())}}
        (out / "snapshot-manifest.json").write_text(json.dumps(manifest, indent=2) + "\n")
        for path in out.iterdir():
            path.chmod(0o444)
        out.chmod(0o555)
        receipts.append({**receipt, "manifest": manifest})
    (ROOT / "human-roster-case-receipts.json").write_text(json.dumps(receipts, indent=2) + "\n")
    print(json.dumps({"frozen_cases": len(receipts), "observed": sum(not row["status"].startswith("inconclusive") for row in receipts),
                      "inconclusive": sum(row["status"].startswith("inconclusive") for row in receipts)}))


if __name__ == "__main__":
    main()
