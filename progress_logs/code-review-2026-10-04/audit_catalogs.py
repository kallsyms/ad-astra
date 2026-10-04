import json,re,collections,hashlib
from pathlib import Path
root=Path('v2/internal/bap/content')
findings=[]; results=[]; catalogs={}
def no_duplicates(pairs):
 out={}
 for k,v in pairs:
  if k in out: findings.append(['duplicate_json_key',str(path),k])
  out[k]=v
 return out
for path in sorted(root.glob('*.json')):
 data=json.loads(path.read_text(),object_pairs_hook=no_duplicates)
 result={'path':str(path),'sha256':hashlib.sha256(path.read_bytes()).hexdigest()}
 if 'scenario' in data:
  assert data['format_version']==1
  catalogs[path.stem.removesuffix('_sensor_catalog')]=data
  scenes=data['scenario']['scenes'];seen=set();total=0;names=collections.defaultdict(set)
  for scene in scenes:
   identity=scene['state_hash'];assert re.fullmatch('[0-9a-f]{8}',identity)
   assert identity not in seen,(path,identity);seen.add(identity)
   assert 0<=scene['map_bubble']<64
   keys=set()
   for sensor in scene['sensors']:
    total+=1;k=(sensor['key'],sensor['variant'],sensor['index'])
    assert k not in keys,(path,identity,k);keys.add(k)
    assert re.fullmatch('[0-9a-f]{8}',k[0]) and 0<=k[1]<=125 and 0<=k[2]<=32767
    for field in ['auth_schema','sense_schema']:
     value=sensor.get(field)
     assert value is None or re.fullmatch('8080[0-9a-f]{4}',value)
    assert isinstance(sensor['name'],str)
    names[k].add(sensor['name'])
  result.update(scenes=len(scenes),sensor_occurrences=total,unique_sensors=len(names),keys_with_multiple_names=sum(len(n)>1 for n in names.values()))
 elif 'scenes' in data:
  result.update(scenes=len(data['scenes']),squads=sum(len(s['squads']) for s in data['scenes']))
 else:result['defaults']=len(data['defaults'])
 results.append(result)
for path in sorted(root.glob('*_world_encounters.json')):
 data=json.loads(path.read_text());catalog=catalogs[path.stem.removesuffix('_encounters')]
 scenes={s['state_hash']:s for s in catalog['scenario']['scenes']}
 for scene in data['scenes']:
  c=scenes[scene['state_hash']];assert (c['map_bubble'],c['state_index'])==(scene['map_bubble'],scene['state_index'])
  defs={(s['key'],s['index']):s for s in c['sensors'] if s['variant']==1}
  seen=set()
  for squad in scene['squads']:
   k=(squad['key'],squad['index']);assert k not in seen;seen.add(k)
   if k not in defs: findings.append(['missing_squad_sensor',str(path),scene['state_hash'],k])
   elif defs[k]['name']!=squad['name']:findings.append(['squad_name_mismatch',str(path),k])
   assert re.fullmatch('[0-9a-f]{64}',squad['definition_sha256'])
   for member in squad['members']:
    assert re.fullmatch('[0-9a-f]{8}',member['name_hash'])
    assert len(member['alternatives'])==3
    assert all(re.fullmatch('[0-9a-f]{8}',a) for alternatives in member['alternatives'] for a in alternatives)
Path('.d1/review-2026-10-04/catalog-audit.json').write_text(json.dumps({'files':results,'findings':findings},indent=2)+'\n')
print(json.dumps({'files':len(results),'sensor_occurrences':sum(r.get('sensor_occurrences',0) for r in results),'squads':sum(r.get('squads',0) for r in results),'findings':findings[:20],'finding_count':len(findings)},indent=2))
