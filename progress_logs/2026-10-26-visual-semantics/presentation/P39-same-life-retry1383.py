"""One same-owner pretrigger attempt after exact list-order correction."""
import argparse,json,subprocess,time
from pathlib import Path
import rpcs3_vitality_assist as vitality
from rpcs3ctl import PineClient
from rpcs3_assist_probe import process_identity
ROOT=Path('/run/evidence/client001');PRIVATE=Path('/run/private')
import importlib.util
spec=importlib.util.spec_from_file_location('window1382',PRIVATE/'P39-submission-window1382.py');window=importlib.util.module_from_spec(spec);spec.loader.exec_module(window)
submitted=window.load(PRIVATE/'P39-submitted-audio-reader1380.py',window.READER_SHA,'submitted1380')
ready=submitted.load(PRIVATE/'P39-source-readiness923.py',submitted.READY_SHA,'ready923')
base=ready.load(PRIVATE/'P12-direct-wrapper-read192.py',ready.BASE_SHA,'base192')
binding=ready.load(PRIVATE/'read_binding001.py',ready.BINDING_SHA,'binding060')
utility=ready.load(PRIVATE/'P36-f5-readiness399.py',ready.UTILITY_SHA,'utility399')
args=argparse.Namespace(pid=45,start_ticks=179675080,guardian=519798788,character=0x2000000021f35ec8,require_emitter=False)
source=json.loads((PRIVATE/'P39-one-shot-phase-source922.json').read_text())
client=PineClient(28012,timeout=3)
r=dict(id='P39-same-life-retry1383',started_unix=time.time(),stages=[],Source_writes=0)
assist=ROOT/'assist1383.json'
def run(argv,timeout=30):
 t=time.time();p=subprocess.run(argv,capture_output=True,text=True,timeout=timeout)
 r['stages'].append(dict(argv=argv,started_unix=t,finished_unix=time.time(),returncode=p.returncode,stdout=p.stdout,stderr=p.stderr))
 if p.returncode:raise ValueError('guarded prepared stage refused: '+str(argv))
 return p
try:
 r['before']={};ready.observe(client,args,base,binding,utility,source,r['before'])
 if process_identity()!=(args.pid,args.start_ticks):raise ValueError('native lifetime differs')
 owned=vitality.inspect(client)
 if owned['owner']!=args.guardian or owned['limits']!=[65,65,85,85]:raise ValueError('same owner/original vitality differs')
 run(['python3','/run/tools/rpcs3_vitality_assist.py','--scale','100','--output',str(assist)])
 run(['python3',str(PRIVATE/'P39-submission-window1382.py'),'--pid',str(args.pid),'--start-ticks',str(args.start_ticks),'--guardian',str(args.guardian),'--label','natural1383'],75)
 r['status']='complete_requires_queued_origin_audio_review'
except Exception as e:r.update(status='refused_or_incomplete',error=f'{type(e).__name__}: {e}')
finally:
 if assist.exists():
  try:run(['python3','/run/tools/rpcs3_vitality_assist.py','--restore',str(assist),'--output',str(ROOT/'restore1383.json')])
  except Exception as e:r['restore_error']=str(e)
 try:
  run(['python3','/run/tools/rpcs3ctl.py','pad','clear','--all'])
  r['fresh_original']=vitality.inspect(client)
 except Exception as e:r['cleanup_error']=str(e)
 r['finished_unix']=time.time();(ROOT/'same-life-retry1383.json').open('x').write(json.dumps(r,indent=2)+'\n')
 print(json.dumps({k:v for k,v in r.items() if k not in ('stages','before','fresh_original')}))
raise SystemExit(0 if r['status'].startswith('complete') else 2)
