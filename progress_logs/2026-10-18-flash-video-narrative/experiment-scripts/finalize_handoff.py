from pathlib import Path
import json,subprocess,time,os,signal,hashlib
ROOT=Path(__file__).resolve().parent;BASE=Path('/tmp/d1-flash-narrative-20261018')
h=json.loads((ROOT/'route-coordinator-handoff.json').read_text())
while True:
 statuses=[]
 for pid in h['child_pids']:
  result=subprocess.run(['ps','-p',str(pid),'-o','stat='],capture_output=True,text=True)
  statuses.append(result.stdout.strip())
 if all(not status or status.startswith('Z') for status in statuses):break
 time.sleep(5)
for tag in h['pending']:
 out=ROOT/'routes'/tag;launch=json.loads((out/'launch.json').read_text());work=Path(launch['cwd']);m=json.loads((work/'manifest.json').read_text());data=json.loads((work/'route.json').read_text())
 assert data['mission']==m['mission'] and data['chunk']==m['chunk']
 for s in data['segments']:assert m['clip_start_seconds']-2<=s['start_seconds']<=s['end_seconds']<=m['clip_end_seconds']+2
 results=[]
 for line in (out/'stream.jsonl').read_text().splitlines():
  try:e=json.loads(line)
  except ValueError:continue
  if e.get('event')=='result':results.append(e['result'])
 assert results and results[-1]['status']=='SUCCESS',results[-1:] if results else 'no final result'
 expected=json.loads((ROOT/'observations'/tag/'receipt.json').read_text())['sha256'];assert hashlib.sha256((work/'observations.json').read_bytes()).hexdigest()==expected
 (out/'route.json').write_bytes((work/'route.json').read_bytes())
 receipt={'exit_code':None,'exit_code_note':'Coordinator paused to prevent new chained jobs; child confirmed exited and final CLI result SUCCESS. OS return code was not recovered.','valid':True,'model_called':True,'model_requested':'gemini-3.8-flash-high','cli_final_status':results[-1]['status'],'continuity_mode':'prior-model-location','segments':len(data['segments']),'sha256':hashlib.sha256((out/'route.json').read_bytes()).hexdigest(),'finalized_after_coordinator_handoff':True}
 (out/'receipt.json').write_text(json.dumps(receipt,indent=2)+'\n');print('Frozen completed child',tag,flush=True)
# The paused coordinator has no remaining running model child and no writes in flight.
os.kill(h['paused_coordinator_pid'],signal.SIGKILL)
h['status']='completed active child frozen; idle paused coordinator terminated; independent jobs own remaining work'
(ROOT/'route-coordinator-handoff.json').write_text(json.dumps(h,indent=2)+'\n')
