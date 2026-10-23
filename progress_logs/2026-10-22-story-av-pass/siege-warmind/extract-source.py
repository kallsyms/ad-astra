#!/usr/bin/env python3
"""Extract the scenario's explicit source closure with the existing package decoders."""
from pathlib import Path
import hashlib
import json
import os
import subprocess
import sys

SOURCE = Path('/tmp/d1-story-av-20261022/siege-warmind/source')
ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/siege-warmind')
sys.path.insert(0, str(SOURCE / 'tools'))
import package_sensor_catalog as catalog
from package_encounter_graph import export, inspect_tag
from verify_package_tag_blocks import verify

PACKAGES = Path('/home/nickgregory/d1-nexus-population-20261016/packages')
EXTRACTOR = ROOT.parent / 'last-array/audio/extractor'
TAGS = ROOT / 'source-tags'
TAGS.mkdir(exist_ok=True)
rounds = []
REUSED = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/restoration/source-tags')
loaded = {**catalog.load_tags(REUSED), **catalog.load_tags(ROOT.parent / "dark-within/source-tags"), **catalog.load_tags(ROOT.parent / "warmind/source-tags"), **catalog.load_tags(ROOT.parent / "last-array/source-tags")}


def extract(requested):
    global loaded
    requested = sorted(set(requested) - set(loaded))
    if not requested:
        return
    words = [f'{word:08x}' for word in requested]
    integrity = verify(PACKAGES, words)
    if integrity['issues']:
        raise ValueError(integrity['issues'])
    index = len(rounds)
    with (ROOT / f'source-extract-{index}.log').open('w') as log:
        subprocess.run([str(EXTRACTOR / 'tag_meta'), str(PACKAGES), '-v', 'd1_ttk', '-p', 'ps3',
                        '--extract-dir', str(TAGS), *['0x' + word for word in words]],
                       cwd=EXTRACTOR, env=dict(os.environ, LD_LIBRARY_PATH=str(EXTRACTOR)),
                       stdout=log, stderr=log, check=True)
    loaded.update(catalog.load_tags(TAGS))
    absent = set(requested) - set(loaded)
    if absent:
        raise ValueError(f'Extraction omitted {absent}')
    rounds.append(dict(requested=words, integrity=integrity))


scenario_tag = 0x80cb8101
extract([scenario_tag])
scenario = catalog.parse_scenario(loaded[scenario_tag][1])
extract([int(row['entry_tag'], 16) for row in scenario['states']])
entries = [catalog.parse_scene_entry(loaded[int(row['entry_tag'], 16)][1]) for row in scenario['states']]
extract([int(row['resource_list'], 16) for row in entries])
object_tags = {int(word, 16) for entry in entries
               for group in catalog.parse_resource_list(loaded[int(entry['resource_list'], 16)][1]) for word in group}
extract(object_tags)
for attempt in range(12):
    result = catalog.build_catalog(loaded, object_tags)
    if not result['missing_tags']:
        break
    extract([int(word, 16) for word in result['missing_tags']])
else:
    raise ValueError('Explicit catalog closure did not converge')
scenes = []
for state in scenario['states']:
    scene = catalog.scene_objects(loaded, int(state['entry_tag'], 16))
    scenes.append({**state, **scene})
    scenes[-1]['sensors'] = catalog.scene_roster(result, scene['objects'], scene['map_bubble'], scene['object_groups'])
result['scenario'] = dict(tag=f'{scenario_tag:08x}', name=scenario['name'], scenes=scenes)
graph = export(result, loaded)
selected = [row for row in graph['controllers'] if row['variant'] in [1, 2, 3, 29, 40]]
requested = {int(row['config_tag'], 16) for row in selected}
requested |= {int(row['squad_definition'], 16) for row in selected if row.get('squad_definition')}
extract(requested)
parsed = []
for word in sorted(requested):
    item, edges = inspect_tag(word, loaded[word])
    item['decoded_edges'] = [dict(target=f'{target:08x}', role=role, source_offset=offset)
                             for target, role, offset in edges]
    parsed.append(item)
(ROOT / 'source-catalog.json').write_text(json.dumps(result, indent=2) + '\n')
(ROOT / 'encounter-graph.json').write_text(json.dumps(export(result, loaded), indent=2) + '\n')
(ROOT / 'source-closure.json').write_text(json.dumps(dict(
    controllers=selected, definitions=parsed,
    limits=['Full scenario scopes retained; source membership and placements do not establish activation/allocation/visibility/death.',
            'Public/ambient/variant classification and mission producer policy are reviewed separately.']), indent=2) + '\n')
used_integrity = verify(PACKAGES, [f'{word:08x}' for word in requested])
if used_integrity['issues']:
    raise ValueError(used_integrity['issues'])
(ROOT / 'source-definition-integrity.json').write_text(json.dumps(used_integrity, indent=2) + '\n')
manifest = Path('/home/nickgregory/d1-destination-core-20260926/manifest-package-report.json')
(ROOT / 'source-integrity.json').write_text(json.dumps(dict(
    manifest_report_sha256=hashlib.sha256(manifest.read_bytes()).hexdigest(), rounds=rounds), indent=2) + '\n')
print(json.dumps(dict(extracted_tags=len(loaded), rounds=len(rounds), definitions=len(parsed),
                     squads=sum(item['class_id'] == '808012d9' for item in parsed))))
