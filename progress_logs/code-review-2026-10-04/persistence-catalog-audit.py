import json,re,hashlib,pathlib,collections,base64
root=pathlib.Path('.')
manifest=json.load(open('.d1/review-2026-10-04/persistence-manifest.json'))
out={'files':{},'checks':{},'anomalies':[]}
data={}
def pairs(p):
 d={}
 for k,v in p:
  if k in d: raise ValueError('duplicate JSON key '+k)
  d[k]=v
 return d
def walk(x):
 yield x
 if isinstance(x,dict):
  for y in x.values():yield from walk(y)
 elif isinstance(x,list):
  for y in x:yield from walk(y)
for ent in manifest:
 p=ent['path']
 if not p.endswith('.json'):continue
 raw=root.joinpath(p).read_bytes();d=json.loads(raw,object_pairs_hook=pairs);data[pathlib.Path(p).stem]=d
 nodes=list(walk(d));out['files'][p]={'sha256':hashlib.sha256(raw).hexdigest(),'bytes':len(raw),'recursive_values':len(nodes),'objects':sum(isinstance(x,dict) for x in nodes),'top_level_counts':{k:len(v) for k,v in d.items() if isinstance(v,(list,dict))},'duplicate_object_keys':0}
def unique(label,rows,key):
 vals=[r[key] for r in rows];dups=[k for k,n in collections.Counter(vals).items() if n>1];out['checks'][label]={'entries':len(vals),'duplicate_keys':dups}
 if dups:out['anomalies'].append([label,'duplicate keys',dups])
for name,table,keys in [('api_items','items',['itemHash','rawBAPKind']),('import_progressions','progressions',['hash','slot','runtime']),('import_buckets','buckets',['hash','index']),('quest_objectives','quests',['raw_kind','public_hash']),('bounty_rewards','bounties',['raw_kind','public_hash']),('talent_grids','grids',['hash','index']),('weapon_stats','weapons',['rawKind']),('activity_completion_flags','mappings',['activityHash'])]:
 for key in keys:unique(name+'.'+key,data[name][table],key)
api={x['rawBAPKind']:x for x in data['api_items']['items']};hashes={x['itemHash']:x for x in api.values()};grid={x['hash'] for x in data['talent_grids']['grids']};unmapped=set(data['talent_grids']['unmapped']);buckets={x['hash'] for x in data['import_buckets']['buckets']}
checks=collections.Counter()
def validate_kind(kind,h,label):
 checks['kind_hash_pairs']+=1
 if kind not in api or api[kind]['itemHash']!=h:out['anomalies'].append([label,'unresolved/mismatched kind-hash',kind,h])
for name,table in [('bounty_rewards','bounties'),('quest_objectives','quests')]:
 for row in data[name][table]:
  validate_kind(row['raw_kind'],row['public_hash'],name)
  for r in row.get('rewards',[]):validate_kind(r['raw_kind'],r['hash'],name+'.reward')
  if 'objectives' in row:
   expected=set(api[row['raw_kind']]['objectiveHashes']);actual={x['hash'] for x in row['objectives']}
   checks['quest_objective_sets']+=1
   if actual!=expected:out['anomalies'].append([name,'objective hash mismatch',row['raw_kind'],list(actual-expected),list(expected-actual)])
   for o in row['objectives']:
    if o['target']<0 or o['selector']<0:out['anomalies'].append([name,'invalid objective range',o])
for name in ['story_rewards','reward_policies']:
 for node in walk(data[name]):
  if isinstance(node,dict) and 'rawKind' in node:
   h=node.get('hash',node.get('stepHash'))
   if h is not None:validate_kind(node['rawKind'],h,name)
for row in api.values():
 g=row['talentGridHash']; checks['api_grid_references']+=1
 if g and g not in grid and g not in unmapped:out['anomalies'].append(['api_items','unresolved talent grid',row['rawBAPKind'],g])
 if row['bucketTypeHash'] not in buckets:checks['api_buckets_without_ps3_layout']+=1
 if not 0<=row['rawBAPKind']<=65535:out['anomalies'].append(['api_items','rawKind range',row['rawBAPKind']])
for w in data['weapon_stats']['weapons']:
 if w['rawKind'] not in api:out['anomalies'].append(['weapon_stats','unmapped kind',w['rawKind']])
 ix=[x['index'] for x in w['stats']]
 if len(ix)!=len(set(ix)):out['anomalies'].append(['weapon_stats','duplicate stat index',w['rawKind']])
 checks['weapon_stats']+=1
