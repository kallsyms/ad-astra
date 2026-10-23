#!/usr/bin/env python3
"""Rank extracted audio occurrences in a gameplay WAV using audfprint landmarks.

Requires numpy, scipy and a separately installed dpwe/audfprint checkout.
Results are evidence candidates, not calibrated probabilities or proof of the
game event that started playback. References may be stems or partial segments.
"""

import argparse
from collections import Counter, defaultdict
import hashlib
import json
import math
from pathlib import Path
import sys

import numpy as np
from scipy.io import wavfile
from scipy.signal import resample_poly


SAMPLE_RATE = 11025


def sha256(path):
    digest = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b""):
            digest.update(block)
    return digest.hexdigest()


def reference_pipeline_sources():
    directory = Path(__file__).resolve().parent
    return {name: sha256(directory / name) for name in
            ("audio_landmark_match.py", "audio_reference_fingerprints.py")}


def read_mono(path):
    rate, samples = wavfile.read(path)
    dtype = samples.dtype
    samples = samples.astype(np.float64)
    if dtype == np.uint8:
        samples = (samples - 128) / 128
    elif np.issubdtype(dtype, np.signedinteger):
        samples /= float(2 ** (np.iinfo(dtype).bits - 1))
    elif not np.issubdtype(dtype, np.floating):
        raise ValueError(f"unsupported PCM dtype: {dtype}")
    if samples.ndim == 2:
        samples = samples.mean(axis=1)
    if samples.ndim != 1 or not len(samples) or not np.isfinite(samples).all():
        raise ValueError(f"invalid or empty PCM: {path}")
    divisor = math.gcd(rate, SAMPLE_RATE)
    return resample_poly(samples, SAMPLE_RATE // divisor, rate // divisor)


def offset_peaks(reference, lookup, hop, count, separation):
    """Vote for query minus reference time; retain distributed support."""
    pairs = [
        (int(query_time - ref_time), int(ref_time), int(fingerprint))
        for ref_time, fingerprint in reference
        for query_time in lookup[int(fingerprint)]
    ]
    if not pairs:
        return []
    pairs = np.asarray(pairs, dtype=np.int64)
    histogram = Counter(pairs[:, 0])
    scores = {offset: sum(histogram[offset + delta] for delta in (-1, 0, 1))
              for offset in histogram}
    peaks = []
    for offset in sorted(scores, key=lambda value: (-scores[value], value)):
        if any(abs(offset - peak["frame_offset"]) * hop < separation for peak in peaks):
            continue
        hits = pairs[np.abs(pairs[:, 0] - offset) <= 1]
        unique = np.unique(hits[:, 1:], axis=0)
        start, end = float(unique[:, 0].min() * hop), float(unique[:, 0].max() * hop)
        peaks.append(dict(
            frame_offset=int(offset), offset_seconds=float(offset * hop),
            distinct_reference_landmarks=len(unique),
            reference_support_seconds=[start, end],
            query_support_seconds=[float(offset * hop + start), float(offset * hop + end)],
            supported_half_second_bins=len(set(np.floor(unique[:, 0] * hop * 2).astype(int))),
        ))
        if len(peaks) >= count:
            break
    return peaks


def match(args):
    if args.output.exists():
        raise ValueError(f"refusing to overwrite {args.output}")
    if args.density <= 0 or args.peaks < 1 or args.separation <= 0:
        raise ValueError("density, peaks and separation must be positive")
    references = sorted(args.references.glob("*.wav"))
    if not references:
        raise ValueError("no reference WAV files")
    sys.path.insert(0, str(args.audfprint.resolve(strict=True)))
    import audfprint_analyze

    analyzer = audfprint_analyze.Analyzer(density=args.density)
    hop = analyzer.n_hop / SAMPLE_RATE
    dependency_sources = {path.name: sha256(path) for path in sorted(args.audfprint.glob("*.py"))}
    cached = {}
    cache_dir = getattr(args, "reference_fingerprints", None)
    if cache_dir:
        cache_index = json.loads((cache_dir / "index.json").read_text())
        expected = dict(sample_rate=SAMPLE_RATE, density=args.density, hop_seconds=hop)
        if (cache_index["parameters"] != expected
                or cache_index["dependency_sources"] != dependency_sources
                or cache_index.get("reference_pipeline_sources") != reference_pipeline_sources()):
            raise ValueError("reference fingerprint parameters or analyzer sources differ")
        cached = {row["reference"]: row for row in cache_index["references"]}

    def fingerprints(samples):
        return audfprint_analyze.landmarks2hashes(
            analyzer.peaks2landmarks(analyzer.find_peaks(samples, SAMPLE_RATE)))

    query = read_mono(args.query)
    query_hashes = fingerprints(query)
    lookup = defaultdict(list)
    for time, fingerprint in query_hashes:
        lookup[int(fingerprint)].append(int(time))
    rows = []
    for path in references:
        source_hash = sha256(path)
        if cache_dir:
            if path.name not in cached or cached[path.name]["sha256"] != source_hash:
                raise ValueError(f"reference fingerprint WAV missing or changed: {path.name}")
            entry = cached[path.name]
            fingerprint_path = cache_dir / entry["fingerprint_file"]
            if sha256(fingerprint_path) != entry["fingerprint_sha256"]:
                raise ValueError(f"reference fingerprint cache changed: {path.name}")
            with np.load(fingerprint_path, allow_pickle=False) as archive:
                reference = archive["hashes"]
            if reference.ndim != 2 or reference.shape[1] != 2 or len(reference) != entry["landmarks"]:
                raise ValueError(f"invalid reference fingerprint shape: {path.name}")
            duration = entry["duration_seconds"]
        else:
            samples = read_mono(path)
            reference = fingerprints(samples)
            duration = len(samples) / SAMPLE_RATE
        peaks = offset_peaks(reference, lookup, hop, args.peaks, args.separation)
        shuffled = reference.copy()
        # Stable per-file null: preserve hash frequencies and destroy timing.
        # This is a diagnostic null, not a false-positive probability estimate.
        np.random.default_rng(321).shuffle(shuffled[:, 0])
        null = offset_peaks(shuffled, lookup, hop, 1, args.separation)
        rows.append(dict(
            reference=path.name, sha256=source_hash, duration_seconds=duration,
            reference_landmarks=len(reference), peaks=peaks, shuffled_time_null=null,
        ))
    result = dict(
        format_version=1, query=str(args.query), query_sha256=sha256(args.query),
        query_duration_seconds=len(query) / SAMPLE_RATE,
        query_landmarks=len(query_hashes),
        parameters=dict(sample_rate=SAMPLE_RATE, density=args.density, hop_seconds=hop,
                        offset_tolerance_frames=1, peaks=args.peaks, separation_seconds=args.separation),
        dependency_sources=dependency_sources,
        references=rows,
        limits=[
            "No match is not proof of absence; mixing, pitch, versions and short clips affect recall.",
            "An offset extrapolates reference sample zero; it does not prove playback began there.",
            "Loops and shared stems can produce several valid alignments and ambiguous controllers.",
            "The shuffled-time null is one diagnostic control, not a calibrated significance test.",
            "Audible occurrence does not establish a server trigger or controller argument mask.",
        ],
    )
    if cache_dir:
        result["reference_fingerprint_cache"] = dict(
            index_sha256=sha256(cache_dir / "index.json"),
            reference_pipeline_sources=reference_pipeline_sources())
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, indent=2) + "\n")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--audfprint", type=Path, required=True)
    parser.add_argument("--query", type=Path, required=True, help="gameplay PCM WAV; its sample zero defines time zero")
    parser.add_argument("--references", type=Path, required=True, help="directory of extracted PCM WAV references")
    parser.add_argument("--reference-fingerprints", type=Path,
                        help="optional verified cache from audio_reference_fingerprints.py")
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--density", type=float, default=30)
    parser.add_argument("--peaks", type=int, default=5)
    parser.add_argument("--separation", type=float, default=3, help="minimum seconds between reported offset peaks")
    args = parser.parse_args()
    try:
        match(args)
    except (ValueError, OSError) as error:
        parser.exit(2, f"error: {error}\n")


if __name__ == "__main__":
    main()
