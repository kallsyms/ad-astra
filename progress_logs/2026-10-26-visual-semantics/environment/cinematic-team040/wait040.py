"""Wait only for an actual whole initial Team040 F6 publication and owned C03."""
import argparse
import json
from pathlib import Path
import re
import sys
import time
sys.path.insert(0,'/run/tools')
from analyze_story_sensors import frames,sensor_records
from verify_bubble_roundtrip import Bits

def resolve_primary(trace_path, log_path):
    # Fresh selection has no prior leases. The ordinary allocator assigns its
    # first successful activity-service C07 the primary role; later services
    # may be auxiliary. Bind that token to the original owned native C03.
    rows = []
    for line in trace_path.read_text().splitlines():
        try:
            rows.append(json.loads(line))
        except json.JSONDecodeError:
            continue  # A final append can be in progress; no guessed row.
    connections = [row for row in rows if row.get('kind') == 'bap_connection']
    frames = [row for row in rows if row.get('kind') == 'bap_frame']
    services = []
    for row in frames:
        if row.get('direction') != 'server_to_client' or row.get('id') != 7:
            continue
        connection = connections[row['conn_index']]
        body = bytes.fromhex(row['payload_hex'])
        if connection['server'] == '172.30.234.10:30001' and len(body) == 139 and body[:2] == b'\x00\xc8':
            services.append((row, connection, body[3:11]))
    if not services:
        raise RuntimeError('No successful original activity-service C07')
    service, connection, token = services[0]
    joins = []
    for row in frames:
        if row.get('direction') != 'client_to_server' or row.get('id') != 8 or row.get('conn_index') != service['conn_index']:
            continue
        body = bytes.fromhex(row['payload_hex'])
        if len(body) >= 73 and int.from_bytes(body[9:13], 'big') == 3:
            if body[:8] == body[25:33] == token and int.from_bytes(body[49:57], 'big') == 0x400000000ABAD13F and int.from_bytes(body[57:65], 'big') == 0x2000000011F35EC8:
                joins.append(row)
    if not joins:
        raise RuntimeError('First activity service lacks its exact owned native C03')
    remote = connection['client']
    sessions = re.findall(r'session_id=(\S+) role=activity remote=' + re.escape(remote) + r'(?:\s|$)', log_path.read_text())
    sessions = list(dict.fromkeys(sessions))
    if len(sessions) != 1:
        raise RuntimeError('Original primary transport has no unique owned server-session binding')
    return {'session_id': sessions[0], 'connection': service['conn_index'], 'remote': remote,
            'service_frame': service['frame_order'], 'join_frame': joins[0]['frame_order'],
            'account': '400000000abad13f', 'character': '2000000011f35ec8',
            'basis': 'Fresh normal first activity-service lease plus exact native C03 token/owner; actual queued-writer guard rechecks live primary role.'}



def ready(trace,log,expected_team=1):
    binding=resolve_primary(trace,log)
    found=[]
    for connection,row in frames(trace):
        if connection!=binding['connection'] or row.get('id')!=9:continue
        payload=bytes.fromhex(row.get('payload_hex',''))
        if len(payload)<17 or int.from_bytes(payload[9:13],'big')!=5:continue
        if len(payload)!=17+int.from_bytes(payload[13:17],'big'):raise RuntimeError('selected envelope length differs')
        stream=sensor_records(payload[17:],include_payload=True)
        for record in stream['records']:
            if (record['key'],record['variant'],record['index'])!=('5c6751f4',6,0):continue
            data=bytes.fromhex(record['payload_hex']);reader=Bits(data)
            reset,present=reader.u(1),reader.u(1)
            if not present:raise RuntimeError('actual cinematic authority absent')
            activation=reader.u(32)^0x80000000
            phase=reader.u(32);flag0=reader.u(1);flag1=reader.u(1)
            source=[reader.u(32),reader.u(7)-1,reader.u(16)^0x8000]
            team=reader.u(6)-3
            participants=[reader.u(64) for _ in range(reader.u(5))]
            secondary=[reader.u(64) for _ in range(reader.u(3))]
            tail=reader.u(32)
            if reader.pos!=record['bits']:raise RuntimeError('whole cinematic bit extent differs')
            padding=len(data)*8-reader.pos
            if not 0<=padding<=7 or reader.u(padding):raise RuntimeError('cinematic padding differs')
            found.append(dict(frame=row['frame_order'],time=row['frame_ts'],activation=activation,phase=phase,
                              flag0=flag0,flag1=flag1,Source=source,Team=team,participants=participants,
                              secondary=secondary,tail=tail,record_bits=record['bits'],reset=reset))
    if not found:raise RuntimeError('no actual primary F6 publication')
    last=found[-1]
    if (last['phase'],last['flag0'],last['flag1'],last['Team'])!=(2,1,0,expected_team) or last['Source']!=[0x811C9DC5,-1,65535] or last['participants']!=[0x2000000011F35EC8] or last['secondary'] or last['tail']:
        raise RuntimeError('latest F6 is not exact prepared Phase2/owned participant/expected Team')
    return dict(status='actual initial source publication ready',binding=binding,F6=last,
                scope='Whole actual S05 and owned native C03; final queued publisher and native reader remain mandatory.')


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--trace',required=True,type=Path)
    parser.add_argument('--log',required=True,type=Path)
    parser.add_argument('--output',required=True,type=Path)
    parser.add_argument('--expected-team',type=int,default=1)
    parser.add_argument('--timeout',type=float,default=60)
    args=parser.parse_args()
    if args.output.exists():raise RuntimeError('fresh output required')
    end=time.monotonic()+args.timeout
    errors=[]
    while time.monotonic()<end:
        try:result=ready(args.trace,args.log,args.expected_team)
        except (OSError,ValueError,RuntimeError,KeyError) as error:
            errors.append(dict(time=time.time(),error=str(error)))
            time.sleep(.2)
            continue
        result['prior_readiness_errors']=errors
        args.output.write_text(json.dumps(result,indent=2)+'\n')
        print(json.dumps(dict(status='ready',frame=result['F6']['frame'],record_bits=result['F6']['record_bits'])))
        return
    args.output.write_text(json.dumps(dict(status='not ready',errors=errors),indent=2)+'\n')
    raise SystemExit(2)


if __name__=='__main__':
    main()
