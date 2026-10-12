#!/usr/bin/env python3
"""Export Director group choices and state expressions from verified PS3 tags.

These are map-node presentation predicates, separate from Activity-node simple
requirements. Source-less runtime flags are unresolved, not assumed to be
global availability or character progression. This tool never changes state.
"""
import argparse
import hashlib
import json
from pathlib import Path
import struct

from package_sensor_catalog import array, word


def source_flags(blob):
    if word(blob, 0) != len(blob):
        raise ValueError('source map size mismatch')
    result = {}
    for field, scope in ((4, 'account_history'), (12, 'account_offer'),
                         (20, 'character_history')):
        for slot, offset in enumerate(array(blob, field, 0x8080183e, 8)):
            public_hash, runtime, reserved = struct.unpack_from('>IHH', blob, offset)
            if reserved or runtime in result:
                raise ValueError('invalid or repeated source mapping')
            result[runtime] = dict(scope=scope, slot=slot, public_hash=f'{public_hash:08x}')
    return result


def objective_unlocks(blob):
    """Native00c5a448 enables these flags while an owned objective is incomplete.

    A definition index, its value selector and a runtime unlock flag are three
    separate namespaces. Retain each rather than treating the array as another
    persisted character-history mapping.
    """
    if word(blob, 0) != len(blob):
        raise ValueError('objective catalog size mismatch')
    result = {}
    for index, offset in enumerate(array(blob, 4, 0x80801e83, 40)):
        objective = dict(definition_index=index, offset=offset,
            public_hash=f'{word(blob, offset):08x}',
            value_selector=struct.unpack_from('>h', blob, offset + 4)[0],
            comparison_mode=blob[offset + 8],
            threshold=struct.unpack_from('>i', blob, offset + 20)[0])
        for entry in array(blob, offset + 24, 0x8080479f, 2):
            runtime = struct.unpack_from('>h', blob, entry)[0]
            if not 0 <= runtime < 8192:
                raise ValueError('invalid objective unlock flag')
            result.setdefault(runtime, []).append(objective)
    return result


def expression(blob, field, sources, objectives):
    steps = []
    for offset in array(blob, field, 0x80801776, 8):
        opcode, operand = blob[offset], word(blob, offset + 4)
        if blob[offset + 1:offset + 4] != bytes(3):
            raise ValueError('nonzero expression reserved bytes')
        step = dict(opcode=opcode, operand=f'{operand:08x}')
        if opcode == 1:
            step['runtime_flag'] = operand & 0xffff
            step['source'] = sources.get(operand & 0xffff)
            if operand & 0xffff in objectives:
                step['incomplete_objectives'] = objectives[operand & 0xffff]
        steps.append(step)
    return steps


def groups(blob, sources, objectives=None):
    if word(blob, 0) != len(blob):
        raise ValueError('Director group size mismatch')
    result = []
    objectives = objectives or {}
    for offset in array(blob, 4, 0x80801918, 20):
        group = dict(hash=f'{word(blob, offset):08x}', offset=offset,
                     activities=[], states=[])
        for member in array(blob, offset + 4, 0x8080177d, 16):
            if word(blob, member) != word(blob, offset):
                raise ValueError('activity member group hash mismatch')
            node, reserved = struct.unpack_from('>HH', blob, member + 4)
            if reserved:
                raise ValueError('nonzero activity member reserved halfword')
            group['activities'].append(dict(node_index=node, offset=member,
                expression=expression(blob, member + 8, sources, objectives)))
        for state in array(blob, offset + 12, 0x80801791, 12):
            if blob[state + 1:state + 4] != bytes(3):
                raise ValueError('nonzero state reserved bytes')
            group['states'].append(dict(state=blob[state], offset=state,
                expression=expression(blob, state + 4, sources, objectives)))
        result.append(group)
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tags-dir', type=Path, required=True)
    parser.add_argument('--unlock-sources', type=Path, required=True,
                        help='manifest-verified 80a5f249 source mapping')
    parser.add_argument('--objectives', type=Path,
                        help='manifest-verified 80a5f242 objective catalog; annotate owned incomplete-objective flags')
    parser.add_argument('--node', type=int, action='append', default=[],
                        help='retain groups containing this Activity-node index; repeatable')
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    source = args.unlock_sources.read_bytes()
    sources = source_flags(source)
    objectives = objective_unlocks(args.objectives.read_bytes()) if args.objectives else {}
    result = dict(format_version=1, source_mapping_sha256=hashlib.sha256(source).hexdigest(),
                  limits='Unmapped flags and numeric states retain unknown provenance; '
                         'an export does not authorize granting their values.', resources=[])
    if args.objectives:
        result['objective_catalog_sha256'] = hashlib.sha256(args.objectives.read_bytes()).hexdigest()
    for path in sorted(args.tags_dir.glob('*_ref-808017ae_*.bin')):
        blob = path.read_bytes()
        rows = groups(blob, sources, objectives)
        if args.node:
            rows = [row for row in rows if any(member['node_index'] in args.node
                    for member in row['activities'])]
        if rows:
            result['resources'].append(dict(tag=path.name[:8],
                sha256=hashlib.sha256(blob).hexdigest(), groups=rows))
    if not result['resources']:
        raise ValueError('no matching Director groups')
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(result, indent=2) + '\n')


if __name__ == '__main__':
    main()
