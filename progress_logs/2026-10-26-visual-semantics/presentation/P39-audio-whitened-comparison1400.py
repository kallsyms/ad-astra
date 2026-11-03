"""Finite offline comparison on closed1383 audio; no playback/absence inference."""

from fractions import Fraction
import hashlib
import json
from pathlib import Path
import time
import wave

import numpy as np
from scipy import fft, ndimage, signal


INPUT = Path('/run/user/1000/d1-source-audio1388/natural1388.wav')
REFERENCES = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/source225-789/reference-audio')
UNRELATED = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/dark-within/audio/wav/276679057.wav')
OUTPUT = Path('/run/user/1000/d1-source-audio1400')
RATE = 12000
PLAYBACK_RATES = (0.995, 1.0, 1.005)
PEAK_THRESHOLD = 0.10
QUARTER_THRESHOLD = 0.05
OFFSET_SECONDS = 2.25


def load_pcm(path):
    with wave.open(str(path)) as stream:
        if (stream.getsampwidth(), stream.getnchannels(), stream.getframerate()) != (2, 2, 48000):
            raise ValueError('Exact retained stereo48k PCM16 required')
        return np.frombuffer(stream.readframes(stream.getnframes()), dtype='<i2').reshape(-1, 2).astype(float) / 32768


def write_pcm(path, samples):
    if np.max(np.abs(samples)) >= 1:
        raise ValueError('Synthetic control would clip; no normalization or clipping allowed')
    with wave.open(str(path), 'wb') as stream:
        stream.setnchannels(2)
        stream.setsampwidth(2)
        stream.setframerate(48000)
        stream.writeframes(np.rint(samples * 32767).astype('<i2').tobytes())


def channels(samples):
    return np.column_stack((samples, samples.mean(axis=1)))


def rescale_rate(samples, rate):
    ratio = Fraction(1 / rate).limit_denominator(2000)
    return signal.resample_poly(samples, ratio.numerator, ratio.denominator, axis=0)


def inject(background, reference, gain_db, *, playback_rate=1):
    addition = rescale_rate(reference, playback_rate) * 10 ** (gain_db / 20)
    start = round(OFFSET_SECONDS * 48000)
    if start + len(addition) > len(background):
        raise ValueError('Fixed full reference does not fit in retained capture')
    value = background.copy()
    value[start:start + len(addition)] += addition
    return value


started = time.time()
OUTPUT.mkdir(exist_ok=False)
original = load_pcm(INPUT)
references = {path.stem: load_pcm(path) for path in sorted(REFERENCES.glob('*.wav'))}
assert set(references) == {'877433003', '885424416', '576847367'}
primary = references['877433003']
# The detector and acceptance rule are fixed before evaluating actual audio.
# Same stationary spectral weights apply to every query/control and template.
actual = channels(signal.resample_poly(original, 1, 4, axis=0))
frequency, psd = signal.welch(actual, RATE, nperseg=2048, axis=0, average='median')
noise = ndimage.gaussian_filter1d(psd.mean(axis=1), 3)
noise = np.maximum(noise, noise.max() * 0.001)
size = fft.next_fast_len(len(actual) + round(15 * RATE))
weight = 1 / np.sqrt(np.interp(fft.rfftfreq(size, 1 / RATE), frequency, noise))
weight /= weight.max()


def whiten(samples):
    samples = samples - samples.mean(axis=0)
    return fft.irfft(fft.rfft(samples, n=size, axis=0) * weight[:, None], n=size, axis=0)[:len(samples)]


templates = []
for name, samples in references.items():
    down = signal.resample_poly(samples, 1, 4, axis=0)
    for rate in PLAYBACK_RATES:
        value = whiten(channels(rescale_rate(down, rate)))
        templates.append((name, rate, value))

cases = [('actual1383', INPUT, False, None)]
controls = [
    ('CLEAN877_minus11', inject(np.zeros_like(original), primary, -11), '877433003', 1),
    ('MIX877_minus11', inject(original, primary, -11), '877433003', 1),
    ('MIX877_minus17', inject(original, primary, -17), '877433003', 1),
    ('MIX576_minus11', inject(original, references['576847367'], -11), '576847367', 1),
    ('MIX885_minus11', inject(original, references['885424416'], -11), '885424416', 1),
    ('MIX877_minus11_rate0995', inject(original, primary, -11, playback_rate=0.995), '877433003', 0.995),
]
# A deterministic half-second block permutation preserves source energy but
# removes its long temporal alignment. The unrelated track is a separately
# qualifiedF5 media107dc991, cropped and RMS-matched only for this negative.
blocks = [primary[n:n + 24000] for n in range(0, len(primary), 24000)]
order = np.random.default_rng(1398).permutation(len(blocks))
shuffled = np.concatenate([blocks[index] for index in order])
wrong = load_pcm(UNRELATED)[:len(primary)]
wrong *= np.sqrt(np.mean(primary * primary) / np.mean(wrong * wrong))
controls += [
    ('BACKGROUND_shuffled877_minus11', inject(original, shuffled, -11), None, None),
    ('BACKGROUND_unrelated107dc991_minus11', inject(original, wrong, -11), None, None),
]
# The original1398 mixed-control backgrounds contain the newly identified885
# occurrence. They are carry-through controls, not full-null queries. Add true
# nulls without changing the detector, templates, thresholds or rate bank.
actual_blocks = [original[n:n + 24000] for n in range(0, len(original), 24000)]
actual_order = np.random.default_rng(1400).permutation(len(actual_blocks))
shuffled_actual = np.concatenate([actual_blocks[index] for index in actual_order])
unrelated_full = load_pcm(UNRELATED)
unrelated_only = np.zeros_like(original)
unrelated_start = round(OFFSET_SECONDS * 48000)
assert unrelated_start + len(unrelated_full) <= len(original)
unrelated_only[unrelated_start:unrelated_start + len(unrelated_full)] = unrelated_full * 0.28
controls += [
    ('NEGATIVE_time_shuffled_actual1383', shuffled_actual, None, None),
    ('NEGATIVE_unrelated_only107dc991', unrelated_only, None, None),
    ('NEGATIVE_shuffled877_into_shuffled_actual', inject(shuffled_actual, shuffled, -11), None, None),
]
for name, samples, expected, rate in controls:
    path = OUTPUT / (name + '.wav')
    write_pcm(path, samples)
    cases.append((name, path, expected is not None, dict(reference=expected, playback_rate=rate)))


