#!/usr/bin/env python3
"""Finite owned Count leg caller; readable A authorizes B separately."""
from pathlib import Path
import argparse
import base64
import hashlib
import json
import subprocess
import time

ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/nvidia-objective-count001')
PROBE=ROOT/'server/visual-probe-objective-count'
EVIDENCE=ROOT/'evidence/count-run007'
VIRTUAL_EVIDENCE='/run/evidence/count-run007'
CLIENT='d1-visual-semantics-objective-count001-client'
CLIENT_ENV=json.loads((ROOT/'tools/P09-count-client-env007.json').read_text())
EXEC=['docker','exec']
for key,value in CLIENT_ENV.items():
 EXEC+=['-e',key+'='+value]
EXEC+=[CLIENT]
CONTROL=['python3',str(ROOT/'control-count007.py')]

def command(args,timeout=25):
 p=subprocess.run(args,capture_output=True,text=True,timeout=timeout)
 if p.returncode:raise RuntimeError(dict(command=args,exit=p.returncode,stdout=p.stdout[-1800:],stderr=p.stderr[-1800:]))
 return p.stdout

def event(kind,**values):
 row=dict(kind=kind,time=time.time(),**values)
 with (EVIDENCE/'client/count-batch001.jsonl').open('a') as stream:stream.write(json.dumps(row)+'\n')
 print(json.dumps(row),flush=True)

p=argparse.ArgumentParser();p.add_argument('stage',choices=['A','B-A2','restore']);args=p.parse_args()
context=json.loads((PROBE/'context.json').read_text())
parameters=context['parameters']
statefile=PROBE/'host-state.json'
state=json.loads(statefile.read_text()) if statefile.exists() else dict(serial=0,cached=None)
status=json.loads(command(CONTROL+['status']))
assert len(status['processes'])==1 and status['tracked_pid']==status['processes'][0]['pid']
assert status['pine']['uuid']=='PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a'
pid=status['tracked_pid']

def save_state():statefile.write_text(json.dumps(state,indent=2)+'\n')

def request(case,action,count=None):
 case='fresh6-'+case
 remaining=parameters['event_deadline']-int(time.time()*1000)
 assert remaining>3000,'real event deadline leaves no whole-write/cleanup margin'
 if action=='capture':
  assert remaining>=30000,'actual capture admission requires unchanged30s margin'
 data=dict(case_id=case,action=action,scope='activity',domain='public_objective_count',
  expected_session_id=context['session_id'],catalog='moon_world',registry=0x25211add,family=32,
  sensor_name='pf_event_countdown_dropship[0].pf_preset.po_event_countdown',baseline_id='Count-1-3-1-fresh6',
  parameters=parameters,deadline_unix_milli=min(int(time.time()*1000)+8000,parameters['event_deadline']-500))
 if count is not None:data.update(field='/ObjectiveCount',value=count)
 target=PROBE/(case+'.json');assert not target.exists();target.write_text(json.dumps(data)+'\n')
 temporary=PROBE/'request.tmp';assert not temporary.exists();temporary.write_bytes(target.read_bytes());temporary.replace(PROBE/'request.json')
 event('request',case=case,action=action,count=count,request_sha256=hashlib.sha256(target.read_bytes()).hexdigest())
 until=time.monotonic()+9
 while time.monotonic()<until:
  rows=[]
  if (PROBE/'receipts.jsonl').exists():
   for line in (PROBE/'receipts.jsonl').read_text().splitlines():
    try:row=json.loads(line)
    except json.JSONDecodeError:continue
    if row.get('case_id')==case:rows.append(row)
  final=[row for row in rows if row.get('status')!='planned']
  if final:
   receipt=final[-1];event('receipt',case=case,status=receipt['status'])
   expected_status='observed' if action=='capture' else 'written'
   assert receipt['status']==expected_status,receipt
   if action!='capture':
    result=receipt['result'];prepared=result['prepared']
    expected_count=0 if action.startswith('restore') else count if count is not None else state['count']
    expected_phase=1 if action in ['arm','restore_arm'] else 3
    assert prepared['Phase']==expected_phase and prepared['Unknown2C4']==expected_count
    assert len(result['rows'])==1
    encoded=result['rows'][0]['Body'];assert isinstance(encoded,str) and len(encoded)<16384
    assert len(base64.b64decode(encoded,validate=True))>0
    state['count']=expected_count
    state['last_written']=[expected_phase,expected_count]
    save_state()
   return receipt
  time.sleep(.05)
 raise RuntimeError('uncertain whole-write completion; no request retry')

