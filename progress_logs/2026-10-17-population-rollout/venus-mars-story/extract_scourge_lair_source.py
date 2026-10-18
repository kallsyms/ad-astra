"""Extract the exact Scourge lower-room boundary; no activation inferred."""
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
from package_encounter_graph import firing_area_resources, parse_ai_policies
from package_collectibles import component_root

tags = package.load_tags(args.tags)
obj = package.parse_object(tags[0x80fe14ec][1])
catalog = package.build_catalog(tags, {0x80fe14ec})
slots = {(row['variant'], row['index']): row for row in obj['slots']}
bindings = [row for source in catalog['objects'] for placement in source['placements'] for row in placement['bindings']]
trigger = next(row for row in bindings if row['variant'] == 29 and row['index'] == 22)
trigger_tag = int(trigger['config_tag'], 16)
trigger_blob = tags[trigger_tag][1]
trigger_offset = trigger['descriptor_offset']
ref_offsets = package.array(trigger_blob, trigger_offset + 0x44, 0x808004b1, 8)
references = [f'{package.word(trigger_blob, at):08x}:{package.word(trigger_blob, at+4)>>24}:{package.word(trigger_blob, at+4)&0xffffff}' for at in ref_offsets]
assert references == ['993ee7f8:58:44']
resources = {}
def retain(tag, offset, size):
    blob = tags[tag][1]
    entry = resources.setdefault(f'{tag:08x}', {'tag':f'{tag:08x}', 'sha256':hashlib.sha256(blob).hexdigest(), 'size':len(blob), 'spans':[]})
    entry['spans'].append({'offset':offset, 'hex':blob[offset:offset+size].hex()})
retain(trigger_tag, trigger_offset, 0x50)
for at in ref_offsets:
    retain(trigger_tag, at, 8)
volume_source = None
area_source = None
for tag, (cls, blob, _) in tags.items():
    if cls != package.CONFIG_CLASS:
        continue
    component, root = component_root(blob)
    if len(blob) >= 0x40 and package.word(blob, 0x38) == 0x80800937:
        for volume in parse_volumes(blob):
            if volume['key'] == references[0]:
                volume_source = {'config_tag':f'{tag:08x}', **volume}
                retain(tag, volume['offset'], 240)
    elif component == 0x80800633:
        areas = firing_area_resources(blob, root)
        sets = [row for row in areas['sets'] if row['key'] in ('993ee7f8:42:49', '993ee7f8:42:56')]
        if sets:
            selected_areas = {member['area'] for row in sets for member in row['members'] if 'area' in member}
            area_source = {'config_tag':f'{tag:08x}', 'sets':sets, 'areas':[row for row in areas['areas'] if row['key'] in selected_areas], 'sha256':hashlib.sha256(blob).hexdigest()}
assert volume_source and area_source
ai_binding = next(row for row in bindings if row['variant'] == 3 and row['index'] == 0)
ai_tag = int(ai_binding['config_tag'], 16)
ai = parse_ai_policies(tags[ai_tag][1], ai_binding['descriptor_offset'])
policies = [row for row in ai['policies'] if row['row'] in (4, 6)]
selected = []
for index in (5, 14):
    binding = next(row for row in bindings if row['variant'] == 1 and row['index'] == index)
    config_tag = int(binding['config_tag'],16)
    definition_tag = package.word(tags[config_tag][1], binding['descriptor_offset']+0x44)
    selected.append({'name':slots[1,index]['name'], **binding, 'definition_tag':f'{definition_tag:08x}', 'definition_sha256':hashlib.sha256(tags[definition_tag][1]).hexdigest()})
print(json.dumps({'format_version':1, 'activity':'scourge-of-winter', 'scenario':'80fe0079', 'source_scope':'exact lower-room trigger and selected optional routes; source does not recover retail assignment/counts', 'trigger':{'name':slots[29,22]['name'], **trigger, 'source_resources':references, 'reference_offsets':ref_offsets}, 'volume':volume_source, 'ai':{'config_tag':f'{ai_tag:08x}', **ai_binding, 'policies':policies}, 'firing_areas':area_source, 'selected_squads':selected, 'resources':list(resources.values()), 'limits':['Trigger geometry is not a player landing.', 'AI row availability is authored; squad assignment and one actor per category are reconstruction.', 'No other lair cohort, native activation, native clear or retail population completeness is inferred.']}, indent=2))
