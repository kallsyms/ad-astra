#!/usr/bin/env python3
"""Export installed 56578 Director map groups and their ordered predicates.

The active book-to-group alias matters: the old Earth group remains installed
alongside the RoI group. This read-only exporter never grants a flag or value.
"""

import argparse
import hashlib
from pathlib import Path
import struct
import sys

sys.path.append(str(Path(__file__).resolve().parents[1]))
from package_unlock_contexts import expression_tree
from orbis_ownership_contract import Image
from roi_strike_collectible_layout import native_fields_for_schema, native_type_index
from roi_strike_contract import Tags, pointer, rows, u32, write_json


PERSISTENT_SCOPES = {1: 'account_history', 2: 'account_offers', 3: 'character_history'}


def checked_resource(tags, tag, schema):
    blob = tags.get(tag, schema)
    if blob is None or len(blob) < 8 or struct.unpack_from('<Q', blob)[0] != len(blob):
        raise ValueError(f'missing or invalid installed resource {tag:08x}')
    return blob


def scalar_sources(blob):
    result = {}
    for field, scope in ((8, 'account_values'), (24, 'character_values')):
        for slot, at in enumerate(rows(blob, field, 0x80801A25, 8)):
            public, runtime, reserved = struct.unpack_from('<IHH', blob, at)
            if reserved or runtime in result:
                raise ValueError('duplicate or invalid native scalar source')
            result[runtime] = dict(scope=scope, slot=slot, public_hash=f'{public:08x}', offset=at)
    return result


def flag_sources(metadata, mapping):
    result = {}
    for runtime, at in enumerate(rows(metadata, 8, 0x808018B8, 8)):
        public, scope, slot = struct.unpack_from('<IHH', metadata, at)
        if scope not in (0, 1, 2, 3) or scope == 0 and slot != 0xFFFF:
            raise ValueError('unsupported native flag source scope')
        result[runtime] = dict(public_hash=f'{public:08x}', scope_code=scope,
                               scope=PERSISTENT_SCOPES.get(scope, 'unresolved_computed'),
                               slot=slot if scope else None, metadata_offset=at)
    for field, scope_code in ((8, 1), (24, 2), (40, 3)):
        for slot, at in enumerate(rows(mapping, field, 0x8080183E, 8)):
            public, runtime, reserved = struct.unpack_from('<IHH', mapping, at)
            source = result.get(runtime)
            if reserved or source is None or (source['public_hash'], source['scope_code'], source['slot']) != (f'{public:08x}', scope_code, slot):
                raise ValueError('native flag source and reverse map differ')
            source['source_mapping_offset'] = at
    return result


def expression(blob, field, flags, scalars):
    steps = []
    for at in rows(blob, field, 0x80801776, 8):
        opcode, operand = struct.unpack_from('<II', blob, at)
        if not 1 <= opcode <= 21:
            raise ValueError('unsupported native expression opcode or reserved bytes')
        step = dict(offset=at, opcode=opcode, operand=f'{operand:08x}')
        if opcode == 1:
            step['runtime_flag'] = operand & 0xFFFF
            step['source'] = flags.get(operand & 0xFFFF)
        elif opcode == 10:
            step['runtime_scalar'] = operand & 0xFFFF
            step['source'] = scalars.get(operand & 0xFFFF)
        steps.append(step)
    return dict(field_offset=field, steps=steps, tree=expression_tree(steps))


def groups(blob, flags, scalars, activity_hashes):
    result = []
    for at in rows(blob, 8, 0x80801918, 40):
        public = u32(blob, at)
        if u32(blob, at + 4):
            raise ValueError('native Director group padding differs')
        group = dict(hash=f'{public:08x}', offset=at, members=[], states=[])
        for member in rows(blob, at + 8, 0x8080177D, 24):
            repeated, node, reserved = struct.unpack_from('<IHH', blob, member)
            if repeated != public or reserved or node >= len(activity_hashes):
                raise ValueError('invalid native Director member identity')
            group['members'].append(dict(node=node, activity_hash=activity_hashes[node], offset=member,
                                         expression=expression(blob, member + 8, flags, scalars)))
        for state in rows(blob, at + 24, 0x80801791, 24):
            if blob[state] > 4 or blob[state + 1:state + 8] != bytes(7):
                raise ValueError('unsupported native Director state or padding')
            group['states'].append(dict(state=blob[state], offset=state,
                                        expression=expression(blob, state + 8, flags, scalars)))
        result.append(group)
    return result


