"""Publish exactly one reviewed current-reputation phase; never replay uncertainty."""
import argparse, hashlib, json, os, re, sqlite3, subprocess, sys, time
from pathlib import Path
ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/equipment')
sys.path[:0]=[str(ROOT),str(ROOT.parent/'shared/tools')]
from inspect_equip_trace import Reader, children
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from prepare_roster_light_trial import table_hashes
CASE=ROOT/'evidence/cases/eq-character-progression-values-001/trial-001'
A_SHA='5a4beda4afa16128b030e40e2ff6aafad3378c7ed5d0fda2031692ed29fa684e'
B_SHA='e1a8fbb0b78a9a2ab4510c94a9e6bf8a72ab54e117bd5a7cfcd643a9152d79b2'
sha=lambda data:hashlib.sha256(data).hexdigest()

def write(path,value):
 with path.open('x') as stream:
  json.dump(value,stream,indent=2);stream.write('\n');stream.flush();os.fsync(stream.fileno())

def plain(v):
 if isinstance(v,dict) and 'present' in v:return plain(v.get('value')) if v['present'] else None
 return [plain(x) for x in v] if isinstance(v,list) else v

def target_records():
 Reader.u=Reader.uint
 native=NativeSchemaReader(ElfImageClient(Path('/home/nickgregory/d1c/rpcs3-config/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.elf'),0x10000))
 records=[];definition_seen=False
 for line in (CASE/'traces/decrypted_bap.jsonl').read_bytes().splitlines():
  frame=json.loads(line)
  if frame.get('direction')!='server_to_client' or frame.get('id')!=123:continue
  for parent,parent_key,sequence,flags,token,key,body in children(bytes.fromhex(frame['payload_hex'])):
   if token!=0xeb4b8439 or key!=0x200000000ef35ec8 or not body:continue
   assert parent==4 and parent_key==0x4000000007bad13f
   reader=Reader(body);fields=plain(native.read(reader,0x80801714));padding=len(body)*8-reader.position
   assert 0<=padding<8 and reader.uint(padding)==0
   if fields[8] is None:continue
   assert fields[8][0]==37
   row=fields[8][1][13][0]
   if row[3] is not None:
    assert row[3]==32894;definition_seen=True
   for i in (1,2):assert row[i] is None or row[i]==0x80000000
   if row[0] is not None:records.append((frame,sequence,body,row[0]-0x80000000))
 assert definition_seen,'original definition 126 was not admitted'
 return records

def main():
 parser=argparse.ArgumentParser(description=__doc__);parser.add_argument('phase',choices=['A','B','A2']);phase=parser.parse_args().phase
 previous,next_value,expected,output={'A':(0,0,A_SHA,A_SHA),'B':(0,1500,A_SHA,B_SHA),'A2':(1500,0,B_SHA,A_SHA)}[phase]
 assert not (CASE/(phase+'-request.json')).exists(),'never replay an installed/uncertain request'
 if phase!='A':
  prior='A' if phase=='B' else 'B';r=json.loads((CASE/(prior+'-receipt.json')).read_text())
  assert r['status']=='written' and r['result']['whole_selected_progression_write_completed']
 records=target_records();assert records and records[-1][3]==previous
 if phase!='A':assert sha(records[-1][2])==expected,'target progression was superseded'
 state=json.loads(subprocess.check_output(['docker','inspect','d1-visual-semantics-equipment-20261026-server'],text=True))[0];assert state['State']['Status']=='running'
 log=subprocess.check_output(['docker','logs','--since',state['State']['StartedAt'],'d1-visual-semantics-equipment-20261026-server'],stderr=subprocess.STDOUT,text=True)
 sessions=re.findall(r'session_id=(main-[^ ]+) role=main',log);assert len(sessions)==1;session=sessions[0]
 connection=sqlite3.connect('file:'+str(CASE/'server.sqlite')+'?mode=ro',uri=True);connection.row_factory=sqlite3.Row
 character=dict(connection.execute("SELECT * FROM characters WHERE id='titan-light8'").fetchone())
 assert character['account_id']=='local-account' and character['runtime_key_hex']=='200000000ef35ec8'
 profile=json.loads(character['progression_json']);initial=profile['initial_progressions'];assert len(initial)==37
 values=initial+[[0,0,0] for _ in range(127-len(initial))];count=37
 for r in connection.execute("SELECT l.entry_count,p.slot,p.value0,p.value1,p.value2 FROM reward_progressions p JOIN reward_progression_layouts l ON l.character_id=p.character_id WHERE p.character_id='titan-light8'"):
  count=max(count,r['entry_count']);values[r['slot']]=[r['value0'],r['value1'],r['value2']]
 assert count==37 and values[13]==[0,0,0]
 profile_sha=sha(character['progression_json'].encode());values_sha=sha(json.dumps(values[:count],separators=(',',':')).encode())
 tables=table_hashes(connection);held={k:v for k,v in tables.items() if k not in ('activity_sessions','resource_sequences')}
 baseline={'session_id':session,'profile_sha256':profile_sha,'values_sha256':values_sha,'held_table_hashes':held}
 if phase=='A':write(CASE/'measured-source-baseline.json',baseline)
 else:assert baseline==json.loads((CASE/'measured-source-baseline.json').read_text()),'source/session/other DB cells changed'
 snapshot=sqlite3.connect(CASE/(phase+'-before.sqlite'));connection.backup(snapshot);snapshot.close();connection.close()
 request={'case_id':'eq-character-progression-values001-'+phase,'action':'publish','scope':'main','domain':'equipment_character_progression_values','expected_session_id':session,'baseline_id':'eq-character-progression-values001','field':'/Progressions/13/Values/0','deadline_unix_milli':int(time.time()*1000)+20000,'parameters':{'character_id':'titan-light8','expected_profile_sha256':profile_sha,'expected_source_values_sha256':values_sha},'value':{'expected_last_published_current':previous,'next_current':next_value,'expected_last_published_body_sha256':expected}}
 request_path=CASE/(phase+'-request.json');write(request_path,request);data=request_path.read_bytes();digest=sha(data)
 target=ROOT/'server/visual-probe/equipment-lock-request.json';temporary=target.with_name('values-next-request.json')
 with temporary.open('xb') as stream:stream.write(data);stream.flush();os.fsync(stream.fileno())
 os.replace(temporary,target);(CASE/'current-request-receipt.json').write_text(json.dumps({'phase':phase,'installed_request_sha256':digest})+'\n')
 deadline=time.monotonic()+10
 while time.monotonic()<deadline:
  path=ROOT/'server/visual-probe/equipment-lock-receipts.jsonl'
  matches=[json.loads(l) for l in path.read_bytes().splitlines() if json.loads(l).get('case_id')==request['case_id'] and json.loads(l).get('request_sha256')==digest]
  if matches:
   assert len(matches)==1;r=matches[0];write(CASE/(phase+'-receipt.json'),r)
   assert r['status']=='written' and r['result']['whole_selected_progression_write_completed'],r
   assert r['result']['after_body_sha256']==output
   latest=target_records()[-1];assert sha(latest[2])==output and latest[0]['context']==r['result']['application_context'] and latest[1]==r['result']['resource_sequence']
   (CASE/(phase+'.original-selected.bin')).write_bytes(latest[2]);write(CASE/(phase+'-original-frame.json'),latest[0])
   print(json.dumps({'phase':phase,'frame':latest[0]['frame_order'],'context':latest[0]['context'],'body_sha256':output,'whole_write_completed':True}));return
  time.sleep(.2)
 raise RuntimeError('no conclusive whole-write receipt; do not replay')

if __name__=='__main__':main()
