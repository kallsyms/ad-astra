import json,sys,hashlib
from pathlib import Path
sys.path.insert(0,'tools')
from analyze_story_sensors import frames,sensor_records
from verify_bubble_roundtrip import Bits,authority
p=Path(__file__).parent;out={'requests':[],'records':[],'unparsed_sensor_frames':[],'method':'Strict known S05 envelope/record framing; decode complete target sequence authority and require exact bit consumption. C15 authority prefix only.','native_scope':'Current80 catalog has no map28 sequence resource; delivered preload is not proof of instantiated/running or audible music.'}
for conn,row in frames(p/'trace.jsonl'):
 data=bytes.fromhex(row['payload_hex']);stamp={'connection':conn,'frame':row['frame_order'],'time':row['frame_ts']}
 if len(data)<17:continue
 kind=int.from_bytes(data[9:13],'big')
 if row['id']==8 and kind==21:
  try:a=authority(data[21:],allow_unparsed_tail=True)
  except (ValueError,IndexError):continue
  if 'requested' in a and a['requested']['index'] in (80,224,32):out['requests'].append(stamp|{k:{x:y for x,y in a[k].items() if x!='peer'} for k in ('current','requested') if k in a})
 if row['id']!=9 or kind!=5:continue
 try:s=sensor_records(data[17:],include_payload=True)
 except ValueError as e:out['unparsed_sensor_frames'].append(stamp|{'reason':str(e)});continue
 for rec in s['records']:
  if (rec['key'],rec['variant'],rec['index']) not in [('726e51de',5,19),('e7880c24',5,16)]:continue
  b=Bits(bytes.fromhex(rec['payload_hex']));reset=b.u(1);present=b.u(1);tick=b.u(32)-0x80000000;marker=b.u(8);args=[b.u(32) for _ in range(b.u(2))];source={'registry':f'{b.u(32):08x}','family':b.u(7)-1,'index':b.u(16)-32768}
  assert present and b.pos==rec['bits']
  out['records'].append(stamp|{'epoch':s['epoch'],'sequence':s['sequence'],'stream_start':s['stream_start'],'record':rec,'reset':bool(reset),'StartTick':tick,'Marker':marker,'Arguments':args,'Source':source})
out['trace_sha256']=hashlib.sha256((p/'trace.jsonl').read_bytes()).hexdigest();(p/'music-wire.json').write_text(json.dumps(out,indent=2)+'\n');print(json.dumps(out,indent=2))
