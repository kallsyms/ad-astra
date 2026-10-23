"""Bounded selected fixed-member source identities, without enabling carriers."""
from pathlib import Path
import hashlib,json,os,subprocess,sys
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-array')
SOURCE=Path('/tmp/d1-story-av-20261022/last-array/source')
sys.path.insert(0,str(SOURCE/'tools'))
import package_sensor_catalog as package
from package_component_graph import layout,ai_definition
from package_placement import squad_candidates
from package_encounter_graph import inspect_tag
from verify_package_tag_blocks import verify
PACKAGES=Path('/home/nickgregory/d1-nexus-population-20261016/packages')
EXTRACTOR=ROOT/'audio/extractor';TAGS=ROOT/'source-tags'
tags={}
for kind in ['restoration','dark-within','warmind','last-array']:tags.update(package.load_tags(ROOT.parent/kind/'source-tags'))
receipts=[]
def extract(words):
 words=sorted(set(words)-set(tags))
 if not words:return
 check=verify(PACKAGES,[f'{x:08x}'for x in words]);assert not check['issues']
 with (ROOT/f'fixed-extract-{len(receipts)}.log').open('w')as log:
  subprocess.run([str(EXTRACTOR/'tag_meta'),str(PACKAGES),'-v','d1_ttk','-p','ps3','--extract-dir',str(TAGS),*['0x'+f'{x:08x}'for x in words]],cwd=EXTRACTOR,env=dict(os.environ,LD_LIBRARY_PATH=str(EXTRACTOR)),stdout=log,stderr=log,check=True)
 tags.update(package.load_tags(TAGS));assert not set(words)-set(tags)
 receipts.append(check)
graph=json.loads((ROOT/'encounter-graph.json').read_text());fixed=json.loads((ROOT/'fixed-actor-review.json').read_text())
candidates=json.loads((SOURCE/'v2/internal/bap/content/last-array_mission_candidates.json').read_text())
parents={c['index']:c for s in candidates['scenes']if s['map_bubble']==9 for c in s['squads']}
selected=[r for r in fixed['configs']if r['controller']['index']in[14,33,35,37]]
templates={int(t,16)for c in selected for m in parents[c['parent_index']]['members']for tier in m['alternatives']for t in tier}
extract(templates)
components={tag:[(i,row,package.word(tags[tag][1],row))for i,row in enumerate(package.array(tags[tag][1],16,0x80800715,12))]for tag in templates}
extract([c for rows in components.values()for _,_,c in rows])
interfaces=[]
for rows in components.values():
 for i,row,tag in rows:
  view=layout(tags[tag][1])['definition']
  if view and view['schema']=='80801308':interfaces.append(package.word(tags[tag][1],view['offset']+0x190))
extract(interfaces)
identities=[];used=set()
for actor in selected:
 c=actor['controller'];parent=parents[actor['parent_index']];root=c['descriptor_offset'];raw=bytes.fromhex(actor['raw_hex']);member=package.word(raw,root+0x34)
 squadtag=int(parent['definition_tag'],16);squadraw=tags[squadtag][1]
 members=squad_candidates(squadraw);matching=[m for m in members if int(m['name_hash'],16)==member];assert len(matching)==1
 tiers=[]
 for tier,cands in enumerate(matching[0]['tiers']):
  assert len(cands)==1
  candidate=cands[0]['placement'];entity=int(candidate['template'],16)
  ai=[]
  for ordinal,row,tag in components[entity]:
   blob=tags[tag][1];view=layout(blob)['definition']
   if not view or view['schema']!='80801308':continue
   interface=package.word(blob,view['offset']+0x190)
   init=[a for a in candidate['arguments']if a['component_index']==ordinal and a['schema']=='80801333'];assert len(init)==1
   word=package.word(squadraw,init[0]['offset']+0x10)
   combatant=package.word(tags[interface][1],4)if word==0x811c9dc5 else word
   ai.append(dict(tier=tier,entity=f'{entity:08x}',entity_component_row=row,component=f'{tag:08x}',definition_offset=view['offset'],interface=f'{interface:08x}',interface_field_offset=view['offset']+0x190,initializer_offset=init[0]['offset'],combatant=f'{combatant:08x}',placement=candidate))
   used.update([entity,tag,interface])
  assert len(ai)==1;tiers+=ai
 used.update([int(c['config_tag'],16),squadtag])
 identities.append(dict(index=c['index'],actor=c['name'],config=c['config_tag'],root=root,parent_index=actor['parent_index'],parent_name=parent['name'],squad_definition=parent['definition_tag'],member_name_hash=f'{member:08x}',tiers=tiers))
# Retain exact route/task source relationships for carriers, but never infer a
# whole admission/passenger/departure state machine from Enabled alone.
tasks=[c for c in graph['controllers']if c['key']=='85639457'and c['variant']==56 and 165<=c['index']<=172]
extract([int(c['config_tag'],16)for c in tasks])
transport=[]
for c in tasks:
 tag=int(c['config_tag'],16);value,edges=inspect_tag(tag,tags[tag]);used.add(tag)
 transport.append(dict(controller=c,definition=value,edges=edges))
fixture=dict(capture_sha256=fixed['capture_sha256'],ground_actors=identities,
 resources=[dict(tag=f'{t:08x}',sha256=hashlib.sha256(tags[t][1]).hexdigest(),bytes=len(tags[t][1]),raw_hex=tags[t][1].hex())for t in sorted(used)],
 carrier_tasks=transport,positive_actors=sorted({r['actor']for r in fixed['history']if r['authority']['enabled']}),
 limits=['Ground placements, fixed parent/member, all tier combatants and first native routing independently joined.','Carrier capture has named F56 tasks165..172, ordered command cursor/route operation and changing passenger cohorts; bare Enabled is insufficient. No invented route deadline/native cargo admission.'])
(ROOT/'fixed-source-contract.json').write_text(json.dumps(fixture,indent=2)+'\n')
(ROOT/'fixed-source-integrity.json').write_text(json.dumps(receipts,indent=2)+'\n')
print(json.dumps(dict(actors=[dict(index=r['index'],parent=r['parent_index'],combatant=r['tiers'][0]['combatant'])for r in identities],carrier_tasks=[(r['controller']['index'],r['controller']['name'])for r in transport],resources=len(used))))
