from pathlib import Path
import json,shutil,html,hashlib,gzip
ROOT=Path(__file__).resolve().parent;BASE=Path('/tmp/d1-flash-narrative-20261018');DEST=Path('progress_logs/2026-10-18-flash-video-narrative')

def stamp(t):
 return f'{int(t)//60:02d}:{t%60:04.1f}'
def cell(s):return str(s).replace('|','\\|').replace('\n',' ')

all_events=[];receipts={};prompts=[]
contradictions=json.loads((ROOT/'route-review.json').read_text())['alias_contradictions']
observation_warnings={}
for issue in json.loads((DEST/'observation-review.json').read_text())['issues']:
 for event_id in issue.get('events',[issue.get('event_id')]):
  if event_id:observation_warnings[event_id]=issue['description']
for name in ('guardian','spire'):
 manifests=json.loads((ROOT/(name+'-chunks.json')).read_text());merged=[];receipts[name]=[]
 for m in manifests:
  tag=f"{name}-{m['chunk']:02d}";obs=ROOT/'observations'/tag;route=ROOT/'routes'/tag
  oreceipt=json.loads((obs/'receipt.json').read_text());rreceipt=json.loads((route/'receipt.json').read_text());assert oreceipt.get('valid') and rreceipt.get('valid'),tag
  data=json.loads((obs/'observations.json').read_text());spatial=json.loads((route/'route.json').read_text())
  out=DEST/'chunks'/name/f"{m['chunk']:02d}";out.mkdir(parents=True,exist_ok=True)
  for src in (obs/'observations.json',route/'route.json'):shutil.copy2(src,out/src.name)
  shutil.copy2(BASE/name/f"chunk-{m['chunk']:02d}/TASK.md",out/'observation-task.md')
  route_task=BASE/name/f"route-{m['chunk']:02d}/TASK.md"
  if route_task.exists():shutil.copy2(route_task,out/'route-task.md')
  (out/'manifest.json').write_text(json.dumps(m,indent=2)+'\n')
  receipts[name].append({'chunk':m['chunk'],'observations':oreceipt,'route':rreceipt})
  for stage,p in [('observations',obs),('routes',route)]:
   for launch in sorted(p.glob('*launch.json')):
    d=json.loads(launch.read_text());cmd=d['command'];prompts.append({'mission':name,'chunk':m['chunk'],'stage':stage,'attempt_file':launch.name,'started':d['started'],'model':cmd[cmd.index('--model')+1],'nested_cli_sandbox':'--sandbox' in cmd,'continuity_mode':d.get('continuity_mode','prior-model-location' if stage=='routes' else 'video-only'),'prompt':cmd[cmd.index('-p')+1]})
  for e in data['events']:
   a=max(e['start_seconds'],m['core_start_seconds']);b=min(e['end_seconds'],m['core_end_seconds'])
   if b<a or (a==b and not m['core_start_seconds']<=e['start_seconds']<m['core_end_seconds']):continue
   locations=[s for s in spatial['segments'] if s['start_seconds']<=b and s['end_seconds']>=a]
   warnings=[f"Model region/map pair conflicts with known mapping: {c['region']} reported as map {c['candidate_map']}, known map {c['known_map']}." for c in contradictions if name=='spire' and c['chunk']==m['chunk'] and c['start_seconds']<=b and c['end_seconds']>=a]
   if e['id'] in observation_warnings:warnings.append(observation_warnings[e['id']])
   row={**e,'coordinator_warnings':warnings,'mission':name,'chunk':m['chunk'],'display_start_seconds':a,'display_end_seconds':b,'continuation':e['start_seconds']<m['core_start_seconds'] or not e.get('onset_observed',True),'spatial_hypotheses':locations,'video_url':m['video_url'],'raw_observations':str((out/'observations.json').relative_to(DEST))}
   merged.append(row)
 merged.sort(key=lambda e:(e['display_start_seconds'],e['display_end_seconds'],e['id']));all_events+=merged
 (DEST/(name+'-timeline.json')).write_text(json.dumps(merged,indent=2)+'\n')
 lines=[f'# {name.title()} — observed timeline', '', 'Model annotations, not verified gameplay facts. Times are source-video times. Overlap is trimmed to each core interval; ongoing events are labeled as continuations. Spatial matches are hypotheses. Raw unmodified annotations retain both sides of every overlap.', '', '| Time | Kind | Observation | Possible location / atlas features (unverified) |', '| --- | --- | --- | --- |']
 for e in merged:
  when=f"{stamp(e['display_start_seconds'])}–{stamp(e['display_end_seconds'])}"+(' (continued)' if e['continuation'] else '')
  locations=[]
  for s in e['spatial_hypotheses']:
   ids=', '.join(f['id'] for f in s['feature_candidates']);label=s.get('region_hypothesis') or 'Unresolved region'
   if ids:label+='; candidates '+ids
   if label not in locations:locations.append(label)
  link=e['video_url']+'&t='+str(int(e['display_start_seconds']))+'s'
  if e['coordinator_warnings']:locations.append('WARNING: coordinator review required; see findings')
  description=e['description']
  lines.append(f"| [{when}]({link}) | {cell(e['kind'])} | {cell(description)} | {cell('; '.join(locations) or 'Not localized')} |")
 (DEST/(name+'-timeline.md')).write_text('\n'.join(lines)+'\n')
 atlas=DEST/'atlas'/name;shutil.copytree(BASE/name/'atlas',atlas,dirs_exist_ok=True)
 shutil.copy2(ROOT/(name+'-atlas-receipt.json'),DEST/(name+'-atlas-receipt.json'))
(DEST/'execution-receipts.json').write_text(json.dumps(receipts,indent=2)+'\n')
(DEST/'prompts.json').write_text(json.dumps(prompts,indent=2)+'\n')
shutil.copy2(ROOT/'audit.json',DEST/'audit.json')
for src in ('prepare.py','build_atlas.py','run_observations.py','run_routes.py','run_routes_independent.py','finalize_handoff.py','audit.py','review_routes.py','publish.py'):
 target=DEST/'experiment-scripts'/src;target.parent.mkdir(exist_ok=True);shutil.copy2(ROOT/src,target)
# Compact source-independent input/output provenance, not bulk video or CLI history.
manifest={str(p.relative_to(DEST)):hashlib.sha256(p.read_bytes()).hexdigest() for p in DEST.rglob('*') if p.is_file() and p.name!='artifact-hashes.json'}
(DEST/'artifact-hashes.json').write_text(json.dumps(manifest,indent=2)+'\n')
print(json.dumps({'rendered_event_intervals':len(all_events),'by_mission':{n:sum(e['mission']==n for e in all_events) for n in ('guardian','spire')},'bytes':sum(p.stat().st_size for p in DEST.rglob('*') if p.is_file())}))
