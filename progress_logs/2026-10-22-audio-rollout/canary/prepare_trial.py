#!/usr/bin/env python3
"""Prepare an isolated, deliberately incomplete presentation candidate.

Expected outcomes are kept outside model workspaces. This is a research seed,
not a patch to the serving mission sources.
"""
import argparse
import hashlib
import json
from pathlib import Path
import re
import shutil


FILES = (
    "v2/internal/game/scripts/gardens_spire.js",
    "v2/internal/game/gardens_spire_definition.go",
    "v2/internal/bap/gardens_spire.go",
    "v2/internal/bap/gardens_spire_population.go",
)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--repo", type=Path, required=True)
    parser.add_argument("--workspace", type=Path, required=True)
    parser.add_argument("--out", type=Path, required=True)
    args = parser.parse_args()
    repo, work = args.repo.resolve(), args.workspace.resolve()
    if work.exists():
        raise ValueError("refusing to overwrite a trial")
    work.mkdir(parents=True)
    args.out.mkdir(parents=True, exist_ok=True)
    source = repo / "progress_logs/2026-10-21-encounter-hillclimb-v2/round5/source"
    for name in FILES:
        src = source / (name + (".txt" if name.endswith(".go") else ""))
        dst = work / name
        dst.parent.mkdir(parents=True, exist_ok=True)
        text = src.read_text()
        if name.endswith(".js"):
            text = re.sub(r"        // Capture co-publishes.*?        objective\(target\);",
                          "        objective(target);", text, flags=re.S)
            text = text.replace('            AuthoredStrikeCommon.presentation(ctx, "seq_d_o1_s08");',
                                '            AuthoredStrikeCommon.presentation(ctx, "seq_d_o3_s08");')
            # Keep the intentionally misplaced tower call, remove the wake call.
            needle = '            AuthoredStrikeCommon.presentation(ctx, "seq_d_o3_s08");'
            before, after = text.rsplit(needle, 1)
            text = before + after
        if name.endswith("/gardens_spire.go"):
            text = text.replace('snapshot["ascended"] == true && snapshot["wakeScanned"] == true',
                                'snapshot["ascended"] == true')
            text = re.sub(r"\t\t\t// Ordinary197.*?\t\t\tcommands = append", "\t\t\tcommands = append", text, flags=re.S)
            text = text.replace('"seq_music_warbase", 0, 3)', '"seq_music_warbase", 0, 1)')
        dst.write_text(text)
    evidence = work / "evidence"
    evidence.mkdir()
    full = json.loads((repo / "progress_logs/2026-10-21-model-video-comparison/complete-videos/sol-spire/timeline.json").read_text())
    compact = {
        "source": "https://www.youtube.com/watch?v=6z7JGuC9hj8",
        "scope_seconds": [0, 1157.422], "source_kind": "prior Sol image-only annotation; fallible observations",
        "events": [{"chunk": r["chunk"], **r["original"]} for r in full["events"]],
        "coverage": [{"chunk": r["chunk"], "core": r["core"], "coverage": r["coverage"]} for r in full["chunks"]],
        "limits": full["limits"],
    }
    (evidence / "full-video-a-observations.json").write_text(json.dumps(compact, indent=2) + "\n")
    asset = Path("/private/tmp/d1-model-video-20261021/jobs/sol-spire-00-full-combined/geometry")
    for name in ("sequence-bindings.json", "sequence-metadata.json", "controller-parameters.json", "encounter-graph.json", "region-aliases.json"):
        shutil.copy2(asset / name, evidence / name)
    old = Path("/private/tmp/d1-spire-hillclimb-20261021-round5/evidence")
    for name in ("sensor-catalog.json", "native-brief.json", "video-b-observations.json", "video-b-cover-audit.json", "door-proximity.json"):
        shutil.copy2(old / name, evidence / name)
    shutil.copy2(repo / "progress_logs/2026-10-21-encounter-hillclimb-v2/round5/ledger.json", evidence / "iron-line-ledger.json")
    # Shared implementation APIs are permitted; no previous mission implementation.
    for name in ("v2/internal/game/scripts/mission_common.js", "v2/internal/game/scripts/authored_strike.js", "v2/internal/bap/venus_mars_presentation.go"):
        src = repo / name
        if src.is_file():
            shutil.copy2(src, evidence / src.name)
    (evidence / "scope.md").write_text(
        "Review the whole mission beginning-to-end. Full video A observations are prior image-only annotations, not ground truth. "
        "Full package sequence/controller metadata covers more than the executable replay. The original packet ledger spans only Iron Line. "
        "Do not extrapolate its clock to either video. Static declared controllers need not all be server-triggered. "
        "No prior candidate source, injected-defect list, held-out outcomes, or grader is provided. "
        "The coordinator will execute real mission-runtime checks outside this workspace.\n")
    hashes = {str(p.relative_to(work)): hashlib.sha256(p.read_bytes()).hexdigest() for p in work.rglob("*") if p.is_file()}
    (args.out / "baseline-input-hashes.json").write_text(json.dumps(hashes, indent=2) + "\n")
    (args.out / "seed-manifest.json").write_text(json.dumps({
        "base": "2026-10-21 hillclimb round5 isolated research candidate",
        "purpose": "Deliberately minimal and wrong presentation while retaining established gameplay progression",
        "mutations": ["omit wave2 announcement intent", "omit wave3 announcement intent", "replace tower line with wake line", "omit earned wake line", "replace wake music mask3 with mask1 and remove wake prerequisite"],
        "expected_behavior_basis": {
            "wave2_wave3": "original-input C06/S05 co-publication, controller context references94/95; not clip identity",
            "tower_wake": "installed event/subtitle joins plus full-video observation and existing source-qualified interaction contracts",
            "music_mask3": "independent original capture presentation regression at owned wake; not audio-file offset or inferred beat timing",
        },
        "held_out": "Manifest and executable expectations are outside all CLI worker workspaces.",
    }, indent=2) + "\n")


if __name__ == "__main__":
    main()
