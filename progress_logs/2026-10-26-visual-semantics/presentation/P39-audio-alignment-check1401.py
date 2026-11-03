"""Finite candidate/common-segment check, reusing the frozen1400 DSP prefix."""
import ast
import hashlib
import json
from pathlib import Path
import wave

import numpy as np
from scipy import signal


ROOT = Path('/run/user/1000/d1-source-audio1388')
METHOD = ROOT / 'P39-audio-whitened-comparison1400.py'
ORIGINAL_METHOD = ROOT / 'P39-audio-whitened-comparison1398.py'
OUT = Path('/run/user/1000/d1-source-audio1401')
source = METHOD.read_text()
prefix = source.split("\ncases = [('actual1383'")[0]
prefix = prefix.replace("OUTPUT = Path('/run/user/1000/d1-source-audio1400')", f'OUTPUT = Path({str(OUT)!r})')
namespace = {}
exec(compile(prefix, str(METHOD), 'exec'), namespace)
# All detector functions and thresholds must be unchanged from the first1398
# run; only fresh control composition changed in1400.
def functions(text):
    return {node.name: ast.dump(node, include_attributes=False) for node in ast.parse(text).body
            if isinstance(node, ast.FunctionDef)}
assert functions(source) == functions(ORIGINAL_METHOD.read_text())
for key in ('RATE', 'PLAYBACK_RATES', 'PEAK_THRESHOLD', 'QUARTER_THRESHOLD', 'OFFSET_SECONDS'):
    def assigned(text):
        return next(ast.dump(node.value, include_attributes=False) for node in ast.parse(text).body
                    if isinstance(node, ast.Assign) and any(isinstance(x, ast.Name) and x.id == key for x in node.targets))
    assert assigned(source) == assigned(ORIGINAL_METHOD.read_text())

RATE = namespace['RATE']
actual = namespace['actual']
white = namespace['whiten'](actual)
templates = {name: value for name, rate, value in namespace['templates'] if rate == 1}
comparison = json.loads(Path('/run/user/1000/d1-source-audio1400/comparison1398.json').read_text())
observed = comparison['results'][0]
lag = round(observed['top'][0]['offset_seconds'] * RATE)
chosen = templates['885424416']
results = dict(id='P39-audio-alignment-check1401', frozen_method_functions_equal=True,
               fixed_thresholds_equal=True, candidate='885424416', lag_samples_12k=lag,
               offset_seconds=lag / RATE, full_reference_seconds=len(chosen) / RATE,
               alternate_channels=observed['passing'], full_candidates=[], common_segments=[])
curves = {}
for name, template in templates.items():
    ref = template[:, 1]
    q = white[:, 1]
    length = len(ref)
    energy = np.r_[0, np.cumsum(q * q)]
    curve = signal.fftconvolve(q, ref[::-1], mode='valid') / np.sqrt(
        np.maximum(energy[length:] - energy[:-length], 1e-30) * np.dot(ref, ref))
    index = int(np.argmax(np.abs(curve)))
    curves[name] = curve
    results['full_candidates'].append(dict(reference=name, channel='R/R', rate=1,
        strongest_absolute_score=float(abs(curve[index])), offset_seconds=index / RATE))
# Could another expected variant account for these same quarter-length spans?
# Search each chosen quarter against each other complete candidate, all channel
# pairs; report the best possible common-waveform alignment without thresholds.
for other_name, other in templates.items():
    if other_name == '885424416':
        continue
    for quarter, indices in enumerate(np.array_split(np.arange(len(chosen)), 4), 1):
        best = None
        for target_channel in (0, 1, 2):
            for other_channel in (0, 1, 2):
                ref = chosen[indices, target_channel]
                q = other[:, other_channel]
                energy = np.r_[0, np.cumsum(q * q)]
                curve = signal.fftconvolve(q, ref[::-1], mode='valid') / np.sqrt(
                    np.maximum(energy[len(ref):] - energy[:-len(ref)], 1e-30) * np.dot(ref, ref))
                index = int(np.argmax(abs(curve)))
                row = dict(other_reference=other_name, chosen_quarter=quarter,
                    strongest_absolute_score=float(abs(curve[index])), offset_seconds=index / RATE,
                    chosen_channel=target_channel, other_channel=other_channel)
                if best is None or row['strongest_absolute_score'] > best['strongest_absolute_score']:
                    best = row
        results['common_segments'].append(best)
