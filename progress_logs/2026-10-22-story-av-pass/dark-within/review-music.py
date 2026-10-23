"""Bounded raw action verification and explicit native timing/selection limits."""
from pathlib import Path
import hashlib,json,struct
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/dark-within')
bundle=json.loads((ROOT/'audio-bundle-full-text.json').read_text())
controllers=[row for row in bundle['controllers'] if row['key'] in ['8bd80dbe:5:10','8bd80dbe:5:12','8bd80dbe:5:13','8bd80dbe:5:14']]
banks={row['bank']['filename'][:-4]:row for row in json.loads((ROOT/'audio/bank-summary.json').read_text())}
descriptors={row['resource']:row for row in bundle['descriptors']}
proofs=[]
for descriptor in bundle['descriptors']:
 if descriptor['resource'] not in ['80cc0305','80ac2a1f']:
  continue
 tag=descriptor['bank_tag'];path=ROOT/'audio/banks'/(tag+'.bnk');raw=path.read_bytes()
 objects={int(row['id']):row for row in banks[tag]['objects']}
 for role in ['event_id','secondary_event_id']:
  event=objects.get(int(descriptor[role],16))
  assert event and event['type']=='CAkEvent'
  actions=[]
  for field in event['fields']:
   if field['name']!='ulActionID':continue
   offset=int(field['offset']);assert int.from_bytes(raw[offset:offset+4],'big')==int(field['value'])
   action=objects[int(field['value'])];verified=[]
   for value in action['fields']:
    if value['name'] not in ['ulActionType','idExt','ulStateGroupID','ulStateID','ulSwitchGroupID','ulSwitchStateID','pID','pValue']:continue
    offset=int(value['offset']);kind=value['type'];size=2 if kind=='u16' else 1 if kind=='u8' else 4
    segment=raw[offset:offset+size]
    if value['name']=='pValue':assert struct.unpack('>f',segment)[0]==float(value['value'])
    else:assert int.from_bytes(segment,'big')==int(value['value'])
    verified.append(dict(**value,raw_hex=segment.hex()))
   actions.append(dict(id=f'{int(action["id"]):08x}',type=action['type'],raw_verified_fields=verified))
  proofs.append(dict(descriptor=descriptor['resource'],bank=tag,bank_sha256=hashlib.sha256(raw).hexdigest(),role=role,event=descriptor[role],actions=actions))
report=dict(controllers=controllers,actions=proofs,choice_tree_report='music-cue1-verified.json',retained_capture_contract=dict(controller='8bd80dbe:5:14',initial_mask=3,local48_mask=7,earned_crossing14_mask=15,original_start_tick=308,meaning='Allowed choice updates retain one active F5 authority age; native eligibility and volume predicates choose among surviving bits.'),limits=['No server timer is fitted to source-zero or first landmark.','Cue1 secondary switches to2f056c5d, schedules native20sStop and resets State; its selected2f branch is null in this bank, so no positive ending stinger is claimed.','Outro13 installed bank has two empty event objects and no streamed media; keep existing sequence lifecycle without claiming audible output.','Normal ending10 owns native1s delay; existing Results producer is retained. Original2280/1391 incident at51477 is not independently decoded as a sequencing callback.','Source choice table includes only1/2/4/8. A different table value or volume is not an extra server trigger.'])
(ROOT/'music-review.json').write_text(json.dumps(report,indent=2)+'\n')
print(json.dumps(dict(actions=len(proofs),controllers=len(controllers))))
