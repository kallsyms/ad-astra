from pathlib import Path
from collections import defaultdict
import hashlib,json,math
from PIL import Image, ImageDraw, ImageFont
ROOT=Path(__file__).resolve().parent
BASE=Path('/tmp/d1-flash-narrative-20261018')
font=ImageFont.truetype('/System/Library/Fonts/Menlo.ttc',14)
small=ImageFont.truetype('/System/Library/Fonts/Menlo.ttc',11)
for name in ('guardian','spire'):
 source=Path('/tmp/d1-argon-baseline-20261018')/name/'static/encounter-graph.json';g=json.loads(source.read_text());out=BASE/name/'atlas';out.mkdir(exist_ok=True)
 joins=defaultdict(list)
 for c in g['controllers']:
  for ref in c.get('source_resources',[])+([c['source_resource']] if c.get('source_resource') else []):
   # Presentation producers are intentionally not supplied. Geometry associations only.
   if c['variant'] not in (29,30,32,4):continue
   row={'controller':f"{c['key']}:{c['variant']}:{c['index']}",'name':c['name'],'phase':c['phase_hash'],'scopes':c['scopes']}
   if row not in joins[ref]:joins[ref].append(row)
 features=[]
 for d in g['definitions'].values():
  for v in d.get('volumes',[]):
   features.append({'kind':'volume','source_tag':d['tag'],'source_sha256':d['sha256'],**v,'controllers':joins[v['key']]})
  for p in d.get('activity_points',[]):
   features.append({'kind':'activity_point','source_tag':d['tag'],'source_sha256':d['sha256'],**p})
 placements_seen=set();omitted_many=[]
 for c in g['controllers']:
  if c['variant'] not in (4,6):continue
  if 'dynamics[' in c['name'] or 'dynamic[' in c['name'] or c['name'].startswith(('chest_', 'iron_')):
   omitted_many.append({'controller':f"{c['key']}:{c['variant']}:{c['index']}",'name':c['name'],'count':len(c.get('placements',[])),'reason':'generic dynamic instances and collectible clusters omitted from landmark atlas'});continue
  if len(c.get('placements',[]))>20:
   omitted_many.append({'controller':f"{c['key']}:{c['variant']}:{c['index']}",'name':c['name'],'count':len(c['placements'])});continue
  for p in c.get('placements',[]):
   key=(c['key'],c['variant'],c['index'],tuple(p['position']))
   if key in placements_seen:continue
   placements_seen.add(key)
   features.append({'kind':'object_origin','name':c['name'],'key':f"{c['key']}:{c['variant']}:{c['index']}",'source_tag':c['config_tag'],'source_sha256':g['definitions'].get(c['config_tag'],{}).get('sha256'),'map_bubble':c.get('map_bubble',-1),'phase':c['phase_hash'],'scopes':c['scopes'],'position':p['position'],'rotation':p['rotation'],'template':p['template']})
 for i,f in enumerate(features):f['id']=f'{name[0].upper()}{i:03d}'
 groups=defaultdict(list)
 for f in features:groups[f.get('map_bubble',-1)].append(f)
 index=[]
 for bubble,items in sorted(groups.items()):
  stem=f'map-{bubble}';(out/(stem+'.json')).write_text(json.dumps(items,indent=2)+'\n')
  points=[]
  for f in items:
   if f['kind']=='volume':points+=f['vertices'] or [f['minimum'],f['maximum']]
   elif f.get('position'):points.append(f['position'])
  if not points:continue
  xmin=min(p[0] for p in points);xmax=max(p[0] for p in points);ymin=min(p[1] for p in points);ymax=max(p[1] for p in points)
  scale=min(1220/max(xmax-xmin,1),820/max(ymax-ymin,1));cx=(xmin+xmax)/2;cy=(ymin+ymax)/2
  def xy(p):return (700+(p[0]-cx)*scale,510-(p[1]-cy)*scale)
  im=Image.new('RGB',(1400,1020),'#101820');draw=ImageDraw.Draw(im)
  draw.text((25,18),f'{name} map {bubble} — authored volumes and origins; NOT walls or walkable floor',fill='white',font=font)
  draw.text((25,42),f'X right, Y up; source Z is height. X [{xmin:.1f},{xmax:.1f}], Y [{ymin:.1f},{ymax:.1f}]',fill='white',font=font)
  for f in items:
   if f['kind']=='volume':
    poly=[xy(p) for p in f['vertices']]
    if len(poly)>2:draw.line(poly+[poly[0]],fill='#4c9e98',width=2)
    pos=xy([(f['minimum'][0]+f['maximum'][0])/2,(f['minimum'][1]+f['maximum'][1])/2]);color='#8ce3dc'
   elif f.get('position'):
    pos=xy(f['position']);color='#ffb86b' if f['kind']=='object_origin' else '#e7da71';draw.ellipse((pos[0]-3,pos[1]-3,pos[0]+3,pos[1]+3),fill=color)
   else:continue
   draw.text(pos,f['id'],fill=color,font=small)
  draw.text((25,985),'IDs join map-N.json; overlapping phases remain separate. No route or inferred door edges are drawn.',fill='white',font=small)
  im.save(out/(stem+'.png'))
  index.append({'map_bubble':bubble,'json':stem+'.json','image':stem+'.png','features':[{'id':f['id'],'name':f['name'],'kind':f['kind']} for f in items]})
 start={'known_region':'Cosmodrome highway outside the wall, before entering the Breach. Intro cinematic precedes playable movement.','map_bubble':14,'exact_player_xyz':None,'anchor_note':'The placed intro skeleton is a nearby authored landmark, not a verified player spawn.'} if name=='guardian' else {'known_region':'The Barrens, Mars. Mission launch may begin with orbit/loading.','map_bubble':18,'exact_player_xyz':None,'anchor_note':'Known retail starting region; no exact initial player coordinates supplied. Authored map identity independently retained in source contract.'}
 atlas={'mission':name,'scenario':g['scenario'],'source_graph_sha256':hashlib.sha256(source.read_bytes()).hexdigest(),'known_start':start,'coordinate_contract':'Source XYZ, Z-up. Volume footprints and elevations are not walkable mesh. Object origins are not player feet. A location match must cite visible evidence, not just the feature name. Map -1 has unresolved map scope; do not treat it as one room. Different phases can overlap. No sequence metadata, current mission code, capture triggers or route replay is provided.','omitted_dense_object_placements':omitted_many,'maps':index}
 (out/'index.json').write_text(json.dumps(atlas,indent=2)+'\n')
 (ROOT/(name+'-atlas-receipt.json')).write_text(json.dumps({'features':len(features),'maps':len(index),'source_graph_sha256':atlas['source_graph_sha256'],'known_start':start,'file_sha256':{p.name:hashlib.sha256(p.read_bytes()).hexdigest() for p in out.iterdir() if p.is_file()}},indent=2)+'\n')
 print(name,len(features),'features',len(index),'maps',flush=True)
