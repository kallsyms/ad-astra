"""Decode actual F4 authority/lifetime records without grading neighboring fields."""
from pathlib import Path
import hashlib
import json
import struct
import sys

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO/'tools'))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def scalar(fields, offset):
    row = next(row for row in fields if row['offset']==offset)
    assert row['present']
    return row['value']


def decode_record(native, record):
    payload=bytes.fromhex(record['payload_hex'])
    bits=Bits(payload)
    reset=bool(bits.u(1));assert bits.u(1)==1
    fields=native.read(bits,0x808007D9)
    assert bits.u(1)==0 and bits.pos==record['bits']
    padding=len(payload)*8-bits.pos
    assert 0<=padding<8 and bits.u(padding)==0
    return dict(reset=reset,generation=scalar(fields,'0')-0x80000000,
                enabled=bool(scalar(fields,'4')),source=scalar(fields,'8'),fields=fields)


def main():
    elf=REPO/'.d1/ps3-capture/EBOOT.1.24.ca.elf'
    assert sha(elf)=='c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    native=NativeSchemaReader(ElfImageClient(elf,0x10000))
    paired=json.loads((HERE/'retained/pair21-original-S05.json').read_text())
    authorities=[]
    for frame in paired['frames']:
        raw=bytes.fromhex(frame['payload_hex'])
        assert frame['id']==9 and frame['direction']=='server_to_client'
        assert int.from_bytes(raw[9:13],'big')==5 and len(raw)==17+int.from_bytes(raw[13:17],'big')
        body=sensor_records(raw[17:],True)
        selected=[r for r in body['records'] if (r['key'],r['variant'],r['index'])==('41d61614',4,46)]
        assert len(selected)==1
        decoded=decode_record(native,selected[0])
        assert decoded['enabled'] and decoded['generation']==(1 if frame['frame_order']<8000 else 2)
        authorities.append(dict(frame=frame['frame_order'],connection=frame['conn_index'],time=frame['frame_ts'],epoch=body['epoch'],sequence=body['sequence'],record_bits=selected[0]['bits'],packet_sha256=hashlib.sha256(raw).hexdigest(),**decoded))
    historical=REPO/'progress_logs/2026-10-17-darkness-implementation/earth-moon-story/pair21-first-reset-object-review/object-authority.json'
    expected=json.loads(historical.read_text())['records']
    for row in authorities:
        old=next(old for old in expected if old['frame']==row['frame'])
        assert [old[k] for k in ('generation','enabled','bits')]==[row[k] for k in ('generation','enabled','record_bits')]
    cage=[]
    for item in json.loads((HERE/'retained/cage-joined.json').read_text()):
        record=item['original']['record']
        if record['index']!=11:continue
        raw=bytes.fromhex(item['original']['raw_packet_hex'])
        assert len(raw)==17+int.from_bytes(raw[13:17],'big') and int.from_bytes(raw[9:13],'big')==5
        body=sensor_records(raw[17:],True)
        original=next(r for r in body['records'] if (r['key'],r['variant'],r['index'])==('4c63792c',4,11))
        assert all(original[k]==record[k] for k in ('bits','payload_hex'))
        decoded=decode_record(native,original)
        committed=item['receipt']['result']['committed']
        assert decoded['generation']==committed['generation'] and decoded['enabled']==committed['enabled']
        cage.append(dict(case_id=item['receipt']['case_id'],frame=item['original']['frame']['frame_order'],epoch=body['epoch'],sequence=body['sequence'],**decoded))
    assert [(r['generation'],r['enabled']) for r in cage]==[(1,False),(2,True),(2,False),(3,True)]
    cage_all=[]
    for item in json.loads((HERE/'retained/cage-original-S05.json').read_text()):
        if item['record']['index']!=11:continue
        raw=bytes.fromhex(item['raw_packet_hex'])
        assert len(raw)==17+int.from_bytes(raw[13:17],'big') and int.from_bytes(raw[9:13],'big')==5
        body=sensor_records(raw[17:],True)
        record=next(r for r in body['records'] if (r['key'],r['variant'],r['index'])==('4c63792c',4,11))
        assert all(record[k]==item['record'][k] for k in ('bits','payload_hex'))
        cage_all.append(dict(frame=item['frame']['frame_order'],**decode_record(native,record)))
    assert [r['frame'] for r in cage_all]==[813,991,1204,1214,1462,1470]
    changed=[[a['offset'] for a,b in zip(before['fields'],after['fields']) if a!=b]
             for before,after in zip(cage_all,cage_all[1:])]
    assert changed==[['0','4'],['4'],['0','4'],['4'],['0','4']]
    cage_native=[]
    expected=[('f4-cage11-enabled001','A-baseline-native11.json',1,True),('f4-cage11-enabled001','B-disabled-native11.json',1,False),('f4-cage11-enabled001','A-restored-native11.json',2,True),('f4-cage11-fresh001','A-gen2-true-native11.json',2,True),('f4-cage11-fresh001','B-gen3-false-native11.json',2,False),('f4-cage11-fresh001','A-gen4-true-native11.json',3,True)]
    for folder,name,generation,enabled in expected:
        row=json.loads((HERE/'retained'/folder/name).read_text())
        assert row['pid']==99329 and row['guardian']==1056669706
        assert (row['entry']['key'],row['entry']['variant'],row['entry']['index'])==('4c63792c',4,11)
        assert row['controller_header']==[0x80CB92DA,0x334,0x808007DD]
        assert row['authority_generation']==generation==row['sensed_words'][0]
        assert row['enabled']==enabled
        assert row['target']['entity_handle']==row['bound_entity_handle']
        cage_native.append(dict(file=f'{folder}/{name}',time=row['timestamp'],generation=generation,enabled=enabled,entity=row['bound_entity_handle'],resource=row['entry']['resource_handle']))
    assert cage_native[0]['entity']==cage_native[1]['entity']
    assert cage_native[2]['entity']==cage_native[3]['entity']==cage_native[4]['entity']
    assert len({cage_native[i]['entity'] for i in (0,2,5)})==3
    role=json.loads((REPO/'progress_logs/2026-10-26-visual-semantics/actors/interaction-target-retained002/object-sensed-generation-role004.json').read_text())
    catalog=json.loads((REPO/'v2/internal/bap/content/dark-within_sensor_catalog.json').read_text())
    schema_sets={}
    for scene in catalog['scenario']['scenes']:
        for sensor in scene['sensors']:
            if sensor['sense_schema']:schema_sets.setdefault(sensor['variant'],set()).add(sensor['sense_schema'])
    assert all(len(v)==1 for v in schema_sets.values())
    schemas={k:int(next(iter(v)),16) for k,v in schema_sets.items()}
    feedback=[]
    for frame in role['actual_native_prefix_decode']['complete_bodies']:
        bits=Bits(bytes.fromhex(frame['C06_body_hex']));prefix=bits.u(10);selected=[];count=0
        while bits.u(1):
            key,family,index=bits.u(32),bits.u(7)-1,bits.u(16)-32768
            present=bool(bits.u(1));fields=native.read(bits,schemas[family]) if present else None
            sequence=bits.u(32);count+=1
            if (key,family,index)==(0x41D61614,4,46):
                assert present
                selected.append(dict(generation=scalar(fields,'0')-0x80000000,sequence=sequence))
        padding=len(bytes.fromhex(frame['C06_body_hex']))*8-bits.pos
        assert 0<=padding<8 and bits.u(padding)==0 and len(selected)==1
        feedback.append(dict(frame=frame['frame'],connection=frame['connection'],time=frame['time'],prefix=prefix,complete_records=count,**selected[0]))
    assert [r['generation'] for r in feedback]==[1,2,2]
    result=dict(status='PASS',pair21_original_whole_S05=authorities,cage_original_whole_S05=cage,cage_all_original_whole_S05=cage_all,cage_consecutive_changed_offsets=changed,cage_native=cage_native,pair21_complete_C06=feedback,source_scope='Pristine native descriptors, complete framing/body/tail consumption. Explicit requested cage generations3/4 normalized to actual2/3 and are not direct requested-generation controls.',limits=['Retained same-generation false preserves the cage entity. Re-enable advances actual generation and replaces binding; this is a joint enabled/generation lifecycle transition.','Pair21 checkpoint retry changes other scene/lifetime inputs; generation1→2 and new entities are bounded observational evidence, not isolated causal proof.','Source70 is canonical null in these records; no nonnull Source meaning or effect follows.','Original no-motion/no-visual-acceptance cage status and prior failures stay unchanged.'])
    (HERE/'native266.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(status='PASS',whole_S05=len(authorities)+len(cage_all),whole_C06=len(feedback),native_C06_records=sum(r['complete_records'] for r in feedback),cage_native=len(cage_native),output_sha256=sha(HERE/'native266.json'))))

if __name__=='__main__':main()
