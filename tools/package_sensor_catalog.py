#!/usr/bin/env python3
"""Statically inventory D1 PS3 1.24 placed-resource slots and sensor schemas.

Consumes ignored tiger-pkg extracts, never connects to RPCS3 or changes a server.
Package inventories describe possible resources, not authoritative mission state.
"""
import argparse
import copy
from collections import Counter
import hashlib
import json
from pathlib import Path
import re
import struct

from json_artifact import read_bytes, read_json, write_json

ABSENT = 0xffffffff
OBJECT_CLASS = 0x8080076e
CONFIG_CLASS = 0x80800861
INDIRECT_CLASS = 0x808003f6
SCENE_ENTRY_CLASS = 0x808008f0


def parse_scenario(blob):
    """PS3 scenario_client: named bubble states, each with a resource entry.

    File type 0x80 has no stable 8080 class. Validate its nested array classes
    instead of selecting arbitrary tags by their filename/reference alone.
    """
    if word(blob, 0) != len(blob):
        raise ValueError('scenario size mismatch')
    states = []
    for group in array(blob, 0x34, 0x8080060c, 12):
        for state_index, offset in enumerate(array(blob, group + 4, 0x808006a8, 60)):
            states.append(dict(bubble_hash=f'{word(blob, group):08x}',
                               state_index=state_index,
                               public=bool(blob[offset + 12]),
                               state_hash=f'{word(blob, offset + 4):08x}',
                               entry_tag=f'{word(blob, offset + 52):08x}'))
    return dict(name=name_at(blob, 0x28), states=states)


def parse_scene_entry(blob):
    if word(blob, 0) != len(blob):
        raise ValueError('scene entry size mismatch')
    return dict(name=name_at(blob, 4), scenario_hash=f'{word(blob, 8):08x}',
                map_bubble=word(blob, 12), resource_list=f'{word(blob, 16):08x}')


def parse_resource_list(blob):
    if word(blob, 0) != len(blob):
        raise ValueError('resource list size mismatch')
    return [[f'{word(blob, p):08x}' for p in array(blob, field, 0x808040d3, 4)]
            for field in (4, 12, 20)]


def scene_objects(tags, entry_tag):
    """Resolve a single authored state, never union unrelated activity aliases."""
    cls, blob, _ = tags[entry_tag]
    if cls != SCENE_ENTRY_CLASS:
        raise ValueError('not a scene resource entry')
    entry = parse_scene_entry(blob)
    groups = parse_resource_list(tags[int(entry['resource_list'], 16)][1])
    objects = []
    for group in groups:
        for tag in group:
            if tags[int(tag, 16)][0] != OBJECT_CLASS:
                raise ValueError(f'resource {tag} is not an object table')
            if tag not in objects:
                objects.append(tag)
    return dict(**entry, entry_tag=f'{entry_tag:08x}', object_groups=groups, objects=objects)


def scene_roster(catalog, object_tags, map_bubble=None, object_groups=None):
    """Deduplicate placed sensors; schemas must agree across all bindings."""
    objects = {o['tag']: o for o in catalog['objects']}
    rows = {}
    for tag in object_tags:
        obj = objects[tag]
        names = {(s['key'], s['variant'], s['index']): s['name'] for s in obj['slots']}
        for placement in obj['placements']:
            if map_bubble is not None and placement['map_bubble'] not in (-1, map_bubble):
                continue
            if placement.get('unsupported_tags'):
                raise ValueError(f'unresolved placement in {tag}')
            for binding in placement['bindings']:
                if not binding['auth_schema'] and not binding['sense_schema']:
                    continue
                ident = binding['key'], binding['variant'], binding['index']
                pair = binding['sense_schema'], binding['auth_schema']
                row = dict(key=ident[0], variant=ident[1], index=ident[2],
                           name=names[ident], sense_schema=pair[0], auth_schema=pair[1],
                           global_placement=placement['map_bubble'] == -1)
                if 'object_token' in binding:
                    row['object_token'] = binding['object_token']
                if object_groups is not None:
                    row['resource_groups'] = [i for i, group in enumerate(object_groups) if tag in group]
                if ident in rows:
                    previous = rows[ident]
                    if {k: v for k, v in previous.items() if k != 'resource_groups'} != {k: v for k, v in row.items() if k != 'resource_groups'}:
                        raise ValueError(f'conflicting sensor bindings: {ident}')
                    if object_groups is not None:
                        row['resource_groups'] = sorted(set(previous['resource_groups']) | set(row['resource_groups']))
                rows[ident] = row
    return list(rows.values())


