from pathlib import Path
import sys,json,hashlib
sys.path.insert(0,'tools')
import package_sensor_catalog as p
from package_encounter_graph import sensor_reference
from package_trigger_volumes import parse_volumes
base=Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/shadow-thief')
x=json.loads((base/'full-catalog.json').read_text())
tags=p.load_tags(Path('/home/nickgregory/d1-population-rollout-shared-20261017/verified-source'))
wanted={('c33d6bb8',29,53),('9f24395b',29,180),('9f24395b',29,181),('9f24395b',29,182)}
controllers=[]
for obj in x['objects']:
 names={(s['key'],s['variant'],s['index']):s['name'] for s in obj['slots']}
 for place in obj['placements']:
  for b in place['bindings']:
   ident=(b['key'],b['variant'],b['index'])
   if ident not in wanted:continue
   blob=tags[int(b['config_tag'],16)][1]
   r=dict(b,name=names[ident],map_bubble=place['map_bubble'],source_sha256=hashlib.sha256(blob).hexdigest(),source_resources=[sensor_reference(blob,k) for k in p.array(blob,b['descriptor_offset']+0x44,0x808004b1,8)])
   controllers.append(r)
vols=[]
for tag,(cls,blob,name) in tags.items():
 if cls!=0x80800861:continue
 try: vs=parse_volumes(blob)
 except ValueError:continue
 for v in vs:
  if any(v['key'] in c['source_resources'] for c in controllers):
   vols.append(dict(v,config_tag=f'{tag:08x}',source_sha256=hashlib.sha256(blob).hexdigest()))
(base/'route-triggers.json').write_text(json.dumps({'controllers':controllers,'volumes':vols,'limits':'Authored reference and geometry; no measured video camera/player registration or retail callback recovered.'},indent=2)+'\n')
print(json.dumps({'controllers':[(c['name'],c['source_resources']) for c in controllers],'volumes':len(vols)}))
