from pathlib import Path
import json, subprocess, hashlib, math, concurrent.futures
ROOT=Path(__file__).resolve().parent
BASE=Path('/tmp/d1-flash-narrative-20261018')
OLD=Path('/tmp/d1-argon-baseline-20261018')

def write(p,v):
 p.parent.mkdir(parents=True,exist_ok=True);p.write_text(json.dumps(v,indent=2)+'\n')

def build(name):
 old=OLD/name/'media'; source=json.loads((old/'manifest.json').read_text())
 parts=source['parts']; duration=max(p['original_start_seconds']+p['duration_seconds'] for p in parts)
 # Bound to the public recording's advertised duration; last decode may overrun by a fraction.
 duration=min(duration,1414 if name=='guardian' else 1157)
 rows=[]
 for i,start in enumerate(range(0,math.ceil(duration),100)):
  end=min(start+100,duration); a=max(0,start-10); b=min(duration,end+10)
  work=BASE/name/f'chunk-{i:02d}';work.mkdir(parents=True,exist_ok=True)
  included=[p for p in parts if p['original_start_seconds'] < b and p['original_start_seconds']+p['duration_seconds']>a]
  first=included[0]['original_start_seconds']
  for kind,ext in [('video','mp4'),('audio','wav')]:
   listing=work/(kind+'-inputs.txt');listing.write_text(''.join("file '"+str(old/p[kind])+"'\n" for p in included))
   target=work/('clip.'+ext)
   if not target.exists():
    cmd=['ffmpeg','-nostdin','-hide_banner','-loglevel','error','-f','concat','-safe','0','-i',str(listing),'-ss',str(a-first),'-t',str(b-a)]
    cmd+=['-an','-c:v','libx264','-preset','veryfast','-crf','26','-pix_fmt','yuv420p'] if kind=='video' else ['-vn','-c:a','pcm_s16le','-ar','16000','-ac','1']
    subprocess.run(cmd+[str(target)],check=True)
   listing.unlink()
  row={'mission':name,'chunk':i,'video_url':source.get('url'),'clip_start_seconds':a,'clip_end_seconds':b,'core_start_seconds':start,'core_end_seconds':end,'context_overlap_each_side_seconds':10,'video':'clip.mp4','audio':'clip.wav','video_fps':1,'audio_continuous':True,'timestamp_contract':'All output times are absolute original-video seconds. Add clip_start_seconds to tool-relative media times. Core interval is half-open; context may include events owned by neighbors.','source_parts':[p['video'] for p in included]}
  row['sha256']={f:hashlib.sha256((work/f).read_bytes()).hexdigest() for f in ('clip.mp4','clip.wav')}
  write(work/'manifest.json',row);rows.append(row)
 write(ROOT/(name+'-chunks.json'),rows)
 print(name,'chunks',len(rows),'duration',duration,flush=True)
with concurrent.futures.ThreadPoolExecutor(2) as pool:list(pool.map(build,['guardian','spire']))
