"""Case-only read-only initial S01 guard before any death exposure."""
import argparse
import copy
import hashlib
import json
from pathlib import Path
import struct
import sys
sys.path.insert(0,'/tmp/d1-visual-semantics-20261026/source/tools')
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
class Reader(BitReader):
    u=BitReader.read_uint
def field(fields,offset):
    rows=[r for r in fields if r['offset']==offset]
    assert len(rows)==1
    return rows[0]
def variable_map(fields):
    wrapper=field(field(fields,'60')['value'],'4')['value']
    return field(wrapper,'0'),field(wrapper,'4')
def normalized(fields,remove_key):
    result=copy.deepcopy(fields)
    field(field(result,'60')['value'],'4c0')['value']=0
    if remove_key:
        count,entries=variable_map(result)
        count['value']=6
        entries['value']=entries['value'][:6]
    return result
parser=argparse.ArgumentParser(description=__doc__)
parser.add_argument('--root',type=Path,required=True)
parser.add_argument('--expected',type=int,choices=(3,7),required=True)
args=parser.parse_args()
root=args.root
assert root.parent==Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/environment/trial-001')
elf=Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
assert hashlib.sha256(elf.read_bytes()).hexdigest()=='c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
native=NativeSchemaReader(ElfImageClient(elf,0x10000))
contract=json.loads((root/'setup/original-contract.json').read_text())
original=bytes.fromhex(contract['normalized_hex'])
assert hashlib.sha256(original).hexdigest()==contract['normalized_world_time_zero_sha256']
original_fields=native.read(Reader(original),0x80800B8F)
trace=root/'server/traces-run-001/decrypted_bap.jsonl'
raw=trace.read_bytes();prefix=raw[:raw.rfind(b'\n')+1]
rows=[];prepared=[];ordinary=[]
for line in prefix.splitlines():
    event=json.loads(line)
    if event.get('direction')!='server_to_client' or event.get('id')!=9: continue
    payload=bytes.fromhex(event['payload_hex'])
    if len(payload)<17 or payload[0]!=1 or int.from_bytes(payload[9:13],'big')!=1: continue
    size=int.from_bytes(payload[13:17],'big');body=payload[17:]
    assert len(body)==size
    reader=Reader(body);fields=native.read(reader,0x80800B8F)
    consumed=reader.nbit;padding=len(body)*8-consumed
    assert 0<=padding<8 and all(reader.u(1)==0 for _ in range(padding))
    count,entries=variable_map(fields)
    assert count['value']==len(entries['value'])
    row={'frame':event['frame_order'],'connection':event['conn_index'],'time':event['frame_ts'],'context':event['context'],'body_hex':body.hex(),'body_sha256':hashlib.sha256(body).hexdigest(),'token_sha256':hashlib.sha256(payload[1:9]).hexdigest(),'bits':consumed,'zero_padding_bits':padding,'variables':count['value'],'native_fields':fields}
    rows.append(row)
    if count['value']==6 and normalized(fields,False)==original_fields: ordinary.append(row)
    if count['value']!=7: continue
    last=field(entries['value'][-1],'18')['value']
    if field(last,'0')['value']!=0x1F8692DE: continue
    value=field(last,'4')['value']
    assert value['selector_present'] and value['handle']=='8080000f'
    assert field(value['fields'],'0')['value']==struct.unpack('>I',struct.pack('>f',args.expected))[0]
    assert normalized(fields,True)==original_fields,'An original full-S01 sibling differs'
    prepared.append(row)
assert prepared,'No fully qualified prepared initial S01 was emitted'
assert not ordinary,'Fresh primary initial S01 emitted an unprepared ordinary body'
assert len({r['body_hex'] for r in prepared})==1
assert len({r['token_sha256'] for r in prepared})==1
with (root/'server/initial-gate-trace-prefix.jsonl').open('xb') as output: output.write(prefix)
result={'status':'qualified emitted initial S01 prerequisite; not death/UI result','expected':args.expected,'rows':rows,'prepared_frames':[r['frame'] for r in prepared],'prefix_bytes':len(prefix),'prefix_sha256':hashlib.sha256(prefix).hexdigest(),'sole_input':'count6→7 plus typed normal-key Real, every original field/entry retained including actual ordinary timestamp','native_effective_and_mirror':'separate mandatory client readback'}
with (root/'server/initial-wire-gate.json').open('x') as output: json.dump(result,output,indent=2);output.write('\n')
print(json.dumps({'status':result['status'],'prepared_frames':result['prepared_frames'],'S01_records':len(rows),'prefix_sha256':result['prefix_sha256']}))
