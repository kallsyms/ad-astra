"""Recheck five original whole S05s and32 native brackets for exact Enabled reuse."""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[3]
sys.path.insert(0, str(REPO / 'tools'))
from analyze_story_sensors import sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--elf', type=Path, default=REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf')
    args = parser.parse_args()
    assert digest(args.elf) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    elf = args.elf.read_bytes()
    phoff = struct.unpack_from('>Q', elf, 32)[0]
    entsize, count = struct.unpack_from('>HH', elf, 54)
    headers = [struct.unpack_from('>IIQQQQQQ', elf, phoff + i * entsize) for i in range(count)]
    start, end = 0x256E30, 0x25730C
    matched = [(i, h) for i, h in enumerate(headers)
               if h[0] == 1 and h[1] & 1 and h[3] <= start < end <= h[3] + h[5]]
    assert len(matched) == 1
    index, header = matched[0]
    offset = header[2] + start - header[3]
    native_sha = hashlib.sha256(elf[offset:offset + end - start]).hexdigest()
    assert native_sha == 'c66f170a9617b2584cfb0bfd67084098964ff3720158f942d2ba47054511eb59'
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    path = HERE / 'retained/bundles/b7-single-shank-enabled001/joined-publications.json'
    joined = json.loads(path.read_text())
    phases, all_actors, records = [], {28,29,30,31,33,34,35,36}, []
    for leg, item in enumerate(joined):
        originals = item['original_records']
        original = originals[0]['original_frame']
        packet = bytes.fromhex(original['payload_hex'])
        assert original['conn_index'] == 1 and original['direction'] == 'server_to_client'
        assert original['id'] == 9 and packet[0] == 1
        assert int.from_bytes(packet[9:13], 'big') == 5
        assert len(packet) == 17 + int.from_bytes(packet[13:17], 'big')
        parsed = sensor_records(packet[17:], include_payload=True)
        assert packet[17:].hex() == originals[0]['selected_response_body_hex']
        assert parsed['epoch'] == item['receipt']['result']['epoch']
        assert parsed['sequence'] == item['receipt']['result']['sensor_sequence_after']
        assert item['receipt']['status'] == 'written'
        companions = [row for row in parsed['records'] if row['key'] != '4c63792c']
        assert [(row['key'], row['variant'], row['index'], row['bits']) for row in companions] == [('4786c0e0',15,0,41)]
        if leg == 0:
            assert len(parsed['records']) == 11
        else:
            assert len(parsed['records']) == 2
        selected = [row for row in parsed['records'] if row['variant'] == 2]
        assert {row['index'] for row in selected} == (all_actors if leg == 0 else {28})
        decoded = []
        for record in selected:
            assert record['key'] == '4c63792c'
            retained = next(row['record'] for row in originals if row['record']['variant'] == 2 and row['record']['index'] == record['index'])
            assert all(record[k] == retained[k] for k in ('key','variant','index','bits','payload_hex'))
            bits = Bits(bytes.fromhex(record['payload_hex']))
            assert bits.u(1) == 0 and bits.u(1) == 1
            fields = {row['offset']: row for row in native.read(bits, 0x80800868)}
            assert bits.u(1) == 0 and bits.pos == record['bits']
            padding = len(bytes.fromhex(record['payload_hex'])) * 8 - bits.pos
            assert 0 <= padding < 8 and bits.u(padding) == 0
            assert fields['4']['present'] and fields['4']['value'] == 1
            assert fields['5']['present'] and fields['5']['value'] == 1
            assert all(not fields[k]['present'] for k in ('8','2c','b0','8c0'))
            enabled = [False,True,False,True,False][leg]
            assert fields['6']['present'] and bool(fields['6']['value']) == enabled
            assert fields['0']['present'] == (leg == 0)
            if leg == 0:
                assert fields['0']['value'] == 1 and record['bits'] == 45
            else:
                assert fields['0']['value'] is None and record['bits'] == 14
            decoded.append(dict(index=record['index'],bits=record['bits'],fields=fields))
        records += decoded
        phases.append(dict(case_id=item['case_id'],frame=original['frame_order'],epoch=parsed['epoch'],sequence=parsed['sequence'],body_consumed=True,packet_sha256=hashlib.sha256(packet).hexdigest(),records=decoded,companions_framed_not_semantically_decoded=companions))
    assert [row['frame'] for row in phases] == [1314,1341,1445,1470,1496]
    assert json.loads((HERE/'retained/bundles/b7-single-shank-enabled001/incidental-parent-peer-publications.json').read_text()) == []
    brackets = []
    for phase, bound_count in [('A-disabled',0),('B-one-enabled',1),('C-warm-disabled',1),('D-warm-restored',1)]:
        p = HERE / 'retained/probe/b7-single-shank-enabled001' / phase / 'samples.json'
        samples = json.loads(p.read_text())
        assert len(samples) == 4
        for sample in samples:
            for side in ('before','after'):
                bracket = sample[side]
                for context in ('context_before','context_after'):
                    assert [bracket[context][k] for k in ('pid','guardian','current')] == [175430,133922816,152]
                bound = {k:v for k,v in bracket['bindings'].items() if v['bound']}
                assert len(bound) == bound_count
                assert set(bracket['bindings']) == {str(i) for i in all_actors}
                if bound:
                    assert set(bound) == {'28'}
                    target = bound['28']
                    assert target['bound_actor_handle'] == '17f58007' and target['entity_owner'] == '20fb804e'
                    assert target['sensor']['auth_schema'] == '80800868'
                    assert target['sensor']['sense_schema'] == '808005d9'
                brackets.append(dict(phase=phase,sample=sample['index'],side=side,bound_count=len(bound),actor=bound.get('28',{}).get('bound_actor_handle'),owner=bound.get('28',{}).get('entity_owner')))
    output = dict(status='PASS',whole_original_S05s=len(phases),native_F2_records=len(records),native_brackets=len(brackets),native_span=dict(start=f'{start:08x}',end=f'{end:08x}',PT_LOAD=index,file_offset=offset,sha256=native_sha),publications=phases,brackets=brackets,limits='The original sparse updates omit Generation, Route, Commands and Passengers; enum bytes4/5 are present and unchanged. Visible firing is the existing root113/114 original-image finding, not newly inferred from boundness. No new experiment or generic field grade.')
    (HERE/'native257.json').write_text(json.dumps(output,indent=2)+'\n')
    print(json.dumps(dict(status='PASS',whole_original_S05s=5,native_F2_records=len(records),native_brackets=len(brackets),output_sha256=digest(HERE/'native257.json'))))

if __name__ == '__main__':
    main()