def measure(query):
    white = whiten(channels(signal.resample_poly(load_pcm(query), 1, 4, axis=0)))
    candidates = []
    for name, rate, template in templates:
        length = len(template)
        for query_channel, reference_channel in ((0, 0), (0, 1), (1, 0), (1, 1), (2, 2)):
            q, ref = white[:, query_channel], template[:, reference_channel]
            energy = np.r_[0, np.cumsum(q * q)]
            window_energy = energy[length:] - energy[:-length]
            numerator = signal.fftconvolve(q, ref[::-1], mode='valid')
            denominator = np.sqrt(np.maximum(window_energy, 1e-30) * np.dot(ref, ref))
            correlation = numerator / np.maximum(denominator, 1e-30)
            magnitude = np.abs(correlation)
            peaks, _ = signal.find_peaks(magnitude, distance=round(RATE * 0.5))
            peaks = np.unique(np.r_[peaks, 0, len(magnitude) - 1])
            for index in sorted(peaks, key=lambda value: magnitude[value], reverse=True)[:3]:
                polarity = 1 if correlation[index] >= 0 else -1
                quarters = []
                for bounds in np.array_split(np.arange(length), 4):
                    a = q[index + bounds]
                    b = ref[bounds]
                    norm = np.linalg.norm(a) * np.linalg.norm(b)
                    quarters.append(float(polarity * np.dot(a, b) / max(norm, 1e-30)))
                passed = bool(magnitude[index] >= PEAK_THRESHOLD
                              and sum(value >= QUARTER_THRESHOLD for value in quarters) >= 3)
                candidates.append(dict(reference=name, playback_rate=rate,
                    query_channel=query_channel, reference_channel=reference_channel,
                    offset_seconds=float(index / RATE), correlation=float(correlation[index]),
                    absolute_score=float(magnitude[index]), quarter_scores=quarters, passes_rule=passed))
    candidates.sort(key=lambda row: row['absolute_score'], reverse=True)
    return dict(top=candidates[:8], passing=[row for row in candidates if row['passes_rule']])


results = []
for name, path, positive, expected in cases:
    result = measure(path)
    correct = [row for row in result['passing'] if expected and row['reference'] == expected['reference']
               and abs(row['offset_seconds'] - OFFSET_SECONDS) <= 0.05
               and row['playback_rate'] == expected['playback_rate']]
    results.append(dict(name=name, query=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest(),
        injected_positive=positive, expected=expected, positive_detected=bool(correct), **result))
    print(json.dumps(dict(name=name, top=result['top'][0], passing=len(result['passing']), correct=len(correct))), flush=True)

summary = dict(id='P39-audio-whitened-comparison1400', started_unix=started, finished_unix=time.time(),
    method='Stationary-noise-whitened normalized waveform cross-correlation; channel-specific and mono; full-reference valid-lag comparisons plus four-quarter support.',
    parameters=dict(sample_rate=RATE, playback_rates=PLAYBACK_RATES, PSD='actual1383 medianWelch2048, Gaussian3bins, relativefloor0.001; fixed across all cases',
                    peak_threshold=PEAK_THRESHOLD, quarter_threshold=QUARTER_THRESHOLD, quarters_required=3,
                    candidate_peaks_per_channel_template=3, offset_seconds=OFFSET_SECONDS),
    controls=dict(positive_count=6, positive_detected=sum(row['positive_detected'] for row in results),
                  negative_case_count=3, negative_false_positive_cases=[row['name'] for row in results if row['name'].startswith('NEGATIVE') and row['passing']]),
    results=results, inputs=[dict(path=str(path), sha256=hashlib.sha256(path.read_bytes()).hexdigest())
                           for path in [INPUT, *sorted(REFERENCES.glob('*.wav')), UNRELATED]],
    limits=['Synthetic controls are explicitly derived mixtures, not observations of game gain or occurrence.',
            'Fixed thresholds/quarter checks are an empirical rule, not calibrated statistical significance or independent tests.',
            'Rate tolerance is a synthetic sensitivity test, not evidence that actual playback changed rate.',
            'Waveform/approximatelylinear filtering assumptions remain; spatial DSP, pitch, nonlinear mixing and differing media may defeat identification.',
            'An actual match would be occurrence association only. Zero or inconclusive match never proves silence, absence, Source effect or no effect.'])
(OUTPUT / 'comparison1398.json').write_text(json.dumps(summary, indent=2) + '\n')
