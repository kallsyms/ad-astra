"""ELF-driven complete generated Lair scene consumption, no record-end seeks."""
import contextlib,hashlib,io,json,sys
from pathlib import Path
sys.path.insert(0,str(Path('tools').resolve()))
from decode_bap_schema_bits import ElfImageClient,BitReader,decode_schema
run=Path(__file__).parent
elf=Path('.d1/ps3-capture/EBOOT.1.24.elf')
catalog=Path('v2/internal/bap/content/devils-lair_sensor_catalog.json')
c=ElfImageClient(elf,0x10000);meta={}
for sc in json.loads(catalog.read_text())['scenario']['scenes']:
 for x in sc['sensors']:meta[(x['key'],x['variant'],x['index'])]=x

def consume(path):
 body=path.read_bytes();b=BitReader(body);epoch=b.read_uint(8)
 if b.read_bit():raise ValueError('Ownership header not supported by this bounded fixture reader')
 sequence=b.read_uint(32);stream_start=bool(b.read_bit());records=[];failure=None
 try:
  while b.read_bit():
   key=(f'{b.read_uint(32):08x}',b.read_uint(7)-1,b.read_uint(16)-32768);bits=b.read_uint(32);start=b.nbit;m=meta[key]
   reset=None;auth_present=False;sense_present=False
   log=io.StringIO()
   def decode(handle,label):
    with contextlib.redirect_stdout(log):decode_schema(c,b,int(handle,16),depth=0,max_depth=12,path=label,seen=set(),decode_arrays=True,array_show_empty=True,array_entry_limit=100)
   if m['auth_schema'] is not None:
    reset=bool(b.read_bit());auth_present=bool(b.read_bit())
    if auth_present:decode(m['auth_schema'],'auth')
   if m['sense_schema'] is not None:
    sense_present=bool(b.read_bit())
    if sense_present:
     b.read_bit();b.read_bit() # native feedback flag and separate sensed reset
     if b.read_bit():decode(m['sense_schema'],'sense')
     b.read_uint(32) # sensed sequence
   rec={'key':key,'declared':bits,'consumed':b.nbit-start,'reset':reset,'authority':auth_present,'sense':sense_present};records.append(rec)
   if b.nbit-start!=bits:
    failure={'reason':'extent mismatch','record':rec,'decoder':log.getvalue()};break
  if failure is None:
   tail=len(body)*8-b.nbit
   if tail>7 or b.read_uint(tail):raise ValueError('nonpadding trailing bits')
 except Exception as e:failure={'reason':str(e),'bit':b.nbit}
 return {'file':path.name,'sha256':hashlib.sha256(body).hexdigest(),'epoch':epoch,'sequence':sequence,'stream_start':stream_start,'records':records,'record_count':len(records),'failure':failure,'terminator_and_padding_valid':failure is None}
result={'source_manifest_sha256':'e3c217a0a30ce20355f2f5fa5341570b3f3b1759746ca40c4e48a3d7cb94938c','elf_sha256':hashlib.sha256(elf.read_bytes()).hexdigest(),'catalog_sha256':hashlib.sha256(catalog.read_bytes()).hexdigest(),'method':'Parse each actual generated body continuously using static native auth/sense schema descriptors and native envelope rules. Never seek declared record ends. No captured body initializes output.','limits':['Ownership header branch is absent in these fixtures and explicitly unsupported here.','This proves wire consumption, not runtime resource residency, ownership or gameplay policy.'],'scenes':[]}
for p in sorted(run.glob('lair-static-*.bin')):
 r=consume(p);result['scenes'].append(r);print(p.name,r['record_count'],'PASS' if r['failure'] is None else r['failure']['reason'],flush=True)
(run/'all-scene-consumption.json').write_text(json.dumps(result,indent=2)+'\n')
assert len(result['scenes'])==6 and all(r['failure'] is None for r in result['scenes'])
