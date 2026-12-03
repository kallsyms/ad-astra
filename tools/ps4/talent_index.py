#!/usr/bin/env python3
"""Qualify Orbis subclass talent ordinals against independent legacy source grids."""

import argparse
import gzip
import hashlib
import json
from pathlib import Path
import struct

from activity_index import array as checked_array

SUNBREAKER_GRID = 875143769
NO_NODE_SET = 0x811C9DC5


def array(data, offset, element, stride):
    if struct.unpack_from('<Qq', data, offset) == (0, 0):
        return ()
    return checked_array(data, offset, element, stride)


def word(data, offset):
    return struct.unpack_from('<I', data, offset)[0]


def count(data, offset):
    return struct.unpack_from('<Q', data, offset)[0]


def signed_byte(data, offset):
    return struct.unpack_from('b', data, offset)[0]


def decode_grid(data):
    nodes = []
    for node in array(data, 0x10, 0x80801728, 0x40):
        steps = []
        activations = []
        for step_index, step in enumerate(array(data, node + 0x18, 0x80801758, 0x98)):
            activations.append((count(data, step + 0x10), count(data, step + 0x20),
                                word(data, step + 0x30), data[step + 0x34], data[step + 0x35]))
            properties = list(array(data, step, 0x808016DE, 0x50))
            for property_index, prop in enumerate(properties):
                abilities, patterns = [], []
                for ability_index, ability in enumerate(array(data, prop, 0x808018E8, 16)):
                    patterns.append(signed_byte(data, ability + 11))
                    slot = signed_byte(data, ability + 12)
                    if slot != -1:
                        if not 0 <= slot < 5:
                            raise ValueError('ability slot outside the native state')
                        abilities.append([slot, ability_index])
                passive = [struct.unpack_from('<h', data, at)[0]
                           for at in array(data, prop + 0x20, 0x80804628, 2)]
                steps.append(dict(step=step_index, property=property_index,
                                  propertyCount=len(properties), abilities=abilities,
                                  abilityPatterns=patterns, passivePerks=passive))
        variable_relative = struct.unpack_from('<q', data, node + 0x28)[0]
        variable = signed_byte(data, node + 0x28 + variable_relative) if variable_relative else -1
        nodes.append(dict(native_hash=word(data, node), node_set=word(data, node + 0x38),
                          prerequisite_count=count(data, node + 8), flags=data[node + 0x3C],
                          activations=activations, variable=variable,
                          stepCount=count(data, node + 0x18), steps=steps))
    if not 0 < len(nodes) <= 36:
        raise ValueError('grid node count outside talent state capacity')
    return dict(header_hash=word(data, 8),
                progression=struct.unpack_from('<h', data, 0x30)[0], nodes=nodes)


def legacy_node_identities(source):
    data = bytes.fromhex(source['gridHex'])
    if hashlib.sha256(data).hexdigest() != source['source']['sha256']:
        raise ValueError('legacy grid fixture hash differs')
    amount = struct.unpack_from('>I', data, 8)[0]
    start = struct.unpack_from('>I', data, 12)[0] + 28
    result = []
    for index in range(amount):
        node = start + index * 36
        steps = struct.unpack_from('>I', data, node + 12)[0]
        step_start = node + struct.unpack_from('>I', data, node + 16)[0] + 32
        activations = []
        for ordinal in range(steps):
            step = step_start + ordinal * 64
            activations.append((struct.unpack_from('>I', data, step + 8)[0],
                                struct.unpack_from('>I', data, step + 16)[0],
                                struct.unpack_from('>I', data, step + 24)[0],
                                data[step + 28], data[step + 29]))
        result.append(dict(identity=(struct.unpack_from('>I', data, node)[0],
                                    struct.unpack_from('>I', data, node + 28)[0]),
                           prerequisite_count=struct.unpack_from('>I', data, node + 4)[0],
                           flags=data[node + 32], activations=activations))
    return result


