"""Source-clock frame review using the existing bounded ffmpeg/Pillow approach."""
import concurrent.futures,hashlib,json,subprocess
from pathlib import Path
from PIL import Image,ImageDraw
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/media/guardian-intro')
FFMPEG='/tmp/d1-audio-matching-20261021/python-libs/imageio_ffmpeg/binaries/ffmpeg-linux-x86_64-v7.0.2'
TIMES={
 'A':[291,322,350,360,377,395,403,414,422,436,440,444,448,452,457,462,471,480,490,500,505,514,520,535,550,565,580,595,605,620,630,650,675,699,710,720,730,735,750,765,778,790,845,878],
 'B':[0,30,60,90,120,150,180,210,240,270,300,320,335,342,350,360,367,375,386,397,405,420,429,440,460,480,500,520,540,560,580,600,620,640,660,680]}
def sample(recording,t):
 out=ROOT/('context-'+recording.lower());out.mkdir(exist_ok=True)
 source=ROOT/'source-b-progressive.video.mp4';seek=t
 if recording=='A':source=ROOT/'source-a-prior'/f'part-{int(t//180):02d}.mp4';seek=t%180
 frame=out/f'{t:04d}.jpg'
 subprocess.run([FFMPEG,'-hide_banner','-loglevel','error','-ss',str(seek),'-i',str(source),'-frames:v','1','-vf','scale=320:-2','-q:v','3','-y',str(frame)],check=True)
 return {'original_seconds':t,'source_part':str(source),'part_seek_seconds':seek,'frame':str(frame),'sha256':hashlib.sha256(frame.read_bytes()).hexdigest(),'limit':'A reuses prior1fps sampling; B uses original source frames. Seek quantized to source frame. No camera/native clock registration.'}
for recording,times in TIMES.items():
 with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:rows=list(pool.map(lambda t:sample(recording,t),times))
 sheet=Image.new('RGB',(1600,200*((len(rows)+4)//5)),(16,16,16));draw=ImageDraw.Draw(sheet)
 for i,row in enumerate(rows):
  im=Image.open(row['frame']);x=(i%5)*320;y=(i//5)*200;sheet.paste(im,(x,y));draw.text((x+5,y+182),f'{recording} original {row["original_seconds"]}s',fill='white')
 target=ROOT/('context-'+recording.lower());sheet.save(target/'contact.jpg',quality=87);(target/'samples.json').write_text(json.dumps({'recording':recording,'source_id':'ZPjk3nulFu8'if recording=='A'else'08xSOH_tZX4','samples':rows},indent=2)+'\n');print(recording,len(rows),flush=True)