def retain_primary_dependencies(selected, complete):
    """Keep a selected mission roster plus every declared primary resource.

    Registry selection is a policy aid, not a package loading boundary. A
    directly declared group0 object can contain startup dependencies outside
    the mission registry. Keep those bindings without importing group1 world
    populations or inventing activation commands.
    """
    if selected.get('format_version') != 1:
        raise ValueError('unsupported selected runtime catalog')
    authored = complete['scenario']
    if any(selected['scenario'].get(field) != authored.get(field)
           for field in ('tag', 'name')):
        raise ValueError('selected runtime scenario differs from authored scenario')
    scenes = {}
    for scene in authored['scenes']:
        key = scene['state_hash']
        if key in scenes:
            raise ValueError('duplicate authored scenario state')
        scenes[key] = scene
    result = copy.deepcopy(selected)
    seen = set()
    for scene in result['scenario']['scenes']:
        state = scene['state_hash']
        if state in seen or state not in scenes:
            raise ValueError('duplicate or unknown selected scenario state')
        seen.add(state)
        source = scenes[state]
        if any(scene.get(field) != source.get(field) for field in
               ('entry_tag', 'state_index', 'public', 'map_bubble')):
            raise ValueError('selected scene differs from authored scene')
        definitions = {}
        for definition in source['sensors']:
            key = definition['key'], definition['variant'], definition['index']
            if key in definitions:
                raise ValueError('duplicate authored sensor binding')
            if not definition.get('resource_groups'):
                raise ValueError('authored sensor lacks resource scope')
            definitions[key] = definition
        retained = set()
        for definition in scene['sensors']:
            key = definition['key'], definition['variant'], definition['index']
            if key in retained or definitions.get(key) != definition:
                raise ValueError('selected sensor differs from authored binding')
            retained.add(key)
        for key, definition in definitions.items():
            if key not in retained and 0 in definition['resource_groups']:
                scene['sensors'].append(copy.deepcopy(definition))
    return result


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
            entity_placement_tag=f'{word(blob, offset + 12):08x}',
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
        if ident[1] == 4 and component == 0x8080092e:
            result[-1]['object_token'] = f'{word(blob, offset + 52):08x}'
        # Combatants bind a squad immediately after their sensor descriptor.
        # Some social squads have no separate placed squad component: the
        # client registers that sensor from this reference. Schema IDs are
        # D1 family annotations validated against live squad registries.
        if ident[1] == 2 and offset + 76 <= len(blob):
            squad_key = f'{word(blob, offset + 68):08x}'
            squad_packed = word(blob, offset + 72)
            squad = squad_key, squad_packed >> 24, squad_packed & 0xffff
            if squad[1] == 1 and not squad_packed & 0x00ff0000 and squad in slots:
                result.append(dict(key=squad[0], variant=1, index=squad[2],
                                   config_tag=f'{tag:08x}', descriptor_offset=offset + 68,
                                   source='combatant_squad_reference',
                                   component_class=None,
                                   map_bubble=result[-1]['map_bubble'],
                                   sense_schema='80800357', auth_schema='8080071e'))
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
                    # Active patch archives retain removed placement handles
                    # as an all-zero 48-byte record (Tower event decorations).
                    if blob == bytes(48):
                        placement.setdefault('empty_tags', []).append(value)
                        continue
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
            entities = placement['entity_placement_tag']
            if entities != 'ffffffff':
                # 808009a2 is a map entity/transform table, not a parent
                # sensor object. It does not expand the sensor roster.
                placement['entity_placements_decoded'] = False
                if int(entities, 16) in tags:
                    record_source(int(entities, 16))
    return dict(format_version=2, game='Destiny PS3 1.24',
                scope='Declared slots and placed sensor bindings; runtime activation is separate.',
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
    parser.add_argument('--scenario', type=lambda v: int(v, 16), help='Resolve scenario_client bubble states and resource lists (hex tag)')
    parser.add_argument('--state', action='append', default=[], help='Restrict scenario to an authored state hash (hex); repeatable')
    parser.add_argument('--live', type=Path, action='append', default=[], help='Saved read-only sensor catalog to compare')
    parser.add_argument('--output', type=Path, required=True)
    parser.add_argument('--runtime-output', type=Path, help='Also write the compact scenario roster consumed by the server')
    parser.add_argument('--runtime-base', type=Path, help='Retain a selected runtime roster and all directly declared primary dependencies')
    parser.add_argument('--encounter-output', type=Path, help='Also join scoped controllers, volumes, entities and supported native patterns')
    args = parser.parse_args()
    if args.runtime_base and (args.scenario is None or not args.runtime_output):
        parser.error('--runtime-base requires --scenario and --runtime-output')
    tags = load_tags(args.tags)
    scenes = []
    selected = {int(v, 16) for v in args.object}
    if args.scenario is not None:
        if selected:
            parser.error('--scenario and --object are mutually exclusive')
        scenario = parse_scenario(tags[args.scenario][1])
        states = {f'{int(v, 16):08x}' for v in args.state}
        if states - {s['state_hash'] for s in scenario['states']}:
            parser.error('requested state not in scenario')
        for state in scenario['states']:
            if states and state['state_hash'] not in states:
                continue
            scene = scene_objects(tags, int(state['entry_tag'], 16))
            scenes.append({**state, **scene})
            selected.update(int(v, 16) for v in scene['objects'])
    elif args.state:
        parser.error('--state requires --scenario')
    result = build_catalog(tags, selected)
    if scenes:
        if result['missing_tags']:
            raise ValueError('cannot generate scene rosters with missing tags: ' + ', '.join(result['missing_tags']))
        for scene in scenes:
            scene['sensors'] = scene_roster(result, scene['objects'], scene['map_bubble'], scene['object_groups'])
        result['scenario'] = dict(tag=f'{args.scenario:08x}', name=scenario['name'], scenes=scenes)
    result['comparisons'] = {p.name: compare_live(result, json.loads(p.read_text())) for p in args.live}
    if args.encounter_output:
        if not scenes:
            parser.error('--encounter-output requires --scenario')
        from package_encounter_graph import export
        graph = export(result, tags)
        args.encounter_output.parent.mkdir(parents=True, exist_ok=True)
        args.encounter_output.write_text(json.dumps(graph, indent=2) + '\n')
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, indent=2) + '\n')
    if args.runtime_output:
        if not scenes:
            parser.error('--runtime-output requires --scenario')
        raw = tags[args.scenario][1]
        compact_scenes = [{key: scene[key] for key in
                           ('state_hash', 'state_index', 'public', 'entry_tag', 'map_bubble', 'sensors')}
                          for scene in scenes]
        compact = dict(format_version=1, game=result['game'],
                       scenario=dict(tag=f'{args.scenario:08x}', name=scenario['name'], scenes=compact_scenes),
                       provenance=dict(scenario_sha256=hashlib.sha256(raw).hexdigest(),
                                       primary_checksum=f'{word(raw, 8):08x}',
                                       world_checksum=f'{word(raw, 12):08x}',
                                       source_hashes={tag: source['sha256'] for tag, source in result['sources'].items()}))
        if args.runtime_base:
            selected = read_json(args.runtime_base)
            source_provenance = compact['provenance']
            compact = retain_primary_dependencies(selected, compact)
            compact['provenance'] = {
                **compact.get('provenance', {}),
                **dict(selected_runtime_sha256=hashlib.sha256(read_bytes(args.runtime_base)).hexdigest(),
                       complete_runtime_provenance=source_provenance),
            }
        args.runtime_output.parent.mkdir(parents=True, exist_ok=True)
        write_json(args.runtime_output, compact, indent=2)
    print(json.dumps(dict(summary=result['summary'], missing_tags=result['missing_tags'],
                         comparisons={k: v['counts'] for k, v in result['comparisons'].items()})))


if __name__ == '__main__':
    main()
