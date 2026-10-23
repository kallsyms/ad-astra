#!/usr/bin/env python3
"""Verify the exact Patrol/Restoration world-resource join from installed tags."""
from pathlib import Path
import hashlib
import json
import os
import shutil
import subprocess
import sys

ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/steppes-monitor-ambushes')
SOURCE = Path('/tmp/d1-story-av-20261022/steppes-monitor-ambushes/source')
sys.path.insert(0, str(SOURCE / 'tools'))
import package_sensor_catalog as package
from verify_package_tag_blocks import verify

PACKAGES = Path('/home/nickgregory/d1-nexus-population-20261016/packages')
EXTRACTOR = ROOT / 'extractor'
EXTRACTOR.mkdir(exist_ok=True)
for name in ('tag_meta', 'liblinoodle3.so', 'oo2core_3_win64.dll'):
    shutil.copy2(Path('/tmp/d1-audio-rollout-20261022/strikes-all/extractor') / name, EXTRACTOR / name)
TAGS = ROOT / 'runtime-source-tags'
TAGS.mkdir(exist_ok=True)
prior = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/restoration/source-tags')
tags = package.load_tags(prior)
tags.update(package.load_tags(TAGS))
rounds = []


def extract(ids):
    requested = sorted(set(ids) - set(tags))
    if not requested:
        return
    words = [f'{tag:08x}' for tag in requested]
    integrity = verify(PACKAGES, words)
    assert not integrity['issues']
    with (ROOT / f'runtime-source-extract-{len(rounds)}.log').open('w') as log:
        subprocess.run([str(EXTRACTOR / 'tag_meta'), str(PACKAGES), '-v', 'd1_ttk', '-p', 'ps3',
                        '--extract-dir', str(TAGS), *['0x' + tag for tag in words]],
                       cwd=EXTRACTOR, env=dict(os.environ, LD_LIBRARY_PATH=str(EXTRACTOR)),
                       stdout=log, stderr=log, check=True)
    tags.update(package.load_tags(TAGS))
    assert not set(requested) - set(tags)
    rounds.append(dict(requested=words, integrity=integrity))


extract([0x80cca6a0, 0x80ccb16a])
scenario = package.parse_scenario(tags[0x80cca6a0][1])
state = next(x for x in scenario['states'] if x['state_hash'] == '15adf7d2')
assert state['entry_tag'] == '80ccb16a' and state['state_index'] == 0
entry = package.parse_scene_entry(tags[0x80ccb16a][1])
assert entry['map_bubble'] == 7
extract([int(entry['resource_list'], 16)])
groups = package.parse_resource_list(tags[int(entry['resource_list'], 16)][1])
extract([int(tag, 16) for tag in groups[1]])
world_objects = [(tag, package.parse_object(tags[int(tag, 16)][1])) for tag in groups[1]]
matching = [(tag, obj) for tag, obj in world_objects if obj['key'] == 'd7f68da0']
assert len(matching) == 1
runtime_object_tag, source_object = matching[0]
configs = []
for tag, index, volume in ((0x80ccaa75, 63, 188), (0x80ccaa74, 61, 141)):
    blob = tags[tag][1]
    descriptor = next(x for x in package.descriptors(blob, tag,
        {(s['key'], s['variant'], s['index']) for s in source_object['slots']})
        if x['key'] == 'd7f68da0' and x['variant'] == 28 and x['index'] == index)
    offset = descriptor['descriptor_offset'] + 0x44
    assert package.word(blob, offset) == 0xd7f68da0
    assert package.word(blob, offset + 4) == 0x3a000000 | volume
    configs.append(dict(**descriptor, sha256=hashlib.sha256(blob).hexdigest(),
                        volume=f'd7f68da0:58:{volume}', source_reference_offset=offset))
object_configs = []
for placement in source_object['placements']:
    if placement['map_bubble'] in (-1, 7):
        extract([int(tag, 16) for tag in placement['placed_tags']])
        object_configs.extend(placement['placed_tags'])
volume_config = tags[0x80ccaa4d][1]
indirect = []
for tag in object_configs:
    cls, blob, _ = tags[int(tag, 16)]
    if cls == package.INDIRECT_CLASS and len(blob) == 48 and package.word(blob, 12) == 0x80ccaa4d:
        indirect.append(dict(tag=tag, sha256=hashlib.sha256(blob).hexdigest(), target='80ccaa4d'))
assert len(indirect) == 1
for _ in range(4):
    runtime_catalog = package.build_catalog(tags, {int(runtime_object_tag, 16)})
    if not runtime_catalog['missing_tags']:
        break
    extract([int(tag,16) for tag in runtime_catalog['missing_tags']])
assert not runtime_catalog['missing_tags']
runtime_bindings = [binding for obj in runtime_catalog['objects'] for placement in obj['placements']
                    if placement['map_bubble'] in (-1, 7) for binding in placement['bindings']
                    if binding['key'] == 'd7f68da0' and
                    (binding['variant'], binding['index']) in ((28, 63), (28, 61), (1, 30), (1, 46), (3, 31), (3, 47))]
assert len(runtime_bindings) == 6
for config in configs:
    assert any(binding['variant'] == 28 and binding['index'] == config['index'] and
               binding['config_tag'] == config['config_tag'] for binding in runtime_bindings)
integrity = verify(PACKAGES, [runtime_object_tag, '80ccaa75', '80ccaa74', '80ccaa4d', '80cca835'])
assert not integrity['issues']
report = dict(
    format_version=1,
    runtime=dict(catalog='patrol_world', scenario='80cca6a0', state=state, entry=entry, object_groups=groups),
    original=dict(catalog='restoration', scenario='80cb802b', scene='ae426d94'),
    original_object=dict(tag='80cc2fbf', sha256=hashlib.sha256(tags[0x80cc2fbf][1]).hexdigest()),
    runtime_object=dict(tag=runtime_object_tag, sha256=hashlib.sha256(tags[int(runtime_object_tag,16)][1]).hexdigest()),
    monitors=configs, volume_indirection=indirect,
    volume_container=dict(tag='80ccaa4d', sha256=hashlib.sha256(volume_config).hexdigest()),
    runtime_bindings=runtime_bindings, binding_integrity=integrity,
    new_extraction=rounds,
    limits='Different scenario objects explicitly place the same complete monitor/config/volume resources. '
           'These identities establish this narrow cross-scenario binding. '
           'They do not transfer another scenario state or recover its server scheduling callback.')
(ROOT / 'runtime-source-join-v2.json').write_text(json.dumps(report, indent=2) + '\n')
print(json.dumps(dict(monitors=len(configs), runtime_object=report['runtime_object'],
                     new_extraction_rounds=len(rounds), runtime_state=state['state_hash'])))
