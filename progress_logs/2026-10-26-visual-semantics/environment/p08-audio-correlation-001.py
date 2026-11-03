#!/usr/bin/env python3
"""Recompute the fixed P08 waveform comparison from its preserved PCM inputs.

This is offline evidence analysis for one cue. It never contacts RPCS3.
The original command used direct convolution for energy; FFT convolution here
computes the same sliding sum efficiently for independent review.
"""
import json
from pathlib import Path

import numpy as np
from scipy.io import wavfile
from scipy.signal import butter, correlate, fftconvolve, sosfilt

DIRECTORY = Path(
    "/mnt/srv/tmp/d1-visual-semantics-20261026/environment/"
    "trial-001/p08-sequence-001/client"
)
SAMPLE_RATE = 16000
TEMPLATE_SECONDS = (70, 71)
WINDOWS = (
    ("pre-start-null", 0, 1.5),
    ("fresh-start-window", 2.6, 3.8),
    ("post-identical-window", 3.6, 4.5),
    ("post-restart-window", 5.6, 7.0),
    ("passive-tail", 8, 23.9),
)


def read_pcm(name):
    rate, samples = wavfile.read(DIRECTORY / (name + ".mono16k.wav"))
    assert rate == SAMPLE_RATE and samples.ndim == 1
    return samples.astype(np.float64) / 32768


filter_sections = butter(
    4, (300, 3500), btype="bandpass", fs=SAMPLE_RATE, output="sos"
)
ordinary = sosfilt(filter_sections, read_pcm("ordinary-landing-001"))
template = ordinary[
    int(TEMPLATE_SECONDS[0] * SAMPLE_RATE):
    int(TEMPLATE_SECONDS[1] * SAMPLE_RATE)
]
template = template - template.mean()
query = sosfilt(filter_sections, read_pcm("cue-controls-001"))
cross = correlate(query, template, mode="valid", method="fft")
energy = fftconvolve(query * query, np.ones(len(template)), mode="valid")
correlation = cross / np.sqrt(
    np.maximum(energy * np.sum(template * template), 1e-30)
)

results = {}
for label, first, last in WINDOWS:
    start = int(first * SAMPLE_RATE)
    stop = min(int(last * SAMPLE_RATE), len(correlation))
    peak = int(np.argmax(np.abs(correlation[start:stop]))) + start
    results[label] = {
        "candidate_template_start": peak / SAMPLE_RATE,
        "normalized_correlation": float(correlation[peak]),
        "scan_start_times": [first, last],
    }
print(json.dumps(results, indent=2))
