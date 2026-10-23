from pathlib import Path
import json
ROOT=Path(__file__).resolve().parent
aliases=[('scablands',1),('firebase rubicon',20),('rubicon wastes',14),('iron line',9),('legion',28),('barrens',18)]
result={'basis':'Previously validated region/native-map aliases retained in heldout-region-check.json. This checks declared identity, not full localization or physical traversal.','provided_to_model':False,'alias_contradictions':[],'player_coordinate_estimates':[],'last_location_contradictions':[]}
for p in sorted((ROOT/'routes').glob('*/route.json')):
 d=json.loads(p.read_text());name=d['mission'];chunk=d['chunk']
 for s in d['segments']:
  if s.get('player_xyz_estimate') is not None:result['player_coordinate_estimates'].append({'mission':name,'chunk':chunk,'time':s['start_seconds'],'xyz':s['player_xyz_estimate']})
  if name!='spire':continue
  region=(s.get('region_hypothesis') or '').lower();map_id=s.get('map_bubble')
  if any(w in region for w in ('transition','transit','between',' to ')):continue
  expected={v for alias,v in aliases if alias in region}
  if map_id not in (None,-1) and len(expected)==1 and map_id not in expected:result['alias_contradictions'].append({'chunk':chunk,'start_seconds':s['start_seconds'],'end_seconds':s['end_seconds'],'region':s['region_hypothesis'],'candidate_map':map_id,'known_map':next(iter(expected)),'model_confidence':s['confidence'],'feature_ids':[x['id'] for x in s['feature_candidates']]})
 last=d['last_location'];region=(last.get('region') or '').lower();expected={v for alias,v in aliases if alias in region} if name=='spire' else set()
 if len(expected)==1 and last.get('map_bubble') not in (None,-1) and last['map_bubble'] not in expected:result['last_location_contradictions'].append({'chunk':chunk,'location':last,'known_map':next(iter(expected))})
(ROOT/'route-review.json').write_text(json.dumps(result,indent=2)+'\n')
print('Alias contradictions:',len(result['alias_contradictions']),'inventoried player coordinate estimates:',len(result['player_coordinate_estimates']))
