#!/usr/bin/env python3
"""Fit the pinned loop at the observed playback phase, including zero tails."""
import importlib.util
import json
from pathlib import Path

import numpy as np
from scipy.signal import sosfilt

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/environment')
spec = importlib.util.spec_from_file_location('audio', ROOT / 'p08-f11-audio-analysis-002.py')
audio = importlib.util.module_from_spec(spec)
spec.loader.exec_module(audio)
BASE = audio.BASE
query = sosfilt(audio.FILTER, audio.read(BASE / 'client/music-controls-002.wav'))
reference = sosfilt(audio.FILTER, audio.read(BASE / 'setup/references/523054196.wav'))
results = []
for label, loop_start in [('A1', 21.9875625), ('A2', 104.952875)]:
    rows = []
    for second in range(0, 45):
        template = reference[second * audio.RATE:(second + 1) * audio.RATE]
        expected = round((loop_start + second) * audio.RATE)
        lower, upper = expected - 320, expected + audio.RATE + 320
        sample = query[lower:upper]
        coefficients, _ = audio.matches(sample, template)
        offset = int(np.argmax(np.abs(coefficients)))
        observed = sample[offset:offset + len(template)]
        centered = template - template.mean()
        gain = float(np.dot(observed, centered) / np.dot(centered, centered))
        rows.append({'reference_loop_seconds': [second, second + 1],
                     'audio_seconds': (lower + offset) / audio.RATE,
                     'normalized_correlation': float(coefficients[offset]),
                     'least_squares_gain': gain})
    results.append({'activation': label, 'loop_start_observed_audio_seconds': loop_start,
                    'matches': rows})
path = BASE / 'client/music-release-fit-002.json'
with path.open('x') as stream:
    json.dump({'method': 'Pinned1s loop segments, predicted playback phase ±20ms; fitted gain and normalized correlation',
               'loop_anchors': 'Independent maximum matches of reference0..1s in A1/A2',
               'limits': 'Ambient audio remains. Zero gain is not assumed; no exact native dispatch-to-sample latency is claimed.',
               'fits': results}, stream, indent=2)
    stream.write('\n')
for result in results:
    print(result['activation'], result['matches'][:14])
