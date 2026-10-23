import hashlib
import json
import pathlib
import subprocess
import sys

sys.path.insert(0, '/tmp/d1-audio-matching-20261021/python-libs')
from PIL import Image, ImageDraw

ROOT = pathlib.Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/media/siege-warmind')
OLD = pathlib.Path('/mnt/nas/srv/tmp/d1-story-av-20261022/media/siege-warmind')
FFMPEG = '/tmp/d1-audio-matching-20261021/python-libs/imageio_ffmpeg/binaries/ffmpeg-linux-x86_64-v7.0.2'

def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def sample(name, source, start, end, step):
    dest = ROOT / name
    dest.mkdir(exist_ok=True)
    subprocess.run([FFMPEG, '-hide_banner', '-loglevel', 'error', '-ss', str(start),
                    '-i', str(source), '-t', str(end-start), '-vf',
                    f'fps=1/{step},scale=320:-1', '-q:v', '3',
                    str(dest/'frame-%04d.jpg')], check=True)
    frames = sorted(dest.glob('frame-*.jpg'))
    rows = []
    sheets = []
    for offset in range(0, len(frames), 20):
        group = frames[offset:offset+20]
        sheet = Image.new('RGB', (1280, 5*204), 'white')
        draw = ImageDraw.Draw(sheet)
        for j, path in enumerate(group):
            im = Image.open(path)
            x, y = (j % 4)*320, (j//4)*204
            sheet.paste(im, (x,y))
            clock = start + (offset+j)*step
            draw.text((x+3,y+182), f'{name} {clock:.1f}s', fill='black')
            rows.append({'file':str(path),'approximate_source_seconds':clock,'sha256':digest(path)})
        path = dest / f'sheet-{offset//20+1:02}.jpg'
        sheet.save(path, quality=85)
        sheets.append({'file':str(path),'sha256':digest(path)})
    return {'name':name,'source':str(source),'source_sha256':digest(source),
            'start_seconds':start,'end_exclusive_seconds':end,'step_seconds':step,
            'frames':rows,'sheets':sheets,
            'limits':['Contact-frame sample clocks; not native packet clocks or full-frame viewing.']}

specs = [('e-overview', ROOT/'source-e.video.mp4',0,515,8),
         ('d-surface', OLD/'source-d.video.webm',372,396,.5),
         ('a-surface', OLD/'source-a.video.mp4',34,48,.5),
         ('b-ending', OLD/'source-b.video.webm',650,674,.5),
         ('d-ending', OLD/'source-d.video.webm',1330,1354,.5)]
if len(sys.argv)>1 and sys.argv[1]=='e-dense':
    specs = [('e-vault',ROOT/'source-e.video.mp4',136,176,1),
             ('e-ending',ROOT/'source-e.video.mp4',392,426,.5)]
records = [sample(*s) for s in specs]
out = ROOT/('viewing-e-dense.json' if len(sys.argv)>1 else 'viewing-contact-manifest.json')
out.write_text(json.dumps(records,indent=2)+'\n')
print(json.dumps({'manifest':str(out),'frames':sum(len(x['frames']) for x in records),'sheets':[y['file'] for x in records for y in x['sheets']]}))
