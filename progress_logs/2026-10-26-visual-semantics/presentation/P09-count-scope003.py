#!/usr/bin/env python3
"""Existing P09 wire/owned GROUP join, parametrized for the Count case capsule."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys

sys.path.insert(0,'/tmp/d1-visual-semantics-20261026/source/tools')
from analyze_story_sensors import frames,sensor_records
from verify_bubble_roundtrip import Bits,authority
from offline_schema_record import NativeSchemaReader
from decode_bap_schema_bits import ElfImageClient

p=argparse.ArgumentParser();p.add_argument('--input',type=Path,required=True);p.add_argument('--output',type=Path,required=True)
a=p.parse_args();assert not a.output.exists()
trace=a.input/'prefix.jsonl';logs=(a.input/'server.log').read_text();event_source=json.loads((a.input/'event.json').read_text())
elf=Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf')
assert hashlib.sha256(elf.read_bytes()).hexdigest()=='c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
native=NativeSchemaReader(ElfImageClient(elf,0x10000))
candidates={};currents={};joins={}
for conn,row in frames(trace):
 payload=bytes.fromhex(row.get('payload_hex',''))
 if row['id']==8 and row['direction']=='client_to_server' and len(payload)>=21 and int.from_bytes(payload[9:13],'big')==3:
  joins[conn]=row['frame_order']
 if row['id']==8 and row['direction']=='client_to_server' and len(payload)>=21 and int.from_bytes(payload[9:13],'big')==0x15:
  decoded=authority(payload[21:],allow_unparsed_tail=True)
  if 'current' in decoded and decoded['current'] is not None:
   currents[conn]=dict(frame=row['frame_order'],reference={k:v for k,v in decoded['current'].items() if k!='peer'})
 if row['id']!=9 or row['direction']!='server_to_client' or len(payload)<17 or int.from_bytes(payload[9:13],'big')!=5:continue
 parsed=sensor_records(payload[17:],include_payload=True)
 for record in parsed['records']:
  if (record['key'],record['variant'],record['index'])!=('25211add',32,0):continue
  bits=Bits(bytes.fromhex(record['payload_hex']));reset=bits.u(1);has_authority=bits.u(1)
  if not has_authority:continue
  fields=native.read(bits,0x80802a1b);assert bits.pos==record['bits']
  fields={field['offset']:field for field in fields}
  def signed_value(offset):
   field=fields[offset];return field['value']-0x80000000 if field['present'] else None
  source=fields['38']
  candidates[conn]=dict(frame=row['frame_order'],epoch=parsed['epoch'],mask=signed_value('2c0'),count=signed_value('2c4'),phase=fields['0']['value']-1,
    progress_source={f['offset']:f['value'] for f in source['value']} if source['present'] else None)
candidates={conn:row for conn,row in candidates.items() if row['mask'] and currents.get(conn,{}).get('reference',{}).get('index')==8 and conn in joins}
if candidates:
 latest=max(joins[conn] for conn in candidates)
 candidates={conn:row for conn,row in candidates.items() if joins[conn]==latest}
assert len(candidates)==1,('unique active F32 not qualified',candidates)
conn,objective=next(iter(candidates.items()));current=currents[conn]
assert current['reference']['index']==8 and objective['count']==0 and objective['phase']==3
assert objective['progress_source']=={'0':0x25211add,'4':5,'6':0x8029}
clients={};ordinal=-1
for line in trace.read_text().splitlines():
 row=json.loads(line)
 if row.get('kind')=='bap_connection':ordinal+=1;clients[row.get('conn_index',ordinal)]=row['client']
client=clients[conn]
matches=[re.search(r'session_id=(activity-[a-z0-9-]+).*remote='+re.escape(client)+r'(?:\s|$)',line) for line in logs.splitlines()]
sessions={m.group(1) for m in matches if m};assert len(sessions)==1,sessions
instances=re.findall(r'msg="mission instance created" instance_id=(moon-patrol-[a-z0-9]+)',logs)
assert instances and event_source['instance_id']==instances[-1]
instances=instances[-1:]
event=event_source['event']
assert event['site']=='moon_world/1/25211add/pf_event_countdown_dropship[0]'
assert event['phase']=='defend' and event['wave']>=0 and 0<=event['percent']<100 and event['progress_millis']>=0 and event['participated'] and not event['rewarded'] and event['completed_at']==0
member=a.input/'membership.json';assert not member.exists()
child_command=[sys.executable,str(Path(__file__).with_name('P07-decode-membership.py')),'--trace',str(trace),'--elf',str(elf),'--conn-index',str(conn),'--character','2000000021f35ec8','--output',str(member)]
child_env=dict(os.environ,PYTHONPATH='/tmp/d1-visual-semantics-20261026/source/tools'+os.pathsep+os.environ.get('PYTHONPATH',''))
child=subprocess.run(child_command,env=child_env,capture_output=True,text=True)
(a.input/'membership-subprocess.json').write_text(json.dumps(dict(command=child_command,interpreter=sys.executable,pythonpath=child_env['PYTHONPATH'],exit=child.returncode,stdout=child.stdout,stderr=child.stderr),indent=2)+'\n')
child.check_returncode()

identity=json.loads(member.read_text());assert objective['mask']==identity['group_mask']
parameters=dict(activity_id=instances[0],occurrence=event['occurrence'],generation=1,epoch=objective['epoch'],event_deadline=event['deadline'],group=identity['group'],current_hash_hex=f"{current['reference']['hash']:08x}",character_key_hex=identity['character_key_hex'],hardware_sha256=identity['hardware_sha256'])
result=dict(session_id=next(iter(sessions)),parameters=parameters,connection=conn,objective=objective,current=current,event=event,
 membership=identity,trace_sha256=hashlib.sha256(trace.read_bytes()).hexdigest(),
 limit='Generation1 is a fresh-selection constraint rechecked by actual helper, not inferred acceptance. Native F32 Count/Phase and visible element gates remain separate.')
a.output.write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result))