class NativeApplyTimeout(RuntimeError):
 """Only an unchanged, qualified previous publication may await application."""

def native(label,phase,count):
 until=time.monotonic()+2
 first_pending=None
 expected=[phase,count]
 previous=state.get('native_last')
 cleanup_pending=state.get('cleanup_pending_predecessor') if state.get('cleanup_started') else None
 while True:
  state['serial']+=1
  name=f"native-{state['serial']:03d}-{label}.json"
  path=EVIDENCE/'client'/name;assert not path.exists()
  cmd=EXEC+['python3','/run/server/visual-probe-objective-count/P09-count-read-native003.py',
   '--pid',str(pid),'--character',parameters['character_key_hex'],'--hardware-sha256',parameters['hardware_sha256'],
   '--group',str(parameters['group']),'--output',VIRTUAL_EVIDENCE+'/client/'+name]
  if state['cached']:cmd+=['--entry',VIRTUAL_EVIDENCE+'/client/'+state['cached']]
  command(cmd,timeout=3)
  row=json.loads(path.read_text());f32=row['native_f32']
  assert f32['show_timer']==1 and f32['local_eligible']==1
  assert int(f32['group_mask_hex'],16)==1<<parameters['group']
  observed=[f32['phase'],f32['objective_count_signed']]
  if observed!=expected and observed!=previous and observed!=cleanup_pending:
   raise RuntimeError('qualified native state is neither expected nor the preceding publication')
  advanced=True
  if first_pending is not None:
   a,b=first_pending,row['timing_after']
   assert a['clock_pointer']==b['clock_pointer']
   ticks=(b['ticks']-a['ticks'])&0xffffffff
   buffers=(b['completed_buffer_sequence']-a['completed_buffer_sequence'])&0xffff
   assert ticks<1000 and buffers<1000
   advanced=ticks>0 and buffers>0
  if observed==expected and advanced:
   if not state['cached']:state['cached']=name
   state['native_last']=expected
   save_state();event('native',label=label,path=str(path),phase=phase,count=count,timing=row['timing_after'])
   return row
  if first_pending is None:first_pending=row['timing_after']
  save_state();event('native_application_pending',label=label,path=str(path),expected=expected,
                     observed=observed,timing=row['timing_after'],cleanup_acknowledged_predecessor=cleanup_pending)
  if time.monotonic()>=until:
   raise NativeApplyTimeout(label+' did not apply with native frame advancement within2s')
  time.sleep(.05)

def shot(label):
 path=EVIDENCE/'client'/(label+'.png');assert not path.exists()
 started=time.time();command(CONTROL+['screenshot',VIRTUAL_EVIDENCE+'/client/'+path.name,'--full-screen'])
 event('image',path=str(path),sha256=hashlib.sha256(path.read_bytes()).hexdigest(),capture_start=started,capture_end=time.time())

def outside(label):
 path=EVIDENCE/'client'/(label+'-outside.json');assert not path.exists()
 command(EXEC+['python3',VIRTUAL_EVIDENCE+'/source/P09-count-read-outside002.py',
  '--qualification',VIRTUAL_EVIDENCE+'/held001/qualification.json',
  '--binding',VIRTUAL_EVIDENCE+'/held001/binding.json',
  '--held-baseline',VIRTUAL_EVIDENCE+'/held001/held-native.json',
  '--output',VIRTUAL_EVIDENCE+'/client/'+path.name])
 row=json.loads(path.read_text());assert row['actual_outside_zero_rate'] and row['ready']
 event('outside_zero_rate',path=str(path),native=row['native'])

