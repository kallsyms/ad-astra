from pathlib import Path
import concurrent.futures,json,subprocess,time,shutil,hashlib
from run_observations import ROOT,BASE,MODEL,profile
TASK='''Create a spatial movement narrative for ONE short Destiny 1 video section. This is an inference experiment, not code implementation or an exact tracking solution.
Read manifest.json, the immutable observations.json, previous-location.json and atlas/index.json. Inspect clip.mp4; audio may be reopened if necessary. Then inspect only the relevant atlas map-N.json and map-N.png sheets. Write route.json and finish without broad research. Use file tools directly; nested shell sandboxing may be unavailable. Do not inspect other chunk folders, original code/captures, prior experiments, internet or other conversations. No gameplay or new models.

The atlas contains package-derived authored trigger-volume polygons, object origins and activity/marker points. It is NOT full visible world geometry or a floor/navigation mesh. Names are hypotheses, not visual matches. An overlap of bounds is not proof of a connected route. Different heights/phases can overlap; map -1 is unresolved scope. Never claim a precise player position or sensor activation merely because a name resembles the objective. Cite visible shape/layout/landmarks and package feature IDs separately. If only the region is identifiable, report that and leave XYZ null. Source landmark coordinates may be given as landmark references, not claimed as measured player feet. Do not infer travel direction in world axes unless you have an orientation anchor; relative screen movement is acceptable.

Use the known mission starting region on first playable arrival or the preceding chunk's last location for continuity. The previous location is an estimate and may be wrong; re-evaluate it against overlap and visible landmarks. If contradicted, record an explicit correction with evidence. Do not propagate a guessed precise coordinate as certainty. Cutscenes/menus/loading/death/edited cuts can break continuity. If this footage is outside the supplied mission map (e.g. Tower afterward), report unavailable coverage rather than fitting it to the mission.

Link each movement segment to frozen observation event IDs. Preserve timestamps exactly in original-video seconds; keep overlapping context visible but identify the core interval. Describe where the player moves, exits/enters, relative direction and vertical travel, what landmarks are passed, and where interactions/combat occur. For likely trigger candidates, identify at most a few feature IDs with confidence and alternatives; do NOT assert they fired or generated VO.

Schema:
{"mission":"guardian|spire","chunk":0,"media_read":{"video":true,"audio":false},"atlas_files_read":[],"segments":[{"start_seconds":0,"end_seconds":1,"observation_event_ids":[],"movement":"concrete relative motion","visible_landmarks":[],"region_hypothesis":null,"map_bubble":null,"feature_candidates":[{"id":"G000","relationship":"near|approach|cross|interact|same_region","reason":"visible/package match evidence","confidence":"high|medium|low","alternatives":[]}],"player_xyz_estimate":null,"landmark_xyz_reference":null,"confidence":"high|medium|low","uncertainty":[]}],"last_location":{"at_seconds":0,"region":null,"map_bubble":null,"feature_ids":[],"player_xyz_estimate":null,"visible_landmarks":[],"confidence":"unknown|low|medium|high","basis":"evidence or unresolved"},"continuity_corrections":[],"unresolved":[]}

Produce useful region-level descriptions even when coordinates remain unresolved. Preserve genuine gaps. Finish after writing valid route.json; do not rewrite observations.json or atlas files.
'''

