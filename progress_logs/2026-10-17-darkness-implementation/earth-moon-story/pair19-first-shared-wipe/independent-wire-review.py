from pathlib import Path
import hashlib,json,struct,sys
sys.path.insert(0,'tools')
from analyze_story_sensors import sensor_records
from verify_bubble_roundtrip import Bits
from offline_schema_record import NativeSchemaReader
from decode_bap_schema_bits import ElfImageClient
ROOT=Path('.d1/darkness-implementation-20261017/pair-native-c19/case1-independent')
OUT=Path('.d1/darkness-implementation-20261017/pair19-independent')
ELF=Path('.d1/ps3-capture/EBOOT.1.24.elf')
raw=(ROOT/'prefix.jsonl').read_bytes()
assert hashlib.sha256(raw).hexdigest()=='2c5f9f5517f0141e48c6874062321768e586bc053de37dc19b0dcb449699a64d'
rows=[json.loads(x) for x in raw.splitlines()]
native=NativeSchemaReader(ElfImageClient(ELF,0x10000))
def f(a,k,default=None):return next((x['value'] for x in a or [] if x['offset']==k and x['present']),default)
def signed(x):return x-0x80000000
def pad(b,n):
 left=n*8-b.pos
 if not 0<=left<=7 or b.u(left):raise ValueError('nonzero/oversized schema tail')
def decode(body,handle,outer=False):
 b=Bits(body)
 if outer and not b.u(1):raise ValueError('missing root presence')
 v=native.read(b,handle);pad(b,len(body));return v
characters={};hardware={};slot={};current={};maps={};events=[];errors=[];last={};counts={};masks={};bindings=[];cutoff=1792273300.0
for r in rows:
 if r.get('kind')!='bap_frame' or r.get('id')!=8:continue
 p=bytes.fromhex(r['payload_hex'])
 if int.from_bytes(p[9:13],'big')!=3:continue
 j=decode(p[21:],0x80800e98);c=r['conn_index'];characters[c]=f(f(j,'10'),'18');hardware[c]=int.from_bytes(p[33:41],'big')
def edge(identity,point,value,key):
 if last.get(identity)!=value:events.append(point|{key:value});last[identity]=value
