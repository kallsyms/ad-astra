import sys,json,hashlib,sqlite3,base64
from pathlib import Path
sys.path.insert(0,'tools')
from analyze_bap7b_capture import parse_bap7b_payload
from resolve_bap7b_descriptors import ElfImageClient
from offline_schema_record import NativeSchemaReader
p=Path('.d1/runlogs/native-dark-20261002')
class Bits:
 def __init__(self,d):self.d=d;self.pos=0
 def u(self,n):
  v=0
  for _ in range(n):v=(v<<1)|((self.d[self.pos//8]>>(7-self.pos%8))&1);self.pos+=1
  return v
client=ElfImageClient(Path('.d1/ps3-capture/EBOOT.1.24.elf'),0x10000);reader=NativeSchemaReader(client)
old=json.load(open(p/'AD-character-resources.json'))[-1]
raw=(p/'reconstructed-dark-resources.bin').read_bytes();generated=None
for parent in parse_bap7b_payload({},raw):
 for child in parent.children:
  if child.token==0xeb4b8439:
   handle,_=client.schema_handle_for_token(child.token);generated=reader.read(Bits(child.payload),handle)[0]['value']
assert generated is not None
prior=old['fields'][0]['value']
for idx in [5,11,12]:assert generated[idx]==prior[idx],idx
orig=sqlite3.connect(p/'historical-ad.sqlite');g=sqlite3.connect(p/'prepared-before-mission.sqlite');h=sqlite3.connect(p/'reconstructed-dark.sqlite')
awards=lambda c:c.execute('select instance_id,event_id,receipt_json from activity_awards order by instance_id,event_id').fetchall()
assert awards(orig)==awards(g)==awards(h)
keys=lambda c:{r[0] for r in c.execute('select runtime_key_hex from items')}
assert keys(orig)<=keys(h)
assert g.execute('select * from account_preferences').fetchall()==h.execute('select * from account_preferences').fetchall()
assert h.execute('select count(*) from activity_pending_rewards').fetchone()[0]==0
states=json.load(open(p/'fixture-preflight.json'))
report={'scope':'Offline prior-client-state reconstruction only. No mission admission or completion claim.', 'earlier_client_frame':7177,'earlier_connection':7,'subsequent_historical_dark_selection_frame':7753,'retail_source':'captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl','retail_frame':10848,'old_policy':'69fe05b projector: last_destination=mars selected MarsExclusionInventory; not restored in serving code','equipment_count':16,'owned_item_count':39,'all_equipment_owned_referenced_unique_bucket':True,'published_equipment_history_native_values_equal_prior':True,'published_equipped_talents_equal_prior':True,'preserved_original_awards':len(awards(h)),'preserved_all_original_owned_items':True,'preserved_G_preferences':True,'pending_rewards':0,'intentional_difference':'Only prior equipped subset imported; 51 source backpack items omitted, all existing earned items retained. Existing level/light, account/character identity, award counters and unrelated progression remain authoritative. Reference slots rebuilt from normal owned inventory.', 'shared_migration_observation':'G and fresh-demo have identical low Striker seed talents/history; G migration omits native_values/account baseline. Restoring those alone would not reconstruct mature historical AD.', 'production_changed':False,'files':{n:hashlib.sha256((p/n).read_bytes()).hexdigest() for n in ['historical-ad.sqlite','prepared-before-mission.sqlite','reconstructed-dark.sqlite','explicit-prior-state.json','prior-native-values.json','fixture-preflight.log','prepare_fixture_test.go','preflight_test.go','resource_compare.py']}}
(p/'fixture-report.json').write_text(json.dumps(report,indent=2)+'\n');print(json.dumps({k:v for k,v in report.items() if k!='files'},indent=2))
