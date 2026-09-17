#!/usr/bin/env python3
"""Statically inventory D1 PS3 1.24 placed-resource slots and sensor schemas.

Consumes ignored tiger-pkg extracts, never connects to RPCS3 or changes a server.
Package inventories describe possible resources, not authoritative mission state.
"""
import argparse
from collections import Counter
import hashlib
import json
from pathlib import Path
import re
import struct

ABSENT = 0xffffffff
OBJECT_CLASS = 0x8080076e
CONFIG_CLASS = 0x80800861
INDIRECT_CLASS = 0x808003f6


def fnv1(text):
    """D1 authored-name hash: multiply then XOR, with no case normalization."""
    value = 0x811c9dc5
    for byte in text.encode('utf-8'):
        value = ((value * 0x01000193) & 0xffffffff) ^ byte
    return f'{value:08x}'


def word(blob, offset):
    if offset < 0 or offset + 4 > len(blob):
        raise ValueError(f'word outside tag at {offset:#x}')
    return struct.unpack_from('>I', blob, offset)[0]


def array(blob, offset, element_class, stride):
    count = word(blob, offset)
    relative = word(blob, offset + 4)
    if count > 32768:
        raise ValueError('array count exceeds slot bound')
    if count == 0 and relative == 0:
        return []
    header = offset + 4 + struct.unpack('>i', struct.pack('>I', relative))[0]
    if (word(blob, header - 4) != 0x80800184 or word(blob, header) != count
            or word(blob, header + 4) != element_class
            or word(blob, header + 8) or word(blob, header + 12)):
        raise ValueError(f'invalid array header at {header:#x}')
    start = header + 16
    if start + count * stride > len(blob):
        raise ValueError('array exceeds tag')
    return [start + i * stride for i in range(count)]


def name_at(blob, field):
    relative = struct.unpack('>i', struct.pack('>I', word(blob, field)))[0]
    if relative == 0:
        return ''
    start = field + relative
    if not 0 <= start < len(blob):
        raise ValueError('name pointer outside tag')
    end = blob.find(b'\0', start, min(len(blob), start + 4096))
    if end < 0:
        raise ValueError('unterminated authored name')
    name = blob[start:end].decode('utf-8')
    if any(ord(c) < 32 for c in name):
        raise ValueError('control byte in authored name')
    return name


def parse_object(blob):
    if word(blob, 0) != len(blob):
        raise ValueError('expected raw tag with its D1 size prefix')
    key = f'{word(blob, 8):08x}'
    slots = []
    for index, offset in enumerate(array(blob, 0x10, 0x808007d3, 8)):
        kind = word(blob, offset)
        if kind & 0xffffff or kind >> 24 > 126:
            raise ValueError('invalid slot family')
        name = name_at(blob, offset + 4)
        slots.append(dict(key=key, variant=kind >> 24, index=index,
                          name=name, name_fnv1=fnv1(name)))
    phase_names = {}
    for slot in slots:
        if slot['variant'] == 60 and slot['name']:
            phase_names.setdefault(slot['name_fnv1'], []).append(slot['name'])
    placements = []
    for offset in array(blob, 0x1c, 0x808005e9, 24):
        placements.append(dict(
            map_bubble=struct.unpack('>i', struct.pack('>I', word(blob, offset)))[0],
            phase_hash=f'{word(blob, offset + 4):08x}',
            phase_names=sorted(set(phase_names.get(f'{word(blob, offset + 4):08x}', []))),
            parent_tag=f'{word(blob, offset + 12):08x}',
            placed_tags=[f'{word(blob, p):08x}' for p in array(blob, offset + 16, 0x80804222, 4)]))
    return dict(key=key, slots=slots, placements=placements)


def descriptors(blob, tag, slots):
    """Scan aligned descriptor candidates, accepting only complete declared keys.

    These two descriptor-prefix forms are validated against saved live D1
    registries. Matching the self tag/size alone also matches internal relocation
    records, so require the exact family/index and plausible schema handles.
    """
    result = []
    for offset in range(0, len(blob) - 63, 4):
        if word(blob, offset) != tag or word(blob, offset + 4) not in (0x3c, 0x40):
            continue
        component = word(blob, offset + 8)
        packed = word(blob, offset + 40)
        ident = (f'{word(blob, offset + 36):08x}', packed >> 24, packed & 0xffff)
        sense, auth = word(blob, offset + 56), word(blob, offset + 60)
        if (ident not in slots or packed & 0x00ff0000 or component >> 16 != 0x8080
                or any(v != ABSENT and v >> 16 != 0x8080 for v in (sense, auth))):
            continue
        result.append(dict(key=ident[0], variant=ident[1], index=ident[2],
                           config_tag=f'{tag:08x}', descriptor_offset=offset,
                           component_class=f'{component:08x}',
                           map_bubble=struct.unpack('>i', blob[offset+44:offset+48])[0],
                           sense_schema=None if sense == ABSENT else f'{sense:08x}',
                           auth_schema=None if auth == ABSENT else f'{auth:08x}'))
    return result


def load_tags(directory):
    tags = {}
    for path in sorted(directory.glob('*.bin')):
        match = re.match(r'([0-9a-f]{8})_ref-([0-9a-f]{8})_', path.name, re.I)
        if not match:
            continue
        tag, cls = (int(v, 16) for v in match.groups())
        blob = path.read_bytes()
        if tag in tags and tags[tag][:2] != (cls, blob):
            raise ValueError(f'conflicting revisions of tag {tag:08x}')
        tags[tag] = cls, blob, path.name
    return tags


