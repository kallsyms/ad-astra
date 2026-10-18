import pathlib,hashlib,sqlite3,json
p=pathlib.Path('/home/nickgregory/d1-darkness-party-20261017/private/candidate19-first-shared-reset/state.sqlite')
assert hashlib.sha256(p.read_bytes()).hexdigest()=='507517448bff842bbc1f101568def46ee6aefb3a3c4ea92d19c4286736d60368'
c=sqlite3.connect('file:'+str(p)+'?mode=ro',uri=True);instance='dark-within-bade763f6d7710e95b901a8002eda055'
r=c.execute('SELECT revision,state_json FROM game_instances WHERE id=?',(instance,)).fetchone();snap=json.loads(r[1]);s=snap['state'];events=[];counts={}
for ordinal,raw in c.execute('SELECT revision,event_json FROM game_events WHERE instance_id=? ORDER BY revision',(instance,)):
 e=json.loads(raw);typ=e['type'];counts[typ]=counts.get(typ,0)+1;d=e.get('data')or{}
 if typ=='strike.checkpoint.retry'or(typ=='combat.report'and d.get('kind')=='death'):
  events.append({'journal_ordinal':ordinal,'type':typ,'data':{k:d[k]for k in ['kind','solo','teamWipe','checkpointWipe','checkpointTarget','scene','epoch']if k in d}})
print(json.dumps({'database_sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'revision':r[0],'snapshot_sha256':hashlib.sha256(r[1].encode()).hexdigest(),'state':{k:s.get(k)for k in ['phase','scene','sceneEpoch','observationEpoch','interrupted','ghost','stats']},'pending_count':len(snap.get('pending',[])),'event_type_counts':counts,'selected_events':events},indent=2))