for r in rows:
 c=r.get('conn_index')
 if r.get('kind')!='bap_frame' or c not in (6,7) or r.get('id')not in (8,9):continue
 p=bytes.fromhex(r['payload_hex']);client=r['id']==8;k=int.from_bytes(p[9:13],'big');body=p[21:]if client else p[17:]
 point={'frame':r['frame_order'],'time':r['frame_ts'],'connection':c,'direction':'C'if client else'S','kind':f'{k:02x}'}
 if client:point['unknown_header']=int.from_bytes(p[17:21],'big')
 try:
  if client and k==21:
   d=decode(body,0x80800c56,True);w=f(d,'b8');v={}
   if w:
    for name,off in [('current','0'),('requested','a0')]:
     ref=f(w,off)
     if ref:
      a={'ordinal':f(ref,'0')-1,'hash':f'{f(ref,"4"):08x}','index':signed(f(ref,'8')),'kind':f(ref,'c')-1,'mode':f(ref,'d')-1};v[name]=a
      if name=='current':current[c]=a
    for name,off,bias in [('flags','140',0),('state','142',1)]:
     z=f(w,off)
     if z is not None:v[name]=z-bias
   extra=f(d,'200');goal=f(d,'208')
   if extra:v['extra']={'phase':f(extra,'0')-1,'epoch':f(extra,'1'),'counter':signed(f(extra,'4'))}
   if goal:
    ref=f(goal,'4');v['goal']={'phase':f(goal,'0')-1,'index':f(ref,'4')-1,'hash':f'{f(ref,"8"):08x}'}
   if r['frame_ts']>=cutoff and v:edge((c,'world'),point,v,'world')
  elif not client and k==11:
   d=decode(body,0x808009ed,True);groups=f(d,'8')
   for idx,g in enumerate(groups or []):
    if f(f(f(g,'250'),'0'),'18')==characters[c]:slot[c]=idx
   data=f(d,'2e48');load=f(data,'21c0');goal=f(data,'21c8');v={}
   if load:v['load']={'epoch':f(load,'0'),'phase':f(load,'1')-1,'counter':signed(f(load,'4'))}
   if goal:
    ref=f(goal,'4');v['goal']={'phase':f(goal,'0')-1,'index':f(ref,'4')-1,'hash':f'{f(ref,"8"):08x}'}
   if r['frame_ts']>=cutoff and v:edge((c,'load'),point,v,'membership')
  elif not client and k==5:
   s=sensor_records(body,True);state=maps.setdefault(c,{})
   if s['enabled'] is not None:
    for i,en in enumerate(s['enabled']):state.setdefault(i,{})['enabled']=en
    for a in s['owners']:state[a['slot']].update({k:v for k,v in a.items()if k in ('owner','generation','ready')and v is not None})
    a=state.get(8,{})
    if r['frame_ts']>=cutoff:edge((c,'owner'),point,{'enabled':a.get('enabled'),'generation':a.get('generation'),'owner_is_host':a.get('owner')==hardware[6],'owner_is_recipient':a.get('owner')==hardware[c],'epoch':s['epoch']},'map8')
   for rec in s['records']:
    family=rec['variant']
    if (rec['key'],family,rec['index'])==('4786c0e0',12,c-1):
     a=Bits(bytes.fromhex(rec['payload_hex']));a.u(1)
     if a.u(1):
      player_authority=native.read(a,0x808022a5);matches=f(f(player_authority,'3c'),'0')==characters[c]
      if not matches:raise ValueError('own F12 authority does not bind admitted character')
      bindings.append(point|{'sensor_index':c-1,'epoch':s['epoch'],'matches_admitted_C03_character':True})
    if family not in (16,34) or r['frame_ts']<cutoff:continue
    b=Bits(bytes.fromhex(rec['payload_hex']));reset=b.u(1)
    if not b.u(1):continue
    if family==16:
     v={'phase':b.u(4)-1,'unknown01':b.u(3)-1,'unknown02':bool(b.u(1)),'phase_index':signed(b.u(32)),'phase_hash':f'{b.u(32):08x}','map_bubble':signed(b.u(32))}
    else:
     v={'restricted':bool(b.u(1)),'boolean1':bool(b.u(1)),'enum':b.u(2)-1,'timer_running':bool(b.u(1))}
     for name in ['minimum','maximum','elapsed','remaining','sample_tick']:v[name]=signed(b.u(32))
     v['rate']=struct.unpack('>f',b.u(32).to_bytes(4,'big'))[0]
    compare={k:v for k,v in v.items()if k not in('elapsed','sample_tick')}
    edge((c,rec['key'],family,rec['index']),point|{'sensor':f'{rec["key"]}:{family}:{rec["index"]}','epoch':s['epoch'],'sequence':s['sequence'],'reset':reset},compare,'lifetime'if family==16 else'restriction')
  elif client and k==6:
   b=Bits(body);prefix=b.u(10)
   if not b.u(1):continue
   key,fan,idx=b.u(32),b.u(7)-1,b.u(16)-32768
   if (key,fan,idx)!=(0x4786c0e0,12,c-1)or not b.u(1):continue
   d=native.read(b,0x80802c30);core=f(d,'0');sequence=b.u(32)
   while b.u(1):
    trailing_key,trailing_family,trailing_index=b.u(32),b.u(7)-1,b.u(16)-32768
    if trailing_family!=28 or not b.u(1):raise ValueError('unsupported trailing sensed record')
    native.read(b,0x808005c3);b.u(32)
    counts['trailing_F28_consumed']=counts.get('trailing_F28_consumed',0)+1
   pad(b,len(body));counts[f'own_F12_{c}']=counts.get(f'own_F12_{c}',0)+1
   v={'epoch':(prefix>>1)&255,'sequence':sequence,'ordinal':signed(f(core,'0')),'ready':bool(f(core,'8')),'started':bool(f(core,'9')),'raw0A':bool(f(core,'a'))}
   if r['frame_ts']>=cutoff:edge((c,'F12'),point|{'sequence':sequence},{k:v for k,v in v.items()if k!='sequence'},'own_F12')
  elif k in ((0x19,0x1a,0x20)if client else(0x17,0x18)):
   b=Bits(body);v={}
   if k in(0x19,0x20):v['source_slot']=b.u(8)
   if k in(0x1a,0x18):v['raw_kind']=b.u(3)
   if not client:v['entity_epoch']=b.u(8)
   mask=bytes(b.u(8)for _ in range(1536));masks[r['frame_order']]=mask
   if k in(0x19,0x17):v['raw_kind']=b.u(3)
   pad(b,len(body));v['mask_bits']=sum(x.bit_count()for x in mask);v['mask_sha256']=hashlib.sha256(mask).hexdigest()
   if k in(0x19,0x20):
    a=maps.get(c,{}).get(v['source_slot'],{});v.update({'enabled_before':a.get('enabled'),'owner_is_host':a.get('owner')==hardware[6],'owner_is_recipient':a.get('owner')==hardware[c],'generation':a.get('generation'),'current':current.get(c)})
   if r['frame_ts']>=cutoff:events.append(point|{'entities':v})
 except Exception as e:errors.append(point|{'error':str(e)})
