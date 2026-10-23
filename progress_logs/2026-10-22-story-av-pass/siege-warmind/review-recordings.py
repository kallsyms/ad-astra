"""Bounded source-clock contacts and receipts; bulk output stays on the NAS."""
import concurrent.futures
import hashlib
import json
import subprocess
from pathlib import Path

from PIL import Image, ImageDraw

ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/media/siege-warmind')
FFMPEG = '/tmp/d1-audio-matching-20261021/python-libs/imageio_ffmpeg/binaries/ffmpeg-linux-x86_64-v7.0.2'
RECORDINGS = {'A': ('source-a', 125), 'B': ('source-b', 725), 'D': ('source-d', 1460)}


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def sample(source, output, recording, t):
    frame = output / f'{t:04d}.jpg'
    subprocess.run([FFMPEG, '-hide_banner', '-loglevel', 'error', '-ss', str(t),
                    '-i', str(source), '-frames:v', '1', '-vf', 'scale=320:-2',
                    '-q:v', '3', '-y', str(frame)], check=True)
    return {'source_seconds': t, 'frame': str(frame), 'sha256': digest(frame)}


for recording, (source_id, duration) in RECORDINGS.items():
    source = next(p for p in ROOT.glob(f'{source_id}.video.*') if p.suffix != '.log')
    audio = next(p for p in ROOT.glob(f'{source_id}.audio.*') if p.suffix != '.log')
    query = ROOT / f'{recording.lower()}-mono-11025.wav'
    subprocess.run([FFMPEG, '-hide_banner', '-loglevel', 'error', '-i', str(audio),
                    '-ac', '1', '-ar', '11025', '-y', str(query)], check=True)
    times = list(range(0, duration - 1, 10 if recording == 'A' else 40))
    output = ROOT / f'context-{recording.lower()}'
    output.mkdir(exist_ok=True)
    with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:
        rows = list(pool.map(lambda t: sample(source, output, recording, t), times))
    for offset in range(0, len(rows), 30):
        chunk = rows[offset:offset + 30]
        sheet = Image.new('RGB', (1600, 200 * ((len(chunk) + 4) // 5)), (16, 16, 16))
        draw = ImageDraw.Draw(sheet)
        for i, row in enumerate(chunk):
            im = Image.open(row['frame'])
            x, y = i % 5 * 320, i // 5 * 200
            sheet.paste(im, (x, y))
            draw.text((x + 4, y + 182), f'{recording} original {row["source_seconds"]}s', fill='white')
        sheet.save(output / f'contact-{offset // 30}.jpg', quality=87)
    receipt = {'recording': recording, 'source_id': source_id, 'metadata_duration_seconds': duration,
               'review_limit': 'Source-clock sampling; no native clock or exact activation-time claim.',
               'media': [{'path': str(p), 'sha256': digest(p), 'bytes': p.stat().st_size}
                         for p in (source, audio, query)], 'samples': rows}
    (output / 'samples.json').write_text(json.dumps(receipt, indent=2) + '\n')
    print(recording, len(rows), flush=True)
