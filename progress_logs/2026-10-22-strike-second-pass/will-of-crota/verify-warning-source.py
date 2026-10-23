#!/usr/bin/env python3
"""Bounded raw-definition check; no script or runtime expectations as input."""
import hashlib
import json
from pathlib import Path
import struct

base = Path('/home/nickgregory/d1-destination-core-20260926/strike-inventory-20261008')
catalog = json.loads((base/'cosmo_portal_2-catalog.json').read_text())
out = Path('/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/assets/will-of-crota')

def raw(tag):
    files = list(base.glob(tag+'_ref-*.bin'))
    if len(files) != 1:
        raise ValueError('missing/ambiguous original tag '+tag)
    data = files[0].read_bytes()
    digest = hashlib.sha256(data).hexdigest()
    if digest != catalog['sources'][tag]['sha256']:
        raise ValueError('source catalogue hash differs '+tag)
    return data, digest

rows = []
for tag, key, index in [('80cc3d3c', '63a7c9c8', 9), ('80cc3d2d', '7edbc161', 25)]:
    data, digest = raw(tag)
    root = 404
    word = lambda off: struct.unpack_from('>I', data, root+off)[0]
    count, relative = word(0x4c), word(0x50)
    references = []
    for number in range(count):
        offset = root+0x60+relative+8*number
        registry, packed = struct.unpack_from('>II', data, offset)
        references.append(dict(offset=offset, registry=f'{registry:08x}', packed=f'{packed:08x}', family=packed>>24, index=packed&0x00ffffff))
    rows.append(dict(key=f'{key}:5:{index}', config_tag=tag, config_sha256=digest, component_root=root,
                     sequence_resource=f'{word(0x44):08x}', duration_seconds=struct.unpack_from('>f',data,root+0x48)[0],
                     mode=data[root+0x54], prerequisites_count=count, prerequisite_relative=relative, prerequisites=references))
# The reference-array address is relative to the same definition's +0x60
# field. It resolves to a source bubble owner, not a prior speech sequence.
assert rows[0]['prerequisites'] == [dict(offset=528, registry='63a7c9c8', packed='37000018', family=55, index=24)]
for obj in catalog['objects']:
    names = {(slot['key'],slot['variant'],slot['index']):slot['name'] for slot in obj['slots']}
    for placement in obj['placements']:
        for binding in placement['bindings']:
            if (binding['key'],binding['variant'],binding['index']) != ('63a7c9c8',55,24):
                continue
            data, digest = raw(binding['config_tag'])
            rows[0]['prerequisite_owner'] = dict(object_tag=obj['tag'], name=names[('63a7c9c8',55,24)],
                placement_map=placement['map_bubble'], config_sha256=digest, **binding)
assert rows[0]['mode'] == 1 and rows[1]['mode'] == 0 and rows[1]['prerequisites_count'] == 0
result = dict(source_catalog_sha256=hashlib.sha256((base/'cosmo_portal_2-catalog.json').read_bytes()).hexdigest(), rows=rows,
              limits=['Native mode1 and F55 dome_c ownership are preserved. Exact runtime activation callback remains unrecovered.',
                      'No speech predecessor/F5/F58 chain appears in this prerequisite array; this is not a proof that every native runtime predicate is known.',
                      'Resource/action/subtitle identity is joined separately from the immutable complete catalogue bundle; no new audio match is promoted.'])
(out/'warning-source-proof.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(result,indent=2))
