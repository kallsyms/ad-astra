"""Independent complete private F2 and zero-demand parent review."""
from pathlib import Path
import hashlib,json,sys
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-array')
SOURCE=Path('/tmp/d1-story-av-20261022/last-array/source')
sys.path.insert(0,str(SOURCE/'tools'))
from offline_actor_record import decode_actor_record,schema_fields
from verify_bubble_roundtrip import Bits
from package_encounter_graph import inspect_tag
import package_sensor_catalog as package
rows=json.loads((ROOT/'original-july26-rows.json').read_text())
graph=json.loads((ROOT/'encounter-graph.json').read_text())
tags={}
for kind in ['restoration','dark-within','warmind','last-array']:tags.update(package.load_tags(ROOT.parent/kind/'source-tags'))
actors={c['index']:c for c in graph['controllers']if c['key']=='85639457'and c['variant']==2}
parents={};history=[];last={}
for row in rows:
 if row.get('direction')!='output':continue
 for record in row.get('records',[]):
  key=record.get('sensor',{})
  if key.get('key')!=0x85639457 or record.get('bits',0)<=2:continue
  if key.get('variant')==1:
   reader=Bits(bytes.fromhex(record['raw_hex']));reset=bool(reader.u(1));present=bool(reader.u(1))
   state={}if reset else parents.get(key['index'],{}).copy()
   if present:
    fields=schema_fields(reader,0x8080071e)
    for idx,name in [(0,'ai_objective_raw'),(3,'desired_raw'),(5,'generation'),(12,'selector_raw'),(13,'attachment_raw')]:
     if fields[idx]['present']:state[name]=fields[idx]['value']
   parents[key['index']]=state
  if key.get('variant')!=2:continue
  decoded=decode_actor_record(dict(payload_hex=record['raw_hex'],bits=record['bits']))
  authority=decoded.get('authority',{})
  if not authority:continue
  ident=key['index'];signature=json.dumps(authority,sort_keys=True)
  if last.get(ident)==signature:continue
  last[ident]=signature
  c=actors[ident]
  tag=int(c['config_tag'],16);kind,raw,path=tags[tag]
  parent=package.word(raw,c['descriptor_offset']+72)&0xffff
  history.append(dict(frame=row['frame'],actor=ident,parent=parent,authority=authority,parent_authority=parents.get(parent),raw_hex=record['raw_hex'],bits=record['bits']))
configs=[]
for index,c in actors.items():
 tag=int(c['config_tag'],16);kind,raw,path=tags[tag]
 parsed,edges=inspect_tag(tag,tags[tag]);root=c['descriptor_offset']
 configs.append(dict(controller=c,definition=parsed,parent_index=package.word(raw,root+72)&0xffff,raw_hex=raw.hex(),sha256=hashlib.sha256(raw).hexdigest(),source_member_hash_candidates=[dict(offset=i,value=f'{package.word(raw,i):08x}')for i in range(0,len(raw)-3,4)if package.word(raw,i)in [0x74bdfeeb,0x5011c57b]],edges=edges))
report=dict(capture_sha256='b765d8e7d40af5b03039808da617b5117d952712ee64072533152b86b7727b4b',history=history,configs=configs,
 limits=['Complete private F2 set including all9actors; sourcepositive enabled does not prove visible/deployed passengers.','Authority route/commands and F1routing retained independently; no fixed actor converted into dynamic quota or required kill gate.'])
(ROOT/'fixed-actor-review.json').write_text(json.dumps(report,indent=2)+'\n')
for h in history:
 if h['authority']['enabled']:print(h['frame'],h['actor'],h['parent'],h['authority'],h['parent_authority'])
