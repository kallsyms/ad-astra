from pathlib import Path
import concurrent.futures,hashlib,json,subprocess,time,shutil
from run_observations import ROOT,BASE,MODEL,profile
from run_routes import TASK
ADDITION='''
Continuity variant for this job: previous-location.json contains the PRECEDING VIDEO OBSERVATION'S visible endpoint and movement context, not a preceding model's inferred world location. Treat map_bubble and region as unknown unless independently identifiable. The prior endpoint may be inside this clip's overlapping context; honor its absolute timestamp. You have no inherited numeric map-ID hypothesis to preserve.

Keep this bounded: inspect the video and a small number of relevant atlas sheets/feature records, then write the useful narrative with unresolved alternatives. Do not spend the turn searching every map or trying to infer a walkable route from trigger envelopes. Do not compute point containment for invented player positions: no camera-to-world registration or measured player trajectory has been supplied. A suggestive asset name is insufficient for a high-confidence numeric region/volume claim. Prioritize accurate observed movement and uncertainty over a complete list of guessed IDs.
'''

def run(m):
 name=m['mission'];i=m['chunk'];tag=f'{name}-{i:02d}';out=ROOT/'routes'/tag;out.mkdir(parents=True,exist_ok=True)
 if (out/'receipt.json').exists() and json.loads((out/'receipt.json').read_text()).get('valid'):return
 if (out/'launch.json').exists():raise RuntimeError('refusing to overlap existing route launch '+tag)
 obs=ROOT/'observations'/tag;oreceipt=json.loads((obs/'receipt.json').read_text());assert oreceipt['valid']
 prior=json.loads((ROOT/'observations'/f'{name}-{i-1:02d}'/'observations.json').read_text())
 pm=json.loads((BASE/name/f'chunk-{i-1:02d}/manifest.json').read_text())
 previous={'at_seconds':pm['clip_end_seconds'],'region':None,'map_bubble':None,'feature_ids':[],'player_xyz_estimate':None,'visible_landmarks':[prior['movement_summary']['end_visible_location']],'confidence':'unknown','basis':'Frozen preceding video observation, with no inferred map ID inherited. This endpoint can be inside the overlapping context of the new clip.','source_chunk':i-1,'observed_movement_context':prior['movement_summary'],'recent_HUD_environment_observations':[e for e in prior['events'] if e['kind'] in ('objective','environment','loading','death')][-8:]}
 work=BASE/name/f'route-{i:02d}';work.mkdir(exist_ok=True)
 for f in ('clip.mp4','clip.wav','manifest.json'):
  src=BASE/name/f'chunk-{i:02d}'/f;dst=work/f
  if not dst.exists():dst.hardlink_to(src)
 shutil.copy2(obs/'observations.json',work/'observations.json');(work/'previous-location.json').write_text(json.dumps(previous,indent=2)+'\n');(work/'TASK.md').write_text(TASK+ADDITION)
 shutil.copytree(BASE/name/'atlas',work/'atlas',dirs_exist_ok=True)
 sb=ROOT/(tag+'-route.sb');rules=profile(work)
 for p in (work/'observations.json',work/'previous-location.json'):
  rules+='(deny file-write* (literal '+json.dumps(str(p.resolve()))+'))\n'
 rules+='(deny file-write* (subpath '+json.dumps(str((work/'atlas').resolve()))+'))\n';sb.write_text(rules)
 cmd=['sandbox-exec','-f',str(sb),'/opt/homebrew/bin/agy','--model',MODEL,'--dangerously-skip-permissions','--disable-slash-commands','--output-format','stream-json','--print-timeout','0','-p','Read TASK.md and bounded inputs. Inspect this clip and relevant atlas, then write route.json. Continuity comes from preceding video observations, not a guessed numeric location. Finish with unresolved geometry explicitly marked; do not over-research ambiguous matches.']
 start=time.time();(out/'launch.json').write_text(json.dumps({'command':cmd,'cwd':str(work),'started':start,'prior_location':previous,'continuity_mode':'previous-video-landmarks','bounded_geometry_instruction':True},indent=2)+'\n')
 with (out/'stream.jsonl').open('w') as stdout,(out/'stderr.log').open('w') as stderr:
  try:rc=subprocess.run(cmd,cwd=work,stdout=stdout,stderr=stderr,timeout=600).returncode
  except subprocess.TimeoutExpired:rc='timeout'
 result={'exit_code':rc,'seconds':time.time()-start,'valid':False,'model_called':True,'model_requested':MODEL,'continuity_mode':'previous-video-landmarks'}
 try:
  d=json.loads((work/'route.json').read_text());assert d['mission']==name and d['chunk']==i;assert isinstance(d['segments'],list)
  for s in d['segments']:assert m['clip_start_seconds']-2<=s['start_seconds']<=s['end_seconds']<=m['clip_end_seconds']+2
  assert hashlib.sha256((work/'observations.json').read_bytes()).hexdigest()==oreceipt['sha256']
  (out/'route.json').write_bytes((work/'route.json').read_bytes());result.update(valid=True,segments=len(d['segments']),sha256=hashlib.sha256((out/'route.json').read_bytes()).hexdigest())
 except Exception as e:result['validation_error']=str(e)
 (out/'receipt.json').write_text(json.dumps(result,indent=2)+'\n');print(tag,json.dumps(result),flush=True)
if __name__=='__main__':
 rows=json.loads((ROOT/'spire-chunks.json').read_text())
 with concurrent.futures.ThreadPoolExecutor(4) as pool:list(pool.map(run,[m for m in rows if m['chunk']>=4]))
