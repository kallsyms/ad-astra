"""Dense event-relative context, retaining each recording's source clock."""
import concurrent.futures
import hashlib
import json
import subprocess
from pathlib import Path

from PIL import Image, ImageDraw

ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/media/warmind')
FFMPEG = '/tmp/d1-audio-matching-20261021/python-libs/imageio_ffmpeg/binaries/ffmpeg-linux-x86_64-v7.0.2'
SOURCES = {'A':'source-a','B':'source-b','C':'source-c'}
TIMES = {'A':list(range(25,61,3))+list(range(70,131,3)), 'B':list(range(430,461,5))+list(range(565,746,15))+list(range(815,1141,15))+list(range(1150,1481,8)), 'C':list(range(950,1031,10))+list(range(1090,1421,15))+list(range(1650,1781,10))+list(range(1785,2051,8))}
for recording, times in TIMES.items():
    output = ROOT / ('dense-' + recording.lower())
    output.mkdir(exist_ok=True)
    source = next(p for p in ROOT.glob(SOURCES[recording]+'.video.*') if p.suffix != '.log')

    def sample(t):
        frame = output / f'{t:04d}.jpg'
        subprocess.run([FFMPEG, '-hide_banner', '-loglevel', 'error', '-ss', str(t), '-i', str(source),
                        '-frames:v', '1', '-vf', 'scale=320:-2', '-q:v', '3', '-y', str(frame)], check=True)
        return {'source_seconds': t, 'frame': str(frame), 'sha256': hashlib.sha256(frame.read_bytes()).hexdigest()}

    with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:
        rows = list(pool.map(sample, times))
    for offset in range(0, len(rows), 25):
        chunk = rows[offset:offset + 25]
        sheet = Image.new('RGB', (1600, 200 * ((len(chunk) + 4) // 5)), (16, 16, 16))
        draw = ImageDraw.Draw(sheet)
        for i, row in enumerate(chunk):
            x, y = i % 5 * 320, i // 5 * 200
            sheet.paste(Image.open(row['frame']), (x, y))
            draw.text((x + 4, y + 182), f'{recording} original {row["source_seconds"]}s', fill='white')
        sheet.save(output / f'contact-{offset // 25}.jpg', quality=87)
    (output / 'samples.json').write_text(json.dumps({'recording': recording, 'source_id': SOURCES[recording], 'samples': rows}, indent=2) + '\n')
