"""Bounded visual review of the transcript's exact film reference; no soundtrack decode."""
from pathlib import Path
import hashlib,json,subprocess
from PIL import Image,ImageDraw
root=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/media/awoken')
video=root/'reference-a.webm'
meta=json.loads((root/'reference-a-metadata.json').read_text())
frames=root/'frames';frames.mkdir(exist_ok=True)
rows=[];images=[]
for second in sorted(set(range(0,int(meta['duration'])+1,30)) | {105, int(meta['duration'])-1}):
 p=frames/f'{second:03d}.jpg'
 subprocess.run(['/tmp/d1-audio-matching-20261021/python-libs/imageio_ffmpeg/binaries/ffmpeg-linux-x86_64-v7.0.2','-nostdin','-loglevel','error','-y','-ss',str(second),'-i',str(video),'-frames:v','1','-vf','scale=480:-1',str(p)],check=True)
 if not p.exists():continue
 rows.append(dict(second=second,sha256=hashlib.sha256(p.read_bytes()).hexdigest(),path=str(p)))
 im=Image.open(p).convert('RGB');cell=Image.new('RGB',(480,im.height+24));cell.paste(im,(0,24));ImageDraw.Draw(cell).text((8,5),f'{second}s',fill='white');images.append(cell)
contact=Image.new('RGB',(480*3,images[0].height*((len(images)+2)//3)))
for i,im in enumerate(images):contact.paste(im,((i%3)*480,(i//3)*im.height))
contact.save(root/'contact.jpg')
report={k:meta.get(k) for k in ['id','title','uploader','upload_date','duration','webpage_url']}
report.update(video=str(video),bytes=video.stat().st_size,sha256=hashlib.sha256(video.read_bytes()).hexdigest(),frames=rows,scope='Transcript-linked original D1 two-film Awoken activity. Visual samples only; no fingerprint, audible timing or server start inferred.')
(root/'review-receipt.json').write_text(json.dumps(report,indent=2)+'\n')
print(json.dumps({k:v for k,v in report.items() if k!='frames'}))
