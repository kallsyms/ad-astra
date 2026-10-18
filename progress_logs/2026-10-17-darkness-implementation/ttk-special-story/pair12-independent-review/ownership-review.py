from pathlib import Path
import sys,json,hashlib,struct
sys.path.insert(0,'tools')
from analyze_story_sensors import sensor_records
from verify_bubble_roundtrip import Bits,authority
from offline_schema_record import NativeSchemaReader
from decode_bap_schema_bits import ElfImageClient
root=Path('.d1/darkness-implementation-20261017/ttk-pair12-review')
raw=(root/'reset-prefix.jsonl').read_bytes()
elf=Path('.d1/ps3-capture/EBOOT.1.24.elf')
native=NativeSchemaReader(ElfImageClient(elf,0x10000))
rows=[json.loads(x) for x in raw.splitlines()]
hardware={};lastmaps={};out={'trace_sha256':hashlib.sha256(raw).hexdigest(),'trace_bytes':len(raw),'elf_sha256':hashlib.sha256(elf.read_bytes()).hexdigest(),'connections':{},'errors':[]}
def field(rows,offset):return next((r['value'] for r in rows if r['offset']==offset and r['present']),None)
def pad(b,size):
 rem=size*8-b.pos
 if not 0<=rem<=7 or b.u(rem):raise ValueError('native schema tail')
def signed(x):
 x^=0x80000000
 return x-0x100000000 if x&0x80000000 else x
for r in rows:
 c=r.get('conn_index')
 if r.get('kind')!='bap_frame' or c not in (4,5) or r['id'] not in (8,9):continue
 p=bytes.fromhex(r['payload_hex']);k=int.from_bytes(p[9:13],'big');point={'frame':r['frame_order'],'time':r['frame_ts']}
 C=out['connections'].setdefault(str(c),{'slot':c-4,'ownership_edges':[],'f34':[],'post_failure_membership':[],'client_reset_reports_after_failure':[]})
 try:
  if r['id']==8 and k==3:
   b=Bits(p[21:]);native.read(b,0x80800e98);pad(b,len(p[21:]));hardware[c]=int.from_bytes(p[33:41],'big');C['join_frame']=r['frame_order'];C['hardware_sha256']=hashlib.sha256(p[33:41]).hexdigest()
  if r['id']==9 and k==5:
   state=sensor_records(p[17:],True)
   if state['enabled'] is not None:
    previous=lastmaps.get(c,{})
    value=dict(previous,enabled=state['enabled'][8])
    for o in state['owners']:
     if o['slot']==8:
      value.update({key:o[key] for key in ['owner','generation','ready'] if o[key] is not None})
    if value!=previous:C['ownership_edges'].append(dict(point,epoch=state['epoch'],**{x:y for x,y in value.items() if x!='owner'},owner_is_host=value.get('owner') is not None and 4 in hardware and value['owner']==hardware[4],owner_is_guest=value.get('owner') is not None and 5 in hardware and value['owner']==hardware[5],owner_is_recipient=value.get('owner') is not None and c in hardware and value['owner']==hardware[c]))
    lastmaps[c]=value
   for record in state['records']:
    if record['variant']!=34:continue
    b=Bits(bytes.fromhex(record['payload_hex']));reset=b.u(1)
    if not b.u(1):continue
    d={'restricted':bool(b.u(1)),'unknown01':bool(b.u(1)),'unknown02':b.u(2)-1,'running':bool(b.u(1))}
    for name in ['min_ticks','max_ticks','elapsed_ticks','remaining_ticks','sample_tick']:d[name]=signed(b.u(32))
    if r['frame_ts']>=1792258025:C['f34'].append(dict(point,epoch=state['epoch'],reset=reset,state=d))
  if r['id']==9 and k==11 and r['frame_ts']>=1792258030:
   b=Bits(p[17:]);assert b.u(1);m=native.read(b,0x808009ed);pad(b,len(p[17:]));C['post_failure_membership'].append(dict(point,revision=field(m,'0'),groups_generation=field(m,'4'),connected_mask=field(m,'5028'),reserved_mask=field(m,'502c'),recipient_mask=field(m,'5030')))
  if r['id']==8 and k in (0x15,0x19,0x20) and r['frame_ts']>=1792258030:
   item=dict(point,kind=f'C{k:02x}')
   if k==0x15:item['authority_prefix']=authority(p[21:],allow_unparsed_tail=True)
   C['client_reset_reports_after_failure'].append(item)
 except Exception as e:out['errors'].append(dict(point,connection=c,kind=k,error=str(e)))
out['invariants']={'different_authenticated_hardware':hardware[4]!=hardware[5],'map8_final_owner_host_on_both_views':all(lastmaps[c]['owner']==hardware[4] for c in [4,5]),'host_enabled_guest_disabled':lastmaps[4]['enabled'] and not lastmaps[5]['enabled']}
(root/'ownership-review.json').write_text(json.dumps(out,indent=2)+'\n')
print(json.dumps({'invariants':out['invariants'],'errors':out['errors'],'connections':{c:{'ownership_edges':v['ownership_edges'],'countdowns':[e for e in v['f34'] if e['state']['running']],'post_failure_membership':v['post_failure_membership'],'client_reset_reports_after_failure':v['client_reset_reports_after_failure']} for c,v in out['connections'].items()}},indent=2))
