#!/usr/bin/env python3
"""Prearmed host glue: native context, typed inspection, full original C03.

This does not send controller input. Run the separately prepared bounded input
qualification from the known safe floor, then use --finalize to seal its proof.
"""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time
import shlex

from call_support009 import exchange,json_lines


def field(tree,offset):
    rows=[row for row in tree if row['offset']==offset and row['present']]
    if len(rows)!=1:raise RuntimeError('complete native C03 field absent/ambiguous: '+offset)
    return rows[0]['value']


def connection_for_session(rows,session,stdout):
    indices={row['conn_index'] for row in rows if row.get('session_id')==session and row.get('kind')=='state_event'}
    if indices:
        if len(indices)!=1:raise RuntimeError('ambiguous original session/connection events')
        return indices.pop()
    remotes=set()
    for line in stdout.read_text().splitlines():
        values=dict(token.split('=',1) for token in shlex.split(line) if '=' in token)
        if values.get('msg')=='v2 bap client connected' and values.get('session_id')==session and values.get('role')=='activity':
            remotes.add(values.get('remote'))
    if len(remotes)!=1 or None in remotes:raise RuntimeError('exact normal server session/remote log required')
    remote=remotes.pop()
    connections=[row for row in rows if row.get('kind')=='bap_connection']
    # FrameTracer.RecordConnection returns nextConn before increment; its initial value is zero.
    indices=[index for index,row in enumerate(connections) if row.get('client')==remote]
    if len(indices)!=1:raise RuntimeError('normal session remote does not uniquely identify original connection')
    return indices[0]


def decode_connection(rows,connection,elf):
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits
    if hashlib.sha256(elf.read_bytes()).hexdigest()!='c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8':
        raise RuntimeError('pristine decoder ELF required')
    found=[]
    decoder=NativeSchemaReader(ElfImageClient(elf,0x10000))
    for row in rows:
        if row.get('kind')!='bap_frame' or row.get('conn_index')!=connection or row.get('id')!=8 or row.get('direction')!='client_to_server':continue
        raw=bytes.fromhex(row['payload_hex'])
        if len(raw)<21 or int.from_bytes(raw[9:13],'big')!=3:continue
        if int.from_bytes(raw[13:17],'big')!=len(raw)-21:raise RuntimeError('complete C03 envelope required')
        bits=Bits(raw[21:]);tree=decoder.read(bits,0x80800e98)
        tail=len(raw[21:])*8-bits.pos
        if not 0<=tail<8 or bits.u(tail):raise RuntimeError('complete original C03 zero padding required')
        identity=field(tree,'10')
        if field(tree,'8')!=int.from_bytes(raw[:8],'big') or field(identity,'10')!=0x400000000abad13f or field(identity,'18')!=0x2000000011f35ec8:
            raise RuntimeError('original C03 account/character/token differs')
        hardware=bytes(field(entry,'1') for entry in field(identity,'0'))
        if len(hardware)!=8:raise RuntimeError('native eight-byte hardware identity required')
        found.append(dict(frame_order=row['frame_order'],frame_ts=row['frame_ts'],connection=connection,
                          hardware_sha256=hashlib.sha256(hardware).hexdigest(),consumed_bits=bits.pos-tail,
                          payload_sha256=hashlib.sha256(raw).hexdigest(),full_native=True))
    if not found:raise RuntimeError('original complete primary C03 missing')
    return found


def join(trace,session,elf,stdout):
    rows=json_lines(trace)
    connection=connection_for_session(rows,session,stdout)
    return connection,decode_connection(rows,connection,elf)


def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root',type=Path,required=True)
    parser.add_argument('--ram',type=Path,required=True)
    parser.add_argument('--canonical-elf',type=Path,required=True)
    parser.add_argument('--output',type=Path,required=True)
    parser.add_argument('--finalize',action='store_true')
    parser.add_argument('--context-name',default='context110')
    args=parser.parse_args()
    if not args.context_name.replace('-','').isalnum() or not 1<=len(args.context_name)<=48:
        raise RuntimeError('simple exclusive context name required')
    if args.output.exists():raise RuntimeError('fresh exclusive proof output required')
    sys.path.insert(0,str(args.ram/'tools'))
    env=json.loads((args.root/'runtime-environment110.private.json').read_text())
    guest=['docker','exec']
    for key,value in env.items():guest+=['-e',key+'='+value]
    guest+=['d1-device-channels110-client']
    work=args.ram/'evidence'/args.context_name;work.mkdir(exist_ok=True)
    guest_work='/run/evidence/'+args.context_name
    base=dict(binary_sha256='e4849e7db5ceba5db375f1e76c11354b163c9c6ae284b846fe55cf4e0d12c49b',
              source_digest=json.loads((args.ram/'local-tools/render110.json').read_text())['source_digest'])
    request=dict(case_id='ACTORS-F4-CHANNELS-inspect-'+str(time.time_ns()),action='inspect',scope='activity',domain='object',
                 catalog='cayde-stash',registry=0x9d6d5f70,family=4,sensor_name='specops_ball_elevator_b.o_door_top',
                 deadline_unix_milli=int((time.time()+5)*1000))
    receipt=exchange(args.ram,base,request,work)
    session=receipt['result']['session_id'];trace=args.ram/'evidence/server/traces/decrypted_bap.jsonl'
    connection,c03=join(trace,session,args.canonical_elf,args.ram/'evidence/server/stdout.log')
    context=work/'context.json';binding=work/'binding.json'
    if not args.finalize:
        subprocess.run(guest+['python3','/run/local-tools/input_context110.py','context','--output',guest_work+'/context.json'],check=True,timeout=6)
        life=json.loads(context.read_text())['lifetime'];pid,start=life['process']
        subprocess.run(guest+['python3','/run/local-tools/read_channels110.py','prepare','--pid',str(pid),'--start-ticks',str(start),
            '--guardian',str(life['owner']),'--binding',guest_work+'/binding.json','--output',guest_work+'/source.json'],check=True,timeout=6)
    life=json.loads(context.read_text())['lifetime'];pid,start=life['process']
    proof=dict(base,session_id=session,activity_connection=connection,c03=c03,pid=pid,start_ticks=start,guardian=life['owner'],
               door_owner=json.loads(binding.read_text())['owner'],client_container='d1-device-channels110-client',
               environment_file=str(args.root/'runtime-environment110.private.json'),container_binding=guest_work+'/binding.json',
               container_context=guest_work+'/context.json',container_inputs=guest_work+'/inputs.json',
               trace_path=str(trace),native_elf=str(args.canonical_elf),controller_lock=str(args.ram/'controller.lock'))
    if args.finalize:
        inputs=json.loads((work/'inputs.json').read_text())
        if inputs['status']!='qualified_genuine_inputs' or inputs['lifetime']!=life:raise RuntimeError('actual same-lifetime genuine inputs required')
        frames=[row for row in json_lines(trace) if row.get('kind')=='bap_frame' and row.get('direction')=='client_to_server' and row.get('conn_index')==connection]
        if not frames or not 0<=time.time()-frames[-1]['frame_ts']<10:raise RuntimeError('original activity-client frames stale')
        proof.update(inputs['input_changes'],displacement_verified=True,original_traffic_fresh=True,
                     observed_unix=inputs['observed_unix'],input_original=inputs,latest_original_client_frame=frames[-1]['frame_order'])
    with args.output.open('x') as stream:json.dump(proof,stream,indent=2);stream.write('\n')


if __name__=='__main__':main()
