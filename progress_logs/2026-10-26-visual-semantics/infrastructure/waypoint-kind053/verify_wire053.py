"""Reproduce complete original F32 comparisons from the closed053 trace."""
import argparse
import hashlib
import json
from pathlib import Path
import sys


def differences(a,b,path=()):
    if isinstance(a,dict) and isinstance(b,dict):
        assert a.keys()==b.keys()
        return sum((differences(a[k],b[k],path+(k,)) for k in a),[])
    if isinstance(a,list) and isinstance(b,list):
        assert len(a)==len(b)
        return sum((differences(x,y,path+(i,)) for i,(x,y) in enumerate(zip(a,b))),[])
    return [] if a==b else [{'path':list(path),'A':a,'B':b}]


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root',type=Path,required=True)
    parser.add_argument('--evidence',type=Path,required=True)
    parser.add_argument('--tools',type=Path,required=True)
    parser.add_argument('--elf',type=Path,required=True)
    parser.add_argument('--output',type=Path,required=True)
    args=parser.parse_args()
    sys.path.insert(0,str(args.tools))
    from analyze_story_sensors import frames,sensor_records
    from decode_bap_schema_bits import ElfImageClient
    from offline_schema_record import NativeSchemaReader
    from verify_bubble_roundtrip import Bits

    class WaypointReader(NativeSchemaReader):
        def __init__(self,client):
            super().__init__(client)
            self.first_waypoint=None

        def read(self,reader,handle,count=None,depth=0):
            if handle==0x8080293c and self.first_waypoint is None:
                self.first_waypoint=reader.pos
            return super().read(reader,handle,count,depth)

    def decode(record):
        raw=bytes.fromhex(record['payload_hex']);bits=Bits(raw)
        reset,authority=bits.u(1),bits.u(1)
        assert authority==1
        reader=WaypointReader(ElfImageClient(args.elf,0x10000))
        tree=reader.read(bits,0x80802a1b)
        assert bits.pos==record['bits'] and reader.first_waypoint is not None
        assert tree[8]['present'] and len(tree[8]['value'])==10
        kind=tree[8]['value'][0][0]['value'][0]['value']-1
        return {'tree':tree,'reset':reset,'kind':kind,'kind_start_bit':reader.first_waypoint}

    trace=args.evidence/'server/traces/decrypted_bap.jsonl'
    admission=json.loads((args.root/'native-admission.json').read_text())
    assert admission['checks_passed'] and admission['current']['Index']==56
    assert hashlib.sha256(args.elf.read_bytes()).hexdigest()=='c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    originals=[]
    for connection,row in frames(trace):
        if connection!=admission['activity_connection'] or row['id']!=9:
            continue
        packet=bytes.fromhex(row['payload_hex'])
        if len(packet)<17 or int.from_bytes(packet[9:13],'big')!=5:
            continue
        assert len(packet)==17+int.from_bytes(packet[13:17],'big')
        parsed=sensor_records(packet[17:],include_payload=True)
        for record in parsed['records']:
            if (record['key'],record['variant'],record['index'])!=('1200a031',32,1) or record['bits']<=2:
                continue
            item=dict(frame=row['frame_order'],time=row['frame_ts'],context=row['context'],
                      epoch=parsed['epoch'],sequence=parsed['sequence'],stream_start=parsed['stream_start'],
                      envelope_hex=packet.hex(),envelope_sha256=hashlib.sha256(packet).hexdigest(),record=record)
            item.update(decode(record));originals.append(item)
    assert originals
    archive=args.root/'probe/requests-v4'
    def receipt(label):
        value=json.loads((archive/(label+'.receipt.json')).read_text())
        assert value['status']=='written' and value['result']['session_id']==admission['expected_session_id']
        assert value['result']['current']==admission['current'] and value['result']['epoch']==admission['epoch']
        return value
    def actual(label,kind):
        value=receipt(label);start=value['started_unix_milli']/1000;end=value['finished_unix_milli']/1000
        matches=[x for x in originals if start-.05<=x['time']<=end+.05 and x['kind']==kind]
        assert len(matches)==1,(label,start,end,[(x['frame'],x['time'],x['kind']) for x in matches])
        selected=matches[0]
        assert selected['epoch']==0
        preview={'payload_hex':value['result']['committed_record_hex'],'bits':value['result']['committed_record_bits']}
        decoded=decode(preview)
        assert decoded['tree']==selected['tree']
        return selected,value
    blocks=[]
    for kind in (1,8):
        changed,write=actual('publish'+str(kind),kind)
        restored,restore=actual('restore'+str(kind),9)
        before=[x for x in originals if x['time']<write['started_unix_milli']/1000 and x['kind']==9][-1]
        delta=differences(before['tree'],changed['tree'])
        assert delta==[{'path':[8,'value',0,0,'value',0,'value'],'A':10,'B':kind+1}],delta
        assert differences(before['tree'],restored['tree'])==[]
        assert changed['kind_start_bit']==before['kind_start_bit']==restored['kind_start_bit']
        assert before['record']['bits']==changed['record']['bits']==restored['record']['bits']
        controls=[]
        for label in ('before-publish'+str(kind),'before-restore'+str(kind),'after-restore'+str(kind)):
            path=args.evidence/'client'/(label+'.json');native=json.loads(path.read_text())
            assert native['player_binding']['character']=='2000000011f35ec8'
            assert native['player_binding']['hardware_sha256']==admission['hardware_sha256']
            assert native['before']['current_ordinal']==native['after']['current_ordinal']==56
            assert native['before']['waypoint_map']==native['after']['waypoint_map']==7
            controls.append({'path':str(path),'sha256':hashlib.sha256(path.read_bytes()).hexdigest(),
                             'lifetime':native['lifetime'],'kind':native['after']['waypoint_kind'],
                             'actor':native['actor_after'],'native_waypoint':native['after']})
        assert [c['kind'] for c in controls]==[9,kind,9]
        assert controls[0]['lifetime']==controls[1]['lifetime']==controls[2]['lifetime']
        assert all(c['actor']['position']==controls[0]['actor']['position'] and c['actor']['angles']==controls[0]['actor']['angles'] for c in controls)
        blocks.append({'kind':kind,'wire':[before,changed,restored],'complete_native_delta':delta,
                       'A2_tree_identical':True,'A2_record_bytes_identical':before['record']['payload_hex']==restored['record']['payload_hex'],
                       'reset_flags':[x['reset'] for x in (before,changed,restored)],'native_controls':controls,
                       'receipt_pins':[{'label':label,'sha256':hashlib.sha256((archive/(label+'.receipt.json')).read_bytes()).hexdigest()}
                                       for label in ('publish'+str(kind),'restore'+str(kind))]})
    result={'status':'passed','trace':str(trace),'trace_bytes':trace.stat().st_size,
            'trace_sha256':hashlib.sha256(trace.read_bytes()).hexdigest(),'admission_sha256':hashlib.sha256((args.root/'native-admission.json').read_bytes()).hexdigest(),
            'elf_sha256':hashlib.sha256(args.elf.read_bytes()).hexdigest(),'all_full_F32_count':len(originals),
            'all_full_F32_frames':[{'frame':x['frame'],'kind':x['kind'],'bits':x['record']['bits'],'reset':x['reset']} for x in originals],
            'blocks':blocks,'limits':['Exact same held Restoration target/Current56 only.','Ghost/cloud/UI animation may differ between originals; no outside-ROI pixel equality claim.','Glyph/style result does not establish route/area semantic labels or other Kind values.']}
    assert not args.output.exists()
    args.output.write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps({'status':result['status'],'full_F32_count':len(originals),'blocks':[{'kind':b['kind'],'frames':[w['frame'] for w in b['wire']],'reset':b['reset_flags'],'A2_bytes':b['A2_record_bytes_identical']} for b in blocks],'proof_sha256':hashlib.sha256(args.output.read_bytes()).hexdigest()}))


if __name__=='__main__':
    main()