for seed,row in data['demo_inventory'].items():
 checks['demo_seed_profiles']+=1
 bytes.fromhex(row['appearance']);base64.b64decode(row['history'],validate=True)
 for p in row['progressions']:
  if len(p)!=3:out['anomalies'].append(['demo_inventory','progression not triple',seed])
 for k,v in row['unlockFlags'].items():
  if not 0<=int(k)<1628 or not 0<=v<=7:out['anomalies'].append(['demo_inventory','flag range',seed,k,v])
for name,field in [('demo_account_history','history_hex'),('demo_account_offers','offers_hex')]:
 for seed,row in data[name].items():
  values=bytes.fromhex(row[field]);checks[name+'.bytes']+=len(values)
  if any(v>3 for v in values):out['anomalies'].append([name,'enum out of range',seed])
for seed,row in data['demo_native_values'].items():
 checks['demo_native_values.count']+=len(row['values'])
 if any(not isinstance(v,int) or not 0<=v<=0xffffffff for v in row['values']):out['anomalies'].append(['demo_native_values','range',seed])
regpath='v2/internal/investment/unlock_flags_generated.go';raw=root.joinpath(regpath).read_text();entries=re.findall(r'\{PublicHash: (0x[0-9a-f]+), RuntimeID: (0x[0-9a-f]+)\}',raw);registry=[(int(a,16),int(b,16)) for a,b in entries]
assert len(entries)==raw.count('PublicHash:')==raw.count('RuntimeID:')
for ix,key in [(0,'publicHash'),(1,'runtimeID')]:unique('unlock_registry.'+key,[{key:e[ix]} for e in registry],key)
public={a for a,b in registry};runtime={b for a,b in registry}
for row in data['activity_completion_flags']['mappings']:
 checks['activity_completion_flags']+=1
 if row['completionFlagHash'] not in public:out['anomalies'].append(['activity_completion_flags','unmapped flag hash',row])
for row in data['inventory_unlocks']['gates']:
 checks['inventory_unlocks']+=1
 if row['runtimeFlag'] not in runtime:out['anomalies'].append(['inventory_unlocks','unmapped runtime flag',row])
out['files'][regpath]={'sha256':hashlib.sha256(raw.encode()).hexdigest(),'entries':len(registry),'method':'Full entry field parse; uniqueness/ranges and all referencing completion/gate catalog rows checked.'}
usagepath='v2/internal/investment/unlock_flag_usages_generated.go';raw=root.joinpath(usagepath).read_text();slots=[int(x) for x in re.findall(r'^\t(\d+): \{',raw,re.M)];unique('unlock_usage.slots',[{'slot':s} for s in slots],'slot')
if any(s<0 or s>=len(registry) for s in slots):out['anomalies'].append(['unlock_usage','slot outside registry'])
out['files'][usagepath]={'sha256':hashlib.sha256(raw.encode()).hexdigest(),'entries':len(slots),'usage_records':len(re.findall(r'^\s+Kind:',raw,re.M)),'method':'Full generated map slot parse; all usage fields traversed by Go AST companion, text provenance not independently re-derived.'}
out['checks'].update(checks)
json.dump(out,open('.d1/review-2026-10-04/persistence-catalog-audit.json','w'),indent=2)
print('Files:',len(out['files']),'Anomalies:',len(out['anomalies']));print(json.dumps(out['checks'],indent=2));print(json.dumps(out['anomalies'][:35],indent=2))
native_anomalies=[]
for g in data['talent_grids']['grids']:
 if len(g['nodes'])>36 or len(g['limits'])>8:native_anomalies.append([g['hash'],'native array bounds'])
 for n in g['nodes']:
  if not -1<=n['variable']<8:native_anomalies.append([g['hash'],'roll index',n['variable']])
  for step in n['steps']:
   for ability in step['abilities']:
    if not 0<=ability[0]<5 or not -128<=ability[1]<128:native_anomalies.append([g['hash'],'ability bounds',ability])
out['checks']['talent_native_bounds']={'grids':len(data['talent_grids']['grids']),'max_nodes':max(len(g['nodes']) for g in data['talent_grids']['grids']),'max_roll_slots':max(len(g['limits']) for g in data['talent_grids']['grids']),'anomalies':native_anomalies}
json.dump(out,open('.d1/review-2026-10-04/persistence-catalog-audit.json','w'),indent=2)