def qualify(data, legacy, source, progression_data):
    decoded = decode_grid(data)
    # The Sunbreaker header is f45d8278 in both builds. Resolve the
    # actual progression through the compact selector and registry row.
    if decoded['header_hash'] != struct.unpack_from('>I', bytes.fromhex(source['gridHex']), 4)[0]:
        raise ValueError('native/legacy grid header hash differs')
    if len(decoded['nodes']) != len(legacy['nodes']):
        raise ValueError('grid node count differs')
    identities = legacy_node_identities(source)
    for index, (current, previous) in enumerate(zip(decoded['nodes'], legacy['nodes'])):
        identity = identities[index]
        if (current['native_hash'], current['node_set']) != identity['identity']:
            raise ValueError(f'native node identity/order differs at {index}')
        for field in ('prerequisite_count', 'flags', 'activations'):
            if current[field] != identity[field]:
                raise ValueError(f'native node {field} differs at {index}')
        if (current['variable'], current['stepCount']) != (previous['variable'], previous['stepCount']):
            raise ValueError(f'node variable/step shape differs at {index}')
        old_steps = [{key: value for key, value in step.items() if key != 'initiallyUnlocked'}
                     for step in previous['steps']]
        if current['steps'] != old_steps:
            raise ValueError(f'node ability/property/passive bindings differ at {index}')
    rows = list(array(progression_data, 8, 0x808016E3, 0x38))
    progression = decoded['progression']
    if not 0 <= progression < len(rows):
        raise ValueError('native progression ordinal outside registry')
    row = rows[progression]
    progression_hash = word(progression_data, row)
    if progression_hash != legacy['progressionHash'] or progression_hash != source['progression']['hash']:
        raise ValueError('native progression ordinal resolves to a different public hash')
    amounts = [word(progression_data, step)
               for step in array(progression_data, row + 8, 0x808017FA, 8)]
    previous_amounts = [value[0] for value in struct.iter_unpack(
        '>IHH', bytes.fromhex(source['progression']['stepRecordsHex']))]
    if amounts != previous_amounts:
        raise ValueError('native XP progression thresholds differ')
    return dict(progression=progression, progression_hash=progression_hash,
                node_count=len(decoded['nodes']), thresholds=amounts,
                grid_header_hash=decoded['header_hash'],
                node_order_and_bindings_equal=True, activation_counts_rank_and_set_equal=True)


def sunbreaker_hammer_sources(native, legacy, thresholds):
    nodes = list(array(native, 0x10, 0x80801728, 0x40))
    legacy_nodes = struct.unpack_from('>I', legacy, 12)[0] + 28
    result = []
    for index in (0, 1, 9, 11, 12):
        node = nodes[index]
        step, = array(native, node + 0x18, 0x80801758, 0x98)
        prop, = array(native, step, 0x808016DE, 0x50)
        ability, = array(native, prop, 0x808018E8, 16)
        old_node = legacy_nodes + index * 36
        old_step = old_node + struct.unpack_from('>I', legacy, old_node + 16)[0] + 32
        old_property = old_step + struct.unpack_from('>I', legacy, old_step + 4)[0] + 20
        old_ability = old_property + struct.unpack_from('>I', legacy, old_property + 4)[0] + 20
        ability_hash = word(native, ability)
        target_pattern = native[ability + 4]
        pattern, slot = struct.unpack_from('bb', native, ability + 11)
        if (ability_hash, target_pattern, pattern, slot) != struct.unpack_from('>IB6xbb', legacy, old_ability):
            raise ValueError('Sunbreaker ability or modifier operand differs across builds')
        variant = index in (11, 12)
        flags = native[node + 0x3C]
        if count(native, node + 8) or count(native, step + 0x20) or flags != (0 if variant else 2) or native[step + 0x35]:
            raise ValueError('Sunbreaker node introduced an unqualified prerequisite, cost or action')
        rank = native[step + 0x34]
        requires = word(native, step + 0x30)
        members = [] if requires == NO_NODE_SET else [
            i for i, offset in enumerate(nodes) if word(native, offset + 0x38) == requires]
        conditions = []
        for condition in array(native, step + 0x10, 0x808016E4, 16):
            operand, = array(native, condition, 0x80801776, 8)
            conditions.append(struct.unpack_from('<II', native, operand))
        if variant and (target_pattern != 14 or pattern != -1 or members != [9] or conditions != [(1, 5021)]):
            raise ValueError('Sunbreaker Hammer variant target or prerequisite changed')
        if not variant and (members or conditions or target_pattern != 255 or pattern < 0):
            raise ValueError('Sunbreaker base ability target or prerequisite changed')
        result.append(dict(node=index, node_offset=node, step_offset=step, ability_offset=ability,
                           exclusive_set=word(native, node + 0x38), minimum_rank=rank,
                           minimum_xp=sum(thresholds[:rank]), required_set=requires,
                           required_any_nodes=members, native_conditions=conditions, node_flags=flags,
                           ability_hash=ability_hash, target_pattern=target_pattern,
                           pattern=pattern, slot=slot))
    return result


