"""Read-only timing control for unchanged full guards and wall-clock video."""
import importlib.util
import json
from pathlib import Path
import signal
import subprocess
import time
from types import SimpleNamespace

from rpcs3ctl import PineClient

ROOT = Path('/run/evidence/client')
original = json.loads((ROOT/'inspect984.json').read_text())
assert original['status'] == 'qualified_original'
spec = importlib.util.spec_from_file_location('health930','/run/private/P12-health-scaled930.py')
helper = importlib.util.module_from_spec(spec);spec.loader.exec_module(helper)
reader = helper.load_reader(Path('/run/private/P12-direct-wrapper-read192.py'))
args = SimpleNamespace(**original['lifetime'])
client = PineClient(28012,timeout=3)
video=Path('/run/health-media986/timing987.mkv')
assert not video.exists()
argv=['ffmpeg','-hide_banner','-nostdin','-use_wallclock_as_timestamps','1','-f','x11grab','-framerate','30','-video_size','1280x720','-i',':99.0+0,0','-copyts','-vsync','0','-an','-c:v','libx264','-threads','1','-preset','ultrafast','-crf','24',str(video)]
log=Path('/run/health-media986/timing987.stderr').open('x')
started=time.time();p=subprocess.Popen(argv,stdout=subprocess.DEVNULL,stderr=log)
result={'id':'P12-fast-brackets987','read_only':True,'video_argv':argv,'recorder_before_unix':started,'recorder_after_unix':time.time(),'samples':[]}
try:
 time.sleep(.3);assert p.poll() is None
 for _ in range(10):
  row={'original':original['original']}
  a=time.time();helper.observed_endpoint(client,args,reader,row,original['expected']);b=time.time()
  result['samples'].append({'started_unix':a,'finished_unix':b,'seconds':b-a,'cache':row['observed_sample']['cache_values'],'owner':row['endpoint_after']['wrapper']['owned_vitality']['owner'] if 'owner' in row['endpoint_after']['wrapper']['owned_vitality'] else args.owner})
 time.sleep(.3)
finally:
 if p.poll() is None:p.send_signal(signal.SIGINT);p.wait(timeout=8)
 log.close()
result['recorder_finished_unix']=time.time();result['recorder_returncode']=p.returncode
q=subprocess.run(['ffprobe','-v','error','-select_streams','v','-show_frames','-show_entries','frame=best_effort_timestamp_time','-of','json',str(video)],capture_output=True,text=True,timeout=8)
result['ffprobe_returncode']=q.returncode
frames=json.loads(q.stdout)['frames']
result['first_pts']=float(frames[0]['best_effort_timestamp_time']);result['last_pts']=float(frames[-1]['best_effort_timestamp_time']);result['frame_count']=len(frames)
result['absolute_PTS_qualified']=started-.1<=result['first_pts']<=result['recorder_after_unix']+1
result['full_guard_max_seconds']=max(s['seconds'] for s in result['samples'])
result['status']='qualified_timing' if result['absolute_PTS_qualified'] and result['full_guard_max_seconds']<.05 else 'timing_refused'
(ROOT/'fast-timing987.json').open('x').write(json.dumps(result,indent=2)+'\n')
print(json.dumps({k:v for k,v in result.items() if k not in ['video_argv','samples']}))
