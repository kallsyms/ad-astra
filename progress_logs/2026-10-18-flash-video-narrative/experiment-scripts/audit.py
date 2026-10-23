from pathlib import Path
import json,collections,hashlib
ROOT=Path(__file__).resolve().parent;BASE=Path('/tmp/d1-flash-narrative-20261018')
summary={'model':'gemini-3.8-flash-high','observation_chunks':[],'route_chunks':[],'limits':['Successful media tool result establishes delivery, not full perceptual accuracy.','Time ownership and references validated independently; semantic accuracy needs spot checks.']}
for stage,filename,target in [('observations','observations.json','observation_chunks'),('routes','route.json','route_chunks')]:
 for out in sorted((ROOT/stage).glob('*')):
  if not out.is_dir():continue
  receipt=json.loads((out/'receipt.json').read_text()) if (out/'receipt.json').exists() else {'pending':True}
  row={'chunk':out.name,'receipt':receipt,'issues':[]}
  calls={};models=set();conversations=set()
  streams=sorted(out.glob('attempt-*-stream.jsonl'))+([out/'stream.jsonl'] if (out/'stream.jsonl').exists() else [])
  for p in streams:
   for line in p.read_text().splitlines():
    try:e=json.loads(line)
    except ValueError:continue
    if e.get('event')=='init':models.add(e['init'].get('model'));conversations.add(e.get('conversation_id'))
    if e.get('event')=='step_update':
     s=e['step_update'];calls[(p.name,s['step_index'])]=s
  done=[s for s in calls.values() if s.get('state')=='DONE' and s.get('tool_name')=='view_file']
  paths=[s.get('tool_info',{}).get('parameters',{}).get('AbsolutePath','') for s in done]
  row.update(models_reported=sorted(models),conversation_ids=sorted(x for x in conversations if x),media_delivery={'video':any(x.endswith('clip.mp4') for x in paths),'audio':any(x.endswith('clip.wav') for x in paths)},atlas_files_delivered=sorted({x.split('/atlas/')[-1] for x in paths if '/atlas/' in x}))
  row['shell_errors']=[s.get('tool_info',{}).get('output','')[:160] for s in calls.values() if s.get('tool_name')=='run_command' and 'Operation not permitted' in s.get('tool_info',{}).get('output','')]
  if (out/filename).exists():
   d=json.loads((out/filename).read_text());n=d['mission'];m=json.loads((BASE/n/f"chunk-{d['chunk']:02d}/manifest.json").read_text())
   if stage=='observations':
    es=d['events'];row['events']=len(es);row['core_events']=sum(m['core_start_seconds']<=e['start_seconds']<m['core_end_seconds'] for e in es);row['kinds']=dict(collections.Counter(e['kind'] for e in es))
    ids=[e['id'] for e in es]
    if len(set(ids))!=len(ids):row['issues'].append('duplicate event IDs')
    row['core_flag_mismatches']=[e['id'] for e in es if e.get('in_core')!=(m['core_start_seconds']<=e['start_seconds']<m['core_end_seconds'])]
    for e in es:
     if not m['clip_start_seconds']-2<=e['start_seconds']<=e['end_seconds']<=m['clip_end_seconds']+2:row['issues'].append('event outside clip: '+e['id'])
   else:
    obs=ROOT/'observations'/out.name/'observations.json';ids={e['id'] for e in json.loads(obs.read_text())['events']} if obs.exists() else set()
    features={f['id']:f for p in (BASE/n/'atlas').glob('map-*.json') for f in json.loads(p.read_text())}
    row['segments']=len(d['segments']);row['last_location']=d['last_location'];row['unknown_features']=[];row['unknown_observation_ids']=[]
    for s in d['segments']:
     row['unknown_observation_ids'] += [i for i in s.get('observation_event_ids',[]) if i not in ids]
     row['unknown_features'] += [f['id'] for f in s.get('feature_candidates',[]) if f['id'] not in features]
    if row['unknown_features']:row['issues'].append('unknown atlas feature IDs')
    if row['unknown_observation_ids']:row['issues'].append('unknown observation IDs')
  summary[target].append(row)
(ROOT/'audit.json').write_text(json.dumps(summary,indent=2)+'\n')
print(json.dumps({k:{'finished':sum(not x['receipt'].get('pending') for x in v),'valid':sum(bool(x['receipt'].get('valid')) for x in v),'issues':sum(len(x['issues']) for x in v)} for k,v in summary.items() if isinstance(v,list) and k.endswith('chunks')}))
