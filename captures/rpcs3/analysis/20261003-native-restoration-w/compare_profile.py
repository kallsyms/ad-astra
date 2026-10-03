from pathlib import Path
import json,sys,sqlite3,hashlib
sys.path.insert(0,'tools')
from analyze_bap7b_capture import parse_bap7b_payload
from resolve_bap7b_descriptors import ElfImageClient
from offline_schema_record import NativeSchemaReader
p=Path('.d1/runlogs/native-restoration-20261002')
class Bits:
 def __init__(self,d):self.d=d;self.pos=0
 def u(self,n):
  v=0
  for _ in range(n):v=v<<1|((self.d[self.pos//8]>>(7-self.pos%8))&1);self.pos+=1
  return v
client=ElfImageClient(Path('.d1/ps3-capture/EBOOT.1.24.elf'),0x10000);reader=NativeSchemaReader(client)
for parent in parse_bap7b_payload({},(p/'generated-resources.bin').read_bytes()):
 for child in parent.children:
  if child.token==0xeb4b8439:
   h,_=client.schema_handle_for_token(child.token);actual=reader.read(Bits(child.payload),h)[0]['value']
priorrows=json.load(open(p/'Q-character-resources.json'))
def merge(a,b):
 if isinstance(b,dict) and 'present' in b:
  if not b['present']:return a
  c=dict(b)
  if a is not None and isinstance(a,dict) and a.get('present'):c['value']=merge(a.get('value'),b.get('value'))
  return c
 if isinstance(b,list) and isinstance(a,list) and len(a)==len(b):return [merge(x,y) for x,y in zip(a,b)]
 return b
prior=None
for row in priorrows:
 if row['frame']>=119:break
 prior=merge(prior,row['fields'][0]['value'])
print('fields',len(actual),len(prior));print('equalfields',[i for i in range(len(actual)) if actual[i]==prior[i]])
print('difffields',[(i,str(prior[i])[:120],str(actual[i])[:120]) for i in range(len(actual)) if actual[i]!=prior[i]])
report={'historical_trace':'.d1/worktrees/restoration/.d1/runlogs/restoration-20260917/q-traces/decrypted_bap.jsonl','historical_selected_frame':56,'historical_selection_frame':119,'native_field_equal':[i for i in range(len(actual)) if actual[i]==prior[i]],'different_fields':[i for i in range(len(actual)) if actual[i]!=prior[i]]}
orig=sqlite3.connect(p/'original-q-before.sqlite');new=sqlite3.connect(p/'prepared.sqlite')
for table in ('items','item_talent_state','activity_awards','reward_progressions','quest_progress','character_equipment','selected_item_references','account_history','account_offers','account_preferences'):
 cols=[r[1] for r in orig.execute('pragma table_info('+table+')')];a=orig.execute('select '+','.join(cols)+' from '+table+' order by 1').fetchall();b=new.execute('select '+','.join(cols)+' from '+table+' order by 1').fetchall();assert a==b,table;report[table+'_preserved']=len(a)
profile=json.load(open(p/'generated-profile.json'));report['full_item_records_equal']=profile['items']==profile['prior_items'];report['equipment_count']=len(profile['equipment'])
report['character_before']=orig.execute('select level,light from characters').fetchall();report['progressions']=new.execute('select slot,value0,value1,value2 from reward_progressions where slot in (3,5)').fetchall();report['quest_items']=new.execute('select raw_bap_kind,runtime_key_hex from items where raw_bap_kind in (39093,39094)').fetchall()
report['pending_rewards']=new.execute('select count(*) from activity_pending_rewards').fetchone()[0]
(p/'fixture-report-draft.json').write_text(json.dumps(report,indent=2)+'\n')
account_prior=None
for line in open(report['historical_trace']):
 row=json.loads(line)
 if row.get('kind')!='bap_frame' or row.get('id')!=123 or row['frame_order']>=119:continue
 for parent in parse_bap7b_payload(row,bytes.fromhex(row['payload_hex'])):
  for child in parent.children:
   if child.token!=0xb5df2907:continue
   h,_=client.schema_handle_for_token(child.token); account_prior=merge(account_prior,reader.read(Bits(child.payload),h))
for parent in parse_bap7b_payload({},(p/'generated-account.bin').read_bytes()):
 for child in parent.children:
  if child.token==0xb5df2907:
   h,_=client.schema_handle_for_token(child.token);account_actual=reader.read(Bits(child.payload),h)
# Both native wrapper readers expose the class fields directly here.
print('account fields',len(account_prior),len(account_actual))
report['account_fields_equal']=[i for i in range(len(account_actual)) if account_actual[i]==account_prior[i]]
report['account_fields_different']=[i for i in range(len(account_actual)) if account_actual[i]!=account_prior[i]]
print('account equal',report['account_fields_equal'],'different',report['account_fields_different'])
report['differences_scope']={'character6':'Session-owned current activity tuple (+29a0), intentionally outside investment snapshot; supplied by normal session activity producer. No historical participant restored.','character12':'Earlier Q omitted native_values; current explicit legacy-demo migration8 fills absent authored baseline. This declared behavior change receives native validation; not an exact resource equality claim.'}
report['source_manifest_sha256']='fb5369fdec473632912ec54a054f3792c8eb239e16345d9ef985e7c979dcce0e'
report['source_fixture_sha256']=hashlib.sha256((p/'original-q-before.sqlite').read_bytes()).hexdigest()
report['prepared_fixture_sha256']=hashlib.sha256((p/'prepared.sqlite').read_bytes()).hexdigest()
report['historical_trace_sha256']=hashlib.sha256(Path(report['historical_trace']).read_bytes()).hexdigest()
(p/'fixture-report.json').write_text(json.dumps(report,indent=2)+'\n')