def native_talent_requests(path):
    from orbis_ownership_contract import Image

    image = Image(path)
    witnesses = {
        0x553045: ('call', '0x27f8c0'),
        0x55304A: ('mov', 'edi, 0x321'),
        0x553057: ('call', '0x553140'),
        0x553105: ('call', '0x27fa80'),
        0x55310A: ('mov', 'edi, 0x322'),
        0x553117: ('call', '0x553140'),
        0x27F96B: ('mov', 'qword ptr [r13], rax'),
        0x27F96F: ('mov', 'byte ptr [r13 + 8], r14b'),
        0x27FB2B: ('mov', 'qword ptr [r13], rax'),
        0x27FB2F: ('mov', 'byte ptr [r13 + 8], r14b'),
        0x285F4B: ('cmp', 'byte ptr [rdx + rdi + 0x1b], 0xff'),
        0x285F50: ('je', '0x285f91'),
    }
    functions, retained = {}, {}
    for address in witnesses:
        info = image.function(address)
        functions[info['start']] = {k: v for k, v in info.items() if k != 'instructions'}
        retained.update({int(row['rva'], 16): row for row in info['instructions']
                         if int(row['rva'], 16) in witnesses})
    for address, expected in witnesses.items():
        row = retained.get(address)
        if not row or (row['operation'], row['operands']) != expected:
            raise ValueError('native talent request or empty-pattern branch changed')
    return dict(image_sha256=image.sha256, functions=list(functions.values()),
                witnesses=list(retained.values()))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('table', type=Path, help='native 808018c2 grid registry')
    parser.add_argument('progressions', type=Path, help='native 80801779 progression registry')
    parser.add_argument('grids', type=Path, help='directory of extracted 80801963 entries')
    parser.add_argument('legacy_catalog', type=Path, help='talent_grids.json.gz')
    parser.add_argument('legacy_sources', type=Path, help='talent_activation_sources.json')
    parser.add_argument('output', type=Path)
    parser.add_argument('--image', type=Path, help='also qualify 56578 upgrade/switch request and triple consumer')
    args = parser.parse_args()
    with gzip.open(args.legacy_catalog, 'rt') as stream:
        catalog = {entry['hash']: entry for entry in json.load(stream)['grids']}
    sources = {entry['gridHash']: entry for entry in json.loads(args.legacy_sources.read_text())['grids']}
    table, progressions = args.table.read_bytes(), args.progressions.read_bytes()
    result = []
    for index, row in enumerate(array(table, 8, 0x808017CB, 24)):
        public_hash, reserved, padding, tag, tail = struct.unpack_from('<IIQII', table, row)
        if reserved or padding or tail:
            raise ValueError('unexpected grid registry padding')
        if public_hash not in sources:
            continue
        paths = list(args.grids.glob(f'{tag:08x}_ref-80801963_*.bin'))
        if len(paths) != 1:
            raise ValueError(f'missing or ambiguous native grid {tag:08x}')
        payload = paths[0].read_bytes()
        qualified = qualify(payload, catalog[public_hash], sources[public_hash], progressions)
        if public_hash == SUNBREAKER_GRID:
            source = sources[public_hash]
            qualified['hammer_sources'] = sunbreaker_hammer_sources(
                payload, bytes.fromhex(source['gridHex']), qualified['thresholds'])
            qualified['legacy_grid_sha256'] = source['source']['sha256']
        result.append(dict(grid_hash=public_hash, grid=index, source_tag=f'{tag:08x}',
                           source_sha256=hashlib.sha256(payload).hexdigest(), **qualified))
    if set(sources) != {row['grid_hash'] for row in result}:
        raise ValueError('not every independent source grid was qualified')
    proof = dict(build=56578, mappings=result,
        registry_sha256=hashlib.sha256(table).hexdigest(),
        progression_registry_sha256=hashlib.sha256(progressions).hexdigest(),
        legacy_catalog_sha256=hashlib.sha256(args.legacy_catalog.read_bytes()).hexdigest(),
        legacy_sources_sha256=hashlib.sha256(args.legacy_sources.read_bytes()).hexdigest())
    if args.image:
        proof['native_requests'] = native_talent_requests(args.image)
    args.output.write_text(json.dumps(proof, indent=2) + '\n')
    print(f'Qualified {len(result)} native subclass grids, node bindings and XP curves')


if __name__ == '__main__':
    main()
