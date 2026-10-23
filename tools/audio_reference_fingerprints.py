#!/usr/bin/env python3
"""Cache audfprint reference hashes with exact waveform and analyzer provenance."""

import argparse
import json
from pathlib import Path
import sys

import numpy as np

import audio_landmark_match as matching


def prepare(args):
    references = sorted(args.references.glob("*.wav"))
    if not references:
        raise ValueError("no reference WAV files")
    if args.density <= 0:
        raise ValueError("density must be positive")
    args.output_dir.mkdir(parents=True, exist_ok=False)
    sys.path.insert(0, str(args.audfprint.resolve(strict=True)))
    import audfprint_analyze

    analyzer = audfprint_analyze.Analyzer(density=args.density)
    rows = []
    for path in references:
        samples = matching.read_mono(path)
        hashes = audfprint_analyze.landmarks2hashes(
            analyzer.peaks2landmarks(analyzer.find_peaks(samples, matching.SAMPLE_RATE)))
        target = args.output_dir / (path.name + ".npz")
        np.savez_compressed(target, hashes=hashes)
        rows.append(dict(reference=path.name, sha256=matching.sha256(path),
                         duration_seconds=len(samples) / matching.SAMPLE_RATE,
                         landmarks=len(hashes), fingerprint_file=target.name,
                         fingerprint_sha256=matching.sha256(target)))
    index = dict(
        format_version=1,
        parameters=dict(sample_rate=matching.SAMPLE_RATE, density=args.density,
                        hop_seconds=analyzer.n_hop / matching.SAMPLE_RATE),
        dependency_sources={path.name: matching.sha256(path) for path in sorted(args.audfprint.glob("*.py"))},
        reference_pipeline_sources=matching.reference_pipeline_sources(),
        references=rows,
        limits=["Cached landmark identities are candidates, not evidence of playback or calibrated detection."])
    (args.output_dir / "index.json").write_text(json.dumps(index, indent=2) + "\n")
    print(json.dumps(dict(references=len(rows), landmarks=sum(row["landmarks"] for row in rows))))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--audfprint", type=Path, required=True)
    parser.add_argument("--references", type=Path, required=True)
    parser.add_argument("--density", type=float, default=30)
    parser.add_argument("--output-dir", type=Path, required=True)
    args = parser.parse_args()
    try:
        prepare(args)
    except (OSError, ValueError) as error:
        parser.exit(2, f"error: {error}\n")


if __name__ == "__main__":
    main()
