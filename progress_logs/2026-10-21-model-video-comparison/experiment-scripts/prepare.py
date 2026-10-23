"""Prepare blind, timestamped image inputs; never copy prior model answers."""
from pathlib import Path
import hashlib
import json
import shutil
import subprocess

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent
WORK = Path('/private/tmp/d1-model-video-20261021')
PREVIOUS = Path('/private/tmp/d1-flash-narrative-20261018')
STATIC = Path('/private/tmp/d1-argon-baseline-20261018')
FONT = ImageFont.truetype('/System/Library/Fonts/Menlo.ttc', 17)
SMALL = ImageFont.truetype('/System/Library/Fonts/Menlo.ttc', 12)


def write_json(path, value):
    path.write_text(json.dumps(value, indent=2) + '\n')


def prepare_atlas(mission):
    output = WORK / 'assets' / mission / 'geometry'
    output.mkdir(parents=True, exist_ok=True)
    if (output / '.prepared').exists():
        return
    for source in (PREVIOUS / mission / 'atlas').iterdir():
        shutil.copy2(source, output / source.name)
    # Package exports only: no server scripts, retail packet answers or old inference.
    for name in ('encounter-graph.json', 'sequence-bindings.json',
                 'sequence-metadata.json', 'controller-parameters.json'):
        shutil.copy2(STATIC / mission / 'static' / name, output / name)
    aliases = ({14: 'Cosmodrome highway outside wall', 3: 'The Breach', 1: 'The Divide'}
               if mission == 'guardian' else
               {18: 'The Barrens', 1: 'Scablands', 20: 'Firebase Rubicon',
                14: 'Rubicon Wastes', 9: 'Iron Line', 28: "The Legion’s Keep"})
    # Guardian aliases other than start must be independently checked before use.
    if mission == 'guardian':
        aliases = {14: 'Cosmodrome highway outside wall'}
    write_json(output / 'region-aliases.json', {
        'scope': 'Context supplied equally to every spatial condition. Not scored as a discovery.',
        'aliases': aliases,
        'limits': 'Named region, physical boundary, native bubble and HUD banner timing can differ.'})
    for source in sorted(output.glob('map-*.json')):
        features = json.loads(source.read_text())
        for view, coefficients in [('iso', (1, -0.6, 0.35, 0.35)),
                                   ('side', (1, 0, 0, 0))]:
            points = []
            shapes = []
            for feature in features:
                xyz = feature.get('vertices') or ([feature['position']] if feature.get('position') else [])
                if not xyz:
                    continue
                projected = [(p[0]*coefficients[0]+p[1]*coefficients[1],
                              p[2]-p[0]*coefficients[2]-p[1]*coefficients[3]) for p in xyz]
                points.extend(projected)
                shapes.append((feature, projected))
            if not points:
                continue
            xmin, xmax = min(p[0] for p in points), max(p[0] for p in points)
            ymin, ymax = min(p[1] for p in points), max(p[1] for p in points)
            scale = min(1250/max(1, xmax-xmin), 780/max(1, ymax-ymin))
            def project(p):
                return 700+(p[0]-(xmin+xmax)/2)*scale, 480-(p[1]-(ymin+ymax)/2)*scale
            image = Image.new('RGB', (1400, 960), '#15212c')
            draw = ImageDraw.Draw(image)
            draw.text((20, 15), f'{mission} {source.stem} {view}: authored vertices and origins', font=FONT, fill='white')
            draw.text((20, 42), 'NOT environment render/collision mesh. Lines connect source volume vertices; no route is inferred.', font=SMALL, fill='white')
            for feature, polygon in shapes:
                polygon = [project(p) for p in polygon]
                color = '#7fe4d0' if feature['kind'] == 'volume' else '#ffce7a'
                if len(polygon)>2:
                    draw.line(polygon+[polygon[0]], fill=color, width=2)
                else:
                    x, y = polygon[0]
                    draw.ellipse((x-3,y-3,x+3,y+3), fill=color)
                draw.text(polygon[0], feature['id'], font=SMALL, fill=color)
            image.save(output / f'{source.stem}-{view}.png')
    (output / '.prepared').write_text('Prepared from package exports; no model answers.\n')


def prepare_clip(mission, chunk):
    source = PREVIOUS / mission / f'chunk-{chunk:02d}'
    output = WORK / 'assets' / mission / f'chunk-{chunk:02d}'
    if (output / 'input-hashes.json').exists():
        return
    output.mkdir(parents=True, exist_ok=True)
    frames = output / 'frames'
    frames.mkdir(exist_ok=True)
    manifest = json.loads((source / 'manifest.json').read_text())
    subprocess.run(['ffmpeg', '-v', 'error', '-i', str(source/'clip.mp4'),
                    '-vsync', '0', '-q:v', '3', str(frames/'raw-%04d.jpg')], check=True)
    entries = []
    for index, path in enumerate(sorted(frames.glob('raw-*.jpg'))):
        seconds = manifest['clip_start_seconds'] + index
        image = Image.open(path).convert('RGB')
        stamped = Image.new('RGB', (image.width, image.height+26), 'black')
        stamped.paste(image, (0,26))
        ImageDraw.Draw(stamped).text((5,3), f'{seconds:04d}s / {seconds//60:02d}:{seconds%60:02d}', font=FONT, fill='white')
        target = frames / f'{seconds:04d}.jpg'
        stamped.save(target, quality=91)
        path.unlink()
        entries.append({'seconds':seconds, 'path':str(target.relative_to(output))})
    sheets = output / 'sheets'
    sheets.mkdir(exist_ok=True)
    sheet_entries = []
    for start in range(0,len(entries),6):
        group = entries[start:start+6]
        images = [Image.open(output/e['path']) for e in group]
        width, height = images[0].size
        sheet = Image.new('RGB',(width*3,height*2),'#202020')
        for i,image in enumerate(images):
            sheet.paste(image,((i%3)*width,(i//3)*height))
        target=sheets/f"{group[0]['seconds']:04d}-{group[-1]['seconds']:04d}.jpg"
        sheet.save(target,quality=90)
        sheet_entries.append({'path':str(target.relative_to(output)), 'seconds':[e['seconds'] for e in group]})
    manifest.update({'modality':'1fps image sequence; NO audio supplied',
                     'frames':entries,'sheets':sheet_entries,
                     'timestamp_limits':'Integer source-video seconds; sampled frames cannot establish subsecond events.'})
    write_json(output/'manifest.json',manifest)
    write_json(output/'input-hashes.json',{str(p.relative_to(output)):hashlib.sha256(p.read_bytes()).hexdigest()
                                        for p in output.rglob('*') if p.is_file()})
    print(mission,chunk,len(entries),'frames',flush=True)


if __name__ == '__main__':
    import argparse
    parser=argparse.ArgumentParser()
    parser.add_argument('--all',action='store_true')
    args=parser.parse_args()
    for mission in ('guardian','spire'):
        prepare_atlas(mission)
        chunks=range(15) if mission=='guardian' else range(12)
        for chunk in chunks if args.all else [4]:
            prepare_clip(mission,chunk)