def build_catalog(tags, selected):
    objects = []
    for tag, (cls, blob, _) in sorted(tags.items()):
        if cls != OBJECT_CLASS or selected and tag not in selected:
            continue
        obj = parse_object(blob)
        obj.update(tag=f'{tag:08x}', sha256=hashlib.sha256(blob).hexdigest())
        objects.append(obj)
    if selected - {int(o['tag'], 16) for o in objects}:
        raise ValueError('requested object tag missing or wrong class')
    if not objects:
        raise ValueError('no D1 object tables found')
    slots = {(s['key'], s['variant'], s['index']) for o in objects for s in o['slots']}
    desc = []
    # Retain source tags. The same key can be reused in another activity;
    # there is deliberately no global key -> one object simplification.
    for tag, (cls, blob, _) in sorted(tags.items()):
        if cls == CONFIG_CLASS:
            desc.extend(descriptors(blob, tag, slots))
    desc_by_tag = {}
    for row in desc:
        desc_by_tag.setdefault(row['config_tag'], []).append(row)
    missing = set()
    sources = {}

    def record_source(tag):
        cls, blob, filename = tags[tag]
        sources[f'{tag:08x}'] = dict(class_id=f'{cls:08x}', filename=filename,
                                    sha256=hashlib.sha256(blob).hexdigest())

    for row in desc:
        record_source(int(row['config_tag'], 16))
    for obj in objects:
        record_source(int(obj['tag'], 16))
        declared = {(s['key'], s['variant'], s['index']) for s in obj['slots']}
        for placement in obj['placements']:
            placement['bindings'] = []
            for value in placement['placed_tags']:
                tag = int(value, 16)
                entry = tags.get(tag)
                if entry is None:
                    missing.add(value)
                    continue
                cls, blob, _ = entry
                record_source(tag)
                if cls == INDIRECT_CLASS:
                    # Only the direct 48-byte root form was verified. Other
                    # component chains need an explicit reader, not a guess.
                    if len(blob) != 48 or word(blob, 0) != 48:
                        placement.setdefault('unsupported_tags', []).append(value)
                        continue
                    target = word(blob, 12)
                elif cls == CONFIG_CLASS:
                    target = tag
                else:
                    placement.setdefault('unsupported_tags', []).append(value)
                    continue
                if target == ABSENT:
                    continue
                if target not in tags:
                    missing.add(f'{target:08x}')
                    continue
                for row in desc_by_tag.get(f'{target:08x}', []):
                    if (row['key'], row['variant'], row['index']) in declared:
                        placement['bindings'].append(dict(placed_tag=value, **row))
            parent = placement['parent_tag']
            if parent != 'ffffffff':
                # Parent object-list composition is not decoded by this probe.
                placement['parent_expanded'] = False
                if int(parent, 16) not in tags:
                    missing.add(parent)
    return dict(format_version=1, game='Destiny PS3 1.24',
                scope='Declared slots and directly resolved placements; parent composition and activity/state selection remain unresolved.',
                objects=objects, descriptors=desc, sources=sources, missing_tags=sorted(missing),
                summary=dict(objects=len(objects), declared_slots=sum(len(o['slots']) for o in objects),
                             descriptors=len(desc),
                             families=dict(sorted(Counter(s['variant'] for o in objects for s in o['slots']).items()))))


def compare_live(catalog, live):
    names = {}
    for obj in catalog['objects']:
        for row in obj['slots']:
            names.setdefault((row['key'], row['variant'], row['index']), set()).add(row['name'])
    schemas = {}
    for row in catalog['descriptors']:
        ident = row['key'], row['variant'], row['index']
        schemas.setdefault(ident, set()).add((row['sense_schema'], row['auth_schema']))
    rows = []
    for row in live['sensors']:
        ident = row['key'], row['variant'], row['index']
        candidates = schemas.get(ident, set())
        pair = row['sense_schema'], row['auth_schema']
        status = ('out_of_scope' if ident not in names else 'missing_descriptor' if not candidates
                  else 'ambiguous_schema' if len(candidates) != 1
                  else 'matched' if pair in candidates else 'schema_mismatch')
        rows.append(dict(key=ident[0], variant=ident[1], index=ident[2], status=status,
                         names=sorted(names.get(ident, [])), sense_schema=pair[0], auth_schema=pair[1]))
    return dict(counts=dict(Counter(r['status'] for r in rows)), sensors=rows)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tags', type=Path, required=True, help='Flat directory of raw tiger-pkg tag_meta extracts')
    parser.add_argument('--object', action='append', default=[], help='Restrict object tag (hex); repeatable')
    parser.add_argument('--live', type=Path, action='append', default=[], help='Saved read-only sensor catalog to compare')
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    result = build_catalog(load_tags(args.tags), {int(v, 16) for v in args.object})
    result['comparisons'] = {p.name: compare_live(result, json.loads(p.read_text())) for p in args.live}
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(dict(summary=result['summary'], missing_tags=result['missing_tags'],
                         comparisons={k: v['counts'] for k, v in result['comparisons'].items()})))


if __name__ == '__main__':
    main()
