#!/usr/bin/env python3
"""Recheck all ordinary source population/presentation rows without server tables."""
from collections import Counter
import gzip
import hashlib
import json
from pathlib import Path
import struct

base = Path('/home/nickgregory/d1-destination-core-20260926/strike-inventory-20261008')
out = Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/will-of-crota')
catalog_file = base / 'cosmo_portal_2-catalog.json'
catalog = json.loads(catalog_file.read_text())
candidates_file = base / 'cosmo_portal_2-candidates.json'
candidates = json.loads(candidates_file.read_text())
scoped_maps = {0, 9, 10, 11}
mission_registries = {'7edbc161', '5485bb38', '74d68dd5', '63a7c9c8'}
rows = []
seen = set()
for scene in catalog['scenario']['scenes']:
    if scene['map_bubble'] not in scoped_maps or scene['state_index'] != 0:
        continue
    for sensor in scene['sensors']:
        if sensor['variant'] not in [1, 2, 5, 6, 11, 40]:
            continue
        identity = scene['map_bubble'], sensor['key'], sensor['variant'], sensor['index']
        if identity in seen:
            continue
        seen.add(identity)
        bindings = []
        for obj in catalog['objects']:
            if obj['tag'] not in scene['objects']:
                continue
            for placement in obj['placements']:
                if placement['map_bubble'] not in [-1, scene['map_bubble']]:
                    continue
                for binding in placement['bindings']:
                    if (binding['key'], binding['variant'], binding['index']) != identity[1:]:
                        continue
                    tag = binding['config_tag']
                    paths = list(base.glob(tag + '_ref-*.bin'))
                    if len(paths) != 1:
                        raise ValueError(f'missing/ambiguous source {tag}')
                    raw = paths[0].read_bytes()
                    digest = hashlib.sha256(raw).hexdigest()
                    if digest != catalog['sources'][tag]['sha256']:
                        raise ValueError(f'raw source hash mismatch {tag}')
                    row = dict(binding, config_sha256=digest, object=obj['tag'])
                    if binding['variant'] == 5:
                        row['sequence_resource'] = f'{struct.unpack_from(">I", raw, binding["descriptor_offset"]+0x44)[0]:08x}'
                    if binding['variant'] == 2:
                        offset = binding['descriptor_offset']
                        row.update(member_hash=f'{struct.unpack_from(">I", raw, offset+0x34)[0]:08x}',
                                   parent_registry=f'{struct.unpack_from(">I", raw, offset+0x44)[0]:08x}',
                                   parent_packed=f'{struct.unpack_from(">I", raw, offset+0x48)[0]:08x}',
                                   initial_authority='No allocated Enabled/generation is encoded by this definition view; server lifetime policy remains separate.')
                    bindings.append(row)
        candidate = None
        if sensor['variant'] == 1:
            for source_scene in candidates['scenes']:
                if source_scene['map_bubble'] == scene['map_bubble'] and source_scene['state_index'] == 0:
                    candidate = next((squad for squad in source_scene['squads'] if (squad['key'], squad['index']) == (sensor['key'], sensor['index'])), None)
        rows.append(dict(map_bubble=scene['map_bubble'], source_public=scene['public'],
                         scope='mission' if sensor['key'] in mission_registries else 'shared-public-or-ambient',
                         **sensor, bindings=bindings, candidate_definition=candidate))
result = dict(format_version=1, scenario='80cb8120', source_catalog_sha256=hashlib.sha256(catalog_file.read_bytes()).hexdigest(),
              source_candidates_sha256=hashlib.sha256(candidates_file.read_bytes()).hexdigest(),
              source_catalog_missing_tags=catalog['missing_tags'], maps=sorted(scoped_maps),
              counts=dict(Counter(str(row['variant']) for row in rows)),
              unique_counts=dict(Counter(str(row['variant']) for row in {(r['key'], r['variant'], r['index']): r for r in rows}.values())),
              mission_counts=dict(Counter(str(row['variant']) for row in rows if row['scope']=='mission')),
              rows=rows, limits=['Source rows and candidate tiers are identities/alternatives, not positive desired counts or remote activation policy.',
                                 'Local F5/F6/F11/F40 scanned independently of narrative name filters.',
                                 'Other destination maps and Taken/quest scenarios are outside the ordinary Director route; no candidate tier is combined into a count.',
                                 'No original retail Will of Crota server capture has been qualified here; the accepted native trial proves only its reviewed allocations and kills.'])
with gzip.open(out/'source-census.json.gz', 'wt') as stream:
    json.dump(result, stream, indent=2)
print(json.dumps({key:result[key] for key in ['counts','mission_counts','source_catalog_missing_tags']}))
