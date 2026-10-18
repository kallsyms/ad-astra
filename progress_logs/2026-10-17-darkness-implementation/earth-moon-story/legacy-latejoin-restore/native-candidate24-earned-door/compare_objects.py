from pathlib import Path
import hashlib,json,struct,sys
sys.path.insert(0,'tools')
from analyze_story_sensors import sensor_records
from verify_bubble_roundtrip import Bits
from offline_schema_record import NativeSchemaReader
from decode_bap_schema_bits import ElfImageClient
ELF=Path('.d1/ps3-capture/EBOOT.1.24.elf')
native=NativeSchemaReader(ElfImageClient(ELF,0x10000))
def field(rows,key):
    return next((r['value']for r in rows or []if r['offset']==key and r['present']),None)
def channels(arguments):
    result=[]
    for arg in arguments or []:
        dynamic=field(arg,'40')
        if dynamic['handle']not in('8080279a','80802a74'):continue
        rows=dynamic['fields']
        for revision,immediate,target in [('0','4','8'),('c','10','14'),('18','1c','20')]:
            result.append({'revision':field(rows,revision)-0x80000000,'immediate_revision':field(rows,immediate)-0x80000000,'target':struct.unpack('>f',field(rows,target).to_bytes(4,'big'))[0]})
    return result
def inspect(label,path,size,expected,conns):
    raw=path.read_bytes()[:size]
    assert hashlib.sha256(raw).hexdigest()==expected
    out={'prefix_sha256':expected,'prefix_bytes':size,'connections':conns,'S05_framing_complete':0,'objects':[],'errors':[]}
    for row in map(json.loads,raw.splitlines()):
        if row.get('kind')!='bap_frame'or row.get('id')!=9 or row.get('conn_index')not in conns:continue
        payload=bytes.fromhex(row['payload_hex'])
        if int.from_bytes(payload[9:13],'big')!=5:continue
        try:
            batch=sensor_records(payload[17:],True)
            out['S05_framing_complete']+=1
            for rec in batch['records']:
                if (rec['key'],rec['variant'])!=('41d61614',4)or rec['index']not in(0,46):continue
                bits=Bits(bytes.fromhex(rec['payload_hex']))
                reset=bool(bits.u(1))
                if not bits.u(1):continue
                authority=native.read(bits,0x808007d9)
                out['objects'].append({'frame':row['frame_order'],'time':row['frame_ts'],'connection':row['conn_index'],'epoch':batch['epoch'],'sequence':batch['sequence'],'reset':reset,'sensor_index':rec['index'],'generation':field(authority,'0')-0x80000000,'enabled':bool(field(authority,'4')),'channels':channels(field(field(authority,'10'),'10')),'record_sha256':rec['sha256']})
        except Exception as error:
            out['errors'].append({'frame':row['frame_order'],'error':str(error)})
    return out
out={
'accepted21':inspect('accepted21',Path('.d1/darkness-implementation-20261017/pair-native-c21/decrypted_bap-complete.jsonl'),8327498,'b3fa088d393e2efc8389e09a1a84e35a475395a45816cb3e3a3ab1ef33b850b2',[4,5]),
'blocked24':inspect('blocked24',Path('.d1/darkness-implementation-20261017/pair-native-c24/decrypted_bap-complete.jsonl'),6845515,'eac6ea825137d8ce43a93805250bff98b5e3ea5e31f1fb9ec9b2feaf389e0487',[7,8])}
out['decoder_sha256']=hashlib.sha256(Path(__file__).read_bytes()).hexdigest()
out['elf_sha256']=hashlib.sha256(ELF.read_bytes()).hexdigest()
out['source_tools']={p:hashlib.sha256(Path(p).read_bytes()).hexdigest()for p in ['tools/analyze_story_sensors.py','tools/verify_bubble_roundtrip.py','tools/offline_schema_record.py','tools/decode_bap_schema_bits.py']}
Path('.d1/darkness-implementation-20261017/pair24-independent/object-wire-compare.json').write_text(json.dumps(out,indent=2)+'\n')
print(json.dumps({label:{'batches':data['S05_framing_complete'],'object_records':len(data['objects']),'errors':data['errors'],'door_records':[{k:v for k,v in row.items()if k not in('record_sha256','channels')}|{'channel2':row['channels'][2]}for row in data['objects']if row['sensor_index']==0]}for label,data in out.items()if isinstance(data,dict)and'objects'in data},indent=2))
