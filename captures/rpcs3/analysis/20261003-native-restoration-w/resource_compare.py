import sys,json,hashlib
from pathlib import Path
sys.path.insert(0,'tools')
from analyze_bap7b_capture import parse_bap7b_payload
from resolve_bap7b_descriptors import ElfImageClient
from offline_schema_record import NativeSchemaReader
class Bits:
 def __init__(self,d):self.d=d;self.pos=0
 def u(self,n):
  v=0
  for _ in range(n):v=(v<<1)|((self.d[self.pos//8]>>(7-self.pos%8))&1);self.pos+=1
  return v
client=ElfImageClient(Path('.d1/ps3-capture/EBOOT.1.24.elf'),0x10000);reader=NativeSchemaReader(client)
out=Path('.d1/runlogs/native-restoration-20261002')
for label,path in [('Q','.d1/worktrees/restoration/.d1/runlogs/restoration-20260917/q-traces/decrypted_bap.jsonl')]:
 rows=[]
 for line in open(path):
  d=json.loads(line)
  if d.get('kind')!='bap_frame' or d.get('id')!=123:continue
  for p in parse_bap7b_payload(d,bytes.fromhex(d['payload_hex'])):
   for c in p.children:
    if c.token==0xeb4b8439 and len(c.payload)>5000:
     handle,_=client.schema_handle_for_token(c.token);b=Bits(c.payload);fields=reader.read(b,handle)
     doc={'frame':d['frame_order'],'connection':d.get('conn_index'),'schema':hex(handle),'size':len(c.payload),'sha256':hashlib.sha256(c.payload).hexdigest(),'bits':b.pos,'fields':fields};rows.append(doc)
 (out/(label+'-character-resources.json')).write_text(json.dumps(rows,indent=2)+'\n')
 print(label,[(r['frame'],r['connection'],r['size'],r['bits']) for r in rows])
