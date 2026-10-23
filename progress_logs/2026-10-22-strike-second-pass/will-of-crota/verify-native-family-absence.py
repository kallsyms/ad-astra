#!/usr/bin/env python3
"""Check direct scoped placements too, including entries with no wire schema."""
from collections import Counter
import hashlib
import json
from pathlib import Path

source=Path('/home/nickgregory/d1-destination-core-20260926/strike-inventory-20261008/cosmo_portal_2-catalog.json')
catalog=json.loads(source.read_text())
found={}
for scene in catalog['scenario']['scenes']:
    if scene['map_bubble'] not in [0,9,10,11] or scene['state_index']!=0:
        continue
    for obj in catalog['objects']:
        if obj['tag'] not in scene['objects']:
            continue
        names={(s['key'],s['variant'],s['index']):s['name'] for s in obj['slots']}
        for placement in obj['placements']:
            if placement['map_bubble'] not in [-1,scene['map_bubble']]:
                continue
            for binding in placement['bindings']:
                if binding['variant'] not in [6,11,40]:
                    continue
                identity=binding['key'],binding['variant'],binding['index']
                found[identity]=dict(name=names[identity],binding=binding,object_tag=obj['tag'],map_bubble=scene['map_bubble'])
result=dict(source=str(source),source_sha256=hashlib.sha256(source.read_bytes()).hexdigest(),
            direct_placed_binding_counts=dict(Counter(str(i[1]) for i in found)),rows=list(found.values()),
            limit='All direct placed F6/F11/F40 in selected state0 maps, regardless of wire schemas; other scenarios and bank-native owners remain separate.')
Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/will-of-crota/native-family-direct-bindings.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(result))