def consumer_contract(image):
    expected = {
        0x25CDEA: ('mov', 'eax, dword ptr [rax + 0x38]'),
        0x25A752: ('call', 'qword ptr [rax + 0x30]'),
        0x25A781: ('mov', 'eax, dword ptr [r15 + r12*8 + 0x10]'),
        0x267652: ('movzx', 'esi, byte ptr [rcx + 4]'),
        0x267659: ('mov', 'rcx, qword ptr [rcx + 0x330]'),
        0x264375: ('mov', 'rax, qword ptr [rsi + 0x18]'),
        0x264393: ('dec', 'r12'),
        0x2643AE: ('call', '0x28eba0'),
        0x2643B7: ('lea', 'r13, [r15 - 0x18]'),
        0x2643C2: ('call', '0x28e530'),
        0x2643CB: ('movsx', 'eax, byte ptr [r14 + r15 - 8]'),
        0x590244: ('call', '0x264360'),
        0x5902C4: ('cmp', 'r15d, 3'),
        0x5902C8: ('jl', '0x590330'),
        0x5902D7: ('call', '0x263c10'),
    }
    functions, actual = {}, {}
    for at in expected:
        function = image.function(at)
        functions[function['start']] = {k: v for k, v in function.items() if k != 'instructions'}
        actual.update({int(row['rva'], 16): (row['operation'], row['operands']) for row in function['instructions']})
    if any(actual.get(at) != value for at, value in expected.items()):
        raise ValueError('native Director selector/activation consumer differs')
    if image.relative.get(0x190D270) != 0x25A730 or image.relative.get(0x190CF70) != 0x25CDD0:
        raise ValueError('native Director source interface vtable differs')
    return dict(executable_sha256=image.sha256, functions=functions,
                selected_instructions=[dict(rva=f'{at:08x}', operation=value[0], operands=value[1]) for at, value in expected.items()],
                state_choice='Walk states backwards; first empty/true predicate wins; default state0.',
                activity_enumeration='The derived map update enumerates member activities only when selected state >=3.',
                group_selection='The active book source byte+4 chooses the group resource through interface+0x330; its table getter uses client-root+0x38.')


def export(tags, image, selected_nodes=()):
    native = consumer_contract(image)
    root = checked_resource(tags, 0x80A58001, 0x80801750)
    group_tag, activity_tag, book_tag = (u32(root, field) for field in (0x38, 0x48, 0x128))
    if (group_tag, activity_tag, book_tag) != (0x80A5E221, 0x80A63A73, 0x80A5FFB7):
        raise ValueError('installed Director source roots differ')
    index = checked_resource(tags, group_tag, 0x80801868)
    books = checked_resource(tags, book_tag, 0x8080173E)
    activities = checked_resource(tags, activity_tag, 0x80801915)
    activity_hashes = []
    for at in rows(activities, 8, 0x808018A7, 16):
        public, reserved = struct.unpack_from('<II', activities, at)
        if reserved or u32(activities, pointer(activities, at + 8)) != public:
            raise ValueError('native activity hash/index descriptor mismatch')
        activity_hashes.append(public)
    flags = flag_sources(checked_resource(tags, 0x80A5FFCD, 0x8080179C),
                         checked_resource(tags, 0x80A5FFCC, 0x8080189F))
    scalars = scalar_sources(checked_resource(tags, 0x80A5FFCE, 0x808019F0))
    resources = []
    for ordinal, at in enumerate(rows(index, 8, 0x80801841, 24)):
        tag = u32(index, at + 16)
        if index[at + 4:at + 16] != bytes(12) or u32(index, at + 20):
            raise ValueError('Director group index contains unsupported fields')
        blob = checked_resource(tags, tag, 0x808017AE)
        decoded = groups(blob, flags, scalars, activity_hashes)
        if selected_nodes:
            decoded = [group for group in decoded if any(member['node'] in selected_nodes for member in group['members'])]
        resources.append(dict(index=ordinal, index_offset=at, public_hash=f'{u32(index, at):08x}',
                              tag=f'{tag:08x}', sha256=hashlib.sha256(blob).hexdigest(), groups=decoded))
    active_books = []
    for at in rows(books, 8, 0x80801885, 24):
        selector = books[at + 4]
        if selector >= len(resources) or books[at + 5:at + 8] != bytes(3):
            raise ValueError('Director book selects an unknown group resource')
        active_books.append(dict(public_hash=f'{u32(books, at):08x}', offset=at, group_index=selector,
                                 group_tag=resources[selector]['tag'],
                                 expression=expression(books, at + 8, flags, scalars)))
    type_index = native_type_index(image.blob)
    layouts = {}
    for schema, expected_size in ((0x80801918, 40), (0x8080177D, 24), (0x80801791, 24), (0x80801841, 24), (0x80801885, 24)):
        descriptor, table, fields = native_fields_for_schema(image.blob, schema, type_index)
        if type_index[schema]['size'] != expected_size:
            raise ValueError('installed Director element layout differs')
        layouts[f'{schema:08x}'] = dict(descriptor=descriptor, table=table, fields=fields, **type_index[schema])
    return dict(version=1, build=56578, native_consumer=native, layouts=layouts,
                selected_nodes=list(selected_nodes), active_books=active_books, resources=resources,
                source_hashes=tags.sources,
                limits='Numeric states preserve installed meaning. Scope0 flags have no qualified persistent source. Predicates authorize no grants; activity admission and physical playability remain separate.')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tags', type=Path, required=True)
    parser.add_argument('--native-image', type=Path, required=True)
    parser.add_argument('--node', type=int, action='append', default=[])
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    result = export(Tags(args.tags), Image(args.native_image), args.node)
    write_json(args.output, result)
    print(f"{len(result['active_books'])} active books, {sum(len(r['groups']) for r in result['resources'])} selected Director groups")


if __name__ == '__main__':
    main()
