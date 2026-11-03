"""Finite offline join of original Team040 wire, native guards and clip PTS."""
import hashlib
import json
from pathlib import Path
import math
import struct
import sys

sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/source/tools')
from analyze_story_sensors import frames, sensor_records
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
from verify_bubble_roundtrip import Bits

ROOT = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/cinematic-team040/evidence')
ELF = Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
assert hashlib.sha256(ELF.read_bytes()).hexdigest() == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
native = NativeSchemaReader(ElfImageClient(ELF, 0x10000))
binding = json.loads((ROOT/'setup/initial-ready040.json').read_text())['binding']
trace = ROOT/'server/traces-run-001/decrypted_bap.jsonl'
records, streams, incidents = [], [], []
for connection, row in frames(trace):
    if connection != binding['connection']:
        continue
    packet = bytes.fromhex(row['payload_hex'])
    if row.get('id') == 9 and len(packet) >= 17 and int.from_bytes(packet[9:13], 'big') == 5:
        assert len(packet) == 17 + int.from_bytes(packet[13:17], 'big')
        stream = sensor_records(packet[17:], include_payload=True)
        streams.append(dict(frame=row['frame_order'],time=row['frame_ts'],epoch=stream['epoch'],sequence=stream['sequence'],keys=[(x['key'],x['variant'],x['index'],x['bits']) for x in stream['records']]))
        for record in stream['records']:
            if (record['key'],record['variant'],record['index']) != ('5c6751f4',6,0):
                continue
            data = bytes.fromhex(record['payload_hex'])
            reader = Bits(data)
            reset,present = bool(reader.u(1)),bool(reader.u(1))
            fields = native.read(reader,0x8080254D) if present else None
            assert reader.pos == record['bits']
            padding = len(data)*8-reader.pos
            assert 0 <= padding <= 7 and reader.u(padding) == 0
            b = Bits(data); b.u(2)
            activation,phase,flag0,flag1 = b.u(32)^0x80000000,b.u(32),b.u(1),b.u(1)
            source = [b.u(32),b.u(7)-1,b.u(16)^0x8000]
            team = b.u(6)-3
            participants = [b.u(64) for _ in range(b.u(5))]
            secondary = [b.u(64) for _ in range(b.u(3))]
            tail = b.u(32)
            assert b.pos == record['bits'] and present
            records.append(dict(frame=row['frame_order'],time=row['frame_ts'],epoch=stream['epoch'],sequence=stream['sequence'],bits=record['bits'],padding_zero_bits=padding,reset=reset,activation=activation,phase=phase,Unknown08=flag0,Unknown09=flag1,Source=source,Team=team,participants=participants,secondary=secondary,tail=tail,payload_hex=record['payload_hex'],fields=fields))
    if row.get('id') != 8 or len(packet) < 21 or int.from_bytes(packet[9:13], 'big') != 0x12:
        continue
    assert len(packet) == 21 + int.from_bytes(packet[13:17], 'big')
    b = Bits(packet[21:])
    events = [b.u(12) for _ in range(b.u(5))]
    arguments = [b.u(32) for _ in range(b.u(5))] if b.u(1) else []
    payload = bytes(b.u(8) for _ in range(b.u(9)))
    padding = len(b.data)*8-b.pos
    assert 0 <= padding <= 7 and b.u(padding) == 0
    if events not in ([2120],[1393],[734]):
        continue
    assert not arguments
    b = Bits(payload)
    serial,kind,subject = b.u(32),b.u(3)-1,b.u(64)
    character,team = b.u(64),b.u(6)-3
    unknown10,unknown18 = b.u(64),b.u(64)
    flags = [b.u(1),b.u(3)-1,b.u(2)-1]
    sensor = [b.u(32),b.u(7)-1,b.u(16)^0x8000]
    unknown48 = (b.u(32)^0x80000000)
    unknown4c = struct.unpack('>f',b.u(32).to_bytes(4,'big'))[0]
    assert b.pos == 422 and math.isfinite(unknown4c)
    pad = len(payload)*8-b.pos
    assert 0 <= pad <= 7 and b.u(pad) == 0
    incidents.append(dict(frame=row['frame_order'],time=row['frame_ts'],event=events[0],serial=serial,subject_kind=kind,subject=subject,character=character,Team=team,Sensor=sensor,Unknown48_raw_signed_bias_removed=unknown48,Unknown4C=unknown4c,payload_bits=422,padding_zero_bits=pad))

receipts = {name:json.loads((ROOT/'retry041'/(name+'-receipt.json')).read_text()) for name in ('control','release','cleanup')}
selected = {}
for action,receipt in receipts.items():
    found = [r for r in records if r['sequence']==receipt['result']['sensor_sequence_after']]
    assert len(found)==1,(action,len(found),receipt['result']['sensor_sequence_after'])
    selected[action]=found[0]
A = [r for r in records if r['frame']==json.loads((ROOT/'setup/initial-ready040.json').read_text())['F6']['frame']]
assert len(A)==1
selected['A']=A[0]
assert [(selected[k]['phase'],selected[k]['Team']) for k in ('A','control','release','cleanup')]==[(2,1),(3,1),(2,0),(2,-1)]
assert all(r['Source']==[0x811C9DC5,-1,65535] and r['participants']==[0x2000000011F35EC8] and not r['secondary'] and r['Unknown08']==1 and r['Unknown09']==0 and r['tail']==0 for r in selected.values())
assert selected['A']['activation']==selected['control']['activation']
assert selected['release']['activation']==selected['cleanup']['activation']
started=[r for r in incidents if r['event']==2120 and r['subject_kind']==1 and r['subject']==r['character']==0x2000000011F35EC8 and r['Team']==0 and r['Sensor']==[0x5C6751F4,6,0]]
assert len(started)==1 and selected['release']['time']<started[0]['time']<selected['cleanup']['time']
assert not [r for r in incidents if r['event']==2120 and selected['A']['time']<=r['time']<=selected['release']['time']]
readbacks={name:json.loads((ROOT/'retry041/native'/(name+'.json')).read_text()) for name in ('mismatch','control','match','match-second','cleanup')}
assert all(r['status']=='qualified-readonly' and not r['offline_memory_fixture'] and r['full_slice']==17 and r['owned_F12']['Team']==0 for r in readbacks.values())
result=dict(status='complete original F6/incident decode and five native brackets passed; root semantic review pending',trace_sha256=hashlib.sha256(trace.read_bytes()).hexdigest(),primary=binding,S05_streams=streams,F6_records=records,selected_actions=selected,cinematic_incidents=incidents,owned_started_before_cleanup=started[0],native_stages={k:{x:v[x] for x in ('started','finished','process','F6_Team','full_slice','raw_F6_and_provider_words','predicate_busy')} for k,v in readbacks.items()},limits=['Conditional eligibility test with intermediate Phase3 and normal activation resampling; no sole-Team ABA or stopping semantics.','Match samples show local-active1/provider loading status1; cleanup sample shows active index0/status2.','First clear visible film follows Team-1 cleanup. That cleanup holds Phase2/activation and the already-active local flag; visible pixels are not assigned to the earlier black B screenshots.','No audio or exact display-latency claim.','Received Team0 is not actor sensed Team16 or a global Team enum.'])
out=ROOT/'review041';out.mkdir(exist_ok=True)
(out/'wire-native-join041.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(dict(status='pass',S05_streams=len(streams),F6_records=len(records),selected={k:{x:r[x] for x in ('frame','time','sequence','phase','Team','activation')} for k,r in selected.items()},Started=started[0])))
