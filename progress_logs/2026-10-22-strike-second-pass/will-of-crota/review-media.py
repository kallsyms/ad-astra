#!/usr/bin/env python3
"""Add bounded source-time samples without changing the original media/oracle."""
import hashlib
import io
import json
from pathlib import Path
import subprocess
from PIL import Image, ImageDraw

root = Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/media/will-of-crota')
source = Path('/tmp/d1-strike-audio-sources-20261022')
windows = {'9i3btfPN3WI': list(range(215, 246)), 'MteuwLxAqLI': list(range(300, 332, 2))}
receipt = {'clock': 'Untrimmed original media timeline, origin0; no native/runtime clock registration.', 'windows': []}
for recording, times in windows.items():
    rows = []
    cells = []
    target = root / recording
    target.mkdir(parents=True, exist_ok=True)
    video = source / (recording + '.video.mp4')
    for second in times:
        blob = subprocess.check_output(['/tmp/d1-audio-matching-20261021/python-libs/imageio_ffmpeg/binaries/ffmpeg-linux-x86_64-v7.0.2', '-v', 'error', '-ss', str(second), '-i', str(video), '-frames:v', '1', '-f', 'image2pipe', '-vcodec', 'mjpeg', '-threads', '1', '-'])
        frame = target / f'frame-{second:06d}.jpg'
        frame.write_bytes(blob)
        picture = Image.open(io.BytesIO(blob)).convert('RGB')
        picture.thumbnail((480, 270))
        cell = Image.new('RGB', (480, 292))
        cell.paste(picture, (0, 22))
        ImageDraw.Draw(cell).text((5, 4), f'{recording}: {second}s original source time', fill='white')
        cells.append(cell)
        rows.append({'requested_seconds': second, 'path': str(frame), 'sha256': hashlib.sha256(blob).hexdigest()})
    sheet = Image.new('RGB', (480 * 3, 292 * ((len(cells) + 2) // 3)))
    for index, cell in enumerate(cells):
        sheet.paste(cell, ((index % 3) * 480, (index // 3) * 292))
    contact = target / 'contact.jpg'
    sheet.save(contact, quality=90)
    receipt['windows'].append({'recording': recording, 'source_sha256': hashlib.sha256(video.read_bytes()).hexdigest(), 'samples': rows, 'contact': str(contact), 'contact_sha256': hashlib.sha256(contact.read_bytes()).hexdigest()})
(root / 'sample-receipt.json').write_text(json.dumps(receipt, indent=2) + '\n')