# A second, unwhitened fixed-lag check uses the measured lag, without a new
# optimization. It shows whether identification relies only on whitening.
raw_refs = namespace['references']
raw_actual = namespace['channels'](signal.resample_poly(namespace['original'], 1, 4, axis=0))
raw_ref = namespace['channels'](signal.resample_poly(raw_refs['885424416'], 1, 4, axis=0))
results['unwhitened_at_fixed_lag'] = []
for channel in (0, 1, 2):
    a = raw_actual[lag:lag + len(raw_ref), channel]
    b = raw_ref[:, channel]
    scores = []
    for index in np.array_split(np.arange(len(b)), 4):
        x, y = a[index] - a[index].mean(), b[index] - b[index].mean()
        scores.append(float(np.dot(x, y) / (np.linalg.norm(x) * np.linalg.norm(y))))
    a, b = a - a.mean(), b - b.mean()
    results['unwhitened_at_fixed_lag'].append(dict(channel=channel,
        full_correlation=float(np.dot(a, b) / (np.linalg.norm(a) * np.linalg.norm(b))),
        quarter_correlations=scores))
# The selected actual excerpt is copied sample-for-sample from the original
# 48k PCM. No whitening, gain change or enhancement is written to it.
original = namespace['INPUT']
reference = namespace['REFERENCES'] / '885424416.wav'
with wave.open(str(reference)) as stream:
    frames = stream.getnframes()
with wave.open(str(original)) as stream:
    sample0 = lag * 4
    stream.setpos(sample0)
    data = stream.readframes(frames)
with wave.open(str(OUT / 'ACTUAL-excerpt-885candidate1401.wav'), 'wb') as stream:
    stream.setnchannels(2)
    stream.setsampwidth(2)
    stream.setframerate(48000)
    stream.writeframes(data)
results['actual_excerpt'] = dict(first_sample_48k=sample0, samples=frames,
    path=str(OUT / 'ACTUAL-excerpt-885candidate1401.wav'), PCM_sha256=hashlib.sha256(data).hexdigest(),
    limit='Exact raw selected samples; no physical audio-onset wall-clock calibration or Source causality.')
results['limits'] = ['Common-segment maxima and quarter scores are diagnostics, not calibrated probabilities.',
    'Reference end falls inside the actual22.5s recording; weak fourth-quarter score is not capture truncation. Mixing remains.',
    'Observed alignment is media occurrence association only, not isolated Source origin/pan/gain or a physical submission-latency measurement.']
(OUT / 'alignment1401.json').write_text(json.dumps(results, indent=2) + '\n')
try:
    import matplotlib
    matplotlib.use('Agg')
    import matplotlib.pyplot as plt
    fig, ax = plt.subplots(figsize=(10, 4.5))
    for name, curve in curves.items():
        stride = max(1, len(curve) // 5000)
        ax.plot(np.arange(len(curve))[::stride] / RATE, np.abs(curve[::stride]), label=name, linewidth=1)
    ax.axhline(namespace['PEAK_THRESHOLD'], color='gray', linestyle='--', label='Fixed peak gate (quarter support also required)')
    ax.set(xlabel='Reference sample-zero offset in actual capture (s)', ylabel='Absolute normalized correlation',
           title='Actual1383 right channel, exact rate1: three expected media candidates')
    ax.legend(fontsize=8)
    fig.tight_layout()
    fig.savefig(OUT / 'alignment1401.png', dpi=140)
    plt.close(fig)
except ImportError:
    results['plot_unavailable'] = True
print(json.dumps(results, indent=2))
