from pathlib import Path
import sys,json,time,hashlib,re,sqlite3,subprocess,os
sys.path.insert(0,'/tmp/d1-visual-semantics-20261026/presentation-mask-source/tools')
from analyze_story_sensors import frames,sensor_records
from verify_bubble_roundtrip import Bits,authority as parse_authority
from decode_bap_schema_bits import ElfImageClient
from offline_schema_record import NativeSchemaReader
root=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation')
evidence=Path('/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server')
tag=sys.argv[1]
assert tag == 'active'
prefix=evidence/('P09-source025-'+tag+'-scope-prefix-r2.jsonl')
assert not prefix.exists()
raw=(evidence/'traces-source-025/decrypted_bap.jsonl').read_bytes()
raw=raw[:raw.rfind(b'\n')+1]
with prefix.open('xb') as stream:stream.write(raw)
native=NativeSchemaReader(ElfImageClient(Path('/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf'),0x10000))
candidates={}
current_references={}
for conn,r in frames(prefix):
 p=bytes.fromhex(r.get('payload_hex',''))
 if r['id']==8 and r['direction']=='client_to_server' and len(p)>=21 and int.from_bytes(p[9:13],'big')==0x15:
  update=parse_authority(p[21:],allow_unparsed_tail=True)
  if update.get('current',{}).get('index',-1)>=0:
   current_references[conn]={'frame':r['frame_order'],'reference':{k:v for k,v in update['current'].items() if k!='peer'},'payload_sha256':hashlib.sha256(p).hexdigest()}
 if r['id']!=9 or r['direction']!='server_to_client' or len(p)<17 or int.from_bytes(p[9:13],'big')!=5:continue
 parsed=sensor_records(p[17:],include_payload=True)
 for record in parsed['records']:
  if (record['key'],record['variant'],record['index'])!=('25211add',32,0):continue
  b=Bits(bytes.fromhex(record['payload_hex']));reset=b.u(1);authority=b.u(1)
  if not authority:continue
  fields=native.read(b,0x80802a1b)
  field=next(f for f in fields if f['offset']=='2c0')
  mask=(field['value']^0x80000000) if field['present'] else None
  candidates[conn]={'frame':r['frame_order'],'epoch':parsed['epoch'],'mask':mask,'progress_source':{entry['offset']:entry['value'] for entry in next(f for f in fields if f['offset']=='38')['value']}}
if tag=='active':candidates={conn:value for conn,value in candidates.items() if value['mask']}
assert len(candidates)==1,('ambiguous objective owner',candidates)
conn,objective=next(iter(candidates.items()))
current=current_references[conn]
assert current['reference']['index']==8
clients={};ordinal=-1
for line in prefix.read_text().splitlines():
 r=json.loads(line)
 if r.get('kind')=='bap_connection':
  ordinal+=1;clients[r.get('conn_index',ordinal)]=r['client']
client=clients[conn]
logs=subprocess.check_output(['docker','logs','d1-visual-semantics-presentation-source025-20261026-server'],stderr=subprocess.STDOUT,text=True)
matches=[re.search(r'session_id=(activity-[a-z0-9-]+).*remote='+re.escape(client)+r'(?:\s|$)',line) for line in logs.splitlines()]
sessions=[m.group(1) for m in matches if m]
assert len(set(sessions))==1,('source session not uniquely joined',client,sessions)
instances=re.findall(r'msg="mission instance created" instance_id=(moon-patrol-[a-z0-9]+) owner=pair-leader/pair-leader:generated-destination:titan-light8',logs)
assert len(instances)==1,instances
instance=instances[0]
db=sqlite3.connect('file:'+str(root/'server/server-source025.sqlite')+'?mode=ro',uri=True)
snapshot=json.loads(db.execute('select state_json from game_instances where id=?',(instance,)).fetchone()[0]);db.close()
event=snapshot['state']['public_events']['state']['8']
assert event['site']=='moon_world/1/25211add/pf_event_countdown_dropship[0]'
assert event['percent']==0 and event['progress_millis']==0 and not event['participated'] and not event['rewarded'] and event['wave']==-1
if tag=='active':
 assert event['phase']=='deploy' and event['deadline']-time.time()*1000>=30000,event
identity_path=evidence/('P09-source025-'+tag+'-membership.json')
env=dict(os.environ,PYTHONPATH='/tmp/d1-visual-semantics-20261026/presentation-mask-source/tools')
r=subprocess.run(['python3',str(root/'server/visual-probe-source-025/P07-decode-membership.py'),'--trace',str(prefix),'--elf','/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/re-source/EBOOT.1.24.ca.elf','--conn-index',str(conn),'--character','2000000021f35ec8','--output',str(identity_path)],env=env,capture_output=True,text=True)
assert r.returncode==0,(r.stdout,r.stderr)
identity=json.loads(identity_path.read_text())
if tag=='active':assert objective['mask']==identity['group_mask']
# The positive gate already decoded this exact F28 observation. Reuse its
# original output; the capture and every writer revalidate retained native sense.
monitor_report=json.loads((evidence/'P09-source025-positive-monitor.json').read_text())
observations=[row for row in monitor_report['latest'] if row['connection']==conn]
assert not monitor_report['failures'] and len(observations)==1,monitor_report
monitor=observations[0]
record=monitor['record'];values=record['native_fields']
assert values['0']==1 and values['2']==0x80000001 and values['3']==0x80000000+event['occurrence'],monitor
assert record.get('load_epoch',0)==objective['epoch'] and record['sequence']>0
source=objective['progress_source']
assert source=={'0':0x25211add,'4':5,'6':0x8029},source
monitor_path=evidence/'P09-source025-active-monitor.json'
with monitor_path.open('x') as stream:json.dump(monitor_report,stream,indent=2);stream.write('\n')
expect={'session_id':sessions[0],'activity_id':instance,'generation':1,'epoch':objective['epoch'],'occurrence':event['occurrence'],'deadline':event['deadline'],'group':identity['group'],'current_hash_hex':format(current['reference']['hash'],'08x'),'character_key_hex':identity['character_key_hex'],'hardware_sha256':identity['hardware_sha256'],'previous_source':{'Registry':0x25211add,'Family':4,'Index':41},'monitor_sequence':record['sequence'],'expires_unix_milli':min(int(time.time()*1000)+25000,event['deadline'])}
result={'tag':tag,'expect':expect,'conn_index':conn,'objective_wire':objective,'current_wire':current,'prefix':str(prefix),'prefix_sha256':hashlib.sha256(raw).hexdigest(),'membership':str(identity_path),'monitor':str(monitor_path),'event':event,'note':'Generation1 is a fresh-selection constraint checked by actual private capture, not inferred acceptance.'}
context=root/'server/visual-probe-source-025'/('context-'+tag+'.json')
assert not context.exists();context.write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(result))
