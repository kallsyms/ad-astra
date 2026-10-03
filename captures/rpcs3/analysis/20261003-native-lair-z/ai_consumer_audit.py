"""Offline independent ELF schema consumption at the native Z failure boundary."""
import contextlib, hashlib, io, json, sys
from pathlib import Path
sys.path.insert(0,str(Path('tools').resolve()))
from decode_bap_schema_bits import BitReader, ElfImageClient, decode_schema
run=Path(__file__).parent
elf=Path('.d1/ps3-capture/EBOOT.1.24.elf')
client=ElfImageClient(elf,0x10000)
failed=(run/'z-frame918-scene.bin').read_bytes()

def audit(body):
 r=BitReader(body);r.read_uint(8)
 assert not r.read_bit(), 'This bounded comparison expects no ownership header'
 r.read_uint(32);assert r.read_bit()
 receipts=[];next_record=None
 while r.read_bit():
  key=r.read_uint(32);family=r.read_uint(7)-1;index=r.read_uint(16)-32768;bits=r.read_uint(32);start=r.nbit
  if (key,family)==(0x4c63792c,3):
   assert r.read_bit() and r.read_bit()
   with contextlib.redirect_stdout(io.StringIO()):
    decode_schema(client,r,0x808004fa,depth=0,max_depth=12,path='auth',seen=set(),decode_arrays=True,array_show_empty=True,array_entry_limit=24)
   assert not r.read_bit(), 'Generated initialization must omit sensed state'
   receipts.append({'index':index,'declared_bits':bits,'native_consumed_bits':r.nbit-start,'matches':r.nbit-start==bits})
   # Crucially do not seek to the declared end after native schema consumption.
  elif receipts:
   next_record={'registry':f'{key:08x}','family':family,'index':index,'bits':bits};break
  else:
   r.nbit+=bits
 return {'body_sha256':hashlib.sha256(body).hexdigest(),'ai_records':receipts,'following_record':next_record}
result={'method':'Skip unrelated prefix once; thereafter consume AI schema808004fa/808040b9 and sensed absence from one continuous stream, without seeking to declared AI record ends. Read the next record header at the native consumed offset.','elf_sha256':hashlib.sha256(elf.read_bytes()).hexdigest(),'native_z_frame918':audit(failed),'corrected_checkpoint':audit((run/'ai-corrected-scene.bin').read_bytes())}
assert result['native_z_frame918']['ai_records']==[{'index':20,'declared_bits':228,'native_consumed_bits':29,'matches':False}]
assert result['native_z_frame918']['following_record'] is None
assert len(result['corrected_checkpoint']['ai_records'])==4
assert all(x['matches'] for x in result['corrected_checkpoint']['ai_records'])
assert result['corrected_checkpoint']['following_record']=={'registry':'4c63792c','family':1,'index':24,'bits':157}
(run/'ai-consumption-audit.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(result,indent=2))
