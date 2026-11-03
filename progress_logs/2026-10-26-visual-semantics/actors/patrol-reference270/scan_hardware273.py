"""Finite native-descriptor scan of patrol references in one known hardware trace."""
from pathlib import Path
import hashlib
import json
import sys

HERE=Path(__file__).resolve().parent
REPO=HERE.parents[3]
sys.path.insert(0,str(REPO/'tools'))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def patrol_args(value):
    if isinstance(value,dict):
        if value.get('handle')=='80802ba1':
            yield value
        for child in value.values():yield from patrol_args(child)
    elif isinstance(value,list):
        for child in value:yield from patrol_args(child)


def terminal_keys(value):
    if isinstance(value,dict):
        if value.get('name','').startswith('patrol_terminal') and 'key' in value and 'index' in value:
            yield value['key'],value['index']
        for child in value.values():yield from terminal_keys(child)
    elif isinstance(value,list):
        for child in value:yield from terminal_keys(child)


def main():
    source=REPO/'captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl'
    keys=set(terminal_keys(json.loads((REPO/'v2/internal/bap/content/patrol_missions.json').read_text())))
    assert len(keys)==57
    native=NativeSchemaReader(ElfImageClient(REPO/'.d1/ps3-capture/EBOOT.1.24.ca.elf',0x10000))
    connection=-1
    rows=[];errors=[];s05=0
    for line in source.open():
        frame=json.loads(line)
        if frame.get('kind')=='bap_connection':connection+=1
        if frame.get('kind')!='bap_frame' or frame.get('id')!=9:continue
        raw=bytes.fromhex(frame['payload_hex'])
        if len(raw)<17 or int.from_bytes(raw[9:13],'big')!=5:continue
        s05+=1
        try:
            assert len(raw)==17+int.from_bytes(raw[13:17],'big')
            body=sensor_records(raw[17:],True)
        except Exception as error:
            errors.append(dict(frame=frame['frame_order'],stage='framing',error=str(error)))
            continue
        for record in body['records']:
            if record['variant']!=4 or (record['key'],record['index']) not in keys:continue
            try:
                bits=Bits(bytes.fromhex(record['payload_hex']))
                reset=bits.u(1)
                fields=native.read(bits,0x808007D9) if bits.u(1) else None
                sensed=None
                if bits.u(1):
                    sensed=dict(unknown_flag=bool(bits.u(1)),reset=bool(bits.u(1)),state_present=bool(bits.u(1)))
                    sensed['fields']=native.read(bits,0x80800387) if sensed['state_present'] else None
                    sensed['sequence']=bits.u(32)
                assert bits.pos==record['bits']
                padding=len(bytes.fromhex(record['payload_hex']))*8-bits.pos
                assert 0<=padding<8 and bits.u(padding)==0
                for argument in patrol_args(fields):
                    f={x['offset']:x['value'] for x in argument['fields']}
                    ref={x['offset']:x['value'] for x in f['4']}
                    canonical_null=(ref['0'],ref['4'],ref['6'])==(0x811C9DC5,0,0x7FFF)
                    rows.append(dict(frame=frame['frame_order'],time=frame.get('frame_ts'),connection=frame.get('conn_index',connection),key=record['key'],index=record['index'],epoch=body['epoch'],sequence=body['sequence'],bits=record['bits'],reset=reset,Available=f['0'],reference_raw=ref,canonical_null=canonical_null,packet_sha256=hashlib.sha256(raw).hexdigest(),record_payload_hex=record['payload_hex'],full_native_argument=argument['fields']))
            except Exception as error:
                errors.append(dict(frame=frame['frame_order'],key=record['key'],index=record['index'],stage='selected_terminal_native',error=repr(error),record=record,consumed_bits=bits.pos,authority=fields,sensed=sensed))
    output=dict(source=str(source.relative_to(REPO)),source_sha256=hashlib.sha256(source.read_bytes()).hexdigest(),terminal_keys=len(keys),whole_S05_framed=s05,terminal_patrol_arguments=len(rows),nonnull=[r for r in rows if not r['canonical_null']],null_count=sum(r['canonical_null'] for r in rows),errors=errors,records=rows,limits='One existing hardware trace only; exact full terminal records consumed with native descriptors. No gameplay, mutation, guessed nonnull family or unused-field inference.')
    (HERE/'hardware273.json').write_text(json.dumps(output,indent=2)+'\n')
    print(json.dumps({k:output[k] for k in ['terminal_keys','whole_S05_framed','terminal_patrol_arguments','null_count']}))
    print(json.dumps(dict(nonnull=len(output['nonnull']),errors=len(errors))))

if __name__=='__main__':main()
