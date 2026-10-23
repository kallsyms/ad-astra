from pathlib import Path
from concurrent.futures import ThreadPoolExecutor
import subprocess,json,hashlib
from PIL import Image,ImageDraw
root=Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/media/undying-mind');ff='/tmp/d1-audio-matching-20261021/python-libs/imageio_ffmpeg/binaries/ffmpeg-linux-x86_64-v7.0.2'
sets={'a-ascent':('CRiQ0OotXsA',[590,605,615,625,635,640,645,655,665]),'a-upper':('CRiQ0OotXsA',list(range(685,776,5))),'a-boss':('CRiQ0OotXsA',[775+i*2.5 for i in range(19)]),'b-ascent':('Jj0CLizTUtA',list(range(590,676,5))),'b-upper':('Jj0CLizTUtA',list(range(685,776,5))),'b-boss':('Jj0CLizTUtA',[780+i*2.5 for i in range(25)])}
def capture(task):
 section,rid,sec=task;p=root/f'{section}-{sec:.2f}.jpg'
 subprocess.run([ff,'-loglevel','error','-ss',str(sec),'-i',f'/tmp/d1-strike-audio-sources-20261022/{rid}.video.mp4','-frames:v','1','-vf','scale=960:540','-y',str(p)],check=True)
 return dict(section=section,recording_id=rid,time_seconds=sec,path=str(p),sha256=hashlib.sha256(p.read_bytes()).hexdigest())
with ThreadPoolExecutor(max_workers=2) as pool:rows=list(pool.map(capture,[(s,r,t) for s,(r,times) in sets.items() for t in times]))
for section in sets:
 own=[r for r in rows if r['section']==section]
 for page,start in enumerate(range(0,len(own),16)):
  sheet=Image.new('RGB',(1920,1160),'black');draw=ImageDraw.Draw(sheet)
  for i,row in enumerate(own[start:start+16]):
   x=(i%4)*480;y=(i//4)*290;sheet.paste(Image.open(row['path']).resize((480,270)),(x,y));draw.text((x+8,y+272),f'{row["recording_id"]} {row["time_seconds"]}s',fill='white')
  sheet.save(root/f'{section}-sheet-{page}.jpg',quality=84)
(root/'frame-manifest.json').write_text(json.dumps(rows,indent=2)+'\n');print(len(rows),'review samples')