def leg(label,count,restoring=False):
 if restoring:
  assert not state.get('cleanup_started'),'no repeated cleanup publication'
  state['cleanup_started']=True;save_state()
 outside(label+'-before')
 request(label+'-arm','restore_arm' if restoring else 'arm',None if restoring else count)
 first=native(label+'-phase1',1,count)
 shot(label+'-phase1')
 until=time.monotonic()+4
 while True:
  second=native(label+'-phase1-held',1,count)
  assert second['lifetime']==first['lifetime'] and second['entry']==first['entry']
  a,b=first['timing_after'],second['timing_before'];assert a['clock_pointer']==b['clock_pointer']
  ticks=(b['ticks']-a['ticks'])&0xffffffff;buffers=(b['completed_buffer_sequence']-a['completed_buffer_sequence'])&0xffff
  assert ticks<1000 and buffers<1000,'clock/reset drift across held Phase1'
  if ticks>0 and buffers>0:break
  assert time.monotonic()<until,'no native frame advancement under Phase1'
  time.sleep(.05)
 event('phase1_advancement',leg=label,ticks=ticks,completed_buffers=buffers,limit='Not optical FPS or every-widget polling')
 request(label+'-settle','restore_settle' if restoring else 'settle')
 native(label+'-phase3',3,count);shot(label+'-phase3-first')
 time.sleep(.6)
 native(label+'-settled',3,count);shot(label+'-settled')
 outside(label+'-after')

try:
 if args.stage=='A':
  recorder=json.loads((EVIDENCE/'recording.json').read_text())
  assert recorder['status']=='recording' and recorder['container']==CLIENT, 'continuous original recorder required before A'
  assert not statefile.exists(),'fresh single capture only'
  outside('original')
  native('original',3,0)
  admission=json.loads(command(['python3',str(ROOT/'tools/P09-count-state001.py')]))
  actual_event=admission['event']
  assert admission['instance_id']==parameters['activity_id']
  assert actual_event['occurrence']==parameters['occurrence'] and actual_event['deadline']==parameters['event_deadline']
  assert actual_event['phase']=='defend' and actual_event['wave']>=0 and 0<=actual_event['percent']<100 and actual_event['progress_millis']>=0
  assert actual_event['participated'] and not actual_event['rewarded'] and actual_event['completed_at']==0
  assert actual_event['deadline']-admission['time']*1000>=30000,'fresh actual event has insufficient capture margin'
  event('actual_pre_capture_admission',state=admission)
  request('count-capture','capture')
  state['count']=0;save_state()
  leg('A',1)
  event('awaiting_actual_visual_A',remaining_millis=parameters['event_deadline']-int(time.time()*1000))
 elif args.stage=='B-A2':
  positive=json.loads((PROBE/'positive-A.json').read_text())
  assert positive['source_image'] in ['A-phase3-first.png','A-settled.png']
  assert positive['count']==1 and positive['actual_visual_oracle'] and positive['source_image_sha256']==hashlib.sha256((EVIDENCE/'client'/positive['source_image']).read_bytes()).hexdigest()
  leg('B',3);leg('A2',1);leg('cleanup',0,True)
  event('paired_block_closed_pending_review')
 else:
  leg('cleanup',0,True);event('A_only_cleanup_closed_no_B')
except NativeApplyTimeout as error:
 event('native_apply_timeout',error=repr(error),policy='No request retry; immediate approved guarded cleanup only')
 if state.get('cleanup_started'):
  event('cleanup_native_timeout_no_repeat',policy='Cleanup was already requested; no repeated publication')
  raise
 state['cleanup_pending_predecessor']=state['last_written']
 save_state()
 try:
  leg('cleanup-after-apply-timeout',0,True)
  event('apply_timeout_cleanup_closed_no_field_result')
 except BaseException as cleanup_error:
  event('apply_timeout_cleanup_refused',error=repr(cleanup_error),policy='No stale restore or repeated cleanup')
 raise