joins=[]
for e in events:
 if e['direction']!='C'or e['kind']!='1a':continue
 v=e['entities'];same=lambda x:x['entities']['mask_sha256']==v['mask_sha256']and x['entities']['raw_kind']==v['raw_kind']and x['connection']==e['connection']
 claims=[x['frame']for x in events if x['direction']=='S'and x['kind']=='17'and x['frame']<e['frame']and same(x)]
 acks=[x['frame']for x in events if x['direction']=='S'and x['kind']=='18'and x['frame']>e['frame']and same(x)]
 joins.append({'purge_frame':e['frame'],'connection':e['connection'],'prior_S17':claims,'later_S18':acks,'mask_bits':v['mask_bits']})
release_acks=[]
for c in (6,7):
 releases=[e for e in events if e['connection']==c and e['direction']=='C' and e['kind']in('19','20') and e['entities']['source_slot']==8]
 union=bytes([0]*1536)
 for e in releases:union=bytes(a|b for a,b in zip(union,masks[e['frame']]))
 responses=[e for e in events if e['connection']==c and e['direction']=='S'and e['kind']=='18' and e['frame']>max(x['frame']for x in releases)]
 release_acks.append({'connection':c,'release_frames':[x['frame']for x in releases],'union_bits':sum(x.bit_count()for x in union),'matching_S18_frames':[e['frame']for e in responses if masks[e['frame']]==union]})
source_tools=['v2/internal/bap/player_sensor_state.go','v2/internal/bap/content/dark-within_sensor_catalog.json','tools/analyze_story_sensors.py','tools/verify_bubble_roundtrip.py','tools/offline_schema_record.py','tools/decode_bap_schema_bits.py','v2/internal/bap/entity_authority.go']
out={'source_prefix_sha256':hashlib.sha256(raw).hexdigest(),'source_bytes':len(raw),'input':'Driver-owned first-case immutable prefix; no duplicate raw capture written by reviewer.','start_time':cutoff,'primary_connections':{'host':6,'guest':7},'logical_slots':slot,'F12_indices':{'6':5,'7':6},'own_F12_authority_bindings':bindings,'counts':counts,'events':events,'purge_joins':joins,'release_acks':release_acks,'errors':errors,'source_tools':{p:hashlib.sha256(Path(p).read_bytes()).hexdigest()for p in source_tools},'elf_sha256':hashlib.sha256(ELF.read_bytes()).hexdigest(),'decoder_sha256':hashlib.sha256(Path(__file__).read_bytes()).hexdigest()}
(OUT/'joined.json').write_text(json.dumps(out,indent=2)+'\n')
print(json.dumps({'source_sha256':out['source_prefix_sha256'],'slots':slot,'events':len(events),'errors':errors,'counts':counts,'release':[e for e in events if e['kind']in('19','20')],'purge_joins':joins,'final_extra0':[e for e in events if e.get('world',{}).get('extra',{}).get('phase')==0],'fresh_players':[e for e in events if e.get('own_F12',{}).get('epoch')==1]},indent=2))
