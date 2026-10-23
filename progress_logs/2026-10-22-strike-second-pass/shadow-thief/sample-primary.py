from pathlib import Path
import hashlib,json,subprocess
from PIL import Image,ImageDraw
base=Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/media/shadow-thief')
source=Path('/tmp/d1-strike-audio-sources-20261022/4ts2kKx5A60.video.mp4')
ffmpeg='/tmp/d1-audio-matching-20261021/python-libs/imageio_ffmpeg/binaries/ffmpeg-linux-x86_64-v7.0.2'
times=list(range(270,342,4))+list(range(540,618,6))
rows=[]
for i,t in enumerate(times):
 p=base/f'primary-{t:03}.jpg'
 subprocess.run([ffmpeg,'-hide_banner','-loglevel','error','-ss',str(t),'-i',str(source),'-frames:v','1','-vf','scale=480:-2','-q:v','3',str(p)],check=True)
 rows.append({'seconds':t,'path':str(p),'sha256':hashlib.sha256(p.read_bytes()).hexdigest()})
sheet=Image.new('RGB',(3*480,((len(rows)+2)//3)*300),(20,20,20));draw=ImageDraw.Draw(sheet)
for i,row in enumerate(rows):
 x=i%3*480;y=i//3*300;sheet.paste(Image.open(row['path']),(x,y));draw.text((x+5,y+275),f"4ts2kKx5A60 {row['seconds']}s",fill='white')
sheet.save(base/'primary-walker-final-contact.jpg',quality=86)
(base/'primary-dense-manifest.json').write_text(json.dumps({'source':str(source),'source_sha256':hashlib.sha256(source.read_bytes()).hexdigest(),'review':'Samples only; menu/camera gaps and first visibility versus allocation remain distinct. No clock registration.','frames':rows},indent=2)+'\n')
