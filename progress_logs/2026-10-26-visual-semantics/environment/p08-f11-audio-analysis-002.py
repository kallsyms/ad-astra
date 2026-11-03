#!/usr/bin/env python3
"""Reproduce bounded cue matches from the closed F11 trial audio."""
import hashlib
import json
from pathlib import Path

import numpy as np
from scipy.io import wavfile
from scipy.signal import butter, correlate, find_peaks, resample_poly, sosfilt

BASE = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/p08-music-002')
RATE = 16000
FILTER = butter(4, [300, 3500], btype='bandpass', fs=RATE, output='sos')


def read(path):
    rate, data = wavfile.read(path)
    assert data.dtype == np.int16
    samples = data.astype(np.float64) / 32768
    if samples.ndim == 2:
        samples = samples.mean(axis=1)
    return resample_poly(samples, RATE, rate)


def matches(samples, template):
    template = template - template.mean()
    cross = correlate(samples, template, mode='valid', method='fft')
    cumulative = np.concatenate(([0.0], np.cumsum(samples * samples)))
    energy = cumulative[len(template):] - cumulative[:-len(template)]
    coefficients = cross / np.sqrt(np.maximum(energy * np.sum(template * template), 1e-30))
    peaks, _ = find_peaks(np.abs(coefficients), height=.2, distance=RATE // 2)
    return coefficients, [{'seconds': int(i) / RATE, 'correlation': float(coefficients[i])} for i in peaks]


def main():
    query_path = BASE / 'client/music-controls-002.wav'
    raw = read(query_path)
    samples = sosfilt(FILTER, raw)
    references = {
        'intro': sosfilt(FILTER, read(BASE / 'setup/references/176427628.wav')),
        'loop': sosfilt(FILTER, read(BASE / 'setup/references/523054196.wav')),
    }
    sections = [('intro', 5), ('intro', 10), ('intro', 15), ('loop', 0),
                ('loop', 5), ('loop', 10), ('loop', 20), ('loop', 30), ('loop', 40)]
    results = []
    for name, start in sections:
        template = references[name][start * RATE:(start + 1) * RATE]
        coefficients, peaks = matches(samples, template)
        windows = []
        for lo, hi in [(0, 27), (27, 80), (80, 112), (112, 160), (160, 174)]:
            lower, upper = lo * RATE, min(hi * RATE, len(coefficients))
            index = lower + int(np.argmax(np.abs(coefficients[lower:upper])))
            windows.append({'window_seconds': [lo, hi], 'seconds': index / RATE,
                            'correlation': float(coefficients[index])})
        results.append({'reference': name, 'reference_seconds': [start, start + 1],
                        'peaks_abs_at_least_point2': peaks, 'window_maxima': windows})
    energy = []
    for start in range(len(raw) // RATE):
        segment = raw[start * RATE:(start + 1) * RATE]
        filtered = samples[start * RATE:(start + 1) * RATE]
        energy.append({'second': start, 'rms': float(np.sqrt(np.mean(segment * segment))),
                       'band_rms': float(np.sqrt(np.mean(filtered * filtered)))})
    output = {'audio_sha256': hashlib.sha256(query_path.read_bytes()).hexdigest(),
              'duration_seconds': len(raw) / RATE, 'sample_rate_for_analysis': RATE,
              'channel_handling': 'Signed16 PCM /32768, stereo arithmetic mean, resample_poly to16k',
              'filter': 'Fourth-order causal Butterworth bandpass300..3500Hz',
              'normalization': 'Mean-centered template; normalized dot product using cumulative query energy',
              'window_labels': 'Fixed audio-time windows, not native effect labels',
              'matches': results, 'one_second_energy': energy}
    path = BASE / 'client/music-audio-analysis-002.json'
    with path.open('x') as stream:
        json.dump(output, stream, indent=2)
        stream.write('\n')
    print(json.dumps({'result': str(path), 'duration': output['duration_seconds'],
                      'matches': [{'reference': x['reference'], 'start': x['reference_seconds'][0],
                                   'peaks': x['peaks_abs_at_least_point2']} for x in results]}, indent=2))


if __name__ == '__main__':
    main()
