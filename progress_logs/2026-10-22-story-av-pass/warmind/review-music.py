"""Bounded raw action verification and explicit native timing/selection limits."""
from pathlib import Path
import hashlib,json,struct,xml.etree.ElementTree as ET
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/warmind')
bundle=json.loads((ROOT/'audio-bundle-full-text.json').read_text())
controllers=[row for row in bundle['controllers'] if row['key'] in ['82945a01:5:19','82945a01:5:20','82945a01:5:21','82945a01:5:22','82945a01:5:23']]
document=(ROOT/'audio/banks/banks.xml').read_text().replace('<?xml version="1.0" encoding="utf-8"?>','')
banks={}
for bank in ET.fromstring('<banks>'+document+'</banks>'):
 objects=[]
 for node in bank.findall(".//list[@name='listLoadedItem']/object"):
  ident=node.find("field[@name='ulID']")
  objects.append(dict(id=ident.get('value'),type=node.get('name'),fields=[dict(v.attrib) for v in node.iter('field')]))
 banks[bank.get('filename')[:-4]]=dict(objects=objects)
descriptors={row['resource']:row for row in bundle['descriptors']}
proofs=[]
for descriptor in bundle['descriptors']:
 if descriptor['resource'] not in ['80cb9628','80ac2a1f']:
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
    if value['name'] not in ['ulActionType','idExt','ulStateGroupID','ulStateID','ulTargetStateID','ulSwitchGroupID','ulSwitchStateID','pID','pValue']:continue
    offset=int(value['offset']);kind=value['type'];size=2 if kind=='u16' else 1 if kind=='u8' else 4
    segment=raw[offset:offset+size]
    if value['name']=='pValue':assert int.from_bytes(segment,'big')==int(value['value']) or struct.unpack('>f',segment)[0]==float(value['value'])
    else:assert int.from_bytes(segment,'big')==int(value['value'])
    verified.append(dict(**value,raw_hex=segment.hex()))
   actions.append(dict(id=f'{int(action["id"]):08x}',type=action['type'],raw_verified_fields=verified))
  proofs.append(dict(descriptor=descriptor['resource'],bank=tag,bank_sha256=hashlib.sha256(raw).hexdigest(),role=role,event=descriptor[role],actions=actions))
report=dict(controllers=controllers,actions=proofs,choice_tree_report='music-cue2-verified.json',retained_capture_contract=dict(controller='82945a01:5:23',before_terminal_frame=59104,initial_mask=1,terminal_frame=59228,terminal_mask=3,original_start_tick=5266,meaning='Allowed choice update retains one active F5 authority age; bit1 is a null native branch, bit2 has playing media. New earned guards-room arming is a source-volume-backed earlier reconstruction, not recovered original callback/timing.'),limits=['No server timer is fitted to source-zero or first landmark.','Only authored bits1/2 exist; positive ending2f branch is not an extra exported bit. Raw secondary switches to2f056c5d, queues Stop_E_O with native DelayTime40000ms and resets State. This reachability is separate from actual server output and audible acceptance; no server40s timer.','Outro22 installed bank has two empty event objects and no streamed media; keep existing sequence lifecycle without claiming audible output.','Native wave announcement is a shared random family; do not choose a unique line or infer individual wave countdown from it.','Defense overlap remains conservative all-clear policy; F36 task definitions do not independently prove callback thresholds.'])
(ROOT/'music-review.json').write_text(json.dumps(report,indent=2)+'\n')
print(json.dumps(dict(actions=len(proofs),controllers=len(controllers))))