def run_mission(name):
 rows=json.loads((ROOT/(name+'-chunks.json')).read_text());previous={'at_seconds':0,'region':None,'confidence':'unknown','basis':'No playable footage localized yet; use atlas known_start on first arrival.'}
 for m in rows:
  tag=f"{name}-{m['chunk']:02d}";obs=ROOT/'observations'/tag;out=ROOT/'routes'/tag;out.mkdir(parents=True,exist_ok=True)
  if (out/'receipt.json').exists() and json.loads((out/'receipt.json').read_text()).get('valid'):
   previous=json.loads((out/'route.json').read_text())['last_location'];continue
  while not (obs/'receipt.json').exists():time.sleep(5)
  receipt=json.loads((obs/'receipt.json').read_text())
  if not receipt.get('valid'):
   (out/'receipt.json').write_text(json.dumps({'skipped':'observation stage incomplete','model_called':False}));continue
  # These video intervals are outside the supplied playable mission geometry.
  if name=='guardian' and (m['chunk']<3 or m['chunk']>=9):
   reason='Opening pre-rendered cinematic/menus before playable revival' if m['chunk']<3 else 'Post-mission travel/Tower: Tower geometry not supplied'
   d={'mission':name,'chunk':m['chunk'],'segments':[],'last_location':{'at_seconds':m['core_end_seconds'],'region':None,'confidence':'unknown','basis':reason},'unresolved':[reason],'model_called':False,'observations_remain_available':True}
   (out/'route.json').write_text(json.dumps(d,indent=2)+'\n');(out/'receipt.json').write_text(json.dumps({'valid':True,'model_called':False,'reason':reason}));previous=d['last_location'];print('route',tag,'not applicable',flush=True);continue
  work=BASE/name/f"route-{m['chunk']:02d}";work.mkdir(exist_ok=True)
  for f in ('clip.mp4','clip.wav','manifest.json'):
   src=BASE/name/f"chunk-{m['chunk']:02d}"/f;dst=work/f
   if not dst.exists():dst.hardlink_to(src)
  shutil.copy2(obs/'observations.json',work/'observations.json');(work/'previous-location.json').write_text(json.dumps(previous,indent=2)+'\n');(work/'TASK.md').write_text(TASK)
  shutil.copytree(BASE/name/'atlas',work/'atlas',dirs_exist_ok=True)
  sb=ROOT/(tag+'-route.sb');rules=profile(work)
  for p in (work/'observations.json',work/'previous-location.json'):
   rules+='(deny file-write* (literal '+json.dumps(str(p.resolve()))+'))\n'
  rules+='(deny file-write* (subpath '+json.dumps(str((work/'atlas').resolve()))+'))\n';sb.write_text(rules)
  cmd=['sandbox-exec','-f',str(sb),'/opt/homebrew/bin/agy','--model',MODEL,'--dangerously-skip-permissions','--disable-slash-commands','--output-format','stream-json','--print-timeout','0','-p','Read TASK.md and the bounded inputs, inspect the video and relevant atlas, write route.json. No code or broad research. Preserve uncertainty.']
  start=time.time();(out/'launch.json').write_text(json.dumps({'command':cmd,'cwd':str(work),'started':start,'prior_location':previous},indent=2)+'\n');rc=None
  with (out/'stream.jsonl').open('w') as stdout,(out/'stderr.log').open('w') as stderr:
   try:rc=subprocess.run(cmd,cwd=work,stdout=stdout,stderr=stderr,timeout=600).returncode
   except subprocess.TimeoutExpired:rc='timeout'
  result={'exit_code':rc,'seconds':time.time()-start,'valid':False,'model_called':True,'model_requested':MODEL}
  try:
   d=json.loads((work/'route.json').read_text());assert d['mission']==name and d['chunk']==m['chunk'];assert isinstance(d['segments'],list)
   for s in d['segments']:assert m['clip_start_seconds']-2<=s['start_seconds']<=s['end_seconds']<=m['clip_end_seconds']+2
   (out/'route.json').write_bytes((work/'route.json').read_bytes());result.update(valid=True,segments=len(d['segments']),sha256=hashlib.sha256((out/'route.json').read_bytes()).hexdigest());previous=d['last_location']
   assert hashlib.sha256((work/'observations.json').read_bytes()).hexdigest()==receipt['sha256']
  except Exception as e:result['validation_error']=str(e);previous={'at_seconds':m['core_end_seconds'],'region':None,'confidence':'unknown','basis':'Previous route unavailable; re-establish from footage.'}
  (out/'receipt.json').write_text(json.dumps(result,indent=2)+'\n');print('route',tag,json.dumps(result),flush=True)
if __name__=='__main__':
 with concurrent.futures.ThreadPoolExecutor(2) as pool:list(pool.map(run_mission,['guardian','spire']))
