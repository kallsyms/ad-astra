#!/usr/bin/env python3
"""Finite frame selection from closed videos; originals remain unaltered."""
import hashlib
import json
from pathlib import Path
import subprocess
from PIL import Image, ImageChops

ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/policy-scope1628')
A=Path('/dev/shm/d1-presentation-policy1628-234/evidence/window-A1658')
B=Path('/dev/shm/d1-presentation-policy1628-234-B/evidence/window-B1674')
ROI=(340,590,970,650)
WIDTH,HEIGHT=630,60


def mask(image):
    red,green,blue=image.convert('RGB').split()
    selected=ImageChops.darker(red.point(lambda v:255 if v>=200 else 0),
                             green.point(lambda v:255 if v>=200 else 0))
    selected=ImageChops.darker(selected,blue.point(lambda v:255 if v<=80 else 0))
    return ImageChops.darker(selected,ImageChops.difference(red,green).point(lambda v:255 if v<=25 else 0))


def similarity(left,right):
    intersection=ImageChops.darker(left,right).histogram()[255]
    union=ImageChops.lighter(left,right).histogram()[255]
    return intersection/union if union else 0


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    reference=A/'startup-sensitive-160.png'
    template=mask(Image.open(reference).crop(ROI))
    positive=B/'startup-sensitive-162.png'
    negative=A/'post-276.png'
    controls=dict(independent_readable_startup=similarity(template,mask(Image.open(positive).crop(ROI))),
                  shared_colony_caption=similarity(template,mask(Image.open(negative).crop(ROI))))
    assert controls['independent_readable_startup']>.85 and controls['shared_colony_caption']<.3
    threshold=.6  # Frozen candidate selection only; no field grade from a score.
    outputs=[]
    for leg,folder in [('C',Path('/dev/shm/d1-presentation-policy1680-234-C/evidence/window-C1692')),
                       ('E',Path('/dev/shm/d1-presentation-policy1707-234-E/evidence/window-E1717'))]:
        video=folder/'original.mkv'
        argv=['ffmpeg','-nostdin','-loglevel','error','-threads','1','-i',str(video),
              '-vf','crop=630:60:340:590','-threads','1','-f','rawvideo','-pix_fmt','rgb24','pipe:1']
        decoder=subprocess.Popen(argv,stdout=subprocess.PIPE,stderr=subprocess.PIPE)
        rows=[]
        while True:
            raw=decoder.stdout.read(WIDTH*HEIGHT*3)
            if not raw:break
            assert len(raw)==WIDTH*HEIGHT*3
            frame=Image.frombytes('RGB',(WIDTH,HEIGHT),raw)
            selected=mask(frame)
            rows.append(dict(frame=len(rows),jaccard=similarity(template,selected),yellow=selected.histogram()[255]))
        error=decoder.stderr.read().decode();assert decoder.wait()==0,error
        best=max(rows,key=lambda row:row['jaccard'])
        output=ROOT/f'evidence/{leg}-best-startup-candidate1720.png'
        subprocess.run(['ffmpeg','-nostdin','-y','-loglevel','error','-threads','1','-i',str(video),
                        '-vf',f"select=eq(n\\,{best['frame']})",'-vsync','0','-frames:v','1',str(output)],check=True)
        outputs.append(dict(leg=leg,video=str(video),video_sha256=digest(video),frames=len(rows),
            frames_above_threshold=sum(row['jaccard']>=threshold for row in rows),best=best,
            original=str(output),original_sha256=digest(output)))
    result=dict(id='P44-caption-scan1720',method='Full decoded10fps video frames; yellow glyph mask Jaccard only selects unmodified original frames for review.',
        reference=str(reference),reference_sha256=digest(reference),controls=controls,candidate_threshold=threshold,results=outputs,
        limits=['Frame selection is not a proof of subtitle absence or silence.',
                'Faded, differently placed or occluded text may not match; inspect the full originals before any visible grade.',
                'No resizing, sharpening, compositing or color alteration is applied to the selected full original frames.'])
    output=ROOT/'evidence/caption-scan1720.json';output.write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(result,indent=2))


if __name__=='__main__':main()
