#!/usr/bin/env python3
"""Export the exact 56578 SDK/paid-tier/cooperative-access join, read only."""

import argparse
import hashlib
import json
from pathlib import Path
import struct

from director_groups import checked_resource, expression, flag_sources, scalar_sources
from orbis_ownership_contract import Image
from roi_strike_contract import Tags, pointer, rows


def export(tags, image):
    resources = {}
    field_sha = hashlib.sha256(image.read(0x1308050, 48)).hexdigest()
    decoder_sha = hashlib.sha256(image.read(0x102BC20, 48)).hexdigest()
    if field_sha != 'bf26ea3bacf19df52437f59ee5ed6ef89d0ba6f08c17953c9a16e220ec3a12df' or decoder_sha != '2fd6900fe445edf862b2ba66ebdd1d4d1c5217e64b26d26175923259cbad972c':
        raise ValueError('native account enum metadata/decoder changed')

    def resource(tag, schema):
        blob = checked_resource(tags, tag, schema)
        resources[f'{tag:08x}'] = hashlib.sha256(blob).hexdigest()
        return blob

    root = resource(0x80A58001, 0x80801750)
    if struct.unpack_from('<I', root, 0x28)[0] != 0x80A5FFB0:
        raise ValueError('native global activity requirements root changed')
    activities = resource(0x80A63A73, 0x80801915)
    requirements = resource(0x80A5FFB0, 0x80801864)
    metadata = resource(0x80A5FFCD, 0x8080179C)
    mapping = resource(0x80A5FFCC, 0x8080189F)
    scalars = scalar_sources(resource(0x80A5FFCE, 0x808019F0))
    flags = flag_sources(metadata, mapping)
    paid = flags[834]
    if (paid['public_hash'], paid['scope_code'], paid['slot']) != ('af32cee7', 2, 12):
        raise ValueError('native paid-tier account source changed')
    definitions = resource(0x80A63A79, 0x80801822)
    purchase = list(rows(definitions, 8, 0x80801944, 40))[4]
    symbol_at = pointer(definitions, purchase + 8)
    symbol = definitions[symbol_at:definitions.index(0, symbol_at)].decode('ascii')
    key = struct.unpack_from('<I', definitions, purchase + 16)[0]
    operands = [struct.unpack_from('<I', definitions, at)[0]
                for at in rows(definitions, purchase + 24, 0x8080185C, 4)]
    if (symbol, key, operands) != ('paid.tier', 0xE0000002, [0x20342]):
        raise ValueError('native paid-tier definition changed')
    group = next(at for at in rows(requirements, 0x30, 0x80801778, 40)
                 if struct.unpack_from('<I', requirements, at + 32)[0] == 0x99CA0B68)
    sides = {}
    for name, field in [('leader', group), ('fireteam', group + 16)]:
        entries = list(rows(requirements, field, 0x808016E4, 16))
        if len(entries) != 1:
            raise ValueError('cooperative requirement alternatives changed')
        sides[name] = expression(requirements, entries[0], flags, scalars)
        if sides[name]['tree'] != ['or', ['flag', 834], ['and', ['flag', 833], ['not', ['flag', 830]]]]:
            raise ValueError('cooperative paid-tier predicate changed')
    nodes = []
    activity_rows = list(rows(activities, 8, 0x808018A7, 16))
    for node in [380, 426, 428]:
        at = pointer(activities, activity_rows[node] + 8)
        groups = [struct.unpack_from('<I', activities, field)[0]
                  for field in rows(activities, at + 8, 0x80800070, 4)]
        if 0x99CA0B68 not in groups:
            raise ValueError('activity no longer declares cooperative access')
        nodes.append(dict(node=node, descriptor_offset=at, public_hash=f'{struct.unpack_from("<I", activities, at)[0]:08x}',
                          global_requirements=[f'{value:08x}' for value in groups]))
    expected = {
        0x59F943: ('call', '0x244ee0'), 0x59F94B: ('call', '0x2457f0'),
        0x59F950: ('mov', 'bl, al'), 0x59F95A: ('test', 'bl, bl'),
        0x59F95C: ('je', '0x59f9ec'),
        0x59F96C: ('mov', 'dword ptr [rcx + rax*4], 0xe0000002'),
        0x245848: ('mov', 'al, byte ptr [rcx + 0x51]'),
        0x24584B: ('shr', 'al, 7'),
        0x9DB8F8: ('call', '0x263a60'), 0x9DB91A: ('call', '0x28e530'),
        0x9DB921: ('jne', '0x9db848'),
    }
    functions, actual = {}, {}
    for at in expected:
        function = image.function(at)
        functions[function['start']] = {k: v for k, v in function.items() if k != 'instructions'}
        actual.update({int(row['rva'], 16): (row['operation'], row['operands'])
                       for row in function['instructions']})
    if any(actual.get(at) != value for at, value in expected.items()):
        raise ValueError('native SDK/key/requirement consumer changed')
    return dict(version=1, build='56578.17.04.12.1251.evil', executable_sha256=image.sha256,
                sources=resources, nodes=nodes, cooperative_group=dict(hash='99ca0b68', offset=group, expressions=sides),
                feature=dict(key=f'{key:08x}', symbol=symbol, purchase_index=4, purchase_offset=purchase,
                             packed_operand='00020342', source=flags[834], width=2, bias=1,
                             allowed_decoded=2, allowed_wire=3, denied_decoded=1, denied_wire=2),
                wire=dict(schema='80800302', field_rva='01308050', field_span=48, field_sha256=field_sha,
                          decoder_rva='0102bc20', decoder_span=48, decoder_sha256=decoder_sha,
                          independent_contract='progress_logs/ps4-port/roi-bap-offer-refresh-contract.json'),
                native=dict(functions=functions, instructions=[dict(rva=f'{at:08x}', operation=op, operands=arg)
                                                              for at, (op, arg) in sorted(expected.items())]),
                policy='Only an affirmative current-subject/title/service private provider feature intersected with the actual native key report may publish native12. Session-only, expiring, explicitly revocable; no commercial entitlement or legacy/seed cache inference.')


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--tags', type=Path, required=True)
    parser.add_argument('--image', type=Path, required=True)
    parser.add_argument('--output', type=Path, required=True)
    args = parser.parse_args()
    result = export(Tags(args.tags), Image(args.image))
    args.output.write_text(json.dumps(result, indent=2) + '\n')


if __name__ == '__main__':
    main()
