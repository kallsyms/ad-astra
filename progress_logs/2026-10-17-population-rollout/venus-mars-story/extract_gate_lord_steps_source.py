"""Pin the two ordinary Gate Lord ascent trigger/AI scopes; no landing inferred."""
import argparse
import hashlib
import json
from pathlib import Path
import sys

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--tools', required=True, type=Path)
parser.add_argument('--tags', required=True, type=Path)
args = parser.parse_args()
sys.path.insert(0, str(args.tools))
import package_sensor_catalog as package
from package_trigger_volumes import parse_volumes
from package_encounter_graph import firing_area_resources, parse_ai_policies, sensor_reference
from package_collectibles import component_root

tags = package.load_tags(args.tags)
object_tag = next(tag for tag, (cls, blob, _) in tags.items() if cls == package.OBJECT_CLASS and package.parse_object(blob)['key'] == 'e2e79d8e')
obj = package.parse_object(tags[object_tag][1])
catalog = package.build_catalog(tags, {object_tag})
slots = {(row['variant'], row['index']):row for row in obj['slots']}
bindings = [row for source in catalog['objects'] for placement in source['placements'] for row in placement['bindings']]
resources = {}
def retain(tag, offset, size):
    blob = tags[tag][1]
    entry = resources.setdefault(f'{tag:08x}', {'tag':f'{tag:08x}', 'sha256':hashlib.sha256(blob).hexdigest(), 'size':len(blob), 'spans':[]})
    entry['spans'].append({'offset':offset, 'hex':blob[offset:offset+size].hex()})
triggers = []
volume_keys = set()
for index in (65,63):
    binding = next(row for row in bindings if row['variant'] == 29 and row['index'] == index)
    tag = int(binding['config_tag'],16)
    blob = tags[tag][1]
    root = binding['descriptor_offset']
    refs = list(package.array(blob, root+0x44, 0x808004b1,8))
    references = [sensor_reference(blob, at) for at in refs]
    assert len(references) == 1
    volume_keys.update(references)
    retain(tag,root,0x50)
    for at in refs: retain(tag,at,8)
    triggers.append({'name':slots[29,index]['name'], **binding, 'source_resources':references, 'reference_offsets':refs})
volumes = []
area_source = None
for tag,(cls,blob,_) in tags.items():
    if cls != package.CONFIG_CLASS: continue
    component,root = component_root(blob)
    if len(blob)>=0x40 and package.word(blob,0x38)==0x80800937:
        for volume in parse_volumes(blob):
            if volume['key'] in volume_keys or volume['key'] == 'd6817c89:58:33':
                volumes.append({'config_tag':f'{tag:08x}', **volume})
                retain(tag,volume['offset'],240)
    elif component==0x80800633:
        geometry=firing_area_resources(blob,root)
        selected=[row for row in geometry['sets'] if row['key'] in ('e2e79d8e:42:126','e2e79d8e:42:127','e2e79d8e:42:128')]
        if selected:
            assert all('unresolved' not in member for row in selected for member in row['members'])
            area_keys={member['area'] for row in selected for member in row['members']}
            area_source={'config_tag':f'{tag:08x}', 'sha256':hashlib.sha256(blob).hexdigest(), 'sets':selected, 'areas':[row for row in geometry['areas'] if row['key'] in area_keys]}
assert volume_keys <= {row['key'] for row in volumes} and area_source
ai_binding=next(row for row in bindings if row['variant']==3 and row['index']==1)
ai_tag=int(ai_binding['config_tag'],16)
ai=parse_ai_policies(tags[ai_tag][1],ai_binding['descriptor_offset'])
selected=[]
for index in (34,35):
    binding=next(row for row in bindings if row['variant']==1 and row['index']==index)
    tag=int(binding['config_tag'],16)
    definition=package.word(tags[tag][1],binding['descriptor_offset']+0x44)
    selected.append({'name':slots[1,index]['name'], **binding, 'definition_tag':f'{definition:08x}', 'definition_sha256':hashlib.sha256(tags[definition][1]).hexdigest()})
print(json.dumps({'format_version':1, 'activity':'eye-of-a-gate-lord', 'scenario':'80fe009c', 'object_tag':f'{object_tag:08x}', 'triggers':triggers, 'volumes':volumes, 'ai':{**ai_binding,'policies':[row for row in ai['policies'] if row['row'] in (15,16)]}, 'firing_areas':area_source, 'selected_squads':selected, 'resources':list(resources.values()), 'limits':['Overlapping source volumes earn their cohorts independently; no mid-before-top requirement.', 'Category/AI identities and geometry are source facts; counts and assignment to guide-supported ascent timing are reconstruction.', 'Source volumes/AI areas do not establish player support or safe landing coordinates.', 'Summit arrival does not retire support; later actual pillar summon does.']},indent=2))
