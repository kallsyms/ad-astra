from pathlib import Path
import sys,json,hashlib
sys.path.insert(0,'tools')
from analyze_story_sensors import sensor_records
from verify_bubble_roundtrip import authority
root=Path('.d1/darkness-implementation-20261017/ttk-pair12-review')
raw=(root/'reset-prefix.jsonl').read_bytes();hw={};maps={4:{},5:{}};ever={4:set(),5:set()};current={};reports=[];errors=[]
for line in raw.splitlines():
 r=json.loads(line);c=r.get('conn_index')
 if r.get('kind')!='bap_frame' or c not in maps or r['id'] not in (8,9):continue
 p=bytes.fromhex(r['payload_hex']);k=int.from_bytes(p[9:13],'big')
 try:
  if r['id']==8 and k==3:hw[c]=int.from_bytes(p[33:41],'big')
  if r['id']==9 and k==5:
   state=sensor_records(p[17:])
   if state['enabled'] is not None:
    for slot,e in enumerate(state['enabled']):
     maps[c].setdefault(slot,{})['enabled']=e
     if e:ever[c].add(slot)
    for owner in state['owners']:
     maps[c][owner['slot']].update({x:owner[x] for x in ['owner','generation','ready'] if owner[x] is not None})
  if r['id']==8 and k==21:
   a=authority(p[21:],allow_unparsed_tail=True)
   if 'current' in a:current[c]={key:a['current'][key] for key in ['index','ordinal','hash']}
  if r['id']==8 and k in (0x19,0x20):
   body=p[21:];slot=body[0];mask=body[1:1537];state=maps[c].get(slot,{})
   reports.append({'frame':r['frame_order'],'time':r['frame_ts'],'connection':c,'kind':f'C{k:02x}','source_slot':slot,'mask_bits':sum(x.bit_count() for x in mask),'mask_sha256':hashlib.sha256(mask).hexdigest(),'current':current.get(c),'ownership_known':slot in maps[c],'enabled_before':state.get('enabled'),'ever_enabled_before':slot in ever[c],'owner_matches_recipient':state.get('owner')==hw.get(c),'owner_matches_host':state.get('owner')==hw.get(4),'generation':state.get('generation')})
 except Exception as e:errors.append({'frame':r['frame_order'],'error':str(e)})
out={'trace_sha256':hashlib.sha256(raw).hexdigest(),'reports':reports,'errors':errors,'limit':'Ordinary transition reports only; pair12 contains no post-arm guest reset sequence.'}
(root/'guest-release-review.json').write_text(json.dumps(out,indent=2)+'\n')
print(json.dumps(out,indent=2))
