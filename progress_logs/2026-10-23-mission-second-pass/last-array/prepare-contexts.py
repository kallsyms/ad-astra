import sys
sys.path.insert(0,'/tmp/d1-audio-matching-20261021/python-libs')
import hashlib,json,subprocess
from pathlib import Path
from PIL import Image,ImageDraw
old=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/media/last-array')
root=Path('/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/media/last-array')
ffmpeg='/tmp/d1-audio-matching-20261021/python-libs/imageio_ffmpeg/binaries/ffmpeg-linux-x86_64-v7.0.2'
windows=[('B',1420,1460),('C',1166,1206),('B',1708,1732),('C',1570,1606)]
ledger=[]
for recording,start,end in windows:
 source=old/('source-'+recording.lower()+'.video.webm');dest=root/f'{recording}-{start}-{end}';dest.mkdir(exist_ok=True)
 subprocess.run([ffmpeg,'-hide_banner','-loglevel','error','-ss',str(start),'-i',str(source),'-t',str(end-start),'-vf','fps=2,scale=384:-2','-q:v','3','-y',str(dest/'%04d.jpg')],check=True)
 frames=sorted(dest.glob('[0-9]*.jpg'));samples=[]
 for i,p in enumerate(frames):samples.append({'source_seconds':start+i*.5,'path':str(p),'sha256':hashlib.sha256(p.read_bytes()).hexdigest()})
 for offset in range(0,len(samples),24):
  chunk=samples[offset:offset+24];sheet=Image.new('RGB',(1536,240*((len(chunk)+3)//4)),(10,10,10));draw=ImageDraw.Draw(sheet)
  for i,row in enumerate(chunk):
   x=i%4*384;y=i//4*240;sheet.paste(Image.open(row['path']),(x,y));draw.text((x+5,y+219),f'{recording} {row["source_seconds"]:.1f}s',fill='white')
  sheet.save(dest/f'sheet-{offset//24}.jpg',quality=87)
 ledger.append({'recording':recording,'source':str(source),'source_sha256':hashlib.sha256(source.read_bytes()).hexdigest(),'interval_seconds':[start,end],'step_seconds':.5,'samples':samples})
(root/'new-context-coverage.json').write_text(json.dumps(ledger,indent=2)+'\n')
print('frames',sum(len(x['samples']) for x in ledger))
